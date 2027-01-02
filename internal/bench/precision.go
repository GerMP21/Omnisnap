package bench

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/GerMP21/Omnisnap/internal/schema"
)

// LabelledPrecision is a labelled set's precision (capability
// real-site-precision). The pairs and the halves are sampled at different
// rates, so they are given apart and never added into one figure.
type LabelledPrecision struct {
	LabelsSHA256 string `json:"labelsSha256"`
	Seed         string `json:"seed"`
	// Unlabelled are the sampled causes without a final label. While there is
	// one, no group has a precision.
	Unlabelled []string         `json:"unlabelled"`
	Groups     []PrecisionGroup `json:"groups"`
	// Agreement is absent when the blind sample is not finished.
	Agreement *Agreement `json:"agreement,omitempty"`
	// Changed is the share of the model's labels the owner changed outside
	// the blind sample. The owner saw them, so this is not an agreement.
	Changed       Proportion `json:"changed"`
	CarriedOver   int        `json:"carriedOver"`
	New           int        `json:"new"`
	Models        []string   `json:"models"`
	PromptSHA256s []string   `json:"promptSha256s"`
}

// PrecisionGroup is one engine pair, half and tier. An Info group has no
// precision: its bugs are real ones the Report tier leaves out.
type PrecisionGroup struct {
	Engine string      `json:"engine"`
	Split  string      `json:"split"`
	Tier   schema.Tier `json:"tier"`
	// Pages are the half's compared pages; Population and Sample the causes
	// on them and those drawn; Sites and MostPerSite how they spread.
	Pages       int            `json:"pages"`
	Population  int            `json:"population"`
	Sample      int            `json:"sample"`
	Sites       int            `json:"sites"`
	MostPerSite int            `json:"mostPerSite"`
	Counts      CategoryCounts `json:"counts"`
	Precision   *Proportion    `json:"precision,omitempty"`
	// Estimated false alarms per page: the population per page times the
	// sample's share of each label.
	AcceptablePerPage *float64 `json:"acceptablePerPage,omitempty"`
	CapturePerPage    *float64 `json:"capturePerPage,omitempty"`
}

// CategoryCounts are final labels by category.
type CategoryCounts struct {
	Bug        int `json:"bug"`
	Acceptable int `json:"acceptable"`
	Capture    int `json:"capture"`
	Unclear    int `json:"unclear"`
}

func (c *CategoryCounts) add(label string) {
	switch label {
	case LabelBug:
		c.Bug++
	case LabelAcceptable:
		c.Acceptable++
	case LabelCapture:
		c.Capture++
	case LabelUnclear:
		c.Unclear++
	}
}

// Precision is bug over every judged cause; unclear is left out.
func (c CategoryCounts) Precision() Proportion {
	return NewProportion(c.Bug, c.Bug+c.Acceptable+c.Capture)
}

// Agreement is the model against the owner's blind labels.
type Agreement struct {
	N int `json:"n"`
	// Kappa is over the four categories, KappaBug over bug against the rest.
	// Absent when chance alone would agree on everything.
	Kappa    *float64 `json:"kappa,omitempty"`
	KappaBug *float64 `json:"kappaBug,omitempty"`
	// Confusion counts causes by the model's label, then the owner's.
	Confusion map[string]map[string]int `json:"confusion"`
}

// CohenKappa is the agreement beyond chance of a square confusion table; nil
// when it is empty or chance alone would agree on everything.
func CohenKappa(table [][]int) *float64 {
	n, same := 0, 0
	rows, cols := make([]int, len(table)), make([]int, len(table))
	for i, row := range table {
		for j, v := range row {
			n += v
			rows[i] += v
			cols[j] += v
			if i == j {
				same += v
			}
		}
	}
	chance := 0
	for i := range table {
		chance += rows[i] * cols[i]
	}
	if n == 0 || chance == n*n {
		return nil
	}
	po, pe := float64(same)/float64(n), float64(chance)/float64(n*n)
	k := round4((po - pe) / (1 - pe))
	return &k
}

// agreement compares the blind sample's two labels, or gives nil when a blind
// cause lacks one of them. The sample is chosen once, so a cause that later
// left the drawn sample still counts here.
func (f *LabelsFile) agreement() *Agreement {
	a := &Agreement{Confusion: map[string]map[string]int{}}
	index := map[string]int{}
	for i, c := range LabelCategories {
		index[c] = i
	}
	table := make([][]int, len(LabelCategories))
	for i := range table {
		table[i] = make([]int, len(LabelCategories))
	}
	bug := [][]int{{0, 0}, {0, 0}}
	side := func(l string) int {
		if l == LabelBug {
			return 0
		}
		return 1
	}
	for _, l := range f.Labels {
		if !l.Blind {
			continue
		}
		if l.Model == nil || l.OwnerBlind == nil {
			return nil
		}
		m, o := l.Model.Label, l.OwnerBlind.Label
		a.N++
		table[index[m]][index[o]]++
		bug[side(m)][side(o)]++
		if a.Confusion[m] == nil {
			a.Confusion[m] = map[string]int{}
		}
		a.Confusion[m][o]++
	}
	if a.N == 0 {
		return nil
	}
	a.Kappa, a.KappaBug = CohenKappa(table), CohenKappa(bug)
	return a
}

