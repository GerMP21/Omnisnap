package appearance

import (
	"image"
	"math"

	"github.com/GerMP21/Omnisnap/internal/layoutdiff"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

// Graphic is a matched graphics element drawn differently.
type Graphic struct {
	Node *layoutdiff.Node
	SSIM float64
	// Recolored: a graphics tag drawn as the same shape in another colour
	// (Recolored); never set for a background image.
	Recolored bool
}

// Detect finds graphics whose geometry matched but whose pixels differ beyond
// the threshold: an image swapped, an SVG fill, a canvas drawn differently, a
// CSS background image (a capture's bg mark: url() or a gradient). Elements
// with any geometric change are layout-diff's business; dynamic regions are
// ignored.
//
// A background image is compared with the text over it painted out: its own
// lines, and the boxes of descendants that have text or are graphics compared
// on their own. Captures without the bg mark compare graphics tags only, as
// before.
func Detect(A, B *layoutdiff.Tree, M *layoutdiff.Match, deltas map[int]layoutdiff.Delta, maskA, maskB map[int]bool, imgA, imgB image.Image) []Graphic {
	if imgA == nil || imgB == nil {
		return nil
	}
	var out []Graphic
	for _, a := range A.All {
		if !isGraphic(a.N) || bool(a.N.Hid) || a.N.B[2]*a.N.B[3] == 0 {
			continue
		}
		b := M.PairOf[a.UID]
		if b == nil || bool(b.N.Hid) {
			continue
		}
		if d, ok := deltas[a.UID]; ok && d.Any {
			continue // geometry changed: layout-diff explains it
		}
		if maskA[a.UID] || maskB[b.UID] {
			continue
		}
		var s float64
		var ok bool
		if Graphics[a.N.T] {
			s, ok = Similarity(imgA, imgB, a.N.B, b.N.B)
		} else {
			s, ok = SimilarityWithHoles(imgA, imgB, a.N.B, b.N.B, Holes(a), Holes(b))
		}
		if !ok || s >= ssimThreshold {
			continue
		}
		g := Graphic{Node: a, SSIM: s}
		if Graphics[a.N.T] {
			g.Recolored = Recolored(imgA, imgB, a.N.B, b.N.B)
		}
		out = append(out, g)
	}
	return out
}

// isGraphic: a graphics tag, or an element with a background image.
func isGraphic(n *schema.Node) bool { return Graphics[n.T] || bool(n.Bg) }

// Holes are the boxes painted out of a background image's crop: the lines of
// its own text (full width, one line-height tall), and the boxes of visible
// descendants with own text or that are graphics themselves.
func Holes(n *layoutdiff.Node) [][4]float64 {
	holes := textLines(n.N)
	var visit func(x *layoutdiff.Node)
	visit = func(x *layoutdiff.Node) {
		for _, k := range x.Kids {
			if bool(k.N.Hid) {
				continue
			}
			if isGraphic(k.N) || k.TX() != "" {
				holes = append(holes, k.N.B)
				if isGraphic(k.N) {
					continue // its box covers what is inside it
				}
			}
			visit(k)
		}
	}
	visit(n)
	return holes
}

// textLines are an element's own lines as strips across its box: the capture
// has each line's top but not its horizontal extent.
func textLines(n *schema.Node) [][4]float64 {
	if n.Text == nil || n.TX == "" {
		return nil
	}
	lh := n.LH.PX
	if n.LH.Normal || lh <= 0 {
		lh = math.Ceil(n.FS * 1.25)
	}
	var out [][4]float64
	for _, top := range n.LT {
		out = append(out, [4]float64{n.B[0], top, n.B[2], lh})
	}
	return out
}
