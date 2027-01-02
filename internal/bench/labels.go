package bench

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/GerMP21/Omnisnap/internal/fsutil"
	"github.com/GerMP21/Omnisnap/internal/pipeline"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

// Labelled real-site causes (capability real-site-precision): a random sample
// of the causes on clean, held-out pages is labelled by a model and checked by
// the owner. The labels measure precision and nothing else: they are never
// training data and never tune a threshold or a tier.

// The labelling files, relative to the repository root.
const (
	RealSitesDir   = "bench/sets/real-sites"
	LabelsFileName = "labels.json"
	GuidePath      = "bench/labelling/GUIDE.md"
	PromptPath     = "bench/labelling/prompt.md"
)

// LabelsSchema names the format of labels.json.
const LabelsSchema = "real-site-labels/1"

// LabelAcceptable and LabelCapture are the two categories that are not a bug;
// LabelBug and LabelUnclear are the other two (bench/labelling/GUIDE.md).
const (
	LabelAcceptable = "acceptable"
	LabelCapture    = "capture"
)

// LabelCategories are the four categories, in the order of the review keys.
var LabelCategories = []string{LabelBug, LabelAcceptable, LabelCapture, LabelUnclear}

func validCategory(l string) bool {
	for _, c := range LabelCategories {
		if l == c {
			return true
		}
	}
	return false
}

// SampleSizes are how many causes are drawn per engine pair.
type SampleSizes struct {
	HeldOut     int `json:"heldOut"`     // Report causes, held-out half
	Development int `json:"development"` // Report causes, development half
	Info        int `json:"info"`        // Info causes, held-out half
}

// DefaultSampleSizes give the headline an interval of about 6 points per pair
// (design decision 9).
var DefaultSampleSizes = SampleSizes{HeldOut: 240, Development: 60, Info: 100}

func (s SampleSizes) of(split string, tier schema.Tier) int {
	switch {
	case tier == schema.TierReport && split == SplitHeldOut:
		return s.HeldOut
	case tier == schema.TierReport && split == SplitDevelopment:
		return s.Development
	case tier != schema.TierReport && split == SplitHeldOut:
		return s.Info
	}
	return 0
}

// LabelsFile is bench/sets/real-sites/labels.json.
type LabelsFile struct {
	Schema string `json:"schema"`
	Seed   string `json:"seed"`
	// Round counts the reports labels were made for. A label of an earlier
	// round was carried over.
	Round  int          `json:"round"`
	Sizes  SampleSizes  `json:"sizes"`
	Groups []LabelGroup `json:"groups"`
	Labels []CauseLabel `json:"labels"`
}

// LabelGroup is one group causes are drawn from.
type LabelGroup struct {
	Engine     string      `json:"engine"`
	Split      string      `json:"split"`
	Tier       schema.Tier `json:"tier"`
	Population int         `json:"population"`
	Sample     int         `json:"sample"`
}

// CauseLabel is one cause and what was said about it.
type CauseLabel struct {
	// ID is the cause's identity in the captures (causeID): it does not
	// change when a later build scores the same captures.
	ID       string   `json:"id"`
	Case     string   `json:"case"`
	URL      string   `json:"url"`
	Captured string   `json:"captured,omitempty"` // the capture's day
	Engine   string   `json:"engine"`
	Baseline string   `json:"baseline"`
	Finding  string   `json:"finding"` // the finding id in the scoring that drew it
	Side     string   `json:"side"`
	Node     *int     `json:"nodeId,omitempty"`
	Kinds    []string `json:"kinds"`
	Selector string   `json:"selector"`
	// Runs are the captures the crops came from. Labels made before they were
	// recorded have none: their crops always came from run a.
	Runs  *LabelRuns  `json:"runs,omitempty"`
	Split string      `json:"split"`
	Tier  schema.Tier `json:"tier"`
	// Sampled is false for a cause that is gone or left the sample: its
	// label is kept and not counted.
	Sampled bool `json:"sampled"`
	Round   int  `json:"round"`
	// Blind marks the causes the owner labels first, without the model's.
	Blind      bool        `json:"blind,omitempty"`
	Model      *ModelLabel `json:"model,omitempty"`
	OwnerBlind *OwnerLabel `json:"ownerBlind,omitempty"`
	Owner      *OwnerLabel `json:"owner,omitempty"`
}

