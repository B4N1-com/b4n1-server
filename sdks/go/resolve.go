package server

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	// BinEnv is the offline door: an explicit engine binary path.
	BinEnv = "B4N1_SERVER_BIN"
	// CacheEnv overrides the cache root (like XDG_CACHE_HOME).
	CacheEnv = "B4N1_SERVER_CACHE_DIR"
	// BaseEnv overrides the release base URL (tests).
	BaseEnv = "B4N1_SERVER_RELEASE_BASE_URL"
	// DefaultBase is where release assets are downloaded from.
	DefaultBase = "https://github.com/B4N1-com/b4n1-server/releases/download"
)

const (
	crateName   = "b4n1-server"
	assetPrefix = "b4n1-server"
)

// Published lists the platforms a release publishes assets for.
var Published = []string{
	"linux-amd64", "linux-arm64", "linux-ia32",
	"macos-x64", "macos-arm64",
	"windows-amd64", "windows-ia32",
}

var serverChecksums = map[string]map[string]string{
	"0.1.2": {
		"linux-amd64":   "3a727c2937482b1822431498d274ae3132788fca6096ae9457b2c96f41c82d11",
		"linux-arm64":   "527a00cd87b76fe811b16597ff7bdccc157ac84606cc1f7f99771c13e4f17fcd",
		"linux-ia32":    "25192bc79891601f1623a9b2f3a4bd6aa4d6456e4814859b614d5107e80b1c87",
		"macos-x64":     "92f06e6eff62a3021d7406b7dc191f0ee29a727275a4f15109570e85ee17fe54",
		"macos-arm64":   "850daca45aad8866ec1c13a8c2e5333859aea19fb87c8c51485d45b54da76d42",
		"windows-amd64": "c4d237ea77b1cdb60af900bf86cb3b5ba4ace4bfdc42b290d8dd6e3496c90b27",
		"windows-ia32":  "b323be70f7e867fe54981ab6b1531510b944f6db0cd8d4b03bdcee707957af2d",
	},
}

// ResolveError is a typed resolution failure (the message prefix is the code).
type ResolveError struct{ Message string }

func (e *ResolveError) Error() string { return e.Message }

func resolveError(code, detail string) error {
	if detail == "" {
		return &ResolveError{Message: code}
	}
	return &ResolveError{Message: code + ": " + detail}
}

// PlatformKey maps this build's GOOS/GOARCH to a published platform, or "".
func PlatformKey() string { return PlatformKeyFor(runtime.GOOS, runtime.GOARCH) }

// PlatformKeyFor maps an explicit os/arch pair to a published platform.
func PlatformKeyFor(osName, arch string) string {
	mapped := ""
	switch arch {
	case "amd64", "x86_64":
		mapped = "amd64"
	case "arm64", "aarch64":
		mapped = "arm64"
	case "386", "i386", "i686", "x86":
		mapped = "ia32"
	}
	if mapped == "" {
		return ""
	}
	switch osName {
	case "linux":
		return "linux-" + mapped
	case "darwin":
		if mapped == "arm64" {
			return "macos-arm64"
		}
		return "macos-x64"
	case "windows":
		return "windows-" + mapped
	}
	return ""
}

// AssetName maps a platform to the release asset name (Windows carries .exe).
func AssetName(plat string) string {
	if strings.HasPrefix(plat, "windows-") {
		return assetPrefix + "-" + plat + ".exe"
	}
	return assetPrefix + "-" + plat
}

// CacheRoot is the cache root: env > XDG/OS default.
func CacheRoot() string { return CacheRootFrom(os.Getenv) }

// CacheRootFrom is CacheRoot with an explicit env lookup (ServerProcess env).
func CacheRootFrom(lookup func(string) string) string {
	if override := strings.TrimSpace(lookup(CacheEnv)); override != "" {
		return expandHomePath(override)
	}
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "windows":
		if local := lookup("LOCALAPPDATA"); local != "" {
			return local
		}
		return filepath.Join(home, "AppData", "Local")
	case "darwin":
		return filepath.Join(home, "Library", "Caches")
	}
	if xdg := lookup("XDG_CACHE_HOME"); xdg != "" {
		return xdg
	}
	return filepath.Join(home, ".cache")
}

func expandHomePath(value string) string {
	if strings.HasPrefix(value, "~") {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, strings.TrimPrefix(value, "~"))
	}
	return value
}

