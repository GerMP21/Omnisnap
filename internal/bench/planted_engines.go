package bench

import (
	"fmt"
	"path"
	"sort"

	"github.com/GerMP21/Omnisnap/internal/groundtruth"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

// The planted-engines set (change expand-planted-suite): every bug template
// planted in Gecko, WebKit and Blink, its control, and the expected
// differences, split into a development and a held-out half by template id.

// EnginesSetPath is where `omnisnap-lab planted gen` writes the set.
const EnginesSetPath = "bench/sets/planted-engines/set.json"

var classFamily = map[string]schema.Family{
	groundtruth.ClassGecko:  schema.FamilyGecko,
	groundtruth.ClassWebKit: schema.FamilyWebKit,
	groundtruth.ClassBlink:  schema.FamilyBlink,
}

// EnginesSet builds the set from the templates, with one case per generated
// page, in the generator's order.
func EnginesSet(ts []groundtruth.Template) (*Set, error) {
	s := &Set{
		Name: "planted-engines", Version: "1", Source: "planted",
		Description: "Synthetic pages planted in every engine family: each bug template once in Gecko, WebKit and Blink, and once as a control, plus pages with acceptable engine differences. Templates are split into a development and a held-out half by a hash of their id. Generated from testdata/planted-engines/templates by `omnisnap-lab planted gen`.",
		Pages:       path.Join(groundtruth.EnginesDir, "pages"),
	}
	for _, p := range groundtruth.EnginePages(ts) {
		t := p.Template
		split := SplitDevelopment
		if groundtruth.HeldOut(t.ID) {
			split = SplitHeldOut
		}
		c := Case{ID: p.ID, Page: p.ID + ".html", Category: t.Category, Split: split,
			Provenance: Provenance{Source: "planted", Origin: OriginProject,
				Ref: path.Join(groundtruth.EnginesDir, "templates", t.ID+".html")}}
		switch {
		case t.Kind == groundtruth.TemplateExpected:
			c.Kind = KindExpectedDifference
		case t.Kind == groundtruth.TemplateControl || p.Class == "":
			c.Kind = KindControl
		default:
			budget := t.Budget
			c.Kind, c.Engine, c.Budget, c.Intent = KindBug, classFamily[p.Class], &budget, t.Intent
			for _, id := range t.Expect {
				c.Expect = append(c.Expect, "#"+id)
			}
		}
		s.Cases = append(s.Cases, c)
	}
	if err := s.Validate(); err != nil {
		return nil, err
	}
	return s, nil
}

// EnginesCounts summarises a set for the generator's output: cases by kind,
// bug templates by category, and templates by half.
func EnginesCounts(ts []groundtruth.Template) string {
	kinds := map[string]int{}
	cats := map[string]int{}
	halves := map[string]int{}
	for _, t := range ts {
		kinds[t.Kind]++
		if t.Kind == groundtruth.TemplateBug {
			cats[t.Category]++
		}
		h := SplitDevelopment
		if groundtruth.HeldOut(t.ID) {
			h = SplitHeldOut
		}
		halves[h]++
	}
	pages := len(groundtruth.EnginePages(ts))
	out := fmt.Sprintf("%d templates (%d bug, %d control, %d expected-difference), %d pages, %d bug pages\n",
		len(ts), kinds[groundtruth.TemplateBug], kinds[groundtruth.TemplateControl], kinds[groundtruth.TemplateExpected],
		pages, 3*kinds[groundtruth.TemplateBug])
	keys := make([]string, 0, len(cats))
	for k := range cats {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out += "bug templates by category:"
	for _, k := range keys {
		out += fmt.Sprintf(" %s %d,", k, cats[k])
	}
	out = out[:len(out)-1] + "\n"
	var missing []string
	for _, k := range groundtruth.TemplateCategories {
		if cats[k] == 0 {
			missing = append(missing, k)
		}
	}
	if len(missing) > 0 {
		out += fmt.Sprintf("categories without a template: %v\n", missing)
	}
	out += fmt.Sprintf("templates by half: development %d, held-out %d\n", halves[SplitDevelopment], halves[SplitHeldOut])
	return out
}

// EnginesFiles is everything `omnisnap-lab planted gen` writes, by path
// relative to the repository root: every page and the set manifest.
func EnginesFiles(ts []groundtruth.Template) (map[string][]byte, error) {
	s, err := EnginesSet(ts)
	if err != nil {
		return nil, err
	}
	b, err := Marshal(s)
	if err != nil {
		return nil, err
	}
	files := map[string][]byte{EnginesSetPath: b}
	for _, p := range groundtruth.EnginePages(ts) {
		files[path.Join(s.Pages, p.ID+".html")] = p.Render()
	}
	return files, nil
}
