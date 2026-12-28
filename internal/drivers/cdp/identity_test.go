package cdp

import (
	"testing"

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
