package layoutdiff

import (
	"testing"

	"github.com/GerMP21/Omnisnap/internal/schema"
)

// A class with a non-breaking space is one class in the "same component"
// test, as in the selector (B12).
func TestIntentSigKeepsANonBreakingSpaceInOneClass(t *testing.T) {
	a := &Node{N: &schema.Node{T: "button", C: "btn primary"}}
	b := &Node{N: &schema.Node{T: "button", C: "btn primary"}}
	split := &Node{N: &schema.Node{T: "button", C: "btn primary"}}
	if intentSig(a) != intentSig(b) {
		t.Errorf("siblings with the same class: %q != %q", intentSig(a), intentSig(b))
	}
	if got, want := intentSig(a), "button.btn primary"; got != want {
		t.Errorf("intentSig = %q; want %q", got, want)
	}
	if intentSig(a) == intentSig(split) {
		t.Errorf("btn U+00A0 primary and btn primary have the same signature %q", intentSig(a))
	}
	tabs := &Node{N: &schema.Node{T: "li", C: "c\tb\na"}}
	if got, want := intentSig(tabs), "li.a.b.c"; got != want {
		t.Errorf("intentSig = %q; want %q", got, want)
	}
}
