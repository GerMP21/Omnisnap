// Package bench measures Omnisnap against sets of cases with known answers
// and writes the versioned report every published number comes from
// (SPEC-ground-truth.md, "Benchmarks"; capability benchmark-harness). A set is
// a directory under bench/sets/ with a manifest, set.json; the lab's
// `omnisnap-lab bench` command captures or reads the cases' bundles, and this
// package scores them, compares runs and aggregates the metrics.
package bench

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/GerMP21/Omnisnap/internal/schema"
)

// Kind says how a case is scored.
type Kind string

// Case kinds.
const (
	KindBug                Kind = "bug"                 // a known bug: counts toward recall
	KindControl            Kind = "control"             // no bug: every Report cause is a false alarm
	KindExpectedDifference Kind = "expected-difference" // a real, acceptable difference: no Report cause expected
)

// Origin says whether a case's page or answer was made by the project.
type Origin string

// Origins. An external case must carry a licence.
const (
	OriginProject  Origin = "project"
	OriginExternal Origin = "external"
)

// Sources of a known answer (proposal of add-benchmark-harness).
var sources = map[string]bool{"planted": true, "mutation": true, "labelled": true, "reference": true}

// Set is one benchmark set's manifest.
type Set struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Source      string `json:"source"`
	Description string `json:"description,omitempty"`
	// Pages is the directory, relative to the repository root, that holds the
	// set's local pages; the lab serves it when capturing. Empty when every
	// page is a URL.
	Pages  string  `json:"pages,omitempty"`
	Cases  []Case  `json:"cases"`
	Labels []Label `json:"labels,omitempty"`
	// Mutation traces a mutation set to its site list, training list,
	// injected script and sessions (capability mutation-benchmark).
	Mutation *MutationInfo `json:"mutation,omitempty"`

	// Hash is the SHA-256 of the manifest file's bytes, filled by Load.
	Hash string `json:"-"`
}

// Case is one page with its known answer.
type Case struct {
	ID   string `json:"id"`
	Page string `json:"page"`
	Kind Kind   `json:"kind"`
	// Engine is the family the bug lives in (bug cases only).
	Engine schema.Family `json:"engine,omitempty"`
	// Expect lists the expected elements: a cause hits when its selector, or
	// one of its instances, contains one of them (the planted gate's rule).
	Expect   []string `json:"expect,omitempty"`
	Category string   `json:"category,omitempty"`
	// Budget is the most causes, of any tier, the case may have (the planted
	// suite's maxFindings). Report causes beyond it are false alarms.
	Budget *int `json:"budget,omitempty"`
	// Intent marks a bug that breaks a design relation; the report counts
	// the intent violations found on these.
	Intent bool `json:"intent,omitempty"`
	// Split puts a case in the development or the held-out half of a set:
	// tuning may look only at the first, and the report gives each half's
	// numbers apart (capability planted-suite).
	Split      string     `json:"split,omitempty"`
	Provenance Provenance `json:"provenance"`
}

// Halves of a set.
const (
	SplitDevelopment = "development"
	SplitHeldOut     = "held-out"
)

// Provenance is where a case's answer comes from.
type Provenance struct {
	Source  string `json:"source"`
	Origin  Origin `json:"origin"`
	Ref     string `json:"ref,omitempty"`
	Licence string `json:"licence,omitempty"`
}

// Label is a judgement of one cause, for sets that measure precision.
// "bug" counts as a true report, "unclear" is counted apart, and any other
// label counts as not a bug.
type Label struct {
	Case   string `json:"case"`
	Engine string `json:"engine"`
	Cause  string `json:"cause"` // the cause's id
	Label  string `json:"label"`
}

// LabelBug and LabelUnclear are the two labels the scoring treats specially.
const (
	LabelBug     = "bug"
	LabelUnclear = "unclear"
)

// Load reads <dir>/set.json and validates it. Unknown fields are an error, so
// a typo cannot make the scoring silently ignore part of an answer.
func Load(dir string) (*Set, error) {
	path := filepath.Join(dir, "set.json")
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("bench: %w", err)
	}
	s, err := Parse(b)
	if err != nil {
		return nil, fmt.Errorf("bench: %s: %w", path, err)
	}
	return s, nil
}

