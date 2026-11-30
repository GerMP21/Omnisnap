package triage

import (
	"strings"
	"testing"

	"github.com/GerMP21/Omnisnap/internal/layoutdiff"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

// Two sibling buttons with class "btn U+00A0 primary" and the same change get
// one grouping signature, which names one class (B12).
func TestSignatureKeepsANonBreakingSpaceInOneClass(t *testing.T) {
	parent := &layoutdiff.Node{N: &schema.Node{T: "div", C: "row"}}
	mk := func() layoutdiff.Cause {
		n := &layoutdiff.Node{N: &schema.Node{T: "button", C: "btn primary"}, Parent: parent}
		return layoutdiff.Cause{Side: "B", Node: n, Kinds: []string{"size"}}
	}
	d := layoutdiff.Delta{DW: 12}
	s1, s2 := signature(mk(), d, ""), signature(mk(), d, "")
	if s1 != s2 {
		t.Errorf("siblings: %q != %q", s1, s2)
	}
	if !strings.HasPrefix(s1, "button.btn primary|div.row|") {
		t.Errorf("signature = %q; want it to name one class, btn U+00A0 primary", s1)
	}
}
