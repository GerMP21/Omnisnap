package triage

import (
	"fmt"
	"math"
	"regexp"

	"github.com/GerMP21/Omnisnap/internal/layoutdiff"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

// The knowledge base's matching rules (SPEC-triage.md §1): the computations
// stay in Go, and assets/kb/<id>.json names one rule, gives its params and
// writes its texts from the values it returns. Each rule is the matching half
// of a branch of the matcher that preceded the data files
// (kb_legacy_test.go), with its literals replaced by params.

// kbRule is one named rule.
type kbRule struct {
	params   []string // exactly the params an entry must give
	provides []string // the placeholders its texts may use
	// prepare turns the params into state once, at load (nil: none).
	prepare func(params map[string]float64) (any, error)
	match   func(in *kbInput, params map[string]float64, state any) (map[string]any, bool)
}

// kbInput is what the rules read from one cause, computed once per Match.
type kbInput struct {
	c          layoutdiff.Cause
	a, b       *layoutdiff.Node
	d          *layoutdiff.Delta
	engA, engB string
	lah, lbh   schema.LineHeight
	lafs, lbfs float64
	laff, lbff string
	lafw, lbfw string
	oka, okb   bool
}

func newKBInput(c layoutdiff.Cause, ctx Context) *kbInput {
	in := &kbInput{c: c, a: c.Node, b: c.Other, d: c.D, engA: ctx.Engines.A, engB: ctx.Engines.B}
	if in.d == nil {
		in.d = &layoutdiff.Delta{}
	}
	in.lah, in.lafs, in.laff, in.lafw, in.oka = dominantType(in.a)
	in.lbh, in.lbfs, in.lbff, in.lbfw, in.okb = dominantType(in.b)
	return in
}

// sameFont: both sides' dominant text has the same size, family and weight.
func (in *kbInput) sameFont() bool {
	return in.oka && in.okb && in.lafs == in.lbfs && in.laff == in.lbff && in.lafw == in.lbfw
}

// pitch is the K1/K2 gate: same font and line-height, the same number of
// lines on both sides; it returns the lines and both pitches.
func (in *kbInput) pitch() (lines int, pa, pb float64, ok bool) {
	if !in.sameFont() || in.lah != in.lbh {
		return 0, 0, 0, false
	}
	la, lpa, oka := lineInfo(in.a)
	lb, lpb, okb := lineInfo(in.b)
	if !oka || !okb || la != lb {
		return 0, 0, 0, false
	}
	return la, lpa, lpb, true
}

var kbRules = map[string]kbRule{
	// K1: a fractional line-height laid out at a different pitch.
	"pitch-fractional": {
		params:   []string{"minPitchDelta", "maxPitchDelta"},
		provides: []string{"lh", "lhRound", "pitchA", "pitchB", "lines", "height", "engineA", "engineB"},
		match: func(in *kbInput, p map[string]float64, _ any) (map[string]any, bool) {
			la, lpa, lpb, ok := in.pitch()
			if !ok {
				return nil, false
			}
			dp := math.Abs(lpb - lpa)
			if in.lah.Normal || in.lah.PX == math.Trunc(in.lah.PX) || dp < p["minPitchDelta"] || dp > p["maxPitchDelta"] {
				return nil, false
			}
			height := "a small drift"
			if in.d.DH != 0 {
				height = fmt.Sprintf("%+.1fpx", in.d.DH)
			}
			return map[string]any{"lh": in.lah.PX, "lhRound": int(math.Round(in.lah.PX)), "pitchA": lpa, "pitchB": lpb,
				"lines": la, "height": height, "engineA": in.engA, "engineB": in.engB}, true
		},
	},
	// K2: line-height: normal, derived from font metrics, at a different pitch.
	"pitch-normal": {
		params:   []string{"minPitchDelta"},
		provides: []string{"pitchA", "pitchB", "lines", "engineA", "engineB"},
		match: func(in *kbInput, p map[string]float64, _ any) (map[string]any, bool) {
			la, lpa, lpb, ok := in.pitch()
			if !ok || !in.lah.Normal || math.Abs(lpb-lpa) < p["minPitchDelta"] {
				return nil, false
			}
			return map[string]any{"pitchA": lpa, "pitchB": lpb, "lines": la, "engineA": in.engA, "engineB": in.engB}, true
		},
	},
	// K5: a long unbreakable token (URL, long word) wraps differently.
	"long-token": {
		params:   []string{"minTokenLength"},
		provides: []string{"token", "linesA", "linesB", "engineA", "engineB"},
		prepare: func(p map[string]float64) (any, error) {
			n := p["minTokenLength"]
			if n < 1 || n != math.Trunc(n) {
				return nil, fmt.Errorf("minTokenLength %v: want a whole number of 1 or more", n)
			}
			return regexp.MustCompile(fmt.Sprintf(`(://|\S{%d,})`, int(n))), nil
		},
		match: func(in *kbInput, _ map[string]float64, state any) (map[string]any, bool) {
			if in.d.DLN == 0 || !state.(*regexp.Regexp).MatchString(in.a.TX()) {
				return nil, false
			}
			tx := in.a.TX()
			if len(tx) > 40 { // the quoted excerpt, in bytes
				tx = tx[:40]
			}
			return map[string]any{"token": tx, "linesA": in.a.LN(), "linesB": in.b.LN(), "engineA": in.engA, "engineB": in.engB}, true
		},
	},
	// K8: a native form control with an engine-specific default size.
	"form-control-size": {
		provides: []string{"tag", "parts"},
		match: func(in *kbInput, _ map[string]float64, _ any) (map[string]any, bool) {
			if !formControls[in.a.N.T] || (in.d.DW == 0 && in.d.DH == 0) {
				return nil, false
			}
			parts := ""
			if in.d.DW != 0 {
				parts = fmt.Sprintf("width %+.1fpx", in.d.DW)
			}
			if in.d.DH != 0 {
				if parts != "" {
					parts += ", "
				}
				parts += fmt.Sprintf("height %+.1fpx", in.d.DH)
			}
			return map[string]any{"tag": in.a.N.T, "parts": parts}, true
		},
	},
	// K4: the same text in the same font measures differently (shaping,
	// hinting), with no line change, and the box change is no larger than the
	// text change plus slackPx. Table cells are exempt from that bound: an
	// auto-layout column follows its widest text.
	"text-advance": {
		params:   []string{"minRatio", "maxRatio", "slackPx"},
		provides: []string{"twA", "twB", "engineA", "engineB"},
		match: func(in *kbInput, p map[string]float64, _ any) (map[string]any, bool) {
			a, b := in.a, in.b
			if !contains(in.c.Kinds, "width") || in.d.DLN != 0 || !a.HasText() || !b.HasText() ||
				a.TW() == 0 || b.TW() == 0 || !in.sameFont() {
				return nil, false
			}
			ratio := b.TW() / a.TW()
			boxChange := math.Abs(b.N.B[2] - a.N.B[2])
			explains := a.N.T == "td" || a.N.T == "th" || boxChange <= math.Abs(b.TW()-a.TW())+p["slackPx"]
			if ratio <= p["minRatio"] || ratio >= p["maxRatio"] || !explains {
				return nil, false
			}
			return map[string]any{"twA": a.TW(), "twB": b.TW(), "engineA": in.engA, "engineB": in.engB}, true
		},
	},
}