// setCauses are the causes of a labelled set's pages in the first run, and the
// pages compared per engine and half.
func setCauses(outcomes []CaseOutcome) ([]SetCause, map[[2]string]int) {
	var causes []SetCause
	pages := map[[2]string]int{}
	for _, o := range outcomes {
		if o.Missing {
			continue
		}
		for _, p := range o.Pairs {
			pages[[2]string{p.Engine, o.Case.Split}]++
			for _, c := range p.Causes {
				causes = append(causes, SetCause{Case: o.Case, Engine: p.Engine, Baseline: o.Baseline, Runs: p.Runs, Cause: c})
			}
		}
	}
	return causes, pages
}

// Precision scores the labels against the causes this build finds. The sample
// is drawn again from those causes, so a cause the labels do not cover is
// named instead of ignored.
func (f *LabelsFile) Precision(outcomes []CaseOutcome) (*LabelledPrecision, error) {
	causes, pages := setCauses(outcomes)
	sample, groups, err := drawSample(causes, f.Seed, f.Sizes)
	if err != nil {
		return nil, err
	}
	byID := map[string]CauseLabel{}
	for _, l := range f.Labels {
		byID[l.ID] = l
	}
	r := &LabelledPrecision{Seed: f.Seed, Unlabelled: []string{}, Models: []string{}, PromptSHA256s: []string{}}
	type key struct {
		engine, split string
		tier          schema.Tier
	}
	at := map[key]int{}
	perSite := make([]map[string]int, len(groups))
	for i, g := range groups {
		at[key{g.Engine, g.Split, g.Tier}] = i
		perSite[i] = map[string]int{}
		r.Groups = append(r.Groups, PrecisionGroup{Engine: g.Engine, Split: g.Split, Tier: g.Tier,
			Pages: pages[[2]string{g.Engine, g.Split}], Population: g.Population, Sample: g.Sample})
	}
	models, prompts := map[string]bool{}, map[string]bool{}
	changed, reviewed := 0, 0
	for _, d := range sample {
		i := at[key{d.Engine, d.Case.Split, d.Cause.Tier}]
		g := &r.Groups[i]
		perSite[i][d.Case.ID]++
		g.MostPerSite = max(g.MostPerSite, perSite[i][d.Case.ID])
		g.Sites = len(perSite[i])
		l := byID[d.id]
		if !l.done() || !l.shows(d.SetCause) {
			r.Unlabelled = append(r.Unlabelled, d.id+" "+d.Cause.ID)
			continue
		}
		g.Counts.add(l.Owner.Label)
		models[l.Model.Model], prompts[l.Model.PromptSHA256] = true, true
		if l.Round < f.Round {
			r.CarriedOver++
		} else {
			r.New++
		}
		if !l.Blind {
			reviewed++
			if l.Owner.Label != l.Model.Label {
				changed++
			}
		}
	}
	sort.Strings(r.Unlabelled)
	r.Models, r.PromptSHA256s = append(r.Models, sortedKeys(models)...), append(r.PromptSHA256s, sortedKeys(prompts)...)
	r.Changed = NewProportion(changed, reviewed)
	r.Agreement = f.agreement()
	if len(r.Unlabelled) > 0 {
		return r, nil
	}
	for i := range r.Groups {
		g := &r.Groups[i]
		if g.Tier != schema.TierReport || g.Sample == 0 || g.Pages == 0 {
			continue
		}
		p := g.Counts.Precision()
		g.Precision = &p
		perPage := func(k int) *float64 {
			v := round4(float64(g.Population) / float64(g.Pages) * float64(k) / float64(g.Sample))
			return &v
		}
		g.AcceptablePerPage, g.CapturePerPage = perPage(g.Counts.Acceptable), perPage(g.Counts.Capture)
	}
	return r, nil
}

// scoreLabels adds a labelled set's precision when its labels.json exists.
func scoreLabels(setDir string, outcomes []CaseOutcome) (*LabelledPrecision, error) {
	path := filepath.Join(setDir, LabelsFileName)
	f, err := loadLabelsIfAny(path)
	if f == nil || err != nil {
		return nil, err
	}
	p, err := f.Precision(outcomes)
	if err != nil {
		return nil, err
	}
	p.LabelsSHA256, err = fileSHA256(path)
	return p, err
}

