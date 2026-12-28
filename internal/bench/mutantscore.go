package bench

import (
	"fmt"
	"sort"

	"github.com/GerMP21/Omnisnap/internal/groundtruth"
	"github.com/GerMP21/Omnisnap/internal/layoutdiff"
	"github.com/GerMP21/Omnisnap/internal/pipeline"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

// MutantScorer scores one page's mutants from their captures with this build:
// the mutant's cross-engine diff, and the causes the answer key marks
// positive (reuse-benchmark-captures, design decision 5). The lab uses it
// when it writes a mutant's findings.json and labels.json, and `bench score`
// uses it on the kept captures, so the two cannot drift apart. The clean
// cross-engine diff is computed once per engine.
type MutantScorer struct {
	pageDir, slug string
	caps          map[string][2]*schema.Capture
	clean         map[string][]groundtruth.CauseRef // engine -> the clean diff's causes
}

// NewMutantScorer reads the page's clean captures.
func NewMutantScorer(pageDir, slug string) (*MutantScorer, error) {
	caps, err := PageCaptures(pageDir)
	if err != nil {
		return nil, err
	}
	return &MutantScorer{pageDir: pageDir, slug: slug, caps: caps, clean: map[string][]groundtruth.CauseRef{}}, nil
}

// MutantVerdict is one mutant scored by this build.
type MutantVerdict struct {
	Baseline string
	// Pair is the mutant's cross-engine diff against the baseline's clean run.
	Pair pipeline.FindingsPair
	// Positives are the finding ids the answer key marks positive, sorted.
	Positives []string
}

// Score diffs the mutated capture against the baseline engine's clean run
// and joins its causes with the answer key. An error says why the mutant
// could not be diffed (no baseline engine, no clean run).
func (s *MutantScorer) Score(engine, mutantDir string, mutated *schema.Capture, label groundtruth.MutantLabel) (MutantVerdict, error) {
	baselineID := BaselineExcept(s.caps, engine)
	if baselineID == "" {
		return MutantVerdict{}, fmt.Errorf("no baseline engine")
	}
	bA, bA2 := s.caps[baselineID][0], s.caps[baselineID][1]
	if bA == nil {
		return MutantVerdict{}, fmt.Errorf("baseline has no run a")
	}
	clean, clean2 := s.caps[engine][0], s.caps[engine][1]
	if clean == nil {
		return MutantVerdict{}, fmt.Errorf("%s has no clean run", engine)
	}
	mutant, pair := Compare(s.pageDir, mutantDir, s.slug, baselineID, engine, bA, bA2, mutated, nil, s.caps)
	// A cause the clean cross-engine diff already had existed before the
	// injection: never positive. Its refs carry the clean capture's node ids,
	// so the exclusion compares elements, not selectors.
	cleanRefs, ok := s.clean[engine]
	if !ok {
		compared, cp := Compare(s.pageDir, s.pageDir, s.slug, baselineID, engine, bA, bA2, clean, clean2, s.caps)
		cleanRefs = inRunA(CauseRefs(cp.Causes), map[string]*layoutdiff.Match{
			"A": toRunA(compared.RunA, bA, bA2), "B": toRunA(compared.RunB, clean, clean2),
		})
		s.clean[engine] = cleanRefs
	}
	pos := groundtruth.PositiveCauses(groundtruth.CauseJoin{
		Causes: inRunA(CauseRefs(pair.Causes), map[string]*layoutdiff.Match{"A": toRunA(mutant.RunA, bA, bA2)}),
		Label:  label, Mutant: mutated, Clean: clean,
		Baseline: bA, CleanCauses: cleanRefs,
	})
	ids := make([]string, 0, len(pos))
	for id := range pos {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return MutantVerdict{Baseline: baselineID, Pair: pair, Positives: ids}, nil
}

// CauseRefs turns a diff's causes into the refs the label joins on.
func CauseRefs(causes []pipeline.FindingsCause) []groundtruth.CauseRef {
	refs := make([]groundtruth.CauseRef, 0, len(causes))
	for _, c := range causes {
		ref := groundtruth.CauseRef{Cause: c.Cause, Side: c.Side}
		if c.Node != nil {
			ref.Node, ref.HasNode = *c.Node, true
		}
		refs = append(refs, ref)
	}
	return refs
}

// toRunA matches an engine's run b with its run a when run b was the one
// compared; nil means that the nodes are run a's already.
func toRunA(run string, a, b *schema.Capture) *layoutdiff.Match {
	if run != "b" {
		return nil
	}
	return layoutdiff.MatchTrees(layoutdiff.Prep(b, ""), layoutdiff.Prep(a, ""))
}

// inRunA gives every cause the number its element has in its engine's run a,
// where the answer key looks it up (settle-mutants-like-captures, design
// decision 2). The matches are by side. A cause whose element is not in run a is
// left out: it is on no labelled element, so it is not positive.
func inRunA(refs []groundtruth.CauseRef, matches map[string]*layoutdiff.Match) []groundtruth.CauseRef {
	out := make([]groundtruth.CauseRef, 0, len(refs))
	for _, ref := range refs {
		if m := matches[ref.Side]; m != nil && ref.HasNode {
			n := m.PairOf[ref.Node]
			if n == nil {
				continue
			}
			ref.Node = n.UID
		}
		out = append(out, ref)
	}
	return out
}

// BaselineExcept prefers a Blink engine other than the mutated one, then any
// other engine with a run a.
func BaselineExcept(caps map[string][2]*schema.Capture, engine string) string {
	for _, id := range []string{"chrome", "chromium", "brave", "edge"} {
		if id == engine {
			continue
		}
		if c, ok := caps[id]; ok && c[0] != nil {
			return id
		}
	}
	for _, id := range SortedEngines(caps) {
		if id != engine && caps[id][0] != nil {
			return id
		}
	}
	return ""
}
