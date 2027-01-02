package appearance

import (
	"image"
	"image/color"
	"math/rand"
	"testing"

	"github.com/GerMP21/Omnisnap/internal/layoutdiff"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

// displacedPage is a card with a drawn background among eight texts, below a
// banner of 100 px. The baseline's picture draws the card cardDY px lower and
// the texts textDY px lower than their boxes.
func displacedPage(cardDY, textDY int) (A, B *layoutdiff.Tree, imgA, imgB image.Image) {
	root := schema.Node{T: "body", B: [4]float64{0, 0, 400, 1200}}
	card := schema.Node{T: "div", ID: "card", Bg: true, B: [4]float64{20, 500, 300, 80}}
	root.K = append(root.K, card)
	for i := range 8 {
		y := float64(120 + i*45)
		if i >= 4 {
			y = float64(620 + (i-4)*45)
		}
		root.K = append(root.K, schema.Node{T: "p", B: [4]float64{20, y, 200, 20},
			Text: &schema.Text{TX: "text", TH: string(rune('a' + i)), LN: 1, FS: 16}})
	}
	draw := func(cardDY, textDY int) image.Image {
		img := image.NewGray(image.Rect(0, 0, 400, 1200))
		for i := range img.Pix {
			img.Pix[i] = 255
		}
		for i, n := range root.K {
			dy := textDY
			if n.ID == "card" {
				dy = cardDY
			}
			r := rand.New(rand.NewSource(int64(i)))
			for y := 0; y < int(n.B[3]); y += 4 {
				for x := 0; x < int(n.B[2]); x += 4 {
					c := color.Gray{Y: uint8(r.Intn(256))}
					for k := range 16 {
						img.Set(int(n.B[0])+x+k%4, int(n.B[1])+y+k/4+dy, c)
					}
				}
			}
		}
		return img
	}
	c := &schema.Capture{Root: root}
	return layoutdiff.Prep(c, "chrome"), layoutdiff.Prep(c, "firefox"), draw(cardDY, textDY), draw(0, 0)
}

func TestDisplaced(t *testing.T) {
	for _, tc := range []struct {
		name           string
		cardDY, textDY int
		want           int
		ok             bool
	}{
		{"the page moved", 50, 50, 50, true},
		{"the page moved up", -30, -30, -30, true},
		{"only the background is misplaced", 10, 0, 0, false},
		{"only the text moved", 0, 50, 0, false},
		{"they moved apart", 50, 20, 0, false},
		{"nothing moved", 0, 0, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			A, B, imgA, imgB := displacedPage(tc.cardDY, tc.textDY)
			px, ok := Displaced(A, layoutdiff.MatchTrees(A, B), nil, A.Root.Kids[0], imgA, imgB)
			if ok != tc.ok || ok && px != tc.want {
				t.Errorf("%d px, %v; want %d, %v", px, ok, tc.want, tc.ok)
			}
		})
	}
}

// Without text around it nothing says that the page moved.
func TestDisplacedNeedsTextAround(t *testing.T) {
	A, B, imgA, imgB := displacedPage(50, 50)
	A.Root.Kids, A.All = A.Root.Kids[:3], A.All[:4]
	if _, ok := Displaced(A, layoutdiff.MatchTrees(A, B), nil, A.Root.Kids[0], imgA, imgB); ok {
		t.Error("two texts are enough; want at least three")
	}
}
