package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/GerMP21/Omnisnap/internal/discovery"
)

// partialBytes is the size of the files in dir, 0 when it does not exist yet.
func partialBytes(dir string) int64 {
	var n int64
	files, _ := os.ReadDir(dir)
	for _, f := range files {
		if fi, err := f.Info(); err == nil {
			n += fi.Size()
		}
	}
	return n
}

// settle-public-surface-questions group 3 (backlog B7 row 11): an interrupt
// exits 130 wherever it arrives, and 4 means only a bug.

// Ctrl-C during a page's captures is an interrupt too, even when the capture
// code records the cancelled captures as failures instead of returning an
// error: no summary, exit 130.
func TestInterruptMidPageExits130(t *testing.T) {
	m := &fakeMachine{browsers: fiveEngines(), cancelAt: "nav firefox"}
	out := t.TempDir()
	code, stderr := runCancellable(t, m, "https://example.com/", "--out", out, "--quiet", "--runs", "1", "--baseline", "chrome")
	if code != ExitInterrupted {
		t.Fatalf("exit %d, stderr %q; want %d", code, stderr, ExitInterrupted)
	}
	if _, err := os.Stat(filepath.Join(out, "summary.json")); err == nil {
		t.Error("summary.json written for an interrupted job")
	}
}

// Under --json the last event of an interrupted run is an error event that
// says so, and no done event is written (run-interruption delta).
func TestInterruptedProgressStream(t *testing.T) {
	m := &fakeMachine{browsers: fiveEngines(), cancelAt: "launch edge"}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	m.cancel = cancel
	var stdout, stderr bytes.Buffer
	args := []string{"omnisnap", "https://example.com/", "--out", t.TempDir(), "--json", "--runs", "1", "--max-browsers", "3"}
	if code := main0(ctx, args, &stdout, &stderr, m.env()); code != ExitInterrupted {
		t.Fatalf("exit %d; want %d (stderr %s)", code, ExitInterrupted, stderr.String())
	}
	lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
	var last struct{ Type, Message string }
	if err := json.Unmarshal([]byte(lines[len(lines)-1]), &last); err != nil {
		t.Fatalf("last line %q: %v", lines[len(lines)-1], err)
	}
	if last.Type != "error" || !strings.HasPrefix(last.Message, "interrupted") {
		t.Errorf("last event %+v; want an error event saying the run was interrupted", last)
	}
	for _, l := range lines {
		if strings.Contains(l, `"type":"done"`) {
			t.Errorf("done event in an interrupted stream: %s", l)
		}
	}
}

// The other commands that take the context map a cancellation to 130 through
// exitFor, not to 4.
func TestOtherCommandsExit130WhenInterrupted(t *testing.T) {
	t.Run("check-fonts", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		m := &fakeMachine{browsers: fiveEngines()}
		var stdout, stderr bytes.Buffer
		if code := main0(ctx, []string{"omnisnap", "check-fonts"}, &stdout, &stderr, m.env()); code != ExitInterrupted {
			t.Errorf("exit %d, stderr %q; want %d", code, stderr.String(), ExitInterrupted)
		}
	})
	t.Run("warm", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		e := brandedMachine().env()
		e.find = func(ctx context.Context) ([]discovery.Browser, error) {
			return nil, fmt.Errorf("discovery: %w", ctx.Err())
		}
		var stdout, stderr bytes.Buffer
		if code := main0(ctx, []string{"omnisnap", "warm", "brave"}, &stdout, &stderr, e); code != ExitInterrupted {
			t.Errorf("exit %d, stderr %q; want %d", code, stderr.String(), ExitInterrupted)
		}
	})
	t.Run("install", func(t *testing.T) {
		// The server sends part of the archive, then the user presses Ctrl-C
		// and the download is cut: the partial file stays in downloads/ for
		// the next attempt to resume (SPEC-install.md).
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		const size = 1 << 20
		cache := t.TempDir()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Length", fmt.Sprint(size))
			if r.Method == http.MethodHead {
				return
			}
			_, _ = w.Write(bytes.Repeat([]byte("x"), 64<<10))
			w.(http.Flusher).Flush()
			// Press Ctrl-C once the client has written part of the archive,
			// not before it has created the file.
			for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
				if partialBytes(filepath.Join(cache, "downloads")) > 0 {
					break
				}
			}
			cancel()
			<-r.Context().Done()
		}))
		defer srv.Close()
		m := &fakeMachine{cacheDir: cache}
		e := m.env()
		e.installBase = srv.URL + "/"
		var stdout, stderr bytes.Buffer
		code := main0(ctx, []string{"omnisnap", "install", "firefox", "--version", "999.0"}, &stdout, &stderr, e)
		if code != ExitInterrupted {
			t.Fatalf("exit %d, stderr %q; want %d", code, stderr.String(), ExitInterrupted)
		}
		files, _ := os.ReadDir(filepath.Join(cache, "downloads"))
		if len(files) != 1 {
			t.Fatalf("downloads/ holds %d files; want the partial archive", len(files))
		}
		if fi, _ := files[0].Info(); fi.Size() == 0 || fi.Size() >= size {
			t.Errorf("partial archive has %d bytes; want part of %d", fi.Size(), size)
		}
	})
}

// A bug still exits 4, and only a bug (run_test.go's panic case covers the
// message); a cancellation is never reported as one.
func TestExitForKeepsOtherErrors(t *testing.T) {
	var out, errb bytes.Buffer
	r := &reporter{out: &out, err: &errb}
	if code := r.exitFor(context.Background(), fmt.Errorf("boom"), ExitInternal); code != ExitInternal {
		t.Errorf("plain error: exit %d; want %d", code, ExitInternal)
	}
	if code := r.exitFor(context.Background(), fmt.Errorf("x: %w", context.Canceled), ExitInternal); code != ExitInterrupted {
		t.Errorf("wrapped cancellation: exit %d; want %d", code, ExitInterrupted)
	}
}
