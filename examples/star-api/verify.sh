#!/usr/bin/env bash
# Live verification of the Star API example.
#
# Compiles the example with the b4n1-server transport, starts it on a free
# loopback port, asserts every answer (exists and correct, exists and
# incorrect, should exist, must not exist), measures throughput with the
# server's own load client and prints METRIC lines. Exit 0 only when every
# check passes.
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$HERE/../../../.." && pwd)"
SERVER_DIR="$ROOT/private-repos/b4n1-server"
COMPILER="${B4N1_LANG_BIN:-$ROOT/private-repos/b4n1-lang/target/release/b4n1-lang}"
LOADGEN="${B4N1_LOADGEN:-$SERVER_DIR/target/release/examples/loadgen}"
PORT="${B4N1_STAR_PORT:-$(shuf -i 20000-40000 -n 1)}"
TMP="$(mktemp -d /tmp/star-api-verify.XXXXXX)"
PID=""

cleanup() {
    [ -n "$PID" ] && kill "$PID" 2>/dev/null
    [ -n "$PID" ] && wait "$PID" 2>/dev/null
    rm -rf "$TMP"
}
trap cleanup EXIT

pass=0; fail=0
ok()  { pass=$((pass+1)); echo "  ok   $1"; }
bad() { fail=$((fail+1)); echo "  FAIL $1" >&2; }
check_eq() { # check_eq <label> <got> <want>
    if [ "$2" = "$3" ]; then ok "$1"; else bad "$1 (got '$2', want '$3')"; fi
}

echo "== 0. runtime library exports the API the compiler emits"
RLIB="${B4N1_SERVER_RLIB:-$SERVER_DIR/target/release/libb4n1_server.rlib}"
if [ ! -f "$RLIB" ]; then
    bad "runtime library not found at $RLIB (rebuild private-repos/b4n1-server, release library)"
    exit 1
fi
# Capture the symbols in a variable first: with `set -o pipefail`, `nm | grep -q`
# reports failure because grep closes the pipe (SIGPIPE, exit 141).
has_add_header=0
if command -v nm >/dev/null 2>&1; then
    syms="$(nm -C "$RLIB" 2>/dev/null || true)"
    case "$syms" in *"Response::add_header"*) has_add_header=1 ;; esac
else
    strs="$(strings "$RLIB" 2>/dev/null || true)"
    case "$strs" in *add_header*) has_add_header=1 ;; esac
fi
if [ "$has_add_header" != 1 ]; then
    bad "$RLIB has no Response::add_header (stale runtime library; rebuild private-repos/b4n1-server, release library)"
    exit 1
fi
ok "runtime exports Response::add_header ($(stat -c%s "$RLIB") bytes)"

echo "== 1. compile with the b4n1-server transport"
[ -x "$COMPILER" ] || { echo "FAIL: compiler not found at $COMPILER (set B4N1_LANG_BIN)" >&2; exit 1; }
if ( cd "$HERE" && B4N1_HTTP_ENGINE=jewel "$COMPILER" compile main.bl "$TMP/star-api" >"$TMP/compile.log" 2>&1 ); then
    ok "compiled -> $(stat -c%s "$TMP/star-api") bytes"
else
    bad "compile failed"; tail -10 "$TMP/compile.log"; exit 1
fi

echo "== 2. start on 127.0.0.1:$PORT"
( B4N1_PORT="$PORT" B4N1_BIND=127.0.0.1 B4N1_RUNTIME_STATIC_DIR="$HERE/static" \
  setsid "$TMP/star-api" >"$TMP/server.log" 2>&1 & echo $! >"$TMP/pid" )
