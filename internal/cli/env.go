package cli

import (
	"context"
	"fmt"

	"path/filepath"
	"runtime"
	"time"

	"github.com/GerMP21/Omnisnap/internal/branded"
	"github.com/GerMP21/Omnisnap/internal/discovery"
	"github.com/GerMP21/Omnisnap/internal/drivers"
	"github.com/GerMP21/Omnisnap/internal/drivers/bidi"
	"github.com/GerMP21/Omnisnap/internal/drivers/cdp"
	"github.com/GerMP21/Omnisnap/internal/install"
	"github.com/GerMP21/Omnisnap/internal/process"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

// env is the machine the commands run on; tests replace it.
type env struct {
	find   func(context.Context) ([]discovery.Browser, error)
	launch func(context.Context, discovery.Browser, launchOptions) (engine, error)
	cache  func() (string, error) // omnisnap's browser cache (install/uninstall)
	// oom re-applies the highest out-of-memory score to every launched tree
	// (Linux; a no-op elsewhere): called after each new session.
	oom func() error
	// template returns the browser's fresh warmed template, nil when it has
	// none; warm builds one (SPEC-branded.md). nil hooks mean no warming.
	template func(discovery.Browser) *branded.Template
	warm     func(context.Context, discovery.Browser, func(string, ...any)) (branded.Template, error)
	// pointer is why WebKitGTK cannot have a mouse on this machine, "" when it
	// can; nil means it can.
	pointer func() string
	// installBase replaces Mozilla's release host for `omnisnap install`
	// (tests only; "" is Mozilla's).
	installBase string
}

// launchOptions are the job's choices that change how a browser starts
// (OpenSpec change implement-neutral-profile, design decision 1). The zero
// value is the plain launch.
type launchOptions struct {
	// Neutral (--neutral) starts a Blink browser from a new profile with
	// branded.NeutralLaunch's settings, never from a warmed template. Gecko
	// and WebKit start as without it.
	Neutral bool
	// BraveOwnScreen (--brave-screen=false) leaves on Brave's protection that
	// shows pages a made-up screen (branded.ScreenSwitches).
	BraveOwnScreen bool
}

// engine is one running browser: one per engine for its group of the job.
type engine interface {
	NewSession(ctx context.Context) (drivers.Session, error)
	Close(ctx context.Context) error
}

// profiler is an engine that says how its profile was started: blinkEngine
// reports warm, with the template's components, when it runs from a copy of
// a warmed template, and neutral after a neutral launch. An engine without it
// started from a fresh profile.
type profiler interface {
	Profile() (schema.Profile, []schema.Component)
}

// profileOf is how eng's profile was started.
func profileOf(eng engine) (schema.Profile, []schema.Component) {
	if p, ok := eng.(profiler); ok {
		return p.Profile()
	}
	return schema.ProfileFresh, nil
}

func defaultEnv() env {
	return env{
		find: func(ctx context.Context) ([]discovery.Browser, error) {
			return discovery.Find(ctx, discovery.Options{})
		},
		launch:  launch,
		cache:   func() (string, error) { return install.CacheDir(nil) },
		oom:     process.ApplyOOMScore,
		pointer: process.PointerWarning,
		template: func(b discovery.Browser) *branded.Template {
			cache, err := install.CacheDir(nil)
			if err != nil {
				return nil
			}
			t, err := branded.Find(filepath.Dir(cache), b.ID, b.Version, time.Now())
			if err != nil {
				return nil
			}
			return t
		},
		warm: func(ctx context.Context, b discovery.Browser, logf func(string, ...any)) (branded.Template, error) {
			cache, err := install.CacheDir(nil)
			if err != nil {
				return branded.Template{}, err
			}
			return branded.Warm(ctx, branded.WarmOptions{
				Browser: b.ID, Exe: b.Executable, Version: b.Version, Cache: filepath.Dir(cache), Logf: logf,
			})
		},
	}
}

// canDrive says which families have a driver: one protocol per family, all
// three since Phase 3 (SPEC-drivers.md).
func canDrive(b discovery.Browser) bool {
	switch b.Family {
	case schema.FamilyBlink, schema.FamilyGecko, schema.FamilyWebKit:
		return true
	}
	return false
}

func launch(ctx context.Context, b discovery.Browser, lo launchOptions) (engine, error) {
	if !canDrive(b) {
		return nil, fmt.Errorf("%s: %s engines are not supported", b.ID, b.Family)
	}
	switch b.Family {
	case schema.FamilyGecko:
		return launchGecko(ctx, b)
	case schema.FamilyWebKit:
		return launchWebKit(ctx, b)
	default:
		return launchBlink(ctx, b, lo)
	}
}

func launchBlink(ctx context.Context, b discovery.Browser, lo launchOptions) (engine, error) {
	// Branded browsers run from a copy of their warmed template when one is
	// fresh (SPEC-branded.md): a fresh profile has not downloaded its
	// blocking lists and would behave like Chrome. Under --neutral they
	// start from a new profile with their blocking off instead.
	p, t, err := startBlink(ctx, b, lo)
	if err != nil {
		return nil, err
	}
	c, err := cdp.Dial(ctx, p.WSURL)
	if err != nil {
		_ = p.Close(context.WithoutCancel(ctx))
		return nil, err
	}
	return &blinkEngine{proc: p, cdp: c, template: t, neutral: lo.Neutral}, nil
}

// startBlink uses the warmed template for branded browsers, else a fresh
// profile. It returns the template it copied, nil for a fresh profile. Under
// --neutral no template is looked up: a new profile gets the browser's
// neutral settings (branded.NeutralLaunch; none for most browsers).
func startBlink(ctx context.Context, b discovery.Browser, lo launchOptions) (*process.Blink, *branded.Template, error) {
	var screen []string
	if !lo.BraveOwnScreen {
		screen = branded.ScreenSwitches(runtime.GOOS, b.ID)
	}
	if lo.Neutral {
		switches, prefs := branded.NeutralLaunch(b.ID)
		switches = append(switches, screen...)
		p, err := process.StartBlinkWith(ctx, b.Executable, "", process.BlinkOptions{Switches: switches, Prefs: prefs})
		return p, nil, err
	}
	cache, err := install.CacheDir(nil)
	if err == nil {
		if t, ferr := branded.Find(filepath.Dir(cache), b.ID, b.Version, time.Now()); ferr == nil && t != nil {
			p, err := process.StartBlinkTemplate(ctx, b.Executable, "", t.Dir, screen...)
			return p, t, err
		}
	}
	p, err := process.StartBlinkWith(ctx, b.Executable, "", process.BlinkOptions{Switches: screen})
	return p, nil, err
}

func launchGecko(ctx context.Context, b discovery.Browser) (engine, error) {
	p, err := process.StartGecko(ctx, b.Executable, "")
	if err != nil {
		return nil, err
	}
	c, err := bidi.Dial(ctx, p.WSURL)
	if err != nil {
		_ = p.Close(context.WithoutCancel(ctx))
		return nil, err
	}
	return &geckoEngine{proc: p, bidi: c}, nil
}

type blinkEngine struct {
	proc     *process.Blink
	cdp      *cdp.Browser
	template *branded.Template // the warmed template copied for it; nil: fresh
	neutral  bool              // started by a neutral launch (never from a template)
}

// Profile is neutral after a neutral launch; warm, with the template's
// components, when the browser runs from a copy of a warmed template;
// otherwise fresh.
func (e *blinkEngine) Profile() (schema.Profile, []schema.Component) {
	if e.neutral {
		return schema.ProfileNeutral, nil
	}
	if e.template != nil {
		return schema.ProfileWarm, e.template.Components
	}
	return schema.ProfileFresh, nil
}

func (e *blinkEngine) NewSession(ctx context.Context) (drivers.Session, error) {
	return e.cdp.NewSession(ctx)
}

func (e *blinkEngine) Close(ctx context.Context) error {
	_ = e.cdp.Close()
	return e.proc.Close(ctx)
}

type geckoEngine struct {
	proc *process.Gecko
	bidi *bidi.Browser
}

func (e *geckoEngine) NewSession(ctx context.Context) (drivers.Session, error) {
	return e.bidi.NewSession(ctx)
}

func (e *geckoEngine) Close(ctx context.Context) error {
	_ = e.bidi.Close(ctx)
	return e.proc.Close(ctx)
}
