package triage

import (
	"fmt"

	"github.com/GerMP21/Omnisnap/internal/layoutdiff"
)

// content.go: causes that carry the proof that they are not layout
// differences (backlog B57, demote-differences-in-content). tierOf moves them
// to Info unless they have a hard consequence, and the cause's title says why.

// notLayout is the reason why a cause is not a layout difference, in the words
// that follow its title, or "".
func notLayout(c layoutdiff.Cause, cons []string, ctx Context) string {
	a, b := c.Node, c.Other
	if c.Side == "B" {
		a, b = b, a
	}
	if a == nil || b == nil {
		return ""
	}
	switch {
	case bool(a.N.Hid) && bool(b.N.Hid):
		return "hidden in both engines"
	case otherText(a, b):
		return "the engines show different text"
	}
	if px, ok := ctx.Displaced[a.UID]; ok && len(c.Kinds) == 1 && len(cons) == 1 && cons[0] == "appearance" {
		return fmt.Sprintf("the page had moved %d px in the picture", max(px, -px))
	}
	return ""
}

// otherText: each side shows a text that the other one does not have at all,
// shown or hidden. The texts are the elements' hashes, which styles and line
// breaks do not change; their order does not count. A text on one side only
// can be lost content, so it is not enough.
func otherText(a, b *layoutdiff.Node) bool {
	return lacksText(a, b) && lacksText(b, a)
}

// lacksText: of has a visible text more often than in has it.
func lacksText(of, in *layoutdiff.Node) bool {
	left := map[string]int{}
	for _, n := range layoutdiff.Subtree(in) {
		if h := n.TH(); h != "" {
			left[h]++
		}
	}
	for _, n := range layoutdiff.Subtree(of) {
		if h := n.TH(); h != "" && !bool(n.N.Hid) {
			if left[h]--; left[h] < 0 {
				return true
			}
		}
	}
	return false
}
