// Package process starts browsers in a known, isolated state and always
// cleans them up: every child process and every temporary profile
// (SPEC-process.md).
package process

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
)

// maxStderr bounds the browser output kept for error messages.
const maxStderr = 16 << 10

// liveHandles holds every started handle until it is closed: ApplyOOMScore
// re-applies the out-of-memory score to all their trees.
var liveHandles sync.Map // *Handle -> struct{}

// Handle is a running browser process with its temp dir. Close it with defer.
type Handle struct {
	cmd    *exec.Cmd
	tmp    tempDir
	out    *tailBuffer
	exit   chan struct{} // closed when the process has exited
	reaped bool          // the exit watcher already reaped it (valid after exit closes)

	//nolint:unused // the Job Object handle, read by job_windows.go
	job uintptr

	closeOnce sync.Once
	closeErr  error
}

// spawn starts exe in its own process group with a fresh temp dir under root
// ("" = the OS temp dir). args may refer to the dir through argsFor.
func spawn(ctx context.Context, root, exe string, args []string, argsFor func(tempDir) []string) (*Handle, error) {
	var setup func(tempDir) ([]string, []string)
	if argsFor != nil {
		setup = func(d tempDir) ([]string, []string) { return argsFor(d), nil }
	}
	return spawnEnv(ctx, root, exe, args, setup)
}

// englishEnv makes every browser on Linux ask for pages in English, whatever
// the system's language is: the engines read it differently, and with C or
// POSIX, common in containers, WebKitGTK calls its language "C"
// (align-browser-environment). Changing it changes what is measured: ask first.
func englishEnv(goos string) []string {
	if goos != "linux" {
		return nil
	}
	return []string{"LC_ALL=en_US.UTF-8", "LANG=en_US.UTF-8", "LANGUAGE=en_US"}
}

// spawnEnv is spawn with a setup hook that may also add environment variables
// (appended to os.Environ()): the private Wayland display, a profile path.
func spawnEnv(ctx context.Context, root, exe string, args []string, setup func(tempDir) (args, env []string)) (*Handle, error) {
	tmp, err := newTempDir(root)
	if err != nil {
		return nil, err
	}
	var env []string
	if setup != nil {
		var extraArgs []string
		extraArgs, env = setup(tmp)
		args = append(extraArgs, args...)
	}
	// The browser's own temp files (Chrome's singleton socket, Firefox's
	// extension staging) belong in our temp dir too: Close removes it, so a
	// capture leaves nothing under the machine's TMPDIR (SPEC-capture.md,
	// "Cleanup hardening"). Chrome's singleton socket has a hard 108-byte
	// path limit, so a deep TMPDIR keeps the child's own directory instead.
	if len(tmp.dir)+len("/org.chromium.Chromium.XXXXXX/SingletonSocket") < 108 {
		env = append(env, "TMPDIR="+tmp.dir, "TMP="+tmp.dir, "TEMP="+tmp.dir)
	}
	cmd := exec.Command(exe, args...)
	cmd.Env = append(append(os.Environ(), englishEnv(runtime.GOOS)...), env...)
	out := &tailBuffer{max: maxStderr}
	cmd.Stdout, cmd.Stderr = out, out
	setProcessGroup(cmd)
	if err := ctx.Err(); err != nil {
		_ = tmp.remove()
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		_ = tmp.remove()
		return nil, fmt.Errorf("process: start %s: %w", exe, err)
	}
	h := &Handle{cmd: cmd, tmp: tmp, out: out, exit: make(chan struct{})}
	h.afterStart()
	liveHandles.Store(h, struct{}{})
	// The sweeper needs the browser's process group id: owner.lock names the
	// dead omnisnap process, not the group its browsers lead (SPEC-process.md,
	// cleanup layer 3).
	_ = os.WriteFile(filepath.Join(tmp.dir, groupLock), []byte(strconv.Itoa(cmd.Process.Pid)+"\n"), 0o600)
	go func() {
		// Where the platform can, observe the exit without reaping: the
		// zombie keeps holding the pid, so the group kill in Close can never
		// reach a recycled process group id.
		if err := waitExitedNoReap(cmd.Process.Pid); err != nil {
			_ = cmd.Wait()
			h.reaped = true
		}
		close(h.exit)
	}()
	return h, nil
}

// ProfileDir is the browser's profile inside the temp dir. Warming a branded
// browser's template copies it before Close deletes the temp dir.
func (h *Handle) ProfileDir() string { return h.tmp.profile() }

// Dir is the launch's temp dir (owner.lock and profile).
func (h *Handle) Dir() string { return h.tmp.dir }

// PID is the browser's process id (and its process group id).
func (h *Handle) PID() int { return h.cmd.Process.Pid }

// Close kills the whole process tree and deletes the temp dir. It is
// idempotent. No graceful shutdown: the profile is thrown away, so there is
// nothing to flush, and Chrome takes seconds to act on SIGTERM.
func (h *Handle) Close(ctx context.Context) error {
	h.closeOnce.Do(func() {
		liveHandles.Delete(h)
		var errs []error
		// The tree: a process group on Unix, a Job Object on Windows.
		h.killTree()
		select {
		case <-h.exit:
			if !h.reaped {
				_ = h.cmd.Wait() // only now may the pid be reused
			}
		case <-ctx.Done():
			errs = append(errs, fmt.Errorf("process: %d did not exit: %w", h.PID(), ctx.Err()))
		}
		if err := h.tmp.remove(); err != nil {
			errs = append(errs, err)
		}
		h.closeErr = errors.Join(errs...)
	})
	return h.closeErr
}

// output returns the end of the browser's stdout and stderr, for errors.
func (h *Handle) output() string { return h.out.String() }

// tailBuffer keeps the last max bytes written to it.
type tailBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
	max int
}

func (t *tailBuffer) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.buf.Write(p)
	if extra := t.buf.Len() - t.max; extra > 0 {
		t.buf.Next(extra)
	}
	return len(p), nil
}

func (t *tailBuffer) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.buf.String()
}
