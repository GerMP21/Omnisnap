package capture

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GerMP21/Omnisnap/internal/drivers"
)

// A lane whose window cannot be sized (WebKitGTK without a private display,
// backlog B19, won't do) is captured at the size it got, and the capture says
// so: the comparison goes ahead with that note (SPEC-capture.md §1).
func TestUnsizableViewportIsCapturedWithANote(t *testing.T) {
	f := newFake()
	f.viewport = drivers.Viewport{Width: 671, Height: 680, DPR: 1}
	f.docW = 671
	o := opts(t)
	o.NoProbes = true
	if _, err := Page(context.Background(), f, o); err != nil {
		t.Fatalf("a viewport that could not be sized is not a failure: %v", err)
	}
	m := readCapture(t, filepath.Join(o.Out, "p", "chrome-a.json")).Meta
	if m.VW != 671 || m.VH != 680 {
		t.Errorf("meta viewport %dx%d, want the 671x680 the page got", m.VW, m.VH)
	}
	if !strings.Contains(m.ShotNote, "viewport could only be sized to 671x680") {
		t.Errorf("shotNote %q, want the viewport note", m.ShotNote)
	}
}
