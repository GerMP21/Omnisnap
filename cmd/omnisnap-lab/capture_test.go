package main

import (
	"context"
	"errors"
	"testing"

	"github.com/GerMP21/Omnisnap/internal/discovery"
	"github.com/GerMP21/Omnisnap/internal/drivers"
)

// fakeBrowser is a launched browser whose sessions are refused while it is
// hung, as WebKitWebDriver refuses a second session while a hung page holds
// the first.
type fakeBrowser struct {
	hung   bool
	closed bool
}

type fakeLauncher struct {
	launched []*fakeBrowser
	hangNext bool // the next launched browser starts hung
	failNext bool // the next launch fails
}

func (l *fakeLauncher) launch(context.Context, discovery.Browser) (labEngine, error) {
	if l.failNext {
		l.failNext = false
		return labEngine{}, errors.New("did not start")
	}
	b := &fakeBrowser{hung: l.hangNext}
	l.hangNext = false
	l.launched = append(l.launched, b)
	return labEngine{id: "webkitgtk",
		new: func(context.Context) (drivers.Session, error) {
			if b.hung {
				return nil, errors.New("classic: session not created: Maximum number of active sessions")
			}
			return nil, nil
		},
		close: func() { b.closed = true }}, nil
}

func newFakeSlot(t *testing.T, l *fakeLauncher) *engineSlot {
	t.Helper()
	s := &engineSlot{b: discovery.Browser{ID: "webkitgtk"}, launch: l.launch}
	if err := s.relaunch(context.Background()); err != nil {
		t.Fatal(err)
	}
	return s
}

// A browser that refuses a new session is closed and launched again, and the
// session comes from the new browser.
func TestSlotRelaunchesABrowserThatRefusesASession(t *testing.T) {
	l := &fakeLauncher{}
	s := newFakeSlot(t, l)
	l.launched[0].hung = true
	if _, err := s.session(context.Background()); err != nil {
		t.Fatalf("session after a hang: %v", err)
	}
	if len(l.launched) != 2 || !l.launched[0].closed || l.launched[1].closed {
		t.Fatalf("want the hung browser closed and one new browser open, got %d launches, first closed %v", len(l.launched), l.launched[0].closed)
	}
	if s.dead {
		t.Fatal("slot left dead after a good relaunch")
	}
}

// A slot marked dead (its last session did not close) is relaunched before
// the next session, even though its browser would still answer.
func TestSlotMarkedDeadIsRelaunchedFirst(t *testing.T) {
	l := &fakeLauncher{}
	s := newFakeSlot(t, l)
	s.dead = true
	if _, err := s.session(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(l.launched) != 2 || !l.launched[0].closed {
		t.Fatalf("want a relaunch before the session, got %d launches", len(l.launched))
	}
}

// When the relaunched browser refuses too, the page fails and the slot stays
// dead, so the next page tries a fresh browser again.
func TestSlotStaysDeadWhenTheRelaunchDoesNotHelp(t *testing.T) {
	l := &fakeLauncher{}
	s := newFakeSlot(t, l)
	l.launched[0].hung = true
	l.hangNext = true
	if _, err := s.session(context.Background()); err == nil {
		t.Fatal("want an error when the new browser refuses too")
	}
	if !s.dead {
		t.Fatal("want the slot dead")
	}
	if _, err := s.session(context.Background()); err != nil {
		t.Fatalf("next page: %v", err)
	}
	if len(l.launched) != 3 {
		t.Fatalf("want a third browser for the next page, got %d", len(l.launched))
	}

	l.failNext = true
	s.dead = true
	if _, err := s.session(context.Background()); err == nil || !s.dead {
		t.Fatalf("a browser that does not start: err %v, dead %v", err, s.dead)
	}
}
