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

// ParseSums reads sha256sum format into {name: hex}.
func ParseSums(text string) map[string]string {
	out := map[string]string{}
	for _, line := range strings.Split(text, "\n") {
		parts := strings.Fields(strings.TrimSpace(line))
		if len(parts) != 2 {
			continue
		}
		out[strings.TrimPrefix(parts[1], "*")] = strings.ToLower(parts[0])
	}
	return out
}

func instructions(plat, version, asset string, lookup func(string) string) string {
	shown := plat
	if shown == "" {
		shown = "<unsupported platform>"
	}
	dir := filepath.Join(CacheRootFrom(lookup), "b4n1", crateName, version, shown)
	return fmt.Sprintf("download %s and SHA256SUMS from v%s (%s/v%s/), put them in %s or set %s to the binary path",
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
	sumsFile := filepath.Join(dir, "SHA256SUMS")
	if _, err := os.Stat(binary); err == nil {
		if raw, err := os.ReadFile(sumsFile); err == nil {
			if expected := ParseSums(string(raw))[asset]; expected != "" {
				if got, err := SHA256Of(binary); err == nil && got == expected {
					return binary, nil
				}
			}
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
	tmpSums := filepath.Join(dir, ".SHA256SUMS.part")
	if err := downloadFile(tag+"/SHA256SUMS", tmpSums); err != nil {
		return "", resolveError("server-download-failed", fmt.Sprintf("cannot download %s from %s (no network or the release does not exist yet). %s", asset, tag, hint))
	}
	if err := downloadFile(tag+"/"+asset, tmpBin); err != nil {
		_ = os.Remove(tmpBin)
		_ = os.Remove(tmpSums)
		return "", resolveError("server-download-failed", fmt.Sprintf("cannot download %s from %s (no network or the release does not exist yet). %s", asset, tag, hint))
	}
	raw, err := os.ReadFile(tmpSums)
	if err != nil {
		_ = os.Remove(tmpBin)
		_ = os.Remove(tmpSums)
		return "", resolveError("server-checksum-missing", "cannot read SHA256SUMS. "+hint)
	}
	expected := ParseSums(string(raw))[asset]
	if expected == "" {
		_ = os.Remove(tmpBin)
		_ = os.Remove(tmpSums)
		return "", resolveError("server-checksum-missing", fmt.Sprintf("SHA256SUMS of v%s does not list %s. %s", version, asset, hint))
	}
	got, err := SHA256Of(tmpBin)
	if err != nil || got != expected {
		_ = os.Remove(tmpBin)
		_ = os.Remove(tmpSums)
		return "", resolveError("server-checksum-mismatch", fmt.Sprintf(
			"%s expected %s and got %s; it is NOT executed (download it again from the official release)", asset, expected, got))
	}
	if err := os.Chmod(tmpBin, 0o755); err != nil {
		return "", resolveError("server-download-failed", fmt.Sprintf("cannot chmod %s: %v", tmpBin, err))
	}
	if err := os.Rename(tmpSums, sumsFile); err != nil {
		return "", resolveError("server-download-failed", fmt.Sprintf("cannot install %s: %v", sumsFile, err))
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
