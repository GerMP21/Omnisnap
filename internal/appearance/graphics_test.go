package appearance

import (
	"image"
	"image/color"
	"image/draw"
	"testing"

	"github.com/GerMP21/Omnisnap/internal/layoutdiff"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

// withBlock draws r over a copy of img in c.
func withBlock(img *image.RGBA, r image.Rectangle, c color.Color) *image.RGBA {
	out := image.NewRGBA(img.Bounds())
	draw.Draw(out, out.Bounds(), img, image.Point{}, draw.Src)
	draw.Draw(out, r, &image.Uniform{c}, image.Point{}, draw.Src)
	return out
}

// Text over a background image is painted out: two crops that differ only
// inside the hole compare as the same background.
func TestSimilarityWithHolesIgnoresTheHole(t *testing.T) {
	bg := noise(120, 80, 7)
	text := image.Rect(20, 30, 90, 50)
	a := withBlock(bg, text, color.Black)
	b := withBlock(bg, text, color.White)
	box := [4]float64{0, 0, 120, 80}
	if s, ok := Similarity(a, b, box, box); !ok || s >= ssimThreshold {
		t.Fatalf("without holes: SSIM %.3f (%v); want the text to read as a difference, or the test proves nothing", s, ok)
	}
	hole := [][4]float64{{20, 30, 70, 20}}
	if s, ok := SimilarityWithHoles(a, b, box, box, hole, hole); !ok || s < ssimThreshold {
		t.Errorf("with the text painted out: SSIM %.3f (%v), want >= %.2f", s, ok, ssimThreshold)
	}
	// A hole on one side only is painted out of both crops.
	if s, ok := SimilarityWithHoles(a, b, box, box, hole, nil); !ok || s < ssimThreshold {
		t.Errorf("hole from side A only: SSIM %.3f (%v)", s, ok)
	}
}

// Different background bitmaps stay different with holes elsewhere.
func TestSimilarityWithHolesSeesADifferentBackground(t *testing.T) {
	a, b := noise(120, 80, 7), noise(120, 80, 8)
	box := [4]float64{0, 0, 120, 80}
	if s, ok := SimilarityWithHoles(a, b, box, box, [][4]float64{{20, 30, 70, 20}}, nil); !ok || s >= ssimThreshold {
		t.Errorf("different backgrounds: SSIM %.3f (%v), want < %.2f", s, ok, ssimThreshold)
	}
}

// pairOf builds two one-element trees (body > div) and their match.
func pairOf(divA, divB schema.Node) (*layoutdiff.Tree, *layoutdiff.Tree, *layoutdiff.Match) {
	mk := func(div schema.Node) *schema.Capture {
		return &schema.Capture{Root: schema.Node{T: "body", B: [4]float64{0, 0, 120, 80}, D: "block", K: []schema.Node{div}}}
	}
	A, B := layoutdiff.Prep(mk(divA), "chrome"), layoutdiff.Prep(mk(divB), "firefox")
	m := &layoutdiff.Match{PairOf: map[int]*layoutdiff.Node{}, RevPair: map[int]*layoutdiff.Node{}}
	for i := range A.All {
		m.PairOf[A.All[i].UID], m.RevPair[B.All[i].UID] = B.All[i], A.All[i]
	}
	return A, B, m
}

func TestDetectBackgroundImages(t *testing.T) {
	a, b := noise(120, 80, 7), noise(120, 80, 8)
	box := [4]float64{10, 10, 100, 60}
	detect := func(n schema.Node) []Graphic {
		A, B, m := pairOf(n, n)
		return Detect(A, B, m, map[int]layoutdiff.Delta{}, nil, nil, a, b)
	}
	// A div whose pixels differ but that has no bg mark and no graphics tag
	// is never compared: captures from before the mark behave as before.
	if gs := detect(schema.Node{T: "div", B: box, D: "block"}); len(gs) != 0 {
		t.Errorf("a plain div was compared: %+v", gs)
	}
	gs := detect(schema.Node{T: "div", Bg: true, B: box, D: "block"})
	if len(gs) != 1 || gs[0].Node.N.T != "div" {
		t.Fatalf("a bg div with a different background: %+v", gs)
	}
	// The same background with text drawn differently over it, in a child
	// and in the div's own line: no cause.
	same := noise(120, 80, 7)
	ta := withBlock(withBlock(same, image.Rect(20, 20, 100, 36), color.Black), image.Rect(20, 44, 100, 60), color.Black)
	tb := withBlock(withBlock(same, image.Rect(20, 20, 100, 36), color.White), image.Rect(20, 44, 100, 60), color.White)
	div := schema.Node{T: "div", Bg: true, B: box, D: "block",
		Text: &schema.Text{TX: "Hero", LN: 1, LT: []float64{20}, LH: schema.LineHeight{PX: 16}, FS: 14},
		K:    []schema.Node{{T: "p", B: [4]float64{20, 44, 80, 16}, D: "block", Text: &schema.Text{TX: "Over the image"}}}}
	A, B, m := pairOf(div, div)
	if gs := Detect(A, B, m, map[int]layoutdiff.Delta{}, nil, nil, ta, tb); len(gs) != 0 {
		t.Errorf("text over the same background was reported: %+v (holes %v)", gs, Holes(A.All[1]))
	}
}

func TestHoles(t *testing.T) {
	div := schema.Node{T: "div", Bg: true, B: [4]float64{0, 0, 200, 100}, D: "block",
		Text: &schema.Text{TX: "x", LT: []float64{4, 24}, LH: schema.LineHeight{Normal: true}, FS: 16},
		K: []schema.Node{
			{T: "img", B: [4]float64{0, 50, 40, 40}, D: "inline", K: []schema.Node{{T: "span", B: [4]float64{1, 51, 5, 5}, D: "inline", Text: &schema.Text{TX: "inner"}}}},
			{T: "span", B: [4]float64{50, 50, 30, 20}, D: "inline", Text: &schema.Text{TX: "label"}},
			{T: "span", B: [4]float64{90, 50, 30, 20}, D: "inline", Hid: true, Text: &schema.Text{TX: "hidden"}},
			{T: "div", B: [4]float64{130, 50, 60, 40}, D: "block"},
		}}
	A, _, _ := pairOf(div, div)
	got := Holes(A.All[1])
	want := [][4]float64{{0, 4, 200, 20}, {0, 24, 200, 20}, {0, 50, 40, 40}, {50, 50, 30, 20}}
	if len(got) != len(want) {
		t.Fatalf("holes %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("hole %d: %v, want %v", i, got[i], want[i])
		}
	}
}
