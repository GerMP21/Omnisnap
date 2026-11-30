package install

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// Options configure Firefox.
type Options struct {
	Channel Channel
	Version string // "" = resolve from Mozilla's version feed
	Cache   string // the browsers cache dir; "" = CacheDir(nil)
	Client  *http.Client
	// Log is told what is downloaded, from where, and its size, before the
	// download starts (SPEC-install.md: "Always").
	Log      func(format string, args ...any)
	Progress Progress

	// Base overrides Mozilla's release host; Key overrides the pinned key.
	// Both are for tests only (the shipped zero values are Mozilla's).
	Base string
	Key  []byte
}

// Result describes an installed build.
type Result struct {
	Version    string
	Dir        string
	Executable string
	URL        string
	Already    bool // it was already installed
}

// Firefox downloads, verifies and unpacks the requested Firefox into the
// cache. Nothing is written into the cache before both the SHA-512 and the
// OpenPGP signature verify.
func Firefox(ctx context.Context, o Options) (Result, error) {
	if o.Client == nil {
		o.Client = &http.Client{Timeout: 30 * time.Minute}
	}
	if o.Channel == "" {
		o.Channel = Release
	}
	if o.Base == "" {
		o.Base = releaseBase
	}
	key := o.Key
	if key == nil {
		key = mozillaKey
	}
	logf := o.Log
	if logf == nil {
		logf = func(string, ...any) {}
	}
	cache := o.Cache
	if cache == "" {
		var err error
		if cache, err = CacheDir(nil); err != nil {
			return Result{}, err
		}
	}
	target := HostTarget()
	version := o.Version
	if version == "" {
		var err error
		if version, err = ResolveVersion(ctx, o.Client, o.Channel); err != nil {
			return Result{}, err
		}
	}
	dir := versionDir(cache, version)
	exe := executablePath(dir)
	if installedAt(dir, version) {
		return Result{Version: version, Dir: dir, Executable: exe, Already: true}, nil
	}
	// A version directory without its marker is what a kill between the move
	// and the marker leaves (B11): nothing lists it, so it is installed again.
	if _, err := os.Stat(dir); err == nil {
		if err := removeAll(dir); err != nil {
			return Result{}, fmt.Errorf("install: remove an incomplete install: %w", err)
		}
	}
	relPath, err := archivePath(version, target)
	if err != nil {
		return Result{}, err
	}
	urlPath, err := archiveURL(o.Base, version, target)
	if err != nil {
		return Result{}, err
	}
	name := archiveName(version, target)
	dirURL := releaseDir(o.Base, version)
	sumsURL := dirURL + "SHA512SUMS"
	sigURL := sumsURL + ".asc"

	// Disk space: the download, any intermediate copy and the unpacked tree.
	size := remoteSize(ctx, o.Client, urlPath)
	if size > 0 {
		logf("downloading %s (%s) from %s", name, HumanBytes(size), urlPath)
		need := diskFactor(runtime.GOOS) * size
		if free, err := freeDisk(nearestExisting(cache)); err == nil && free < uint64(need) {
			return Result{}, fmt.Errorf("install: the cache has %s free; installing this Firefox needs about %s (%d times the %s download, for the download and the unpacked browser)",
				HumanBytes(int64(free)), HumanBytes(need), diskFactor(runtime.GOOS), HumanBytes(size))
		}
	} else {
		logf("downloading %s from %s", name, urlPath)
	}

	archive := filepath.Join(downloadsDir(cache), name)
	if err := download(ctx, o.Client, urlPath, archive, o.Progress); err != nil {
		return Result{}, err
	}
	cleanup := func() {
		_ = os.Remove(archive)
	}
	sums, err := fetch(ctx, o.Client, sumsURL)
	if err != nil {
		cleanup()
		return Result{}, err
	}
	sig, err := fetch(ctx, o.Client, sigURL)
	if err != nil {
		cleanup()
		return Result{}, err
	}
	if err := VerifyDetached(sums, sig, key); err != nil {
		cleanup()
		return Result{}, fmt.Errorf("%w (the SHA512SUMS signature did not verify: nothing was installed)", err)
	}
	// SHA512SUMS lists the archive by its path in the release directory, not by
	// the local file name (macOS and Windows are renamed on download).
	if err := verifyArchive(archive, sums, relPath); err != nil {
		cleanup()
		return Result{}, err
	}
	logf("verified %s: SHA-512 and Mozilla's signature", name)

	tmp, err := os.MkdirTemp(cache, "install-")
	if err != nil {
		cleanup()
		return Result{}, fmt.Errorf("install: %w", err)
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	if err := unpackArchive(archive, tmp); err != nil {
		cleanup()
		return Result{}, err
	}
	if err := finalize(tmp, dir); err != nil {
		cleanup()
		return Result{}, err
	}
	execPath := executablePath(dir)
	if _, err := os.Stat(execPath); err != nil {
		return Result{}, fmt.Errorf("install: the archive has no browser at %s", execPath)
	}
	src := Source{Version: version, Channel: o.Channel, URL: urlPath, InstalledAt: time.Now().UTC(), Verified: "sha512+openpgp"}
	if err := writeSource(dir, src); err != nil {
		_ = os.RemoveAll(dir)
		return Result{}, err
	}
	cleanup()
	return Result{Version: version, Dir: dir, Executable: execPath, URL: urlPath}, nil
}

// diskFactor is how many times the download's size an install needs free,
// estimated before downloading (Firefox 153.8.0esr: a 90 MB setup unpacks to
// 359 MB, about 4x):
//
//	Windows       6x  download (1) + carved 7z archive (1) + unpacked core/ (~4)
//	Linux, macOS  5x  download (1) + unpacked tree (~3.5-4)
func diskFactor(goos string) int64 {
	if goos == "windows" {
		return 6
	}
	return 5
}

// freeDisk is freeBytes, replaceable in tests to simulate a full drive.
var freeDisk = freeBytes

// nearestExisting is dir, or its nearest parent that exists: on a first
// install the cache does not exist yet, and the free space it will have is
// that of the file system it will be created on (B10). It stops at the
// volume root, which it returns even when that does not exist either.
func nearestExisting(dir string) string {
	for {
		if _, err := os.Stat(dir); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return dir
		}
		dir = parent
	}
}

