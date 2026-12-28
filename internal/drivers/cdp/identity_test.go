package cdp

import (
	"testing"
	"time"

	"github.com/GerMP21/Omnisnap/internal/drivers/replaytest"
)

// Backlog B56. The transcript holds the whole exchange: the hints are read in
// a tab of their own, which is not ready at first, and sent back with the
// regular user agent before anything is opened.
func TestAHeadlessBrowserSendsItsRegularUserAgent(t *testing.T) {
	r := replaytest.Replay(t, transcripts, "identity.jsonl")
	b, s := open(t, r)
	closeAll(t, r, b, s)
}

// Without hints the browser stays as it is: a regular user agent with no
// hints would be neither of the two.
func TestWithoutHintsTheUserAgentIsLeftAlone(t *testing.T) {
	r := replaytest.Replay(t, transcripts, "identity-unreadable.jsonl")
	b, s := open(t, r)
	closeAll(t, r, b, s)
}

// A frame of another site, and a frame in it, get the page's user agent before
// they run; a worker does not (align-browser-environment).
func TestFramesGetTheRegularUserAgent(t *testing.T) {
	r := replaytest.Replay(t, transcripts, "identity-frames.jsonl")
	b, s := open(t, r)
	// The transcript ends with a failed request, after the last setup.
	for end := time.Now().Add(5 * time.Second); len(s.FailedRequests()) == 0; time.Sleep(5 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("the frames were not set up as in the transcript")
		}
	}
	closeAll(t, r, b, s)
}
