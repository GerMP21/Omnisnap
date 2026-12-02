package branded

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/GerMP21/Omnisnap/internal/drivers/cdp"
	"github.com/GerMP21/Omnisnap/internal/process"
)

// WarmPages are neutral pages that trigger a branded browser's component and
// filter-list downloads. They are not research pages: only the downloads
// matter, and the template is a copy.
var WarmPages = []string{
	"https://example.com/",
	"https://www.wikipedia.org/",
}

// WarmSettle is how long a warm waits on each page for the blocking
// components to download: a fixed settle, not a readiness signal (the spike's
// warm waits; 8 s covers a slow runner).
const WarmSettle = 8 * time.Second

// Warmable reports whether a run warms this browser by itself when it has no
// fresh template (SPEC-branded.md): Brave and Edge, the two whose blocking
// was measured. `omnisnap warm` accepts any branded Blink browser.
func Warmable(id string) bool { return id == "brave" || id == "edge" }

// WarmOptions configure a template warm.
type WarmOptions struct {
	Browser string   // "brave", "edge", ...
	Exe     string   // the installed browser
	Version string   // its version, for the template name
	Cache   string   // the omnisnap cache root
	Pages   []string // default WarmPages
	Now     time.Time
	// Settle is how long each page gets (default WarmSettle).
	Settle time.Duration
	Logf   func(format string, args ...any)
}

// warmBrowser is the browser a warm drives: a fresh profile and one page.
// Tests replace startWarm.
type warmBrowser interface {
	Navigate(ctx context.Context, url string) error
	WaitNetworkIdle(ctx context.Context, quiet, max time.Duration) error
	ProfileDir() string
	Close(ctx context.Context) error
}

var startWarm = func(ctx context.Context, exe string) (warmBrowser, error) {
	p, err := process.StartBlink(ctx, exe, "")
	if err != nil {
		return nil, err
	}
	c, err := cdp.Dial(ctx, p.WSURL)
	if err != nil {
		_ = p.Close(context.WithoutCancel(ctx))
		return nil, err
	}
	s, err := c.NewSession(ctx)
	if err != nil {
		_ = c.Close()
		_ = p.Close(context.WithoutCancel(ctx))
		return nil, err
	}
	return &cdpWarm{proc: p, cdp: c, s: s}, nil
}

type cdpWarm struct {
	proc *process.Blink
	cdp  *cdp.Browser
	s    *cdp.Session
}

func (w *cdpWarm) Navigate(ctx context.Context, url string) error { return w.s.Navigate(ctx, url) }
func (w *cdpWarm) WaitNetworkIdle(ctx context.Context, quiet, max time.Duration) error {
	return w.s.WaitNetworkIdle(ctx, quiet, max)
}
func (w *cdpWarm) ProfileDir() string { return w.proc.ProfileDir() }
func (w *cdpWarm) Close(ctx context.Context) error {
	_ = w.s.Close(ctx)
	_ = w.cdp.Close()
	return w.proc.Close(ctx)
}

// Warm builds a template profile (Task 65): launch the branded browser with a
// fresh profile, visit neutral pages so it downloads its blocking lists, and
// copy the profile into the cache. Every capture then uses a copy, so the
// template never accumulates state. A warm in which no page loaded saves
// nothing and fails: a template with no lists would count as fresh for 7 days.
func Warm(ctx context.Context, o WarmOptions) (Template, error) {
	if o.Now.IsZero() {
		o.Now = time.Now()
	}
	if o.Settle == 0 {
		o.Settle = WarmSettle
	}
	if o.Logf == nil {
		o.Logf = func(string, ...any) {}
	}
	pages := o.Pages
	if len(pages) == 0 {
		pages = WarmPages
	}
	o.Logf("warming %s %s: %d page(s), about %s", o.Browser, o.Version, len(pages), time.Duration(len(pages))*o.Settle)
	w, err := startWarm(ctx, o.Exe)
	if err != nil {
		return Template{}, err
	}
	defer func() { _ = w.Close(context.WithoutCancel(ctx)) }()
	loaded := 0
	for _, pageURL := range pages {
		if err := w.Navigate(ctx, pageURL); err != nil {
			if ctx.Err() != nil {
				return Template{}, ctx.Err()
			}
			o.Logf("  %s: %v (kept warming)", pageURL, err)
			continue
		}
		loaded++
		if err := w.WaitNetworkIdle(ctx, 500*time.Millisecond, 20*time.Second); err != nil {
			o.Logf("  %s: network not idle: %v", pageURL, err)
		}
		select {
		case <-ctx.Done():
			return Template{}, ctx.Err()
		case <-time.After(o.Settle):
		}
	}
	if loaded == 0 {
		return Template{}, fmt.Errorf("warm %s: no page loaded (%s), so no blocking lists were downloaded; no template saved", o.Browser, strings.Join(pages, ", "))
	}
	dir := TemplateDir(o.Cache, o.Browser, o.Version)
	if err := os.RemoveAll(dir); err != nil {
		return Template{}, err
	}
	if err := copyProfile(w.ProfileDir(), dir); err != nil {
		return Template{}, err
	}
	// What host.json records about the template, written before the mtime
	// is set (writing a file into the directory changes it).
	components := scanComponents(dir, o.Browser)
	if err := writeTemplateMeta(dir, templateMeta{Browser: o.Browser, Version: o.Version, Built: o.Now, Components: components}); err != nil {
		return Template{}, err
	}
	// The template's age is when it was warmed.
	if err := os.Chtimes(dir, o.Now, o.Now); err != nil {
		return Template{}, err
	}
	o.Logf("template ready: %s", dir)
	return Template{Browser: o.Browser, Version: o.Version, Built: o.Now, Dir: dir, Components: components}, nil
}

// copyProfile copies a profile, skipping singleton locks and sockets: a copied
// lock would make the next launch think the profile is in use.
func copyProfile(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if strings.HasPrefix(name, "Singleton") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		// DevToolsActivePort names the port of the session that wrote it. A copy
		// would make the next launch dial the dead one (waitDevTools reads the
		// file before the browser rewrites it).
		if name == "DevToolsActivePort" {
			return nil
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		in, err := os.Open(p)
		if err != nil {
			return err
		}
		defer func() { _ = in.Close() }()
		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, info.Mode().Perm())
		if err != nil {
			return err
		}
		if _, err := out.ReadFrom(in); err != nil {
			_ = out.Close()
			return err
		}
		return out.Close()
	})
}

// VersionLine is the template's provenance line for host.json.
func (t Template) VersionLine() string {
	return fmt.Sprintf("%s %s warmed %s", t.Browser, t.Version, t.Built.UTC().Format(time.RFC3339))
}
