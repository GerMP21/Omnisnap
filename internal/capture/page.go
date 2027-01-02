package capture

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/GerMP21/Omnisnap/assets/inject"
	"github.com/GerMP21/Omnisnap/internal/drivers"
	"github.com/GerMP21/Omnisnap/internal/fsutil"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

// Page captures one page in one engine for one run and writes
// <Out>/<Slug>/<Engine>-<Run>.{png,json}, or <Engine>-<Run>.error.txt when it
// fails. The PNG is written first: the JSON's presence means the capture is
// complete.
func Page(ctx context.Context, s drivers.Session, o Options) (Result, error) {
	dir := filepath.Join(o.Out, o.Slug)
	base := filepath.Join(dir, o.Engine+"-"+o.Run)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return Result{}, fmt.Errorf("capture: %w", err)
	}
	// A retry replaces the previous attempt: the bundle must never hold a
	// capture and an error for the same run (resume reads which files exist).
	for _, ext := range []string{".json", ".png", ".probes.json.gz", ".error.txt"} {
		if err := os.Remove(base + ext); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return Result{}, fmt.Errorf("capture: %w", err)
		}
	}
	res, err := page(ctx, s, o, base)
	if err != nil {
		err = fmt.Errorf("capture %s %s run %s: %w", o.Slug, o.Engine, o.Run, err)
		if werr := fsutil.WriteAtomic(base+".error.txt", func(f io.Writer) error {
			_, e := io.WriteString(f, err.Error()+"\n")
			return e
		}); werr != nil {
			err = errors.Join(err, werr)
		}
	}
	return res, err
}

// darkThemeScript tells whether the page sees the dark theme.
const darkThemeScript = `matchMedia('(prefers-color-scheme: dark)').matches`

func page(ctx context.Context, s drivers.Session, o Options, base string) (Result, error) {
	start := time.Now()

	stab, err := Load(ctx, s, o) // steps 1 to 3
	if err != nil {
		return Result{}, err
	}
	// The theme the page saw: light everywhere it can be set, whatever the
	// desktop says in Safari.
	var dark bool
	if err := evaluateJSON(ctx, s, o, darkThemeScript, &dark); err != nil {
		return Result{}, fmt.Errorf("color scheme: %w", err)
	}
	// 4. Extract the geometry.
	var c schema.Capture
	if err := evaluateJSON(ctx, s, o, inject.Extract, &c); err != nil {
		return Result{}, fmt.Errorf("extract: %w", err)
	}
	// 5-7. Screenshot, consistency re-measure and causal probes: the same
	// evidence a mutant carries (see Evidence), so the lab calls it too.
	if err := Evidence(ctx, s, o, &c, base); err != nil {
		return Result{}, err
	}

	m := &c.Meta
	m.ColorScheme = "light"
	if dark {
		m.ColorScheme = "dark"
	}
	m.Stabilize = stab
	m.Failed = []schema.FailedRequest{}
	for _, f := range s.FailedRequests() {
		m.Failed = append(m.Failed, schema.FailedRequest{URL: f.URL, Err: f.Err})
		if strings.Contains(strings.ToUpper(f.Err), "BLOCKED_BY_CLIENT") {
			m.Blocked++ // blocked by the browser itself: explains branded browsers
		}
	}
	m.MS = time.Since(start).Milliseconds()
	m.Engine, m.Version = o.Engine, o.Version

	// 8. Write the JSON last: its presence means the capture is complete.
	if err := fsutil.WriteAtomic(base+".json", func(f io.Writer) error { return json.NewEncoder(f).Encode(c) }); err != nil {
		_ = os.Remove(base + ".png")
		return Result{}, err
	}
	return Result{Nodes: m.Nodes, MS: m.MS, Blocked: m.Blocked, Title: m.Title}, nil
}

// networkChanged is Chrome's error for every request in flight when the machine
// gains or loses a network interface, as Docker does with each container it
// starts or stops. The page is not at fault: loading it again works.
const networkChanged = "ERR_NETWORK_CHANGED"

// maxLoads is how many times a page is loaded while the network keeps changing.
const maxLoads = 3

// Load is steps 1 to 3 of a capture: it sizes the window, opens the page and
// settles it. The lab loads a page with it before it injects a bug, so a
// mutant's page is in the state of a clean capture's
// (settle-mutants-like-captures).
//
// When a network change stopped the navigation or any request, the page lacks
// content that the other engines have, so it is loaded again. The last load
// counts whatever it lost: its failed requests are in the capture.
func Load(ctx context.Context, s drivers.Session, o Options) (schema.Stabilize, error) {
	// 1. Normalize the viewport (the root scrollbar is hidden by stabilize.js).
	vp := o.viewport()
	stepCtx, cancel := context.WithTimeout(ctx, o.scriptTimeout())
	_, err := s.SetViewport(stepCtx, vp.Width, vp.Height, vp.DeviceScaleFactor)
	cancel()
	if err != nil {
		return schema.Stabilize{}, fmt.Errorf("viewport: %w", err)
	}
	afterLoad := o.AfterLoad
	for n := 1; ; n++ {
		stab, err := loadOnce(ctx, s, o, &afterLoad)
		lost := err != nil && strings.Contains(err.Error(), networkChanged)
		if err == nil {
			lost = slices.ContainsFunc(s.FailedRequests(), func(f drivers.FailedRequest) bool {
				return strings.Contains(f.Err, networkChanged)
			})
		}
		if !lost || n == maxLoads || ctx.Err() != nil {
			return stab, err
		}
	}
}

// loadOnce is steps 2 and 3 of a capture. afterLoad runs once per capture: it
// is nil from then on.
func loadOnce(ctx context.Context, s drivers.Session, o Options, afterLoad *func()) (schema.Stabilize, error) {
	var stab schema.Stabilize
	// 2. Navigate, then let the network go quiet.
	navCtx, cancel := context.WithTimeout(ctx, o.navigationTimeout())
	err := s.Navigate(navCtx, o.URL)
	cancel()
	if err != nil {
		return stab, err
	}
	if err := settle(ctx, s, o, idleAfterLoad); err != nil {
		return stab, err
	}
	if *afterLoad != nil {
		(*afterLoad)()
		*afterLoad = nil
	}
	// 3. Stabilize: fonts, lazy content, animations, frozen timers.
	if err := evaluateJSON(ctx, s, o, inject.Stabilize, &stab); err != nil {
		return stab, fmt.Errorf("stabilize: %w", err)
	}
	return stab, settle(ctx, s, o, idleAfterSteps)
}

// settle waits for network idle where the driver can tell; otherwise a fixed
// wait (Classic has no network events). Not reaching idle is not an error:
// some pages poll forever.
func settle(ctx context.Context, s drivers.Session, o Options, limit time.Duration) error {
	if s.Capabilities().NetworkIdle {
		err := s.WaitNetworkIdle(ctx, idleQuiet, limit)
		if err != nil && !errors.Is(err, drivers.ErrTimeout) {
			return err
		}
		return ctx.Err()
	}
	d := o.settle
	if d == 0 {
		d = classicSettle
	}
	select {
	case <-time.After(d):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// evaluateJSON runs one of the injected scripts (they return JSON strings).
func evaluateJSON(ctx context.Context, s drivers.Session, o Options, script string, out any) error {
	ctx, cancel := context.WithTimeout(ctx, o.scriptTimeout())
	defer cancel()
	raw, err := s.Evaluate(ctx, script)
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(raw), out)
}
