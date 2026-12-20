package triage

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"sync"

	kbassets "github.com/GerMP21/Omnisnap/assets/kb"
	"github.com/GerMP21/Omnisnap/internal/layoutdiff"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

// Knowledge base (SPEC-triage.md, Task 52): expected, systematic engine
// differences. Each entry is data in assets/kb (texts, thresholds, the
// engines it was validated on) and names one matching rule in kbrules.go.
// Ported from lib/triage.mjs; moved to data by align-specs-with-code.

var formControls = map[string]bool{"input": true, "select": true, "textarea": true, "button": true}

// dominantType is the typography most of an element's text uses; on a tie,
// the one met first in document order (make-findings-deterministic).
func dominantType(n *layoutdiff.Node) (schema.LineHeight, float64, string, string, bool) {
	type count struct {
		lh     schema.LineHeight
		fs     float64
		ff, fw string
		weight int
	}
	counts := map[string]*count{}
	var order []*count // first appearance in the walk
	var visit func(x *layoutdiff.Node)
	visit = func(x *layoutdiff.Node) {
		if x.N.Text != nil && !bool(x.N.Hid) {
			t := x.N.Text
			key := fmt.Sprintf("%v|%v|%s|%s", t.LH, t.FS, t.FF, t.FW)
			c := counts[key]
			if c == nil {
				c = &count{lh: t.LH, fs: t.FS, ff: t.FF, fw: t.FW}
				counts[key] = c
				order = append(order, c)
			}
			w := t.LN
			if w == 0 {
				w = 1
			}
			c.weight += w
		}
		for _, k := range x.Kids {
			visit(k)
		}
	}
	visit(n)
	var best *count
	for _, c := range order {
		if best == nil || c.weight > best.weight {
			best = c
		}
	}
	if best == nil {
		return schema.LineHeight{}, 0, "", "", false
	}
	return best.lh, best.fs, best.ff, best.fw, true
}

// lineInfo delegates to layoutdiff (the calibration model shares it).
func lineInfo(n *layoutdiff.Node) (int, float64, bool) { return layoutdiff.LineInfo(n) }

// Match finds the knowledge-base entry that explains a cause, if any: the
// entries of assets/kb in their order, the first whose rule matches.
func Match(c layoutdiff.Cause, ctx Context) *KB {
	if c.Side != "A" || c.Other == nil {
		return nil
	}
	in := newKBInput(c, ctx)
	for _, e := range knowledgeBase() {
		vals, ok := e.rule.match(in, e.Params, e.state)
		if !ok {
			continue
		}
		return &KB{ID: e.ID, Expected: e.Expected, Title: e.Title,
			Explanation: e.explanation.render(vals), Fix: e.fix.render(vals)}
	}
	return nil
}

// kbEntry is one assets/kb/<id>.json file (SPEC-triage.md §1).
type kbEntry struct {
	ID          string             `json:"id"`
	Revision    int                `json:"revision"` // up when the rule, params or text change
	Order       int                `json:"order"`    // evaluation order; the first match wins
	Expected    bool               `json:"expected"`
	Title       string             `json:"title"`
	Rule        string             `json:"rule"`
	Params      map[string]float64 `json:"params"`
	Explanation string             `json:"explanation"`
	Fix         string             `json:"fix"`
	Fixture     string             `json:"fixture,omitempty"` // the planted page it is checked on
	ValidatedOn []struct {
		Engine  string `json:"engine"`
		Version string `json:"version"`
	} `json:"validatedOn,omitempty"` // informational: gates nothing

	rule             kbRule
	state            any
	explanation, fix kbTemplate
}

var (
	kbOnce    sync.Once
	kbEntries []*kbEntry
	kbErr     error
)

// knowledgeBase loads assets/kb once. The files are embedded, so an error is
// a build defect: TestKnowledgeBaseLoads catches it, and Match panics rather
// than silently explain nothing.
func knowledgeBase() []*kbEntry {
	kbOnce.Do(func() { kbEntries, kbErr = loadKB(kbassets.Files) })
	if kbErr != nil {
		panic(fmt.Sprintf("triage: knowledge base: %v", kbErr))
	}
	return kbEntries
}

