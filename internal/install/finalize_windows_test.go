package install

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

// unpackedTree lays out what unpackArchive leaves for the Windows setup:
// <tmp>/core/firefox.exe, which finalize moves to <dir>/firefox.
func unpackedTree(t *testing.T) (tmp, dir, exe string) {
	t.Helper()
	root := t.TempDir()
	tmp, dir = filepath.Join(root, "install-1"), filepath.Join(root, "firefox", "999.0")
	exe = filepath.Join(tmp, "core", "firefox.exe")
	if err := os.MkdirAll(filepath.Dir(exe), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(exe, []byte("MZ"), 0o644); err != nil {
		t.Fatal(err)
	}
	return tmp, dir, exe
}

// A file in the unpacked tree held open when the move starts, as an
// antivirus scan holds it, is moved once it is released (B9). Go's os.Open
// on Windows does not share delete access, so the open handle makes the
// directory rename fail with "Access is denied", as the scan does.
func TestFinalizeWaitsForAHeldFile(t *testing.T) {
	tmp, dir, exe := unpackedTree(t)
	f, err := os.Open(exe)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(tmp, "core"), filepath.Join(t.TempDir(), "probe")); err == nil {
		t.Fatal("os.Rename succeeded with a file held: the test no longer reproduces the lock")
	}
	released := make(chan struct{})
	go func() {
		time.Sleep(200 * time.Millisecond)
		_ = f.Close()
		close(released)
	}()
	if err := finalize(tmp, dir); err != nil {
		t.Fatalf("finalize with the file released after 200 ms: %v", err)
	}
	<-released
	if _, err := os.Stat(filepath.Join(dir, "firefox", "firefox.exe")); err != nil {
		t.Errorf("the browser is not in the version directory: %v", err)
	}
}

// A file held for longer than the retries fails the move with the
// operating system's error, and leaves no browser in the version directory.
func TestFinalizeGivesUpOnAFileStillHeld(t *testing.T) {
	tmp, dir, exe := unpackedTree(t)
	f, err := os.Open(exe)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	start := time.Now()
	err = finalize(tmp, dir)
	if err == nil {
		t.Fatal("finalize succeeded with the file held throughout")
	}
	if !errors.Is(err, windows.ERROR_ACCESS_DENIED) && !errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
		t.Errorf("err = %v; want access denied or a sharing violation", err)
	}
	if took := time.Since(start); took > 10*time.Second {
		t.Errorf("gave up after %v; want about %v", took, renameTries*renameWait)
	}
	if _, err := os.Stat(filepath.Join(dir, "firefox")); !os.IsNotExist(err) {
		t.Errorf("a firefox folder was left in the version directory: %v", err)
	}
}
