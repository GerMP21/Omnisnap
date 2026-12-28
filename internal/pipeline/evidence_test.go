package pipeline

import (
	"encoding/json"
	"image"
	_ "image/png"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/GerMP21/Omnisnap/internal/schema/schematest"
	"github.com/GerMP21/Omnisnap/internal/triage/evidence"
)

// settle-public-surface-questions group 6 (backlog B7 row 2): each cause in
// findings.json carries its perception and ink evidence where the pipeline
// computes them, and the file has a published schema, findings/1.json.

// withImages is benchPair plus the two compared runs' screenshots, which the
// ink comparison needs.
func withImages(t *testing.T, slug string) Inputs {
	t.Helper()
	in := benchPair(t, slug)
	load := func(engine, run string) Evidence {
		f, err := os.Open(filepath.Join("../../testdata/golden/planted", slug, engine+"-"+run+".png"))
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = f.Close() }()
		img, _, err := image.Decode(f)
		if err != nil {
			t.Fatal(err)
		}
		return Evidence{Image: img}
	}
	in.EvidenceA = func(run string) Evidence { return load("chrome", run) }
	in.EvidenceB = func(run string) Evidence { return load("firefox", run) }
	return in
}

// findingsOf runs the pair and returns its causes in the findings form.
func findingsOf(t *testing.T, slug string) []FindingsCause {
	t.Helper()
	p := Run(withImages(t, slug))
	return CausesWithRefs(p.Causes, p.CauseRefs)
}

func TestLayoutCauseCarriesPerceptionAndInk(t *testing.T) {
	causes := findingsOf(t, "01-card-width")
	i := slices.IndexFunc(causes, func(c FindingsCause) bool { return c.Selector == "div#target" })
	if i < 0 {
		t.Fatalf("no cause on div#target in %d causes", len(causes))
	}
	c := causes[i]
	if c.Perception == nil || len(c.Perception.Events) == 0 {
		t.Errorf("div#target perception %+v; want at least one event", c.Perception)
	}
	if c.Ink == nil || c.Ink.Ink == 0 {
		t.Errorf("div#target ink %+v; want the comparison of both crops", c.Ink)
	} else if c.Ink.Observable != (c.Ink.Agreement < c.Ink.Floor) {
		t.Errorf("ink %+v: observable must be agreement < floor", c.Ink)
	}
}

// A cause whose element has a box in only one screenshot has nothing to
// compare ink with: the field is absent, not zero.
func TestCauseWithoutBothBoxesHasNoInk(t *testing.T) {
	causes := findingsOf(t, "04-missing")
	found := false
	for _, c := range causes {
		if c.Boxes.Baseline != nil && c.Boxes.Engine != nil {
			continue
		}
		found = true
		if c.Ink != nil {
			t.Errorf("%s (a box on one side only) has ink %+v", c.Selector, c.Ink)
		}
		b, err := json.Marshal(c)
		if err != nil {
			t.Fatal(err)
		}
		var top map[string]json.RawMessage
		if err := json.Unmarshal(b, &top); err != nil {
			t.Fatal(err)
		}
		if _, ok := top["ink"]; ok { // evidence.ink is summary/1.json's scalar, not this
			t.Errorf("%s: json has an ink field: %s", c.Selector, b)
		}
	}
	if !found {
		t.Fatal("04-missing has no cause with a box on one side only")
	}
}

// Every valid fixture decodes into FindingsFile and encodes back to the same
// JSON, and validates: the Go types and the schema describe the same file.
func TestFindingsFixturesRoundTrip(t *testing.T) {
	files, _ := filepath.Glob("../../testdata/schema/findings/valid/*.json")
	if len(files) == 0 {
		t.Fatal("no findings fixtures")
	}
	for _, f := range files {
		t.Run(filepath.Base(f), func(t *testing.T) {
			in, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			schematest.Validate(t, "findings", in)
			var ff FindingsFile
			if err := json.Unmarshal(in, &ff); err != nil {
				t.Fatal(err)
			}
			out, err := json.Marshal(ff)
			if err != nil {
				t.Fatal(err)
			}
			var a, b any
			_ = json.Unmarshal(in, &a)
			_ = json.Unmarshal(out, &b)
			if !reflect.DeepEqual(a, b) {
				t.Errorf("round trip changed the file:\n in: %s\nout: %s", in, out)
			}
		})
	}
}

// The other way: every JSON field of the Go types is in the schema, and every
// property the schema defines for them is a Go field.
func TestFindingsSchemaNamesEveryGoField(t *testing.T) {
	raw, err := os.ReadFile("../../schema/findings.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Properties map[string]any `json:"properties"`
		Defs       map[string]struct {
			Properties map[string]any `json:"properties"`
		} `json:"$defs"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	perceptionEvent := doc.Defs["perception"].Properties["events"].(map[string]any)["items"].(map[string]any)["properties"].(map[string]any)
	for _, tc := range []struct {
		name   string
		typ    reflect.Type
		schema map[string]any
	}{
		{"FindingsFile", reflect.TypeOf(FindingsFile{}), doc.Properties},
		{"FindingsPair", reflect.TypeOf(FindingsPair{}), doc.Defs["pair"].Properties},
		{"FindingsCause (its own fields)", reflect.TypeOf(FindingsCause{}), doc.Defs["cause"].Properties},
		{"FindingsInk", reflect.TypeOf(FindingsInk{}), doc.Defs["ink"].Properties},
		{"evidence.Perception", reflect.TypeOf(evidence.Perception{}), doc.Defs["perception"].Properties},
		{"evidence.Event", reflect.TypeOf(evidence.Event{}), perceptionEvent},
	} {
		var goFields []string
		for i := range tc.typ.NumField() {
			f := tc.typ.Field(i)
			if f.Anonymous {
				continue // the embedded schema.Cause: summary/1.json's cause
			}
			name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
			goFields = append(goFields, name)
		}
		var props []string
		for p := range tc.schema {
			props = append(props, p)
		}
		slices.Sort(goFields)
		slices.Sort(props)
		if !slices.Equal(goFields, props) {
			t.Errorf("%s: Go fields %v, schema properties %v", tc.name, goFields, props)
		}
	}
}