// loadKB decodes every *.json in fsys strictly, checks each entry against
// its rule (known rule, exactly its params, only the placeholders it
// provides), and sorts by order.
func loadKB(fsys fs.FS) ([]*kbEntry, error) {
	names, err := fs.Glob(fsys, "*.json")
	if err != nil {
		return nil, err
	}
	var out []*kbEntry
	ids, orders := map[string]bool{}, map[int]bool{}
	for _, name := range names {
		b, err := fs.ReadFile(fsys, name)
		if err != nil {
			return nil, err
		}
		dec := json.NewDecoder(bytes.NewReader(b))
		dec.DisallowUnknownFields()
		var e kbEntry
		if err := dec.Decode(&e); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if e.ID == "" || e.Revision < 1 || e.Title == "" {
			return nil, fmt.Errorf("%s: id, revision (>= 1) and title are required", name)
		}
		if ids[e.ID] {
			return nil, fmt.Errorf("%s: duplicate id %s", name, e.ID)
		}
		if orders[e.Order] {
			return nil, fmt.Errorf("%s: duplicate order %d", name, e.Order)
		}
		ids[e.ID], orders[e.Order] = true, true
		r, ok := kbRules[e.Rule]
		if !ok {
			return nil, fmt.Errorf("%s: unknown rule %q", name, e.Rule)
		}
		e.rule = r
		for _, p := range r.params {
			if _, ok := e.Params[p]; !ok {
				return nil, fmt.Errorf("%s: rule %s needs param %q", name, e.Rule, p)
			}
		}
		for p := range e.Params { // order-free: validation; any unknown param fails the load
			if !slices.Contains(r.params, p) {
				return nil, fmt.Errorf("%s: rule %s has no param %q", name, e.Rule, p)
			}
		}
		if r.prepare != nil {
			if e.state, err = r.prepare(e.Params); err != nil {
				return nil, fmt.Errorf("%s: %w", name, err)
			}
		}
		if e.explanation, err = parseKBTemplate(e.Explanation, r.provides); err != nil {
			return nil, fmt.Errorf("%s: explanation: %w", name, err)
		}
		if e.fix, err = parseKBTemplate(e.Fix, r.provides); err != nil {
			return nil, fmt.Errorf("%s: fix: %w", name, err)
		}
		out = append(out, &e)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no entries")
	}
	slices.SortFunc(out, func(a, b *kbEntry) int { return a.Order - b.Order })
	return out, nil
}

// kbTemplate is an entry's text: literal parts and placeholders, `{name}` or
// `{name:verb}`, rendered with fmt's %verb (default v).
type kbTemplate []kbPart

type kbPart struct {
	lit, name, verb string
}

var (
	kbPlaceholder = regexp.MustCompile(`\{([A-Za-z]+)(?::([^{}]+))?\}`)
	kbVerbs       = map[string]bool{"v": true, "d": true, "g": true, "q": true, ".2f": true, "+.1f": true}
)

func parseKBTemplate(s string, provides []string) (kbTemplate, error) {
	var t kbTemplate
	last := 0
	for _, m := range kbPlaceholder.FindAllStringSubmatchIndex(s, -1) {
		lit := s[last:m[0]]
		if strings.ContainsAny(lit, "{}") {
			return nil, fmt.Errorf("stray brace in %q", lit)
		}
		name, verb := s[m[2]:m[3]], "v"
		if m[4] >= 0 {
			verb = s[m[4]:m[5]]
		}
		if !slices.Contains(provides, name) {
			return nil, fmt.Errorf("placeholder {%s}: the rule provides %v", name, provides)
		}
		if !kbVerbs[verb] {
			return nil, fmt.Errorf("placeholder {%s:%s}: unknown verb", name, verb)
		}
		t = append(t, kbPart{lit: lit}, kbPart{name: name, verb: verb})
		last = m[1]
	}
	if strings.ContainsAny(s[last:], "{}") {
		return nil, fmt.Errorf("stray brace in %q", s[last:])
	}
	return append(t, kbPart{lit: s[last:]}), nil
}

func (t kbTemplate) render(vals map[string]any) string {
	var b strings.Builder
	for _, p := range t {
		if p.name == "" {
			b.WriteString(p.lit)
			continue
		}
		fmt.Fprintf(&b, "%"+p.verb, vals[p.name])
	}
	return b.String()
}

func contains(ss []string, s string) bool {
	for _, v := range ss {
		if v == s {
			return true
		}
	}
	return false
}

func hasPrefixAny(ss []string, prefixes ...string) bool {
	for _, s := range ss {
		for _, p := range prefixes {
			if strings.HasPrefix(s, p) {
				return true
			}
		}
	}
	return false
}
