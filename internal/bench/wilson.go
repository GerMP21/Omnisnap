package bench

import "math"

// z is the normal quantile of a two-sided 95% interval.
const z = 1.96

// WilsonLower is the 95% Wilson lower bound of k successes in n trials, as
// the spike and the planted gate report it. With no trials it is 1: nothing
// was missed.
func WilsonLower(k, n int) float64 {
	if n == 0 {
		return 1
	}
	lo, _ := Wilson(k, n)
	return lo
}

// Wilson is the 95% Wilson score interval of k successes in n trials. With no
// trials the interval is the whole range.
func Wilson(k, n int) (lo, hi float64) {
	if n == 0 {
		return 0, 1
	}
	p := float64(k) / float64(n)
	nf := float64(n)
	den := 1 + z*z/nf
	centre := p + z*z/(2*nf)
	half := z * math.Sqrt((p*(1-p)+z*z/(4*nf))/nf)
	lo = math.Max(0, (centre-half)/den)
	hi = math.Min(1, (centre+half)/den)
	return lo, hi
}

// Proportion is a count with its rate and 95% Wilson interval. Rate, Low and
// High are absent when N is 0. Values are rounded to four decimals, so a
// report written twice from the same counts has the same bytes.
type Proportion struct {
	K    int      `json:"k"`
	N    int      `json:"n"`
	Rate *float64 `json:"rate,omitempty"`
	Low  *float64 `json:"low,omitempty"`
	High *float64 `json:"high,omitempty"`
}

// NewProportion builds the proportion k/n.
func NewProportion(k, n int) Proportion {
	p := Proportion{K: k, N: n}
	if n == 0 {
		return p
	}
	lo, hi := Wilson(k, n)
	rate, low, high := round4(float64(k)/float64(n)), round4(lo), round4(hi)
	p.Rate, p.Low, p.High = &rate, &low, &high
	return p
}

func round4(x float64) float64 { return math.Round(x*1e4) / 1e4 }