// remoteSize asks for the archive's size; -1 when the server does not say.
func remoteSize(ctx context.Context, client *http.Client, url string) int64 {
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, url, nil)
	if err != nil {
		return -1
	}
	res, err := client.Do(req)
	if err != nil {
		return -1
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return -1
	}
	return res.ContentLength
}

// finalize moves the unpacked tree into its final layout.
func finalize(tmp, dir string) error {
	var src, dst string
	switch runtime.GOOS {
	case "darwin":
		src, dst = filepath.Join(tmp, "Firefox.app"), filepath.Join(dir, "Firefox.app")
	case "windows":
		exe, err := findFile(tmp, "firefox.exe")
		if err != nil {
			return fmt.Errorf("install: %w", err)
		}
		src, dst = filepath.Dir(exe), filepath.Join(dir, "firefox")
	default:
		src, dst = filepath.Join(tmp, "firefox"), filepath.Join(dir, "firefox")
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return fmt.Errorf("install: %w", err)
	}
	// Remove a half-written target from a previous attempt.
	if _, err := os.Stat(dst); err == nil {
		if err := os.RemoveAll(dst); err != nil {
			return fmt.Errorf("install: %w", err)
		}
	}
	if err := renameRetry(src, dst); err != nil {
		return fmt.Errorf("install: move into the cache: %w", err)
	}
	return nil
}

// renameTries and renameWait bound a held move into the cache to about five
// seconds (design decision 1 of OpenSpec change harden-install): an
// antivirus scan of the ~90 files of a freshly unpacked Firefox is slower
// than a closing browser, which removeAll's one second covers.
const (
	renameTries = 50
	renameWait  = 100 * time.Millisecond
)

// renameRetry is os.Rename, retried while transientRename says the failure
// is a held file (Windows only; elsewhere it fails at once).
func renameRetry(src, dst string) error {
	return retryRename(os.Rename, transientRename, renameTries, renameWait)(src, dst)
}

// retryRename returns a rename that calls rename up to tries times, wait
// apart, while transient(err) holds. It returns the last attempt's error.
func retryRename(rename func(oldpath, newpath string) error, transient func(error) bool, tries int, wait time.Duration) func(oldpath, newpath string) error {
	return func(oldpath, newpath string) error {
		var err error
		for i := range tries {
			if err = rename(oldpath, newpath); err == nil || !transient(err) {
				return err
			}
			if i < tries-1 {
				time.Sleep(wait)
			}
		}
		return err
	}
}

// findFile looks for name under root (on Windows the browser is under core/
// in the setup's archive, next to setup.exe).
func findFile(root, name string) (string, error) {
	var found string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && d.Name() == name && found == "" {
			found = path
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	if found == "" {
		return "", errors.New("the unpacked archive has no " + name)
	}
	return found, nil
}

// writeSource writes the marker discovery reads, last and atomically: a
// temp file in the version directory, moved into place (B11), so a kill
// leaves either no marker or the whole one. The move is retried like the
// browser's, since a scan can hold the fresh temp file too.
func writeSource(dir string, s Source) error {
	body := fmt.Sprintf(`{"version":%q,"channel":%q,"url":%q,"installedAt":%q,"verified":%q}`+"\n",
		s.Version, s.Channel, s.URL, s.InstalledAt.Format(time.RFC3339), s.Verified)
	f, err := os.CreateTemp(dir, "."+sourceFile+".tmp-*")
	if err != nil {
		return fmt.Errorf("install: %w", err)
	}
	tmp := f.Name()
	err = writeMarker(f, []byte(body))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = renameRetry(tmp, filepath.Join(dir, sourceFile))
	}
	if err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("install: %w", err)
	}
	return nil
}

// writeMarker writes the marker's bytes; tests replace it to fail part-way.
var writeMarker = func(w io.Writer, b []byte) error {
	_, err := w.Write(b)
	return err
}

// HumanBytes formats a size for the download notice and the progress line.
func HumanBytes(n int64) string {
	switch {
	case n >= 1<<30:
		return fmt.Sprintf("%.1f GB", float64(n)/(1<<30))
	case n >= 1<<20:
		return fmt.Sprintf("%.0f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.0f kB", float64(n)/(1<<10))
	default:
		return fmt.Sprintf("%d B", n)
	}
}
