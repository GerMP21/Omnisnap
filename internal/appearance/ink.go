// Package appearance measures what geometry cannot see (SPEC-appearance-diff.md):
// crops each element at its own position in each engine's screenshot
// (piecewise registration through the matched DOM boxes), compares INK MASKS
// instead of pixel intensities, and detects graphics drawn differently with
// SSIM.
package appearance

import (
	"image"
	"image/color"
	"math"
)

// maxPixels: larger crops are sampled every second pixel (the spike's cap).
const maxPixels = 400000

// luma is the perceptual luminance of a pixel. Each product is rounded on its
// own (the explicit float64 conversions): Go may otherwise fuse x*y+z into one
// FMA instruction (it does on arm64, so on Apple Silicon), and the unrounded
// sums moved pixels across the mask's thresholds (ink 18109 instead of the
// spike's 18082). JavaScript, which the spike ran, never fuses.
// Source: https://go.dev/ref/spec#Floating_point_operators
func luma(c color.Color) float64 {
	r, g, b, _ := c.RGBA()
	return float64(0.299*float64(r>>8)) + float64(0.587*float64(g>>8)) + float64(0.114*float64(b>>8))
}

// photographed reports whether img has a picture of the whole box. A joined
// screenshot is transparent where no screen was taken: a strip along its right
// edge, its bottom edge or both (drivers.Stitch). A box that reaches into one
// has its bottom right corner in it. What lies past the image itself is each
// reader's own business.
func photographed(img image.Image, box [4]float64) bool {
	b := img.Bounds()
	x := min(int(math.Round(box[0]+box[2])), b.Max.X) - 1
	y := min(int(math.Round(box[1]+box[3])), b.Max.Y) - 1
	if !(image.Point{X: x, Y: y}).In(b) {
		return true // not in the image at all
	}
	_, _, _, a := img.At(x, y).RGBA()
	return a != 0
}

// crop is a registered crop: luminance samples and whether each lies inside
// the screenshot.
type crop struct {
	lum    []float64
	inside []bool
	w, h   int
	step   int
}

// cropOf samples box at step over a w x h extent (in samples), so two boxes
// of different sizes can be compared pixel for pixel. The extent is the union
// of both boxes, the spike's definition: each side is sampled from its own
// origin, so the strip beyond a narrower box still counts on both sides.
// Rows and columns outside the image are marked not inside.
func cropOf(img image.Image, box [4]float64, w, h, step int) crop {
	if step < 1 {
		step = 1
	}
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	c := crop{lum: make([]float64, w*h), inside: make([]bool, w*h), w: w, h: h, step: step}
	b := img.Bounds()
	for r := range h {
		y := int(math.Round(box[1])) + r*step
		for col := range w {
			x := int(math.Round(box[0])) + col*step
			i := r*w + col
			if x < b.Min.X || y < b.Min.Y || x >= b.Max.X || y >= b.Max.Y {
				continue
			}
			c.lum[i] = luma(img.At(x, y))
			c.inside[i] = true
		}
	}
	return c
}

// backgroundLuma is the histogram mode (4-level bins) of the pixels marked
// in use, so a border or an edge line cannot win the vote.
func backgroundLuma(lum []float64, use []bool) float64 {
	var hist [64]int
	for i, v := range lum {
		if !use[i] {
			continue
		}
		hist[min(int(v)>>2, 63)]++
	}
	mode := 63
	for k := range hist {
		if hist[k] > hist[mode] {
			mode = k
		}
	}
	return float64(mode*4 + 2)
}

// mask is where something is drawn: pixels that differ from the crop's
// background by more than 32 luma. The background is the histogram mode
// (4-level bins), so a border or an edge line cannot win the vote.
func (c crop) mask() (m []bool, ink int) {
	bg := backgroundLuma(c.lum, c.inside)
	m = make([]bool, len(c.lum))
	for i, v := range c.lum {
		if c.inside[i] && math.Abs(v-bg) > 32 {
			m[i] = true
			ink++
		}
	}
	return m, ink
}

// dilate expands the mask by one pixel in eight directions.
func dilate(m []bool, w, h int) []bool {
	out := make([]bool, len(m))
	for r := range h {
		for c := range w {
			if !m[r*w+c] {
				continue
			}
			for dr := -1; dr <= 1; dr++ {
				for dc := -1; dc <= 1; dc++ {
					rr, cc := r+dr, c+dc
					if rr >= 0 && cc >= 0 && rr < h && cc < w {
						out[rr*w+cc] = true
					}
				}
			}
		}
	}
	return out
}

// Ink is one element's ink evidence.
type Ink struct {
	Agreement  float64 // 0..1: how much of the two inks coincide
	Ink        int     // ink pixels in both crops
	Floor      float64 // the page's noise floor
	Observable bool    // agreement below the floor
}

