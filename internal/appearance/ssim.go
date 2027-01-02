package appearance

import (
	"image"
	"math"
)

// SSIM (Task 50): compare the luma of two registered crops with a ±3 px
// offset search, so a one-pixel registration error does not read as a drawn
// difference. A global SSIM is enough here: the crops are single elements, not
// photographs, and the threshold only decides whether an image/SVG/canvas is
// drawn differently.

// maxOffset is the search radius in pixels.
const maxOffset = 3

// ssimThreshold: below this a matched graphic is drawn differently (initial
// value from the spec; changing it needs approval).
const ssimThreshold = 0.90

// grayCrop samples a box at full resolution.
func grayCrop(img image.Image, box [4]float64) ([]float64, int, int, bool) {
	w := int(math.Round(box[2]))
	h := int(math.Round(box[3]))
	if w < 2 || h < 2 {
		return nil, 0, 0, false
	}
	b := img.Bounds()
	out := make([]float64, w*h)
	x0, y0 := int(math.Round(box[0])), int(math.Round(box[1]))
	for r := range h {
		for c := range w {
			x, y := x0+c, y0+r
			if x < b.Min.X || y < b.Min.Y || x >= b.Max.X || y >= b.Max.Y {
				return nil, 0, 0, false // outside the screenshot: skip the element
			}
			out[r*w+c] = luma(img.At(x, y))
		}
	}
	return out, w, h, true
}

// ssimOf computes the global SSIM of two equal-sized windows.
func ssimOf(a, b []float64) float64 {
	n := float64(len(a))
	if n == 0 || len(b) != len(a) {
		return 0
	}
	var ma, mb float64
	for i := range a {
		ma += a[i]
		mb += b[i]
	}
	ma /= n
	mb /= n
	var va, vb, cov float64
	for i := range a {
		da, db := a[i]-ma, b[i]-mb
		va += da * da
		vb += db * db
		cov += da * db
	}
	va /= n
	vb /= n
	cov /= n
	const c1 = 6.5025  // (0.01 * 255)^2
	const c2 = 58.5225 // (0.03 * 255)^2
	return ((2*ma*mb + c1) * (2*cov + c2)) / ((ma*ma + mb*mb + c1) * (va + vb + c2))
}

// Similarity is the best SSIM between two registered crops over the offset
// search. ok is false when a crop is degenerate, outside the screenshot or in a
// part of it without a picture.
func Similarity(imgA, imgB image.Image, boxA, boxB [4]float64) (float64, bool) {
	return SimilarityWithHoles(imgA, imgB, boxA, boxB, nil, nil)
}

// SimilarityWithHoles is Similarity with parts of the crops painted out: the
// hole boxes of either side (document px, like the element's box) are taken
// relative to their element, and their union is filled in both crops with
// each crop's background luma before comparing. A background image is
// compared this way, without the text drawn over it, whose glyphs every
// engine rasterizes differently (align-specs-with-code, design Decision 4).
func SimilarityWithHoles(imgA, imgB image.Image, boxA, boxB [4]float64, holesA, holesB [][4]float64) (float64, bool) {
	if imgA == nil || imgB == nil || !photographed(imgA, boxA) || !photographed(imgB, boxB) {
		return 0, false
	}
	// The window is inset by the search radius so every shifted window stays
	// inside the screenshots.
	w := int(math.Min(math.Round(boxA[2]), math.Round(boxB[2]))) - 2*maxOffset
	h := int(math.Min(math.Round(boxA[3]), math.Round(boxB[3]))) - 2*maxOffset
	if w < 2 || h < 2 {
		return 0, false
	}
	// Holes relative to the window's origin (the element's corner plus the
	// inset), the same for both sides.
	var holes [][4]float64
	for _, hb := range holesA {
		holes = append(holes, [4]float64{hb[0] - boxA[0] - maxOffset, hb[1] - boxA[1] - maxOffset, hb[2], hb[3]})
	}
	for _, hb := range holesB {
		holes = append(holes, [4]float64{hb[0] - boxB[0] - maxOffset, hb[1] - boxB[1] - maxOffset, hb[2], hb[3]})
	}
	ga, _, _, okA := grayCrop(imgA, [4]float64{boxA[0] + maxOffset, boxA[1] + maxOffset, float64(w), float64(h)})
	if !okA {
		return 0, false
	}
	paint(ga, w, h, holes)
	best := 0.0
	found := false
	for dy := -maxOffset; dy <= maxOffset; dy++ {
		for dx := -maxOffset; dx <= maxOffset; dx++ {
			gb, _, _, okB := grayCrop(imgB, [4]float64{
				boxB[0] + maxOffset + float64(dx), boxB[1] + maxOffset + float64(dy), float64(w), float64(h)})
			if !okB {
				continue
			}
			paint(gb, w, h, holes)
			if s := ssimOf(ga, gb); !found || s > best {
				best, found = s, true
			}
		}
	}
	if !found {
		return 0, false
	}
	return best, true
}

// paint fills the holes (window px) of a w×h luma crop with its background
// luma, the histogram mode of the pixels outside the holes.
func paint(lum []float64, w, h int, holes [][4]float64) {
	if len(holes) == 0 {
		return
	}
	in := make([]bool, len(lum))
	for _, hb := range holes {
		x0, y0 := max(0, int(math.Floor(hb[0]))), max(0, int(math.Floor(hb[1])))
		x1, y1 := min(w, int(math.Ceil(hb[0]+hb[2]))), min(h, int(math.Ceil(hb[1]+hb[3])))
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				in[y*w+x] = true
			}
		}
	}
	outside := make([]bool, len(lum))
	for i := range in {
		outside[i] = !in[i]
	}
	bg := backgroundLuma(lum, outside)
	for i := range lum {
		if in[i] {
			lum[i] = bg
		}
	}
}

// Graphics are the tags whose drawn content geometry cannot see.
var Graphics = map[string]bool{
	"img": true, "svg": true, "canvas": true, "video": true, "picture": true, "iframe": true,
}