// ModelLabel is the model's label.
type ModelLabel struct {
	Label        string `json:"label"`
	Reason       string `json:"reason"`
	Model        string `json:"model"`
	PromptSHA256 string `json:"promptSha256"`
	Date         string `json:"date"`
}

// OwnerLabel is the owner's label.
type OwnerLabel struct {
	Label string `json:"label"`
	Date  string `json:"date"`
}

// LabelRuns names the capture of each side, "a" or "b". Empty is "a".
type LabelRuns struct {
	Baseline string `json:"baseline"`
	Engine   string `json:"engine"`
}

func (r LabelRuns) named() LabelRuns {
	if r.Baseline == "" {
		r.Baseline = "a"
	}
	if r.Engine == "" {
		r.Engine = "a"
	}
	return r
}

// shows reports that the crops the label was made from show the captures this
// scoring compares (use-compared-run-evidence, design decision 4).
func (l CauseLabel) shows(c SetCause) bool {
	var made LabelRuns
	if l.Runs != nil {
		made = *l.Runs
	}
	return made.named() == c.Runs.named()
}

// done reports a cause with both labels.
func (l CauseLabel) done() bool { return l.Model != nil && l.Owner != nil }

// SetCause is one cause of a labelled set's page.
type SetCause struct {
	Case     Case
	Engine   string
	Baseline string
	Runs     LabelRuns
	Cause    pipeline.FindingsCause
}

// causeID identifies a cause by the page, the pair, the element in the
// captures and the kinds, and not by its finding id, which a release may
// change (design decision 8).
func causeID(c SetCause) string {
	node := "selector:" + c.Cause.Selector
	if c.Cause.Node != nil {
		node = strconv.Itoa(*c.Cause.Node)
	}
	return hashHex(append([]string{c.Case.ID, c.Engine, c.Cause.Side, node}, c.Cause.Kinds...)...)[:16]
}

func hashHex(parts ...string) string {
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return hex.EncodeToString(sum[:])
}

// drawn is a sampled cause with its identity.
type drawn struct {
	SetCause
	id string
}

// drawSample draws each group's sample: its causes in the order of the hash
// of the seed and their identity, the first ones taken. The result does not
// depend on the order of causes, and a larger size keeps a smaller sample.
func drawSample(causes []SetCause, seed string, sizes SampleSizes) ([]drawn, []LabelGroup, error) {
	type key struct {
		engine, split string
		tier          schema.Tier
	}
	groups := map[key][]drawn{}
	seen := map[string]string{}
	for _, c := range causes {
		k := key{c.Engine, c.Case.Split, c.Cause.Tier}
		if sizes.of(k.split, k.tier) == 0 {
			continue
		}
		id := causeID(c)
		if other, ok := seen[id]; ok {
			return nil, nil, fmt.Errorf("bench: %s and %s are the same element with the same kinds; one label cannot tell them apart", other, c.Cause.ID)
		}
		seen[id] = c.Cause.ID
		groups[k] = append(groups[k], drawn{c, id})
	}
	keys := make([]key, 0, len(groups))
	for k := range groups {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		a, b := keys[i], keys[j]
		if a.engine != b.engine {
			return a.engine < b.engine
		}
		if a.tier != b.tier {
			return a.tier == schema.TierReport
		}
		return a.split == SplitHeldOut && b.split != SplitHeldOut
	})
	var sample []drawn
	var out []LabelGroup
	for _, k := range keys {
		g := groups[k]
		sortByHash(g, func(d drawn) string { return hashHex("sample", seed, d.id) })
		n := min(sizes.of(k.split, k.tier), len(g))
		sample = append(sample, g[:n]...)
		out = append(out, LabelGroup{Engine: k.engine, Split: k.split, Tier: k.tier, Population: len(g), Sample: n})
	}
	return sample, out, nil
}

