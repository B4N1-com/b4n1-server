#!/usr/bin/env bash
# Compile the b4n1-server Java SDK and run its offline suite.
#
# No Maven, no network, no test framework: `javac` plus the JDK's own HTTP
# server is the whole toolchain. The suite is a `main()` (SdkTest), so a
# dependency-free SDK is not forced to bring JUnit into the consumer either.
set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
out="$(mktemp -d)"
trap 'rm -rf "$out"' EXIT

mapfile -t sources < <(find "$here/src" -name '*.java' -print | sort)
if [ "${#sources[@]}" -eq 0 ]; then
    echo "run-tests: no Java sources under $here/src" >&2
    exit 2
fi

javac -encoding UTF-8 -d "$out" "${sources[@]}"
java -cp "$out" com.b4n1.server.SdkTest
