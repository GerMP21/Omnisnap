package bench

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// A mutation set has thousands of cases on live pages. Its report keeps every
// case's score but not what the set manifest already holds or what nobody can
// read: finish drops the expected elements, and all but the first
// unstableChangesKept changes of each unstable case.
const (
	unstableChangesKept = 5
	// markdownListMax is how many case ids or unstable cases report.md lists
	// for a mutation set before it points at report.json instead.
	markdownListMax = 10
)

// finish completes a report before it is written: the detection agreement
// between runs, and a mutation set's compact form. Finishing a finished
// report changes nothing, so `bench render` can run it again.
func (r *Report) finish() {
	for i := range r.Sets {
		s := &r.Sets[i]
		if s.Mutation == nil {
			continue
		}
		s.Stability.Detection = detectionAgreement(s.Results, false)
		s.Stability.DetectionAny = detectionAgreement(s.Results, true)
		if s.Stability.ChangesByKind == nil && len(s.Stability.Unstable) > 0 {
			s.Stability.ChangesByKind = changesByKind(s.Stability.Unstable)
		}
		for j := range s.Stability.Unstable {
			u := &s.Stability.Unstable[j]
			if len(u.Changes) > unstableChangesKept {
				u.Total = len(u.Changes)
				u.Changes = u.Changes[:unstableChangesKept]
			}
		}
		for j := range s.Results {
			s.Results[j].Expect = nil // in the set manifest, named by its hash
			for k := range s.Results[j].Runs {
				if run := &s.Results[j].Runs[k]; run.Pairs == nil {
					run.Pairs = []PairScore{}
				}
			}
		}
	}
}

// detectionAgreement is the share of bug cases with the same outcome, found
// or missed, in every run; nil when no case ran twice. With any, a cause in
// the Info tier counts as found too.
func detectionAgreement(results []CaseResult, any bool) *Proportion {
	same, n := 0, 0
	for _, c := range results {
		if c.Kind != KindBug || c.Missing || len(c.Runs) < 2 {
			continue
		}
		found := func(s CaseScore) bool {
			if any {
				return s.FoundAny
			}
			return s.Found
		}
		n++
		agree := true
		for _, s := range c.Runs[1:] {
			agree = agree && found(s) == found(c.Runs[0])
		}
		if agree {
			same++
		}
	}
	if n == 0 {
		return nil
	}
	p := NewProportion(same, n)
	return &p
}

// changesByKind counts the changed causes by kinds, the part of Change.Cause
// before its selector.
func changesByKind(unstable []UnstableOne) map[string]int {
	out := map[string]int{}
	for _, u := range unstable {
		for _, c := range u.Changes {
			kinds, _, _ := strings.Cut(c.Cause, "@")
			out[kinds]++
		}
	}
	return out
}

// Render writes dir's report.md, and report.json in its current form, again
// from its report.json, without the bundles (`omnisnap-lab bench render`). No
// score is computed: the report still names the build that scored it.
func Render(dir string) (*Report, error) {
	path := filepath.Join(dir, "report.json")
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("bench: render: %w", err)
	}
	// A field this build does not know would be lost by writing it back.
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var r Report
	if err := dec.Decode(&r); err != nil {
		return nil, fmt.Errorf("bench: render: %s: %w", path, err)
	}
	if err := WriteReport(dir, &r); err != nil {
		return nil, err
	}
	return &r, nil
}