PID="$(cat "$TMP/pid")"
ready=0
for _ in $(seq 1 100); do
    if [ "$(curl -s -o /dev/null -w '%{http_code}' --max-time 1 "http://127.0.0.1:$PORT/healthz" 2>/dev/null)" = "200" ]; then ready=1; break; fi
    sleep 0.05
done
if [ "$ready" != 1 ]; then bad "server never answered"; cat "$TMP/server.log" >&2; exit 1; fi
grep -q "(b4n1-server)" "$TMP/server.log" && ok "transport is b4n1-server" || bad "server log does not name b4n1-server"
B="http://127.0.0.1:$PORT"

echo "== 3. four-state matrix (§2a)"
code=$(curl -s -o "$TMP/body" -D "$TMP/hdr" -w '%{http_code}' "$B/")
check_eq "GET / = 200" "$code" "200"
if grep -qi "^X-T: 1" "$TMP/hdr"; then ok "/ carries X-T (add_header statement)"; else bad "/ missing X-T"; fi
grep -qi '^content-type: text/html' "$TMP/hdr" && ok "/ is text/html" || bad "/ content-type is not text/html"
grep -q 'Star API' "$TMP/body" && grep -q '/static/app.css' "$TMP/body" && ok "/ links the static stylesheet" || bad "/ body missing title or stylesheet"

code=$(curl -s -o "$TMP/body" -D "$TMP/hdr" -w '%{http_code}' "$B/healthz")
check_eq "GET /healthz = 200" "$code" "200"
python3 - "$TMP/body" <<'PY' && ok "/healthz is JSON ok=true" || bad "/healthz body wrong"
import json,sys
d=json.load(open(sys.argv[1]))
assert d.get("ok")=="true", d
PY
grep -qi '^content-type: application/json' "$TMP/hdr" && ok "/healthz is application/json" || bad "/healthz content-type wrong"

code=$(curl -s -o "$TMP/body" -D "$TMP/hdr" -w '%{http_code}' "$B/api/status")
check_eq "GET /api/status = 200" "$code" "200"
if grep -qi '^X-Served-By: b4n1lang' "$TMP/hdr"; then ok "/api/status carries X-Served-By (add_header builtin)"; else bad "/api/status missing X-Served-By"; fi
python3 - "$TMP/body" <<'PY' && ok "/api/status carries engine=b4n1-server" || bad "/api/status body wrong"
import json,sys
d=json.load(open(sys.argv[1]))
assert d.get("service")=="star-api" and d.get("engine")=="b4n1-server" and d.get("not_found")=="urn:b4n1:error:not-found", d
PY

code=$(curl -s -o "$TMP/body" -w '%{http_code}' "$B/api/items")
check_eq "GET /api/items = 200" "$code" "200"
python3 - "$TMP/body" <<'PY' && ok "/api/items is a JSON list of 2" || bad "/api/items body wrong"
import json,sys
d=json.load(open(sys.argv[1]))
assert isinstance(d,list) and len(d)==2 and d[0]["name"]=="socket", d
PY

code=$(curl -s -o "$TMP/body" -w '%{http_code}' "$B/api/items/1")
check_eq "GET /api/items/1 = 200 (path capture)" "$code" "200"
python3 - "$TMP/body" <<'PY' && ok "captured id=1 returned the socket" || bad "/api/items/1 body wrong"
import json,sys
d=json.load(open(sys.argv[1]))
assert d.get("id")=="1" and d.get("name")=="socket", d
PY

code=$(curl -s -o "$TMP/body" -D "$TMP/hdr" -w '%{http_code}' "$B/api/items/99")
check_eq "GET /api/items/99 = 404 (unknown item)" "$code" "404"
python3 - "$TMP/body" <<'PY' && ok "unknown item answers typed JSON 404" || bad "unknown item body wrong"
import json,sys
d=json.load(open(sys.argv[1]))
assert d.get("error")=="urn:b4n1:error:not-found" and d.get("id")=="99", d
PY
grep -qi '^content-type: application/json' "$TMP/hdr" && ok "unknown item stays application/json" || bad "unknown item content-type wrong"

code=$(curl -s -o "$TMP/body" -w '%{http_code}' -X POST -H 'Content-Type: application/json' -d '{"name":"cable"}' "$B/api/items")
check_eq "POST /api/items = 201" "$code" "201"
python3 - "$TMP/body" <<'PY' && ok "POST read the JSON body field name=cable" || bad "POST body wrong"
import json,sys
d=json.load(open(sys.argv[1]))
assert d.get("created")=="cable", d
PY

code=$(curl -s -o "$TMP/body" -w '%{http_code}' -X POST -H 'Content-Type: application/json' -d '{}' "$B/api/items")
check_eq "POST /api/items empty = 400" "$code" "400"
python3 - "$TMP/body" <<'PY' && ok "missing field answers urn:b4n1:error:param-ausente" || bad "missing-field body wrong"
import json,sys
d=json.load(open(sys.argv[1]))
assert d.get("error")=="urn:b4n1:error:param-ausente" and d.get("field")=="name", d
PY

code=$(curl -s -o "$TMP/body" -D "$TMP/hdr" -w '%{http_code}' "$B/static/app.css")
check_eq "GET /static/app.css = 200" "$code" "200"
grep -qi '^content-type: text/css' "$TMP/hdr" && ok "static asset is text/css" || bad "static content-type wrong"
grep -qi '^cache-control: public, max-age=31536000, immutable' "$TMP/hdr" && ok "static asset is immutable" || bad "static cache header wrong"
cmp -s "$TMP/body" "$HERE/static/app.css" && ok "static bytes match the file" || bad "static bytes differ"

head_out=$(python3 - "$PORT" <<'PY'
import socket, sys
s = socket.create_connection(("127.0.0.1", int(sys.argv[1])), 5)
s.sendall(b"HEAD / HTTP/1.1\r\nHost: 127.0.0.1\r\nConnection: close\r\n\r\n")
data = b""
while True:
    chunk = s.recv(4096)
    if not chunk:
        break
    data += chunk
s.close()
head, _, body = data.partition(b"\r\n\r\n")
line = head.split(b"\r\n", 1)[0].split(b" ")[1].decode()
print(f"{line} {len(body)}")
PY
)
hcode="${head_out%% *}"; hbody="${head_out##* }"
check_eq "HEAD / = 200" "$hcode" "200"
check_eq "HEAD has no body" "$hbody" "0"

code=$(curl -s -o "$TMP/body" -D "$TMP/hdr" -w '%{http_code}' -X PUT "$B/api/items/1")
check_eq "PUT /api/items/1 = 405" "$code" "405"
grep -qi '^allow: GET, HEAD' "$TMP/hdr" && ok "405 carries Allow: GET, HEAD" || bad "405 Allow header wrong"

code=$(curl -s -o "$TMP/nope" -D "$TMP/nopehdr" -w '%{http_code}' "$B/nope")
check_eq "GET /nope = 404" "$code" "404"
cmp -s "$TMP/nope" "$TMP/body" >/dev/null 2>&1; code2=$(curl -s -o "$TMP/nope2" -w '%{http_code}' "$B/another/unknown")
check_eq "second unknown path = 404" "$code2" "404"
python3 - "$TMP/nope" <<'PY' && ok "unknown path answers the branded 404 fallback" || bad "404 fallback body wrong"
import json,sys
d=json.load(open(sys.argv[1]))
assert d.get("error")=="urn:b4n1:error:not-found", d
PY

code=$(curl -s -o /dev/null -w '%{http_code}' --path-as-is "$B/static/../main.bl")
check_eq "GET /static/../main.bl = 404 (traversal refused)" "$code" "404"

echo "== 4. zero 500 in the probes"
if curl -s -D - -o /dev/null "$B/api/status" | grep -qE '^HTTP/1\.1 5[0-9][0-9]'; then bad "500 seen"; else ok "zero 500"; fi

echo "== 5. measured throughput (b4n1-server loadgen)"
if [ -x "$LOADGEN" ]; then
    for probe in "/healthz:healthz" "/:page" "/api/status:api"; do
        path="${probe%%:*}"; name="${probe##*:}"
        out="$("$LOADGEN" --addr "127.0.0.1:$PORT" --path "$path" --conns 32 --requests 4000 2>&1)"
        rps="$(printf '%s\n' "$out" | awk '/throughput/{print $3}')"
        p95="$(printf '%s\n' "$out" | awk '/p95 latency/{print $4}')"
        delivered="$(printf '%s\n' "$out" | awk '/answered/{print $3}')"
        echo "METRIC probe=$name path=$path conns=32 requests=4000 rps=$rps p95_ms=$p95 delivered=$delivered"
    done
else
    bad "loadgen missing at $LOADGEN — cannot measure throughput"
fi

echo "== Star API: $pass ok, $fail fail"
[ "$fail" -eq 0 ] && echo "ALL_CHECKS_PASSED"
[ "$fail" -eq 0 ]