// CopyLabels puts the labels a report was scored with next to it, so anyone
// can recount it.
func CopyLabels(setDir, out string) error {
	b, err := os.ReadFile(filepath.Join(setDir, LabelsFileName))
	if err != nil {
		return fmt.Errorf("bench: %w", err)
	}
	return os.WriteFile(filepath.Join(out, LabelsFileName), b, 0o644)
}

// precisionMarkdown is report.md's precision section.
func precisionMarkdown(b *strings.Builder, p *LabelledPrecision) {
	w := func(format string, a ...any) { fmt.Fprintf(b, format, a...) }
	w("\n### Precision on labelled causes\n\n")
	w("A random sample of the causes was labelled by a model, and the owner confirmed or changed every label. Precision is `bug` over `bug`, `acceptable` and `capture`; `unclear` is counted apart. The held-out half is the headline: triage work may look only at the development half. Pairs and halves are sampled at different rates, so there is no figure for them together. The intervals treat causes as independent, but causes of one page resemble each other, so the real uncertainty is somewhat larger.\n")
	if n := len(p.Unlabelled); n > 0 {
		w("\n**No precision: %d sampled causes have no final label.** The first: `%s`. `report.json` lists all of them.\n", n, p.Unlabelled[0])
	}
	w("\n| Half | Pair | Precision | Labelled | Sites (most from one) | bug | acceptable | capture | unclear |\n|---|---|---|---|---|---|---|---|---|\n")
	for _, split := range []string{SplitHeldOut, SplitDevelopment} {
		for _, g := range p.Groups {
			if g.Tier != schema.TierReport || g.Split != split {
				continue
			}
			precision := "none"
			if g.Precision != nil {
				precision = prop(*g.Precision)
			}
			w("| %s | %s | %s | %d of %d | %d (%d) | %d | %d | %d | %d |\n", split, g.Engine, precision, g.Sample, g.Population,
				g.Sites, g.MostPerSite, g.Counts.Bug, g.Counts.Acceptable, g.Counts.Capture, g.Counts.Unclear)
		}
	}
	w("\nEstimated false alarms per page: the Report causes per page, times the share of the sample with that label.\n\n| Half | Pair | Report causes per page | acceptable | capture |\n|---|---|---|---|---|\n")
	for _, split := range []string{SplitHeldOut, SplitDevelopment} {
		for _, g := range p.Groups {
			if g.Tier != schema.TierReport || g.Split != split || g.AcceptablePerPage == nil {
				continue
			}
			w("| %s | %s | %.2f | %.2f | %.2f |\n", split, g.Engine, perPage(g.Population, g.Pages), *g.AcceptablePerPage, *g.CapturePerPage)
		}
	}
	w("\n**Real bugs the Report tier leaves out**, from a sample of the Info causes on held-out pages:\n\n| Pair | Labelled | bug | acceptable | capture | unclear |\n|---|---|---|---|---|---|\n")
	for _, g := range p.Groups {
		if g.Tier != schema.TierReport {
			w("| %s | %d of %d | %d | %d | %d | %d |\n", g.Engine, g.Sample, g.Population, g.Counts.Bug, g.Counts.Acceptable, g.Counts.Capture, g.Counts.Unclear)
		}
	}
	w("\n**How far the labels can be trusted**\n\n")
	if a := p.Agreement; a != nil {
		w("- Cohen's kappa between the model and the owner, on %d causes the owner labelled without seeing the model's label: %s over the four categories, %s over `bug` against the rest.\n", a.N, kappa(a.Kappa), kappa(a.KappaBug))
	} else {
		w("- Agreement: not measured, the blind sample is not finished.\n")
	}
	w("- Outside that sample the owner saw the model's label and changed %s. This is not an agreement figure.\n", prop(p.Changed))
	w("- Labels carried over from an earlier report: %d; made for this one: %d.\n", p.CarriedOver, p.New)
	w("- Labelling model: %s. Prompt and guide SHA-256: `%s`.\n", strings.Join(p.Models, ", "), strings.Join(p.PromptSHA256s, "`, `"))
	w("- Sample seed: `%s`. `labels.json` SHA-256: `%s`.\n", p.Seed, p.LabelsSHA256)
	if p.Agreement != nil {
		w("\nThe blind sample, by the model's label (rows) and the owner's (columns):\n\n| |")
		for _, c := range LabelCategories {
			w(" %s |", c)
		}
		w("\n|---|---|---|---|---|\n")
		for _, m := range LabelCategories {
			w("| %s |", m)
			for _, o := range LabelCategories {
				w(" %d |", p.Agreement.Confusion[m][o])
			}
			w("\n")
		}
	}
}

func kappa(k *float64) string {
	if k == nil {
		return "undefined"
	}
	return fmt.Sprintf("%.2f", *k)
}
