package bench

import (
	"math"
	"testing"
)

// The planted gate's own helper before it moved here, kept verbatim as the
// reference the new one must reproduce.
func gateWilson(k, n int) float64 {
	if n == 0 {
		return 1
	}
	p := float64(k) / float64(n)
	z := 1.96
	return (p + z*z/(2*float64(n)) - z*math.Sqrt((p*(1-p)+z*z/(4*float64(n)))/float64(n))) / (1 + z*z/float64(n))
}

func TestWilsonLowerMatchesTheGate(t *testing.T) {
	for _, c := range [][2]int{{24, 24}, {23, 24}, {0, 0}, {21, 24}, {1, 4}, {0, 5}} {
		got, want := WilsonLower(c[0], c[1]), gateWilson(c[0], c[1])
		if math.Abs(got-want) > 1e-12 {
			t.Errorf("WilsonLower(%d, %d) = %v; the gate gives %v", c[0], c[1], got, want)
		}
	}
	// The published planted numbers.
	if got := WilsonLower(24, 24); math.Abs(got-0.8620) > 1e-4 {
		t.Errorf("24/24 lower bound %.4f; want 0.8620", got)
	}
}

func TestProportion(t *testing.T) {
	p := NewProportion(90, 98)
	if *p.Rate != 0.9184 || *p.Low >= *p.Rate || *p.High <= *p.Rate || *p.High > 1 {
		t.Fatalf("90/98: %+v", p)
	}
	empty := NewProportion(0, 0)
	if empty.Rate != nil || empty.Low != nil || empty.High != nil {
		t.Fatalf("0/0 has a rate: %+v", empty)
	}
	full := NewProportion(5, 5)
	if *full.High != 1 {
		t.Fatalf("5/5 upper bound %v; want 1", *full.High)
	}
}
