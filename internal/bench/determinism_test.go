package bench

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/GerMP21/Omnisnap/internal/schema"
)

// carouselCapture is a carousel of five slides side by side, each slide
// holding two panels; withSecond false leaves out every slide's second panel,
// as an engine that does not render it would.
func carouselCapture(engine string, withSecond bool) schema.Capture {
	box := func(t, id, c string, x, y, w, h float64, kids ...schema.Node) schema.Node {
		return schema.Node{T: t, ID: id, C: c, B: [4]float64{x, y, w, h}, D: "block", K: kids}
	}
	var slides []schema.Node
	for i := 1; i <= 5; i++ {
		x := float64(i-1) * 240
		panels := []schema.Node{box("div", "", "slide-inner", x, 100, 220, 60)}
		if withSecond {
			panels = append(panels, box("div", "", "slide-inner", x, 170, 220, 60))
		}
		s := box("div", fmt.Sprintf("slides-item-%d", i), "slide", x, 100, 220, 140, panels...)
		slides = append(slides, s)
	}
	root := box("html", "", "", 0, 0, 1280, 800, box("body", "", "", 0, 0, 1280, 800, box("section", "carousel", "carousel", 0, 100, 1280, 140, slides...)))
	return schema.Capture{Meta: schema.Meta{URL: "http://127.0.0.1/carousel.html", VW: 1280, VH: 800, CW: 1280, DPR: 1, DocW: 1280, DocH: 800, Engine: engine}, Root: root}
}

func TestATiedCarouselGivesTheSameFindingsOnEveryRun(t *testing.T) {
	dir := t.TempDir()
	for _, run := range []string{"a", "b"} {
		writeJSON(t, filepath.Join(dir, "chrome-"+run+".json"), carouselCapture("chrome", true))
		writeJSON(t, filepath.Join(dir, "firefox-"+run+".json"), carouselCapture("firefox", false))
	}
	caps, err := PageCaptures(dir)
	if err != nil {
		t.Fatal(err)
	}
	first := ""
	for run := 0; run < 50; run++ {
		_, fp := Compare(dir, dir, "carousel", "chrome", "firefox", caps["chrome"][0], caps["chrome"][1], caps["firefox"][0], caps["firefox"][1], caps)
		b, err := json.Marshal(fp.Causes)
		if err != nil {
			t.Fatal(err)
		}
		if run == 0 {
			first = string(b)
			if len(fp.Causes) == 0 {
				t.Fatal("the carousel gave no cause")
			}
			continue
		}
		if string(b) != first {
			t.Fatalf("run %d gave other causes:\n%s\nwant\n%s", run, b, first)
		}
	}
	if os.Getenv("OMNISNAP_SHOW") != "" {
		t.Log(first)
	}
}
