package appearance

import (
	"image"
	"image/color"
	"image/draw"
	"testing"

	"github.com/GerMP21/Omnisnap/internal/layoutdiff"
)

// without returns a copy of img with no picture in r, as a joined screenshot
// has past the window's right edge and below the last screen.
func without(img image.Image, r image.Rectangle) *image.RGBA {
	out := image.NewRGBA(img.Bounds())
	draw.Draw(out, out.Bounds(), img, img.Bounds().Min, draw.Src)
	draw.Draw(out, r, image.Transparent, image.Point{}, draw.Src)
	return out
}

// Every reader of pixels leaves an element alone when either picture lacks a
// part of it, and judges its neighbours as before.
func TestElementsWithoutACompletePictureAreNotJudged(t *testing.T) {
	const w, h = 200, 200
	a := noise(w, h, 1)
	b := noise(w, h, 2)
	for name, r := range map[string]image.Rectangle{
		"right": image.Rect(150, 0, w, h), "bottom": image.Rect(0, 150, w, h),
	} {
		cut := without(b, r)
		// Into the missing strip, wholly in it, and clear of it.
		partly, inside := [4]float64{100, 100, 80, 80}, [4]float64{155, 155, 40, 40}
		clear := [4]float64{10, 10, 100, 100}
		for _, box := range [][4]float64{partly, inside} {
			for side, p := range map[string][2]image.Image{"A": {cut, a}, "B": {a, cut}} {
				if _, ok := InkEvidence(p[0], p[1], box, box); ok {
					t.Errorf("%s, side %s, %v: ink evidence without a picture", name, side, box)
				}
				if _, ok := Similarity(p[0], p[1], box, box); ok {
					t.Errorf("%s, side %s, %v: similarity without a picture", name, side, box)
				}
				if _, _, _, ok := bestHeight(p[0], p[1], box, box); ok {
					t.Errorf("%s, side %s, %v: displacement without a picture", name, side, box)
				}
			}
		}
		wantInk, _ := InkEvidence(a, b, clear, clear)
		if got, ok := InkEvidence(a, cut, clear, clear); !ok || got != wantInk {
			t.Errorf("%s: ink of a photographed box = %v, %v; want %v", name, got, ok, wantInk)
		}
		want, _ := Similarity(a, b, clear, clear)
		if got, ok := Similarity(a, cut, clear, clear); !ok || got != want {
			t.Errorf("%s: similarity of a photographed box = %v, %v; want %v", name, got, ok, want)
		}
	}
}

// Transparent pixels read as black, so a white box would look recoloured.
func TestAMissingPictureIsNotARecolouring(t *testing.T) {
	light := fill(60, 60, color.White, color.Gray{200}, 10, 10, 50, 50)
	dark := fill(60, 60, color.White, color.Black, 10, 10, 50, 50)
	box := [4]float64{10, 10, 40, 40}
	if !Recolored(light, dark, box, box) {
		t.Fatal("the opaque pair is not recoloured: the test proves nothing")
	}
	if Recolored(light, without(light, image.Rect(30, 0, 60, 60)), box, box) {
		t.Error("recoloured without a picture")
	}
}

// The search for a displaced drawing does not read past the last screen.
func TestDisplacedStopsAtTheLastScreen(t *testing.T) {
	A, B, imgA, imgB := displacedPage(0, 0)
	m := layoutdiff.MatchTrees(A, B)
	b := imgA.Bounds()
	for _, n := range A.All {
		if m.PairOf[n.UID] == nil || !Graphics[n.N.T] {
			continue
		}
		box := n.N.B
		last := int(box[1]+box[3]) + 1
		at, corr, _, ok := bestHeight(without(imgA, image.Rect(0, last, b.Max.X, b.Max.Y)), imgB, box, box)
		if !ok || at != 0 || corr < 0.99 {
			t.Errorf("found at %d (correlation %.2f, %v); want in place", at, corr, ok)
		}
	}
}
