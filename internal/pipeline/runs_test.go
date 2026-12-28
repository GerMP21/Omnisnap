package pipeline

import (
	"image"
	"image/color"
	"slices"
	"testing"

	"github.com/GerMP21/Omnisnap/internal/schema"
)

// Backlog B55: the second run is compared when its page state matches better,
// and the pictures must then be the second run's.

// shiftedRun is a page with one image whose top is at y, and its screenshot.
func shiftedRun(y int) (*schema.Capture, image.Image) {
	h := y + 400
	c := &schema.Capture{
		Meta: schema.Meta{VW: 1280, VH: 800, DocW: 1280, DocH: h, Nodes: 2, Shot: schema.Shot{W: 1280, H: h}},
		Root: schema.Node{T: "html", D: "block", B: [4]float64{0, 0, 1280, float64(h)}, K: []schema.Node{
			{T: "img", D: "block", B: [4]float64{100, float64(y), 200, 100}},
		}},
	}
	img := image.NewRGBA(image.Rect(0, 0, 1280, h))
	for py := range h {
		for px := range 1280 {
			img.Set(px, py, color.White)
		}
	}
	for py := range 100 {
		for px := range 200 {
			if (px/10+py/10)%2 == 0 {
				img.Set(100+px, y+py, color.RGBA{B: 160, A: 255})
			}
		}
	}
	return c, img
}

// secondRunPair is Chrome at 324 px in both runs, and Firefox at 300 px in run
// a and 324 px in run b.
func secondRunPair() (Inputs, map[string]image.Image) {
	shortC, shortI := shiftedRun(300)
	tallC, tallI := shiftedRun(324)
	images := map[string]image.Image{"a": shortI, "b": tallI}
	return Inputs{
		SlugBase: "p@firefox", BaselineEngine: "chrome", Engine: "firefox",
		A: tallC, A2: tallC, B: shortC, B2: tallC,
		EvidenceA: func(string) Evidence { return Evidence{Image: tallI} },
		EvidenceB: func(run string) Evidence { return Evidence{Image: images[run]} },
	}, images
}

func appearanceCauses(p Pair) int {
	n := 0
	for _, c := range p.Causes {
		if slices.Contains(c.Kinds, "appearance") {
			n++
		}
	}
	return n
}

func TestPicturesComeFromTheComparedRun(t *testing.T) {
	in, images := secondRunPair()
	p := Run(in)
	if p.RunA != "a" || p.RunB != "b" {
		t.Fatalf("compared runs %q and %q; want a and b", p.RunA, p.RunB)
	}
	if n := appearanceCauses(p); n != 0 {
		t.Errorf("%d appearance causes on an image that is the same in both engines", n)
	}
	// The same comparison with the first run's picture reports the image: the
	// fixture does tell the two pictures apart.
	in.EvidenceB = func(string) Evidence { return Evidence{Image: images["a"]} }
	if n := appearanceCauses(Run(in)); n != 1 {
		t.Errorf("%d appearance causes with the wrong picture; want 1", n)
	}
}

// Without the chosen run's picture there is no picture evidence, and the other
// run's is not used in its place.
func TestAMissingPictureIsNotReplaced(t *testing.T) {
	in, _ := secondRunPair()
	asked := []string{}
	in.EvidenceB = func(run string) Evidence { asked = append(asked, run); return Evidence{} }
	if n := appearanceCauses(Run(in)); n != 0 {
		t.Errorf("%d appearance causes without a picture", n)
	}
	if !slices.Equal(asked, []string{"b"}) {
		t.Errorf("asked for runs %v; want only b", asked)
	}
}