// Parse decodes and validates a manifest's bytes.
func Parse(b []byte) (*Set, error) {
	var s Set
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&s); err != nil {
		return nil, err
	}
	if err := s.Validate(); err != nil {
		return nil, err
	}
	sum := sha256.Sum256(b)
	s.Hash = hex.EncodeToString(sum[:])
	return &s, nil
}

// Validate checks every required field. Errors name the case and the field.
func (s *Set) Validate() error {
	switch {
	case s.Name == "":
		return fmt.Errorf("set: missing name")
	case s.Version == "":
		return fmt.Errorf("set %s: missing version", s.Name)
	case !sources[s.Source]:
		return fmt.Errorf("set %s: source %q is not one of planted, mutation, labelled, reference", s.Name, s.Source)
	case len(s.Cases) == 0:
		return fmt.Errorf("set %s: no cases", s.Name)
	}
	seen := map[string]bool{}
	for i, c := range s.Cases {
		if c.ID == "" {
			return fmt.Errorf("case %d: missing id", i)
		}
		if seen[c.ID] {
			return fmt.Errorf("case %q: duplicate id", c.ID)
		}
		seen[c.ID] = true
		if err := c.validate(); err != nil {
			return fmt.Errorf("case %q: %w", c.ID, err)
		}
	}
	for i, l := range s.Labels {
		switch {
		case !seen[l.Case]:
			return fmt.Errorf("label %d: unknown case %q", i, l.Case)
		case l.Engine == "" || l.Cause == "" || l.Label == "":
			return fmt.Errorf("label %d (case %q): missing engine, cause or label", i, l.Case)
		}
	}
	return nil
}

func (c Case) validate() error {
	if c.Page == "" {
		return fmt.Errorf("missing page")
	}
	switch c.Kind {
	case KindBug, KindControl, KindExpectedDifference, KindClean:
	case "":
		return fmt.Errorf("missing kind")
	default:
		return fmt.Errorf("kind %q is not one of bug, control, expected-difference, clean", c.Kind)
	}
	switch {
	case c.Provenance.Source == "":
		return fmt.Errorf("missing provenance.source")
	case !sources[c.Provenance.Source]:
		return fmt.Errorf("provenance.source %q is not one of planted, mutation, labelled, reference", c.Provenance.Source)
	}
	if c.Split != "" && c.Split != SplitDevelopment && c.Split != SplitHeldOut {
		return fmt.Errorf("split %q is not one of development, held-out", c.Split)
	}
	switch c.Provenance.Origin {
	case OriginProject:
	case OriginExternal:
		if c.Provenance.Licence == "" {
			return fmt.Errorf("missing licence (external origin)")
		}
	case "":
		return fmt.Errorf("missing provenance.origin")
	default:
		return fmt.Errorf("provenance.origin %q is not one of project, external", c.Provenance.Origin)
	}
	if c.Kind != KindBug {
		return nil
	}
	switch c.Engine {
	case schema.FamilyBlink, schema.FamilyGecko, schema.FamilyWebKit:
	case "":
		return fmt.Errorf("missing engine")
	default:
		return fmt.Errorf("engine %q is not one of blink, gecko, webkit", c.Engine)
	}
	switch {
	case len(c.Expect) == 0:
		return fmt.Errorf("missing expect (expected elements)")
	case c.Category == "":
		return fmt.Errorf("missing category")
	case c.Budget == nil && c.Provenance.Source != "mutation":
		// A mutant is scored by its label, which has no cause budget.
		return fmt.Errorf("missing budget")
	}
	for _, e := range c.Expect {
		if strings.TrimSpace(e) == "" {
			return fmt.Errorf("empty expected element")
		}
	}
	return nil
}

// LabelsFor returns the labels of one case and engine, by cause id.
func (s *Set) LabelsFor(caseID, engine string) map[string]string {
	var out map[string]string
	for _, l := range s.Labels {
		if l.Case == caseID && l.Engine == engine {
			if out == nil {
				out = map[string]string{}
			}
			out[l.Cause] = l.Label
		}
	}
	return out
}
