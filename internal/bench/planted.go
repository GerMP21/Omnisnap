package bench

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/GerMP21/Omnisnap/internal/groundtruth"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

// PlantedDir is the planted suite, relative to the repository root.
const PlantedDir = "testdata/planted"

// plantedCategories names each planted bug's category (from the page names;
// SPEC-ground-truth.md § 1 lists the bugs). A planted page missing here is an
// error, so a new page cannot enter the set without one.
var plantedCategories = map[string]string{
	"01-card-width":         "sizing",
	"02-heading-wrap":       "wrapping",
	"03-overflow":           "overflow",
	"04-missing":            "visibility",
	"05-padding":            "spacing",
	"06-order":              "order",
	"07-font":               "typography",
	"11-clip":               "overflow",
	"12-gap":                "spacing",
	"13-image":              "images",
	"16-card-cta-align":     "alignment",
	"17-grid-column":        "grid",
	"18-toolbar-align":      "alignment",
	"19-list-rhythm":        "spacing",
	"20-equal-height-tiles": "sizing",
	"21-badge-overlap":      "positioning",
	"22-ellipsis":           "typography",
	"23-line-clamp":         "typography",
	"24-aspect-ratio":       "images",
	"25-nav-wrap":           "wrapping",
	"26-code-scroll":        "overflow",
	"27-hidden-notice":      "visibility",
	"28-table-layout":       "table",
	"29-flex-min-width":     "flex",
}

// PlantedSet turns the planted suite's expectations into the planted
// benchmark set. Planted pages are bugs in Gecko (the suite plants every bug
// in Firefox), controls stay controls, and the knowledge-base fixtures and
// the native form-control page are expected differences: real engine
// differences that must not reach the Report tier.
func PlantedSet(pages []groundtruth.Page) (*Set, error) {
	s := &Set{
		Name:    "planted",
		Version: "1",
		Source:  "planted",
		Description: "The planted suite: synthetic pages whose bugs are planted in Firefox " +
			"by a .ff rule, with controls and knowledge-base fixtures. Generated from " +
			PlantedDir + "/expectations.json by `omnisnap-lab bench planted-set`.",
		Pages: PlantedDir,
	}
	ref := PlantedDir + "/expectations.json"
	for _, p := range pages {
		c := Case{
			ID:         p.Slug,
			Page:       p.Slug + ".html",
			Budget:     p.MaxFindings,
			Provenance: Provenance{Source: "planted", Origin: OriginProject, Ref: ref},
		}
		switch p.Kind {
		case groundtruth.KindPlanted:
			cat, ok := plantedCategories[p.Slug]
			if !ok {
				return nil, fmt.Errorf("bench: planted page %s has no category", p.Slug)
			}
			c.Kind, c.Engine, c.Category, c.Intent = KindBug, schema.FamilyGecko, cat, p.Intent
			for _, g := range p.Expect {
				for _, id := range g.AnyOf {
					c.Expect = append(c.Expect, "#"+id)
				}
			}
			if len(p.Expect) != 1 {
				return nil, fmt.Errorf("bench: planted page %s has %d expect groups; a case has one", p.Slug, len(p.Expect))
			}
		case groundtruth.KindControl:
			c.Kind = KindControl
		case groundtruth.KindKB:
			c.Kind, c.Category = KindExpectedDifference, "knowledge-base"
			c.Provenance.Ref = ref + " (" + p.KB + ")"
		case groundtruth.KindNative:
			c.Kind, c.Category = KindExpectedDifference, "native-controls"
		default:
			return nil, fmt.Errorf("bench: planted page %s: unknown kind %q", p.Slug, p.Kind)
		}
		s.Cases = append(s.Cases, c)
	}
	if err := s.Validate(); err != nil {
		return nil, fmt.Errorf("bench: planted set: %w", err)
	}
	return s, nil
}

// Marshal writes a manifest in its committed form: two-space indents, a final
// newline, no HTML escaping, fields in struct order.
func Marshal(s *Set) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(s); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
