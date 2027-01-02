package appearance

import (
	"image"
	"math"
	"sort"

	"github.com/GerMP21/Omnisnap/internal/layoutdiff"
)

// A page can move between the reading of its geometry and its screenshot (a
// banner that opens): every box below then frames what is drawn somewhat
// higher or lower, and an unchanged graphic looks drawn differently. It is the
// same graphic when its drawing is found at another height and the text around
// it, which layout says did not move, is displaced by the same amount. A
// graphic that is misplaced on its own is a real difference: the text around
// it is in place (demote-differences-in-content, design decision 3).
const (
	// maxDisplacement is how far up and down a drawing is looked for, in px.
	maxDisplacement = 250
	// sameDrawing is the correlation from which two crops show one drawing.
	// It is the SSIM threshold, applied to the crops without their brightness
	// and contrast.
	sameDrawing = ssimThreshold
	// displacementNeighbours is how many of the nearest texts are asked, and
	// displacementAgree how many must be displaced alike; they must also be
	// more than half of those that can be measured.
	displacementNeighbours = 6
	displacementAgree      = 3
	// displacementSamples bounds the pixels compared at each height.
	displacementSamples = 8000
)

// Displaced is how many px lower (negative: higher) the graphic is drawn in
// the baseline's picture than in the engine's, relative to their boxes, when
// the texts around it are displaced by the same amount. ok is false when it is
// not displaced, or displaced on its own.
func Displaced(A *layoutdiff.Tree, M *layoutdiff.Match, deltas map[int]layoutdiff.Delta, n *layoutdiff.Node, imgA, imgB image.Image) (px int, ok bool) {
	b := M.PairOf[n.UID]
	if b == nil {
		return 0, false
	}
	px, corr, _, found := bestHeight(imgA, imgB, n.N.B, b.N.B)
	if !found || corr < sameDrawing || abs(px) <= maxOffset {
		return 0, false
	}
	asked, agree := 0, 0
	for _, t := range textsNear(A, M, deltas, n) {
		// Glyphs are rasterized differently by every engine, so a text is not
		// held to sameDrawing: it only has to fit better there than in place.
		at, c, inPlace, found := bestHeight(imgA, imgB, t.N.B, M.PairOf[t.UID].N.B)
		if !found {
			continue
		}
		asked++
		if abs(at-px) <= maxOffset && c > inPlace {
			agree++
		}
	}
	return px, agree >= displacementAgree && agree*2 > asked
}

// textsNear are the visible elements with own text, other than n, that have
// the same geometry in both engines, nearest to n first.
func textsNear(A *layoutdiff.Tree, M *layoutdiff.Match, deltas map[int]layoutdiff.Delta, n *layoutdiff.Node) []*layoutdiff.Node {
	mid := func(x *layoutdiff.Node) (float64, float64) { return x.N.B[0] + x.N.B[2]/2, x.N.B[1] + x.N.B[3]/2 }
	nx, ny := mid(n)
	dist := func(x *layoutdiff.Node) float64 { tx, ty := mid(x); return math.Hypot(tx-nx, ty-ny) }
	var out []*layoutdiff.Node
	for _, t := range A.All {
		if t == n || t.TX() == "" || bool(t.N.Hid) || t.N.B[2]*t.N.B[3] == 0 {
			continue
		}
		if b := M.PairOf[t.UID]; b == nil || bool(b.N.Hid) {
			continue
		}
		if d, ok := deltas[t.UID]; ok && d.Any {
			continue
		}
		out = append(out, t)
	}
	sort.SliceStable(out, func(i, j int) bool { return dist(out[i]) < dist(out[j]) })
	return out[:min(len(out), displacementNeighbours)]
}

// bestHeight looks for what imgB shows in boxB up and down imgA from boxA. It
// gives the offset where it fits best, the correlation there, and the best one
// within the search radius of the box itself. ok is false for a crop that is
// outside the picture, not photographed, or has next to nothing drawn in it.
func bestHeight(imgA, imgB image.Image, boxA, boxB [4]float64) (at int, corr, inPlace float64, ok bool) {
	const flat = 4.0 // luma deviation under which a crop is a plain surface
	r := math.Round
	xa, ya, xb, yb := int(r(boxA[0])), int(r(boxA[1])), int(r(boxB[0])), int(r(boxB[1]))
	w, h := int(math.Min(r(boxA[2]), r(boxB[2]))), int(math.Min(r(boxA[3]), r(boxB[3])))
	ba, bb := imgA.Bounds(), imgB.Bounds()
	// Only the part of the width that both pictures have.
	cut := max(0, ba.Min.X-xa, bb.Min.X-xb)
	xa, xb, w = xa+cut, xb+cut, w-cut
	w = min(w, ba.Max.X-xa, bb.Max.X-xb)
	if w < 8 || h < 8 || yb < bb.Min.Y || yb+h > bb.Max.Y {
		return 0, 0, 0, false
	}
	if !photographed(imgA, boxA) || !photographed(imgB, boxB) {
		return 0, 0, 0, false
	}
	step := max(1, int(math.Sqrt(float64(w*h)/displacementSamples)))
	cols, rows := (w+step-1)/step, (h+step-1)/step
	want := make([]float64, 0, cols*rows)
	for y := 0; y < h; y += step {
		for x := 0; x < w; x += step {
			want = append(want, luma(imgB.At(xb+x, yb+y)))
		}
	}
	mean, dev := meanDev(want)
	if dev < flat {
		return 0, 0, 0, false
	}
	// The strip of imgA that the search reads, once.
	top := max(ba.Min.Y, ya-maxDisplacement)
	end := min(ba.Max.Y, ya+maxDisplacement+h)
	for end > top && !photographed(imgA, [4]float64{float64(xa), float64(end - 1), float64(w), 1}) {
		end-- // no picture there
	}
	if end-top < h {
		return 0, 0, 0, false
	}
	strip := make([]float64, 0, cols*(end-top))
	for y := top; y < end; y++ {
		for x := 0; x < w; x += step {
			strip = append(strip, luma(imgA.At(xa+x, y)))
		}
	}
	corr, inPlace = -1, -1
	got := make([]float64, len(want))
	for y := top; y+h <= end; y++ {
		for i := range rows {
			copy(got[i*cols:(i+1)*cols], strip[(y-top+i*step)*cols:])
		}
		m, d := meanDev(got)
		c := 0.0
		if d >= flat {
			for i := range got {
				c += (got[i] - m) * (want[i] - mean)
			}
			c /= float64(len(got)) * d * dev
		}
		off := y - ya
		if abs(off) <= maxOffset {
			inPlace = math.Max(inPlace, c)
		}
		// Of two heights that fit alike, the nearer one.
		if c > corr+1e-9 || c > corr-1e-9 && abs(off) < abs(at) {
			corr, at = c, off
		}
	}
	return at, corr, inPlace, true
}

func meanDev(v []float64) (mean, dev float64) {
	for _, x := range v {
		mean += x
	}
	mean /= float64(len(v))
	for _, x := range v {
		dev += (x - mean) * (x - mean)
	}
	return mean, math.Sqrt(dev / float64(len(v)))
}

func abs(n int) int { return max(n, -n) }
