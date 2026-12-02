package pipeline

import (
	"strings"
	"testing"
)

// A capture at the 671 px a window could be sized to is still compared with
// the 1280 px baseline (backlog B19, won't do): the pair gives causes, and
// the warning says the layout viewports differ.
func TestNarrowViewportIsStillCompared(t *testing.T) {
	in := benchPair(t, "01-card-width")
	in.Thirds = nil
	for _, c := range []*struct{ vw, cw *int }{
		{&in.B.Meta.VW, &in.B.Meta.CW}, {&in.B2.Meta.VW, &in.B2.Meta.CW},
	} {
		*c.vw, *c.cw = 671, 671
	}
	in.B.Meta.ShotNote = "viewport could only be sized to 671x680"
	pair := Run(in)
	warned := false
	for _, w := range pair.Warnings {
		warned = warned || strings.HasPrefix(w, "layout viewport differs")
	}
	if !warned {
		t.Errorf("no viewport warning: %q", pair.Warnings)
	}
	if len(pair.Causes) == 0 {
		t.Error("no causes: the pair was not compared")
	}
}
