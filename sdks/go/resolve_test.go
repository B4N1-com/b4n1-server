package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const fakeEngine = `#!/bin/sh
echo "engine $*" >> "$B4N1_FIXTURE_MARKER"
port=""
prev=""
for arg in "$@"; do
  if [ "$prev" = "--addr" ]; then port="${arg##*:}"; fi
  prev="$arg"
done
if [ -n "$port" ]; then B4N1_SERVER_DOUBLE=1 B4N1_SERVER_PORT="$port" exec "$TEST_BIN" -test.run=TestDoubleServer; fi
echo "b4n1-server ` + Version + `"
`

func writeFakeEngine(t *testing.T, path string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(fakeEngine), 0o755); err != nil {
		t.Fatalf("write fake engine: %v", err)
	}
}

func fixtureServer(t *testing.T, root string) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		file := filepath.Join(root, strings.TrimPrefix(r.URL.Path, "/"))
		if !strings.HasPrefix(file, root) {
			http.NotFound(w, r)
			return
		}
		data, err := os.ReadFile(file)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(data)
	}))
	t.Cleanup(server.Close)
	return server
}

func TestResolverHelpers(t *testing.T) {
	sums := ParseSums("abc123  one.bin\ndef456 *two.exe\nbad line here\n")
	if sums["one.bin"] != "abc123" || sums["two.exe"] != "def456" {
		t.Fatalf("sums: %v", sums)
	}
	if AssetName("linux-amd64") != "b4n1-server-linux-amd64" {
		t.Fatalf("asset: %s", AssetName("linux-amd64"))
	}
	if AssetName("windows-amd64") != "b4n1-server-windows-amd64.exe" {
		t.Fatalf("win asset: %s", AssetName("windows-amd64"))
	}
	if PlatformKeyFor("linux", "amd64") != "linux-amd64" ||
		PlatformKeyFor("darwin", "aarch64") != "macos-arm64" ||
		PlatformKeyFor("plan9", "mips") != "" {
		t.Fatalf("platform key mapping wrong")
	}
}