// InkEvidence compares the ink of two registered crops. ok is false when
// there is nothing to compare (no images, a degenerate box, a crop beyond the
// screenshot or in a part of it without a picture).
func InkEvidence(imgA, imgB image.Image, boxA, boxB [4]float64) (Ink, bool) {
	if imgA == nil || imgB == nil {
		return Ink{}, false
	}
	w := math.Max(boxA[2], boxB[2])
	h := math.Max(boxA[3], boxB[3])
	if w < 2 || h < 2 {
		return Ink{}, false
	}
	if boxA[1]+h > float64(imgA.Bounds().Max.Y) || boxB[1]+h > float64(imgB.Bounds().Max.Y) {
		return Ink{}, false
	}
	if !photographed(imgA, [4]float64{boxA[0], boxA[1], w, h}) || !photographed(imgB, [4]float64{boxB[0], boxB[1], w, h}) {
		return Ink{}, false
	}
	step := 1
	if w*h > maxPixels {
		step = 2
	}
	// One shared extent: engines disagree about a box's size, and the two
	// masks must line up (a narrower crop used to index past the wider mask).
	sw := max(1, int(math.Ceil(w/float64(step))))
	sh := max(1, int(math.Ceil(h/float64(step))))
	ca := cropOf(imgA, boxA, sw, sh, step)
	cb := cropOf(imgB, boxB, sw, sh, step)
	ma, na := ca.mask()
	mb, nb := cb.mask()
	if na+nb < 8 {
		return Ink{Agreement: 1, Ink: 0}, true // nothing drawn in either
	}
	da := dilate(ma, ca.w, ca.h)
	db := dilate(mb, cb.w, cb.h)
	hit := 0
	for i := range ma {
		if ma[i] && db[i] {
			hit++
		}
		if mb[i] && da[i] {
			hit++
		}
	}
	return Ink{Agreement: float64(hit) / float64(na+nb), Ink: na + nb}, true
}

// NoiseFloor is the page's rasterization noise: the 5th percentile of ink
// agreement over unchanged elements with enough ink, clamped to [0.5, 0.97].
// Fewer than 10 samples: the default 0.85, not measured.
func NoiseFloor(samples []Ink) (floor float64, n int, measured bool) {
	var xs []float64
	for _, s := range samples {
		if s.Ink >= 20 {
			xs = append(xs, s.Agreement)
		}
	}
	n = len(xs)
	if n < 10 {
		return 0.85, n, false
	}
	sortFloats(xs)
	p5 := xs[int(float64(n)*0.05)]
	if p5 < 0.5 {
		p5 = 0.5
	}
	if p5 > 0.97 {
		p5 = 0.97
	}
	return p5, n, true
}

func sortFloats(xs []float64) {
	// Small slices: insertion sort avoids the sort package's overhead here.
	for i := 1; i < len(xs); i++ {
		v := xs[i]
		j := i - 1
		for j >= 0 && xs[j] > v {
			xs[j+1] = xs[j]
			j--
		}
		xs[j+1] = v
	}
}

// A graphic is recoloured when both crops draw the same shape (their ink
// agrees, or neither has ink against its own background) and their mean
// luminance differs by at least recolorShift levels of 255: a fill, a filter
// or a swapped image of the same outline in another colour. On a live page
// most other differences of a graphic's pixels are what was loaded and when:
// a lazy image's placeholder against the picture, rotating or personalised
// content, which have different shapes (backlog B28, SPEC-triage.md §3).
const (
	recolorShift     = 64
	recolorAgreement = 0.9
)

// Recolored reports whether the two registered crops show one shape drawn in
// another colour (see recolorShift). false when there is nothing to compare.
func Recolored(imgA, imgB image.Image, boxA, boxB [4]float64) bool {
	if imgA == nil || imgB == nil {
		return false
	}
	w := math.Max(boxA[2], boxB[2])
	h := math.Max(boxA[3], boxB[3])
	if w < 2 || h < 2 {
		return false
	}
	if !photographed(imgA, [4]float64{boxA[0], boxA[1], w, h}) || !photographed(imgB, [4]float64{boxB[0], boxB[1], w, h}) {
		return false
	}
	step := 1
	if w*h > maxPixels {
		step = 2
	}
	sw := max(1, int(math.Ceil(w/float64(step))))
	sh := max(1, int(math.Ceil(h/float64(step))))
	ca := cropOf(imgA, boxA, sw, sh, step)
	cb := cropOf(imgB, boxB, sw, sh, step)
	var sumA, sumB float64
	n := 0
	for i := range ca.lum {
		if ca.inside[i] && cb.inside[i] {
			sumA += ca.lum[i]
			sumB += cb.lum[i]
			n++
		}
	}
	if n == 0 || math.Abs(sumA-sumB)/float64(n) < recolorShift {
		return false
	}
	ma, na := ca.mask()
	mb, nb := cb.mask()
	if na+nb < 8 {
		return true // one flat shape on each side
	}
	da := dilate(ma, ca.w, ca.h)
	db := dilate(mb, cb.w, cb.h)
	hit := 0
	for i := range ma {
		if ma[i] && db[i] {
			hit++
		}
		if mb[i] && da[i] {
			hit++
		}
	}
	return float64(hit)/float64(na+nb) >= recolorAgreement
}
