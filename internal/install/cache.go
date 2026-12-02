package install

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Cache layout (SPEC-install.md):
//
//	<cache>/browsers/firefox/<version>/firefox/firefox        Linux
//	<cache>/browsers/firefox/<version>/Firefox.app/...        macOS
//	<cache>/browsers/firefox/<version>/firefox/firefox.exe    Windows
//	<cache>/downloads/firefox-<version>.<ext>
//
// <cache> is LOCALAPPDATA\omnisnap on Windows, ~/Library/Caches/omnisnap on
// macOS, $XDG_CACHE_HOME/omnisnap (or ~/.cache/omnisnap) elsewhere.

// CacheDir is Omnisnap's cache root on this machine.
func CacheDir(getenv func(string) string) (string, error) {
	if getenv == nil {
		getenv = os.Getenv
	}
	var root string
	switch runtime.GOOS {
	case "windows":
		root = getenv("LOCALAPPDATA")
		if root == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", fmt.Errorf("install: cache: %w", err)
			}
			root = filepath.Join(home, "AppData", "Local")
		}
		return filepath.Join(root, "omnisnap", "browsers"), nil
	case "darwin":
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("install: cache: %w", err)
		}
		return filepath.Join(home, "Library", "Caches", "omnisnap", "browsers"), nil
	default:
		root = getenv("XDG_CACHE_HOME")
		if root == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", fmt.Errorf("install: cache: %w", err)
			}
			root = filepath.Join(home, ".cache")
		}
		return filepath.Join(root, "omnisnap", "browsers"), nil
	}
}

// downloadsDir holds archives; it is cleaned after each install.
func downloadsDir(cache string) string { return filepath.Join(cache, "downloads") }

// versionDir is where one installed version lives.
func versionDir(cache, version string) string { return filepath.Join(cache, "firefox", version) }

// executablePath is the browser binary inside a version's directory.
func executablePath(dir string) string {
	switch runtime.GOOS {
	case "darwin":
		return filepath.Join(dir, "Firefox.app", "Contents", "MacOS", "firefox")
	case "windows":
		return filepath.Join(dir, "firefox", "firefox.exe")
	default:
		return filepath.Join(dir, "firefox", "firefox")
	}
}

// Source is the marker written next to an install: what was downloaded and when.
type Source struct {
	Version     string    `json:"version"`
	Channel     Channel   `json:"channel"`
	URL         string    `json:"url"`
	InstalledAt time.Time `json:"installedAt"`
	Verified    string    `json:"verified"` // "sha512+openpgp"
}

const sourceFile = "omnisnap-source.json"

// Installed lists the cached Firefox versions, newest first.
func Installed(cache string) []Source {
	entries, err := os.ReadDir(filepath.Join(cache, "firefox"))
	if err != nil {
		return nil
	}
	var out []Source
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		s, ok := readSource(filepath.Join(cache, "firefox", e.Name()))
		if !ok {
			continue
		}
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return compareVersions(out[i].Version, out[j].Version) > 0 })
	return out
}

// readSource reads a version directory's marker; false when it is missing,
// unparsable or names no version.
func readSource(dir string) (Source, bool) {
	b, err := os.ReadFile(filepath.Join(dir, sourceFile))
	if err != nil {
		return Source{}, false
	}
	var s Source
	if json.Unmarshal(b, &s) != nil || s.Version == "" {
		return Source{}, false
	}
	return s, true
}

// installedAt reports whether dir holds a complete install of version: its
// marker names that version and the browser's executable is there.
func installedAt(dir, version string) bool {
	s, ok := readSource(dir)
	if !ok || s.Version != version {
		return false
	}
	_, err := os.Stat(executablePath(dir))
	return err == nil
}

// InstalledExecutable returns the newest cached build's binary.
func InstalledExecutable(cache string) (Source, string, bool) {
	list := Installed(cache)
	if len(list) == 0 {
		return Source{}, "", false
	}
	exe := executablePath(versionDir(cache, list[0].Version))
	if _, err := os.Stat(exe); err != nil {
		return Source{}, "", false
	}
	return list[0], exe, true
}

// Leftovers lists what an interrupted install left in the cache (B11):
// version directories under firefox/ without a valid marker, which nothing
// lists, and install-* temporary directories directly under the cache.
func Leftovers(cache string) []string {
	var out []string
	root := filepath.Join(cache, "firefox")
	if entries, err := os.ReadDir(root); err == nil {
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			if _, ok := readSource(filepath.Join(root, e.Name())); !ok {
				out = append(out, filepath.Join(root, e.Name()))
			}
		}
	}
	out = append(out, tempDirs(cache)...)
	return out
}

// tempDirs are the install-* directories an install unpacks into.
func tempDirs(cache string) []string {
	entries, err := os.ReadDir(cache)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() && strings.HasPrefix(e.Name(), "install-") {
			out = append(out, filepath.Join(cache, e.Name()))
		}
	}
	return out
}

// HasDownloads reports whether the cache holds a downloads folder, which a
// failed or interrupted download leaves for the next attempt to resume.
func HasDownloads(cache string) bool {
	_, err := os.Stat(downloadsDir(cache))
	return err == nil
}

// Uninstall removes every cached Firefox build, with or without its marker,
// the downloads, and an interrupted install's temporary directories. It
// leaves nothing behind (SPEC-install.md, criterion 3).
func Uninstall(cache string) error {
	dirs := append([]string{filepath.Join(cache, "firefox"), downloadsDir(cache)}, tempDirs(cache)...)
	for _, d := range dirs {
		if err := removeAll(d); err != nil {
			return fmt.Errorf("install: uninstall: %w", err)
		}
	}
	return nil
}

// removeTries and removeWait bound removeAll's retries to about a second, as
// the profile removal in internal/process does for the same reason.
const (
	removeTries = 20
	removeWait  = 50 * time.Millisecond
)

// removeAll is os.RemoveAll, retried. On Windows a Firefox closed a moment
// ago can still hold firefox.exe: closing the Job Object kills the content
// processes, but they take a moment to exit, and until then the delete is
// "Access is denied" (v0.2.0-rc.1's "Install (network)" run 46008712513,
// attempt 2, which uninstalled right after closing the browser).
func removeAll(dir string) error {
	var err error
	for range removeTries {
		if err = os.RemoveAll(dir); err == nil {
			return nil
		}
		time.Sleep(removeWait)
	}
	return err
}

// compareVersions orders "160.0.1" after "153.7.0esr"; non-numeric suffixes
// (esr) are ignored. Enough to pick the newest cache entry.
func compareVersions(a, b string) int {
	as, bs := versionNumbers(a), versionNumbers(b)
	for i := 0; i < len(as) || i < len(bs); i++ {
		var x, y int
		if i < len(as) {
			x = as[i]
		}
		if i < len(bs) {
			y = bs[i]
		}
		if x != y {
			if x > y {
				return 1
			}
			return -1
		}
	}
	return 0
}

func versionNumbers(v string) []int {
	var out []int
	for _, part := range strings.FieldsFunc(v, func(r rune) bool { return r < '0' || r > '9' }) {
		n, err := strconv.Atoi(part)
		if err != nil {
			continue
		}
		out = append(out, n)
	}
	return out
}