// SHA256Of hashes a file.
func SHA256Of(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

func instructions(plat, version, asset string, lookup func(string) string) string {
	shown := plat
	if shown == "" {
		shown = "<unsupported platform>"
	}
	dir := filepath.Join(CacheRootFrom(lookup), "b4n1", crateName, version, shown)
	return fmt.Sprintf("download %s from v%s (%s/v%s/), put it in %s or set %s to the binary path",
		asset, version, DefaultBase, version, dir, BinEnv)
}

func downloadFile(url, dest string) error {
	client := &http.Client{Timeout: 60 * time.Second}
	response, err := client.Get(url)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		return fmt.Errorf("http %d", response.StatusCode)
	}
	file, err := os.Create(dest)
	if err != nil {
		return err
	}
	if _, err := io.Copy(file, response.Body); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}

// Resolve returns the engine binary path, downloading it when needed.
func Resolve(version string) (string, error) { return ResolveWith(version, os.Getenv) }

// ResolveWith is Resolve with an explicit env lookup.
func ResolveWith(version string, lookup func(string) string) (string, error) {
	if envBin := strings.TrimSpace(lookup(BinEnv)); envBin != "" {
		path := expandHomePath(envBin)
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			if abs, err := filepath.Abs(path); err == nil {
				return abs, nil
			}
			return path, nil
		}
		return "", resolveError("server-binary-not-found", fmt.Sprintf(
			"%s=%s does not exist (this variable is the offline door and does not fall back)", BinEnv, envBin))
	}
	plat := PlatformKey()
	if plat == "" {
		return "", resolveError("server-unsupported-platform", fmt.Sprintf(
			"%s/%s is not published; release platforms: %s", runtime.GOOS, runtime.GOARCH, strings.Join(Published, ", ")))
	}
	asset := AssetName(plat)
	dir := filepath.Join(CacheRootFrom(lookup), "b4n1", crateName, version, plat)
	binary := filepath.Join(dir, asset)
	expected, ok := serverChecksums[version][plat]
	if !ok {
		return "", resolveError("server-checksum-missing", fmt.Sprintf(
			"no embedded SHA-256 for %s (v%s, %s). %s", asset, version, plat, instructions(plat, version, asset, lookup)))
	}
	if _, err := os.Stat(binary); err == nil {
		if got, err := SHA256Of(binary); err == nil && got == expected {
			return binary, nil
		}
		_ = os.Remove(binary)
	}
	base := strings.TrimRight(lookup(BaseEnv), "/")
	if base == "" {
		base = DefaultBase
	}
	tag := fmt.Sprintf("%s/v%s", base, version)
	hint := instructions(plat, version, asset, lookup)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", resolveError("server-download-failed", fmt.Sprintf("cannot create cache %s: %v. %s", dir, err, hint))
	}
	tmpBin := filepath.Join(dir, "."+asset+".part")
	if err := downloadFile(tag+"/"+asset, tmpBin); err != nil {
		_ = os.Remove(tmpBin)
		return "", resolveError("server-download-failed", fmt.Sprintf("cannot download %s from %s (no network or the release does not exist yet). %s", asset, tag, hint))
	}
	got, err := SHA256Of(tmpBin)
	if err != nil || got != expected {
		_ = os.Remove(tmpBin)
		return "", resolveError("server-checksum-mismatch", fmt.Sprintf(
			"%s expected %s and got %s; it is NOT executed (download it again from the official release)", asset, expected, got))
	}
	if err := os.Chmod(tmpBin, 0o755); err != nil {
		return "", resolveError("server-download-failed", fmt.Sprintf("cannot chmod %s: %v", tmpBin, err))
	}
	if err := os.Rename(tmpBin, binary); err != nil {
		return "", resolveError("server-download-failed", fmt.Sprintf("cannot install %s: %v", binary, err))
	}
	return binary, nil
}

// EngineArgs builds the argv for the resolved engine: serve --addr ... [--routes] [--static].
func EngineArgs(version, host string, port int, routes string, static []string) ([]string, error) {
	return EngineArgsWith(version, host, port, routes, static, os.Getenv)
}

// EngineArgsWith is EngineArgs with an explicit env lookup.
func EngineArgsWith(version, host string, port int, routes string, static []string, lookup func(string) string) ([]string, error) {
	binary, err := ResolveWith(version, lookup)
	if err != nil {
		return nil, err
	}
	args := []string{binary, "serve", "--addr", fmt.Sprintf("%s:%d", host, port)}
	if routes != "" {
		args = append(args, "--routes", routes)
	}
	for _, entry := range static {
		args = append(args, "--static", entry)
	}
	return args, nil
}
