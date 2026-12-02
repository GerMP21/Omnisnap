package discovery

import (
	"errors"
	"testing"
	"time"
)

// The bounds on share calls (B14), with a fake call and short durations: a
// timeout per call, a dead server asked once, and one budget for all.
func TestUNCGate(t *testing.T) {
	never := make(chan struct{})
	defer close(never)
	hang := func() error { <-never; return nil }
	g := newUNCGate(30*time.Millisecond, 70*time.Millisecond)

	read := 0
	if err := g.do("live", func() error { read++; return nil }); err != nil || read != 1 {
		t.Fatalf("a share that answers: err %v, %d calls; want it read", err, read)
	}
	start := time.Now()
	if err := g.do("dead", hang); !errors.Is(err, errShareTimeout) {
		t.Fatalf("a share that never answers: err %v; want errShareTimeout", err)
	}
	if took := time.Since(start); took < 30*time.Millisecond || took > time.Second {
		t.Errorf("gave up after %v; want the 30 ms timeout", took)
	}
	called := false
	start = time.Now()
	if err := g.do("DEAD", func() error { called = true; return nil }); !errors.Is(err, errShareTimeout) || called {
		t.Errorf("the dead server again: err %v, called %v; want an immediate give-up", err, called)
	}
	if took := time.Since(start); took > 10*time.Millisecond {
		t.Errorf("the dead server's second call waited %v", took)
	}
	// A second dead server spends the rest of the budget (30 + 30 of 70 ms,
	// then the last 10 ms); after that nothing waits, not even a live share.
	_ = g.do("dead2", hang)
	_ = g.do("dead3", hang)
	called = false
	start = time.Now()
	if err := g.do("live", func() error { called = true; return nil }); !errors.Is(err, errShareTimeout) || called {
		t.Errorf("after the budget: err %v, called %v; want an immediate give-up", err, called)
	}
	if took := time.Since(start); took > 10*time.Millisecond {
		t.Errorf("a call after the budget waited %v", took)
	}
	// A nil gate (driveFS{}) calls straight through.
	var none *uncGate
	if err := none.do("x", func() error { return nil }); err != nil {
		t.Errorf("nil gate: %v", err)
	}
}

func TestUNCServer(t *testing.T) {
	for in, want := range map[string]string{
		"UNC:/server/share/x": "server", "UNC:/s": "s", "C:/x": "", "server/share": "",
	} {
		if got := uncServer(in); got != want {
			t.Errorf("uncServer(%q) = %q; want %q", in, got, want)
		}
	}
}
