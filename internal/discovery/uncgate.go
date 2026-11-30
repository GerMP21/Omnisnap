package discovery

import (
	"errors"
	"strings"
	"sync"
	"time"
)

// uncTimeout and uncBudget bound how long discovery waits on network shares
// (B14, design decision 4 of OpenSpec change harden-install): a share that
// does not answer can block a file call for the SMB timeout, tens of seconds,
// and discovery's budget on Windows is 300 ms (SPEC-discovery.md).
const (
	uncTimeout = 100 * time.Millisecond // one call on a share
	uncBudget  = 200 * time.Millisecond // every wait on every share, per Find
)

// errShareTimeout is what a share call that gave up returns: the browser
// counts as not found.
var errShareTimeout = errors.New("discovery: the network share did not answer in time")

// uncGate runs the file calls on network shares for one Find. Each call waits
// at most timeout; a server whose call timed out is not asked again; and once
// the waits add up to budget, every share call gives up at once. A call the
// gate stopped waiting for goes on in its goroutine until the system returns,
// and its result is dropped. A nil gate calls straight through.
type uncGate struct {
	timeout, budget time.Duration

	mu    sync.Mutex
	spent time.Duration
	dead  map[string]bool // lower-cased server names
}

func newUNCGate(timeout, budget time.Duration) *uncGate {
	return &uncGate{timeout: timeout, budget: budget, dead: map[string]bool{}}
}

// do runs call, a file call on server's share, within the gate's bounds.
// call must not touch the caller's variables after do returns an
// errShareTimeout: it writes its result before returning, and do's caller
// reads it only when do returns call's own result.
func (g *uncGate) do(server string, call func() error) error {
	if g == nil {
		return call()
	}
	key := strings.ToLower(server)
	g.mu.Lock()
	wait := min(g.timeout, g.budget-g.spent)
	dead := g.dead[key]
	g.mu.Unlock()
	if dead || wait <= 0 {
		return errShareTimeout
	}
	done := make(chan error, 1)
	start := time.Now()
	go func() { done <- call() }()
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case err := <-done:
		g.mu.Lock()
		g.spent += time.Since(start)
		g.mu.Unlock()
		return err
	case <-timer.C:
		g.mu.Lock()
		g.spent += wait
		g.dead[key] = true
		g.mu.Unlock()
		return errShareTimeout
	}
}

// uncServer is the server of a UNC: name ("UNC:/server/share/x"), or "" for
// any other name.
func uncServer(name string) string {
	rest, ok := strings.CutPrefix(name, "UNC:/")
	if !ok {
		return ""
	}
	server, _, _ := strings.Cut(rest, "/")
	return server
}
