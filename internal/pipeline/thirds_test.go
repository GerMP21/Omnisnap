package pipeline

import (
	"slices"
	"strings"
	"testing"

	"github.com/GerMP21/Omnisnap/internal/layoutdiff"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

// prepared is a matched third with n of A's nodes paired.
func prepared(engine string, family schema.Family, n int) preparedThird {
	m := &layoutdiff.Match{PairOf: map[int]*layoutdiff.Node{}}
	for i := range n {
		m.PairOf[i] = &layoutdiff.Node{}
	}
	return preparedThird{third: layoutdiff.Third{Engine: engine, M: m}, family: family}
}

func engines(ps []preparedThird) []string {
	var out []string
	for _, p := range ps {
		out = append(out, p.third.Engine)
	}
	return out
}

// B13: the compared engines' families give no third opinion.
func TestDropFamilies(t *testing.T) {
	thirds := []ThirdCapture{
		{Engine: "brave", Family: schema.FamilyBlink},
		{Engine: "firefox-esr", Family: schema.FamilyGecko},
		{Engine: "webkitgtk", Family: schema.FamilyWebKit},
		{Engine: "webkit"}, // no family: never dropped
	}
	var got []string
	for _, t := range dropFamilies(thirds, schema.FamilyBlink, schema.FamilyGecko) {
		got = append(got, t.Engine)
	}
	if want := []string{"webkitgtk", "webkit"}; !slices.Equal(got, want) {
		t.Errorf("Chrome against Firefox keeps %v; want %v", got, want)
	}
	got = nil
	for _, t := range dropFamilies(thirds, "", "") {
		got = append(got, t.Engine)
	}
	if len(got) != 4 {
		t.Errorf("unknown compared families drop %v; want none dropped", got)
	}
}

func TestPickThirds(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   []preparedThird
		want []string
	}{
		{"one per family, the best match",
			[]preparedThird{prepared("brave", schema.FamilyBlink, 90), prepared("webkitgtk", schema.FamilyWebKit, 80),
				prepared("edge", schema.FamilyBlink, 95), prepared("wpe", schema.FamilyWebKit, 85)},
			[]string{"edge", "wpe"}},
		{"a tie goes to the lower id",
			[]preparedThird{prepared("wpe", schema.FamilyWebKit, 80), prepared("webkitgtk", schema.FamilyWebKit, 80)},
			[]string{"webkitgtk"}},
		{"no family: each its own",
			[]preparedThird{prepared("x", "", 10), prepared("y", "", 20), prepared("z", schema.FamilyGecko, 5)},
			[]string{"x", "y", "z"}},
		{"one engine per family keeps every third, in order",
			[]preparedThird{prepared("webkit", schema.FamilyWebKit, 3), prepared("firefox", schema.FamilyGecko, 9)},
			[]string{"webkit", "firefox"}},
		{"nothing", nil, nil},
	} {
		if got := engines(pickThirds(tc.in)); !slices.Equal(got, tc.want) {
			t.Errorf("%s: %v; want %v", tc.name, got, tc.want)
		}
	}
}

// An all-Blink job: the other engines are all Blink, so there is no third
// opinion, and the pair says design intent needs a third engine family. A
// pair with no other engine at all says nothing, as before.
func TestAllBlinkPairHasNoThird(t *testing.T) {
	in := benchPair(t, "28-table-layout")
	in.BaselineFamily, in.EngineFamily = schema.FamilyBlink, schema.FamilyBlink
	in.Thirds = []ThirdCapture{{Engine: "brave", Family: schema.FamilyBlink, A: in.A, B: in.A2}}
	pair := Run(in)
	if len(pair.Intent) != 0 {
		t.Errorf("intent violations without a third family: %v", pair.Intent)
	}
	if !slices.ContainsFunc(pair.Warnings, func(w string) bool { return strings.Contains(w, "needs a third engine family") }) {
		t.Errorf("warnings %q; want design intent not checked: needs a third engine family", pair.Warnings)
	}
	in.Thirds = nil
	for _, w := range Run(in).Warnings {
		if strings.Contains(w, "third engine family") {
			t.Errorf("a pair with no other engine warns %q", w)
		}
	}
}

// With one engine per family, setting the families changes nothing.
func TestFamiliesChangeNothingWithOneEnginePerFamily(t *testing.T) {
	in := benchPair(t, "28-table-layout")
	before := Run(in)
	in.BaselineFamily, in.EngineFamily = schema.FamilyBlink, schema.FamilyGecko
	in.Thirds[0].Family = schema.FamilyWebKit
	after := Run(in)
	if len(before.Causes) != len(after.Causes) || len(before.Intent) != len(after.Intent) {
		t.Fatalf("causes %d -> %d, intent %d -> %d", len(before.Causes), len(after.Causes), len(before.Intent), len(after.Intent))
	}
	for i := range before.Causes {
		if before.Causes[i].ID != after.Causes[i].ID || before.Causes[i].Tier != after.Causes[i].Tier {
			t.Errorf("cause %d: %s/%s -> %s/%s", i, before.Causes[i].ID, before.Causes[i].Tier, after.Causes[i].ID, after.Causes[i].Tier)
		}
	}
}
