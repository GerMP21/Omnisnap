package cli

import (
	"context"
	"sync"

	"github.com/GerMP21/Omnisnap/internal/discovery"
	"github.com/GerMP21/Omnisnap/internal/drivers"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

// restartable is one engine's browser for the job, which the crash policy can
// replace (capture.Engine.Relaunch): the dead browser is closed and a fresh
// one launched the way the first was.
type restartable struct {
	b      discovery.Browser
	launch func(context.Context, discovery.Browser, launchOptions) (engine, error)
	opts   launchOptions // the first launch's, so a relaunch is neutral too
	// afterSession runs after every session opened (nil: nothing): the
	// out-of-memory score is re-applied to the browsers' trees.
	afterSession func()
	// profile and components are how the first launch started the browser
	// (profileOf); a relaunch keeps them, so the bundle labels the engine
	// the way its first captures were taken.
	profile    schema.Profile
	components []schema.Component

	mu  sync.Mutex
	cur engine // nil after a relaunch that failed
}

// newRestartable wraps the engine's first browser.
func newRestartable(b discovery.Browser, launch func(context.Context, discovery.Browser, launchOptions) (engine, error), opts launchOptions, eng engine, afterSession func()) *restartable {
	prof, comps := profileOf(eng)
	return &restartable{b: b, launch: launch, opts: opts, cur: eng, afterSession: afterSession, profile: prof, components: comps}
}

// Profile is the first launch's profile.
func (r *restartable) Profile() (schema.Profile, []schema.Component) {
	return r.profile, r.components
}

func (r *restartable) NewSession(ctx context.Context) (drivers.Session, error) {
	r.mu.Lock()
	cur := r.cur
	r.mu.Unlock()
	if cur == nil {
		return nil, drivers.ErrCrashed
	}
	s, err := cur.NewSession(ctx)
	if err == nil && r.afterSession != nil {
		r.afterSession()
	}
	return s, err
}

func (r *restartable) Relaunch(ctx context.Context) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cur != nil {
		_ = r.cur.Close(context.WithoutCancel(ctx))
		r.cur = nil
	}
	eng, err := r.launch(ctx, r.b, r.opts)
	if err != nil {
		return err
	}
	r.cur = eng
	return nil
}

func (r *restartable) Close(ctx context.Context) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cur == nil {
		return nil
	}
	err := r.cur.Close(ctx)
	r.cur = nil
	return err
}