func sortByHash[T any](s []T, h func(T) string) {
	sort.Slice(s, func(i, j int) bool { return h(s[i]) < h(s[j]) })
}

// Blind sample: a tenth of the sampled causes, and at least blindMin.
const blindMin = 60

// Update draws the sample again from causes and brings the file up to date
// (design decision 8): a cause already in the file keeps its labels, a new one
// is added without any, and one no longer drawn is kept and not counted. A
// label whose crops came from other captures than the ones now compared is
// removed, and the cause is labelled again. The
// blind sample is chosen once. It returns the causes that still need a label.
func (f *LabelsFile) Update(causes []SetCause) ([]SetCause, error) {
	sample, groups, err := drawSample(causes, f.Seed, f.Sizes)
	if err != nil {
		return nil, err
	}
	f.Schema, f.Groups = LabelsSchema, groups
	f.Round = max(f.Round, 1)
	have := map[string]int{}
	hasBlind := false
	for i := range f.Labels {
		f.Labels[i].Sampled = false
		have[f.Labels[i].ID] = i
		hasBlind = hasBlind || f.Labels[i].Blind
	}
	var todo []SetCause
	for _, d := range sample {
		i, ok := have[d.id]
		if !ok {
			i = len(f.Labels)
			f.Labels = append(f.Labels, CauseLabel{ID: d.id, Round: f.Round})
		}
		l := &f.Labels[i]
		if !l.shows(d.SetCause) {
			l.Model, l.OwnerBlind, l.Owner = nil, nil, nil
		}
		runs := d.Runs.named()
		l.Runs = &runs
		l.Case, l.URL, l.Engine, l.Baseline = d.Case.ID, d.Case.Page, d.Engine, d.Baseline
		l.Finding, l.Side, l.Node, l.Kinds, l.Selector = d.Cause.ID, d.Cause.Side, d.Cause.Node, d.Cause.Kinds, d.Cause.Selector
		l.Split, l.Tier, l.Sampled = d.Case.Split, d.Cause.Tier, true
		if !l.done() {
			l.Round = f.Round
			todo = append(todo, d.SetCause)
		}
	}
	if !hasBlind {
		var idx []int
		for i := range f.Labels {
			if f.Labels[i].Sampled {
				idx = append(idx, i)
			}
		}
		sortByHash(idx, func(i int) string { return hashHex("blind", f.Seed, f.Labels[i].ID) })
		for _, i := range idx[:min(len(idx), max(blindMin, (len(idx)+9)/10))] {
			f.Labels[i].Blind = true
		}
	}
	sort.Slice(f.Labels, func(i, j int) bool {
		a, b := f.Labels[i], f.Labels[j]
		if a.Case != b.Case {
			return a.Case < b.Case
		}
		if a.Engine != b.Engine {
			return a.Engine < b.Engine
		}
		return a.ID < b.ID
	})
	return todo, nil
}

// LoadLabels reads and checks a labels.json. A missing file is os.ErrNotExist.
func LoadLabels(path string) (*LabelsFile, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("bench: %w", err)
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var f LabelsFile
	if err := dec.Decode(&f); err != nil {
		return nil, fmt.Errorf("bench: %s: %w", path, err)
	}
	if f.Schema != LabelsSchema {
		return nil, fmt.Errorf("bench: %s: schema %q is not %s", path, f.Schema, LabelsSchema)
	}
	seen := map[string]bool{}
	for _, l := range f.Labels {
		if l.ID == "" || seen[l.ID] {
			return nil, fmt.Errorf("bench: %s: missing or repeated cause id %q", path, l.ID)
		}
		seen[l.ID] = true
		for _, o := range []*OwnerLabel{l.OwnerBlind, l.Owner} {
			if o != nil && !validCategory(o.Label) {
				return nil, fmt.Errorf("bench: %s: cause %s: unknown category %q", path, l.ID, o.Label)
			}
		}
		if l.Model != nil && !validCategory(l.Model.Label) {
			return nil, fmt.Errorf("bench: %s: cause %s: unknown category %q", path, l.ID, l.Model.Label)
		}
	}
	return &f, nil
}

