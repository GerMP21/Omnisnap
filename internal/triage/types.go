// Package triage turns layout-diff causes into the findings a developer reads
// (SPEC-triage.md): a knowledge-base explanation when one fits, the visible
// consequences, a tier (Report or Info), and one ranked cause per mechanism or
// structural signature. It is a port of the spike's lib/triage.mjs.
package triage

import (
	"github.com/GerMP21/Omnisnap/internal/layoutdiff"
	"github.com/GerMP21/Omnisnap/internal/schema"
	"github.com/GerMP21/Omnisnap/internal/triage/evidence"
)

// Context is what triage needs beyond one cause.
type Context struct {
	Engines struct{ A, B string }
	D       map[int]layoutdiff.Delta
	VWA     int
	VWB     int
	A       *layoutdiff.Tree
	B       *layoutdiff.Tree
	// Evidence is the probe context for the mechanism diagnosis; nil when
	// probes were not captured.
	Evidence *evidence.Context
	Thirds   []layoutdiff.Third
	M        *layoutdiff.Match
	// Recolored holds the A uids of graphics drawn as the same shape in
	// another colour (appearance.Recolored), which the media rule keeps in
	// Report.
	Recolored map[int]bool
	// Displaced holds the A uids of graphics whose picture had moved together
	// with the text around them, and by how many px (appearance.Displaced).
	Displaced map[int]int
}

// Options are the extra inputs of Build.
type Options struct {
	Evidence *evidence.Context
	Thirds   []layoutdiff.Third
	M        *layoutdiff.Match
	// Ink is the ink evidence per A uid (Task 49); nil without screenshots.
	Ink map[int]*InkFeature
	// Recolored is Context.Recolored; nil without screenshots.
	Recolored map[int]bool
	// Displaced is Context.Displaced; nil without screenshots.
	Displaced map[int]int
	// IntentVerdicts maps an A uid to B-violates / A-violates / none, and
	// HasThirds says whether a third family was available at all (Task 56).
	IntentVerdicts map[int]string
	HasThirds      bool
	// Calibration is the page's systematic-engine model (Task 55).
	Calibration *evidence.Calibration
	// RulesTierOnly keeps the rules' Report/Info decision instead of the
	// model's (Task 76). The golden parity test uses it: the golden is the
	// spike's rules output, and the model tier is a deliberate divergence
	// from it, approved by the corpus gate.
	RulesTierOnly bool
}

// KB is a knowledge-base entry that explains a cause.
type KB struct {
	ID          string
	Title       string
	Explanation string
	Fix         string
	Expected    bool // an expected engine difference
}

// Assessment is a cause's triage.
type Assessment struct {
	KB           *KB
	Consequences []string
	Tier         schema.Tier
	Weight       float64
	Visibility   float64
	// Hiding is set when the cause was demoted for deliberate hiding: the
	// content is out of sight on purpose. The model's tier keeps that
	// demotion: it is about intent, not about noise.
	Hiding bool
	// NotLayout is why the cause is not a layout difference (content.go), or
	// "". The model's tier keeps that demotion too.
	NotLayout string
}

// CauseRef points at the element a cause was grouped on, in the capture it
// came from: side "A" (baseline) or "B" (compared engine), and the node's
// uid in that capture's tree. findings.json carries it so a mutant label can
// be joined by identity instead of by selector.
type CauseRef struct {
	Side string
	Node int
	// Fingerprint is the cause's class across pages (Task 56): the corpus
	// table counts how many pages show it, so the surprise is a cross-corpus
	// number rather than a per-page guess.
	Fingerprint string
	// Perception and Ink are the cause's evidence for findings.json (backlog
	// B7 row 2): its perceptual events and score when the match was there to
	// compute them, and the ink comparison of its element when both
	// screenshots had it. nil otherwise.
	Perception *evidence.Perception
	Ink        *InkFeature
}

// Finding is one cause after triage, before grouping.
type Finding struct {
	Key        string // grouping key: "kb:<id>" or a structural signature
	ID         string
	Kinds      []string
	Sel        string
	Side       string // "A" or "B"
	Node       int    // uid of the cause's element in that side's capture
	Tag        string
	ElID       string
	Text       string
	A          *[4]float64 // baseline box (nil on the side it is missing from)
	B          *[4]float64
	D          layoutdiff.Delta
	Y          float64
	Mechanism  *evidence.Verdict
	Consensus  string
	Perception *float64
	// PerceptionEvidence is the whole perception (events and score) that
	// Perception is the score of; nil without a match.
	PerceptionEvidence *evidence.Perception
	Ink                *InkFeature
	BlockedBy          []string
	Calibration        *evidence.Explained
	Severity           int
	Events             []string
	IntentVerdict      string
	Score              *float64
	// Fingerprint is the cause's class across pages (novelty).
	Fingerprint string
	Assessment
}