func TestResolverContract(t *testing.T) {
	plat := PlatformKey()
	if plat == "" {
		t.Skip("platform not published")
	}
	asset := AssetName(plat)
	root := t.TempDir()
	tag := filepath.Join(root, "v"+Version)
	if err := os.MkdirAll(tag, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	engine := filepath.Join(tag, asset)
	writeFakeEngine(t, engine)
	digest, err := SHA256Of(engine)
	if err != nil {
		t.Fatalf("sha: %v", err)
	}
	sumsText := digest + "  " + asset + "\n"
	sumsPath := filepath.Join(tag, "SHA256SUMS")
	if err := os.WriteFile(sumsPath, []byte(sumsText), 0o644); err != nil {
		t.Fatalf("sums: %v", err)
	}
	server := fixtureServer(t, root)
	dead := "http://127.0.0.1:1"

	t.Run("a. empty cache downloads, verifies and caches", func(t *testing.T) {
		cache := t.TempDir()
		marker := filepath.Join(cache, "marker")
		t.Setenv(CacheEnv, cache)
		t.Setenv(BaseEnv, server.URL)
		t.Setenv("B4N1_FIXTURE_MARKER", marker)
		t.Setenv("TEST_BIN", os.Args[0])
		found, err := Resolve(Version)
		if err != nil {
			t.Fatalf("resolve: %v", err)
		}
		want := filepath.Join(cache, "b4n1", "b4n1-server", Version, plat, asset)
		if found != want {
			t.Fatalf("path %q, want %q", found, want)
		}
		if info, err := os.Stat(found); err != nil || info.Mode()&0o100 == 0 {
			t.Fatalf("not executable: %v", err)
		}
	})

	t.Run("b. full cache works with the release URL dead", func(t *testing.T) {
		cache := t.TempDir()
		t.Setenv(CacheEnv, cache)
		t.Setenv(BaseEnv, server.URL)
		first, err := Resolve(Version)
		if err != nil {
			t.Fatalf("first resolve: %v", err)
		}
		t.Setenv(BaseEnv, dead)
		second, err := Resolve(Version)
		if err != nil {
			t.Fatalf("second resolve: %v", err)
		}
		if first != second {
			t.Fatalf("paths differ: %q vs %q", first, second)
		}
	})

	t.Run("c. bad checksum fails typed and never executes", func(t *testing.T) {
		cache := t.TempDir()
		marker := filepath.Join(cache, "marker")
		if err := os.WriteFile(sumsPath, []byte(strings.Repeat("0", 64)+"  "+asset+"\n"), 0o644); err != nil {
			t.Fatalf("poison sums: %v", err)
		}
		t.Cleanup(func() { _ = os.WriteFile(sumsPath, []byte(sumsText), 0o644) })
		t.Setenv(CacheEnv, cache)
		t.Setenv(BaseEnv, server.URL)
		t.Setenv("B4N1_FIXTURE_MARKER", marker)
		_, err := Resolve(Version)
		if _, ok := err.(*ResolveError); !ok || !strings.Contains(err.Error(), "server-checksum-mismatch") {
			t.Fatalf("expected server-checksum-mismatch, got %v", err)
		}
		if _, err := os.Stat(filepath.Join(cache, "b4n1", "b4n1-server", Version, plat, asset)); err == nil {
			t.Fatalf("bad binary was cached")
		}
		if _, err := os.Stat(marker); err == nil {
			t.Fatalf("engine executed after bad checksum")
		}
	})

	t.Run("c2. missing checksum entry fails typed", func(t *testing.T) {
		cache := t.TempDir()
		if err := os.WriteFile(sumsPath, nil, 0o644); err != nil {
			t.Fatalf("empty sums: %v", err)
		}
		t.Cleanup(func() { _ = os.WriteFile(sumsPath, []byte(sumsText), 0o644) })
		t.Setenv(CacheEnv, cache)
		t.Setenv(BaseEnv, server.URL)
		_, err := Resolve(Version)
		if _, ok := err.(*ResolveError); !ok || !strings.Contains(err.Error(), "server-checksum-missing") {
			t.Fatalf("expected server-checksum-missing, got %v", err)
		}
	})

	t.Run("d. explicit binary wins with empty cache and dead URL", func(t *testing.T) {
		cache := t.TempDir()
		explicit := filepath.Join(root, "explicit-engine")
		writeFakeEngine(t, explicit)
		t.Setenv(BinEnv, explicit)
		t.Setenv(CacheEnv, cache)
		t.Setenv(BaseEnv, dead)
		found, err := Resolve(Version)
		if err != nil {
			t.Fatalf("resolve: %v", err)
		}
		if found != explicit {
			t.Fatalf("path %q, want %q", found, explicit)
		}
		if entries, _ := os.ReadDir(cache); len(entries) != 0 {
			t.Fatalf("cache touched: %v", entries)
		}
	})

	t.Run("missing explicit binary and offline empty cache are typed", func(t *testing.T) {
		t.Setenv(BinEnv, filepath.Join(root, "does-not-exist"))
		_, err := Resolve(Version)
		if _, ok := err.(*ResolveError); !ok || !strings.Contains(err.Error(), "server-binary-not-found") {
			t.Fatalf("expected server-binary-not-found, got %v", err)
		}
		t.Setenv(BinEnv, "")
		t.Setenv(CacheEnv, t.TempDir())
		t.Setenv(BaseEnv, dead)
		_, err = Resolve(Version)
		if _, ok := err.(*ResolveError); !ok || !strings.Contains(err.Error(), "server-download-failed") {
			t.Fatalf("expected server-download-failed, got %v", err)
		}
		if !strings.Contains(err.Error(), asset) {
			t.Fatalf("asset name missing from %q", err.Error())
		}
	})
}

func TestEngineProcessServesThroughResolvedEngine(t *testing.T) {
	if PlatformKey() == "" {
		t.Skip("platform not published")
	}
	root := t.TempDir()
	explicit := filepath.Join(root, "engine-for-process")
	writeFakeEngine(t, explicit)
	marker := filepath.Join(root, "marker")
	port := freePort(t)
	t.Setenv(BinEnv, explicit)
	t.Setenv("B4N1_FIXTURE_MARKER", marker)
	t.Setenv("TEST_BIN", os.Args[0])
	process, err := NewServerProcess(nil, ProcessOptions{Port: port, Engine: true})
	if err != nil {
		t.Fatalf("new engine process: %v", err)
	}
	if err := process.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	t.Cleanup(func() { process.Stop(5 * time.Second) })
	client, err := process.Client()
	if err != nil {
		t.Fatalf("client: %v", err)
	}
	client.Timeout = 5 * time.Second
	answer, err := client.Get("/")
	if err != nil || answer.Status != 200 || !strings.Contains(answer.Text(), "double") {
		t.Fatalf("answer: %v %v", answer, err)
	}
	raw, err := os.ReadFile(marker)
	if err != nil || !strings.Contains(string(raw), fmt.Sprintf("engine serve --addr 127.0.0.1:%d", port)) {
		t.Fatalf("marker %q, err %v", raw, err)
	}
}
