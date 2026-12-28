package process

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// blinkArgs are the spike's Blink flags (SPEC-process.md, "Launch
// configuration"): headless, no scrollbars, DPR 1, and no disk cache (a crawl
// would otherwise write hundreds of MB per session, which WSL's virtual disk
// never gives back). A headless Blink on Linux finds no pointer, so it is told
// that it has a mouse, as Firefox and a visitor's desktop do
// (align-browser-environment). The numbers are Blink's own: hover, and fine.
func blinkArgs(profile string) []string { return blinkArgsMode(profile, true) }

// blinkArgsMode is blinkArgs with the window left visible for the branded
// checks: Edge's tracking prevention is off under --headless (SPEC-branded.md),
// so the only faithful way to measure it is a headed browser on a private
// display.
func blinkArgsMode(profile string, headless bool) []string {
	args := []string{}
	if headless {
		args = append(args, "--headless=new")
	}
	args = append(args,
		"--hide-scrollbars",
		"--no-first-run",
		"--no-default-browser-check",
		"--force-device-scale-factor=1",
		"--disk-cache-size=1",
		"--media-cache-size=1",
		"--blink-settings=primaryHoverType=2,availableHoverTypes=2,primaryPointerType=4,availablePointerTypes=4",
		"--remote-debugging-port=0",
		"--user-data-dir="+profile,
	)
	// Restricted hosts (CI containers, Ubuntu 24.04+ where AppArmor blocks
	// unprivileged user namespaces, small /dev/shm) crash the browser before
	// DevTools opens. OMNISNAP_NO_SANDBOX=1 is the documented escape hatch: no
	// sandbox, and shared memory in /tmp. It weakens isolation, so the product
	// never sets it itself; only CI does.
	if os.Getenv("OMNISNAP_NO_SANDBOX") == "1" {
		args = append(args, "--no-sandbox", "--disable-dev-shm-usage")
	}
	return args
}

// Blink is a running Blink browser.
type Blink struct {
	*Handle
	WSURL string // DevTools websocket of the browser, for cdp.Dial

	displayClose func(context.Context) error // the private display, when visible
}

// Close stops the browser and, when it had one, its private display.
func (b *Blink) Close(ctx context.Context) error {
	err := b.Handle.Close(ctx)
	if b.displayClose != nil {
		if derr := b.displayClose(ctx); derr != nil {
			err = derr
		}
		b.displayClose = nil
	}
	return err
}

// BlinkOptions are additions to a Blink launch (OpenSpec change
// implement-neutral-profile, design decision 3). The zero value is the plain
// launch: no switch is added and no file is written.
type BlinkOptions struct {
	// Switches go after blinkArgsMode's fixed ones.
	Switches []string
	// Prefs is written as <profile>/Default/Preferences before the browser
	// starts, into the new profile only. The browser adds its own defaults
	// around these keys.
	Prefs map[string]any
}

// StartBlink launches exe headless in a fresh profile and waits until its
// DevTools endpoint is up. root is where temp dirs go ("" = the OS temp dir).
func StartBlink(ctx context.Context, exe, root string) (*Blink, error) {
	return StartBlinkWith(ctx, exe, root, BlinkOptions{})
}

// StartBlinkWith is StartBlink with extra switches and seeded preferences:
// the neutral launch of a branded browser (internal/branded.NeutralLaunch).
func StartBlinkWith(ctx context.Context, exe, root string, o BlinkOptions) (*Blink, error) {
	return startBlink(ctx, exe, root, true, o)
}

// StartBlinkVisible starts the browser with a window. On Linux that window
// lives on a private Weston display; without weston the call fails rather than
// opening a window on the user's desktop (TEST-only: the branded checks need
// the browser's shipped behaviour).
func StartBlinkVisible(ctx context.Context, exe, root string) (*Blink, error) {
	return StartBlinkVisibleWith(ctx, exe, root, BlinkOptions{})
}

// StartBlinkVisibleWith is StartBlinkVisible with options (TEST-only: Edge's
// tracking prevention is measured headed, as shipped and under neutral).
func StartBlinkVisibleWith(ctx context.Context, exe, root string, o BlinkOptions) (*Blink, error) {
	return startBlink(ctx, exe, root, false, o)
}

