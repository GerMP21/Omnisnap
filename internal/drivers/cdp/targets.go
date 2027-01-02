package cdp

import (
	"context"
	"encoding/json"
	"errors"
	"time"
)

// Child targets: cross-site iframes run in their own renderer process, with
// their own CDP session. Their requests must count for failed requests and
// network idle (ads and embeds are mostly cross-site), as they did through
// Puppeteer in the spike. Without this, the iframe's document request starts
// on the page's session and ends on the iframe's, so the page never looks idle.

// autoAttach makes new child targets wait until they are set up, so their
// first requests are not missed.
var autoAttach = map[string]any{"autoAttach": true, "waitForDebuggerOnStart": true, "flatten": true}

// childSetup bounds the calls that set up one child target.
const childSetup = 10 * time.Second

func (s *Session) addStop(session string, f func()) {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		f()
		return
	}
	s.stops[session] = append(s.stops[session], f)
	s.mu.Unlock()
}

// networkMethods are the events network tracking follows, in one stream for
// the page and its children (detaches included, to drop a child's requests in order).
var networkMethods = []string{
	"Network.requestWillBeSent", "Network.loadingFinished", "Network.loadingFailed", "Target.detachedFromTarget",
}

// watchTargets handles the children attached to one CDP session.
func (s *Session) watchTargets(session string) {
	events, stop := s.c.Subscribe(session, "Target.attachedToTarget", "Target.detachedFromTarget")
	s.addStop(session, stop)
	go func() {
		for ev := range events {
			var p struct {
				SessionID  string `json:"sessionId"`
				TargetInfo struct {
					Type string `json:"type"`
				} `json:"targetInfo"`
			}
			if json.Unmarshal(ev.Params, &p) != nil || p.SessionID == "" {
				continue
			}
			if ev.Method == "Target.attachedToTarget" {
				s.attachChild(p.SessionID, p.TargetInfo.Type)
			} else {
				s.detachChild(p.SessionID)
			}
		}
	}()
}

// attachChild tracks a new child target's network and its own children, then
// lets it run. Every child must be resumed, whatever its type: it waits. The
// calls run beside the event loop and end with the child: one that goes away
// before it answers must not keep its siblings waiting. They are sent without
// waiting in between: a paused service worker answers Network.enable only once
// it has been resumed (backlog B58).
//
// A frame of another site gets the page's user agent before it runs: its
// requests carry it already, its navigator.userAgent does not. Workers of their
// own (shared, service) answer the call and ignore it.
func (s *Session) attachChild(child, kind string) {
	s.c.AddRoute(s.netSub, child)
	s.addStop(child, func() { s.c.RemoveRoute(s.netSub, child) })
	s.watchTargets(child)
	gone := make(chan struct{})
	s.addStop(child, func() { close(gone) })
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), childSetup)
		defer cancel()
		// Errors are ignored: a target without a network domain still runs.
		type call struct {
			method string
			params any
		}
		calls := []call{{"Network.enable", nil}, {"Target.setAutoAttach", autoAttach}}
		if kind == "iframe" && s.userAgent != nil {
			calls = append(calls, call{"Emulation.setUserAgentOverride", s.userAgent})
		}
		calls = append(calls, call{"Runtime.runIfWaitingForDebugger", nil})
		var waits []func() (json.RawMessage, error)
		for _, c := range calls {
			if wait, err := s.c.Send(ctx, child, c.method, c.params, gone, func() error { return errChildGone }); err == nil {
				waits = append(waits, wait)
			}
		}
		for _, wait := range waits {
			_, _ = wait()
		}
	}()
}

// errChildGone ends the setup of a child target that was detached meanwhile.
var errChildGone = errors.New("cdp: the child target is gone")

// detachChild ends a child's subscriptions. Its requests in flight are
// dropped by network tracking, which sees the detach in order.
func (s *Session) detachChild(child string) {
	s.mu.Lock()
	fs := s.stops[child]
	delete(s.stops, child)
	s.mu.Unlock()
	for _, f := range fs {
		f()
	}
}