// loadLabelsIfAny is LoadLabels, with nil for a missing file.
func loadLabelsIfAny(path string) (*LabelsFile, error) {
	f, err := LoadLabels(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	return f, err
}

// Save writes the file atomically.
func (f *LabelsFile) Save(path string) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", " ")
	if err := enc.Encode(f); err != nil {
		return fmt.Errorf("bench: labels: %w", err)
	}
	return fsutil.WriteAtomic(path, func(w io.Writer) error {
		_, err := w.Write(buf.Bytes())
		return err
	})
}

// PromptHash identifies what a labeller was told: the prompt and the guide it
// follows. repo is the repository root.
func PromptHash(repo string) (string, error) {
	h := sha256.New()
	for _, p := range []string{PromptPath, GuidePath} {
		b, err := os.ReadFile(filepath.Join(repo, filepath.FromSlash(p)))
		if err != nil {
			return "", fmt.Errorf("bench: %w", err)
		}
		// A checkout with CRLF line endings holds the same text.
		b = bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n"))
		fmt.Fprintf(h, "%s %d\n", p, len(b))
		h.Write(b)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// ModelLine is one line a model writes (bench/labelling/prompt.md).
type ModelLine struct {
	ID           string `json:"id"`
	Label        string `json:"label"`
	Reason       string `json:"reason"`
	Model        string `json:"model"`
	PromptSHA256 string `json:"promptSha256"`
}

// Import merges a model's lines into the file. A bad line is left out and
// named in the returned errors; the others are merged.
func (f *LabelsFile) Import(r io.Reader, promptSHA256 string, now time.Time) (merged int, rejected []error) {
	byID := map[string]*CauseLabel{}
	for i := range f.Labels {
		byID[f.Labels[i].ID] = &f.Labels[i]
	}
	sc := bufio.NewScanner(r)
	sc.Buffer(nil, 1<<20)
	for n := 1; sc.Scan(); n++ {
		if strings.TrimSpace(sc.Text()) == "" {
			continue
		}
		reject := func(format string, a ...any) {
			rejected = append(rejected, fmt.Errorf("line %d: "+format, append([]any{n}, a...)...))
		}
		var m ModelLine
		dec := json.NewDecoder(strings.NewReader(sc.Text()))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&m); err != nil {
			reject("%v", err)
			continue
		}
		l := byID[m.ID]
		switch {
		case l == nil:
			reject("unknown cause id %q", m.ID)
		case !validCategory(m.Label):
			reject("unknown category %q (cause %s)", m.Label, m.ID)
		case strings.TrimSpace(m.Reason) == "":
			reject("missing reason (cause %s)", m.ID)
		case strings.TrimSpace(m.Model) == "":
			reject("missing model id (cause %s)", m.ID)
		case m.PromptSHA256 != promptSHA256:
			reject("prompt hash %q is not the current one, %s (cause %s)", m.PromptSHA256, promptSHA256, m.ID)
		case l.Owner != nil:
			reject("cause %s already has the owner's label", m.ID)
		default:
			l.Model = &ModelLabel{Label: m.Label, Reason: m.Reason, Model: m.Model, PromptSHA256: m.PromptSHA256, Date: day(now)}
			merged++
		}
	}
	if err := sc.Err(); err != nil {
		rejected = append(rejected, err)
	}
	return merged, rejected
}

func day(t time.Time) string { return t.UTC().Format(time.DateOnly) }