// blinkLaunchArgs is blinkArgsMode with the options' switches after the fixed
// ones, so empty options give exactly the plain launch.
func blinkLaunchArgs(profile string, headless bool, o BlinkOptions) []string {
	return append(blinkArgsMode(profile, headless), o.Switches...)
}

// seedPrefs writes prefs as the new profile's Default/Preferences. Nothing is
// written when there are none.
func seedPrefs(profile string, prefs map[string]any) error {
	if len(prefs) == 0 {
		return nil
	}
	b, err := json.Marshal(prefs)
	if err != nil {
		return fmt.Errorf("process: preferences: %w", err)
	}
	dir := filepath.Join(profile, "Default")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("process: preferences: %w", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "Preferences"), b, 0o600); err != nil {
		return fmt.Errorf("process: preferences: %w", err)
	}
	return nil
}

func startBlink(ctx context.Context, exe, root string, headless bool, o BlinkOptions) (*Blink, error) {
	var env, extra []string
	var closeDisplay func(context.Context) error
	if !headless {
		var err error
		env, extra, closeDisplay, err = visibleSetup(ctx)
		if err != nil {
			return nil, err
		}
	}
	// The setup hook cannot fail, so a seeding error is kept and the browser,
	// already started, is stopped below: a launch without its preferences
	// would silently be the plain launch.
	var seedErr error
	h, err := spawnEnv(ctx, root, exe, extra, func(d tempDir) ([]string, []string) {
		seedErr = seedPrefs(d.profile(), o.Prefs)
		return blinkLaunchArgs(d.profile(), headless, o), env
	})
	if err == nil && seedErr != nil {
		_ = h.Close(context.WithoutCancel(ctx))
		err = seedErr
	}
	if err != nil {
		if closeDisplay != nil {
			_ = closeDisplay(context.WithoutCancel(ctx))
		}
		return nil, err
	}
	ws, err := h.waitDevTools(ctx)
	if err != nil {
		_ = h.Close(context.WithoutCancel(ctx))
		if closeDisplay != nil {
			_ = closeDisplay(context.WithoutCancel(ctx))
		}
		return nil, err
	}
	return &Blink{Handle: h, WSURL: ws, displayClose: closeDisplay}, nil
}

// waitDevTools waits for DevToolsActivePort, which the browser writes into
// its profile once the endpoint listens (port 0 lets it pick a free one).
func (h *Handle) waitDevTools(ctx context.Context) (string, error) {
	file := filepath.Join(h.tmp.profile(), "DevToolsActivePort")
	tick := time.NewTicker(25 * time.Millisecond)
	defer tick.Stop()
	for {
		if b, err := os.ReadFile(file); err == nil {
			if ws, err := parseDevToolsActivePort(string(b)); err == nil {
				return ws, nil
			}
		}
		select {
		case <-h.exit:
			return "", fmt.Errorf("process: browser exited before DevTools was ready: %s", lastLines(h.output(), 5))
		case <-ctx.Done():
			return "", fmt.Errorf("process: DevTools not ready: %w", ctx.Err())
		case <-tick.C:
		}
	}
}

// parseDevToolsActivePort reads "<port>\n<browser path>\n".
func parseDevToolsActivePort(s string) (string, error) {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) < 2 {
		return "", fmt.Errorf("process: DevToolsActivePort incomplete")
	}
	port, err := strconv.Atoi(strings.TrimSpace(lines[0]))
	if err != nil || port <= 0 || port > 65535 {
		return "", fmt.Errorf("process: DevToolsActivePort port %q", lines[0])
	}
	p := strings.TrimSpace(lines[1])
	if !strings.HasPrefix(p, "/devtools/browser/") {
		return "", fmt.Errorf("process: DevToolsActivePort path %q", p)
	}
	return fmt.Sprintf("ws://127.0.0.1:%d%s", port, p), nil
}

func lastLines(s string, n int) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, " | ")
}
