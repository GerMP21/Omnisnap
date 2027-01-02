package bench

import (
	"testing"

	"github.com/GerMP21/Omnisnap/internal/pipeline"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

func cause(id, sel string, tier schema.Tier) pipeline.FindingsCause {
	return pipeline.FindingsCause{Cause: schema.Cause{ID: id, Selector: sel, Tier: tier, Kinds: []string{"size"}}}
}

func budget(n int) *int { return &n }

func bugCase(engine schema.Family, b int) Case {
	return Case{ID: "c", Page: "c.html", Kind: KindBug, Engine: engine, Expect: []string{"#target"},
		Category: "sizing", Budget: budget(b), Provenance: Provenance{Source: "planted", Origin: OriginProject}}
}

func twoPairs(ff, wk []pipeline.FindingsCause) CaseRun {
	return CaseRun{Baseline: "chrome", BaselineFamily: schema.FamilyBlink, Pairs: []PairRun{
		{Engine: "firefox", Family: schema.FamilyGecko, Causes: ff},
		{Engine: "webkit", Family: schema.FamilyWebKit, Causes: wk},
	}}
}

func TestScoreHit(t *testing.T) {
	s := ScoreCase(bugCase(schema.FamilyGecko, 3),
		twoPairs([]pipeline.FindingsCause{cause("a", "main > div#target", schema.TierReport)}, nil), nil)
	if !s.Found || !s.FoundAny || s.FalseAlarm != 0 {
		t.Fatalf("%+v", s)
	}
	if !s.Pairs[0].Relevant || s.Pairs[1].Relevant {
		t.Fatalf("relevant pairs: %+v", s.Pairs)
	}
}

func TestScoreInfoOnlyHit(t *testing.T) {
	s := ScoreCase(bugCase(schema.FamilyGecko, 3),
		twoPairs([]pipeline.FindingsCause{cause("a", "div#target", schema.TierInfo)}, nil), nil)
	if s.Found || !s.FoundAny {
		t.Fatalf("Info-only hit: found %v, foundAny %v; want false, true", s.Found, s.FoundAny)
	}
}

func TestScoreBudgetOverrun(t *testing.T) {
	ff := []pipeline.FindingsCause{
		cause("a", "div#target", schema.TierReport),
		cause("b", "p", schema.TierReport),
		cause("c", "h1", schema.TierReport),
		cause("d", "nav", schema.TierReport),
	}
	s := ScoreCase(bugCase(schema.FamilyGecko, 2), twoPairs(ff, nil), nil)
	if !s.Found || s.FalseAlarm != 2 || !s.Pairs[0].BudgetBreak {
		t.Fatalf("budget 2, 4 Report causes: %+v; want found, 2 false alarms, a budget break", s)
	}
}

func TestScoreBlinkBugInOnePairOnly(t *testing.T) {
	s := ScoreCase(bugCase(schema.FamilyBlink, 3),
		twoPairs([]pipeline.FindingsCause{cause("a", "div#target", schema.TierReport)}, nil), nil)
	if s.Found {
		t.Fatal("a Blink bug found in the Firefox pair only counts as found")
	}
	both := ScoreCase(bugCase(schema.FamilyBlink, 3), twoPairs(
		[]pipeline.FindingsCause{cause("a", "div#target", schema.TierReport)},
		[]pipeline.FindingsCause{cause("b", "div#target", schema.TierReport)}), nil)
	if !both.Found {
		t.Fatal("a Blink bug found in both pairs is not found")
	}
}

func TestScoreControlWithOneReportCause(t *testing.T) {
	c := Case{ID: "k", Page: "k.html", Kind: KindControl, Provenance: Provenance{Source: "planted", Origin: OriginProject}}
	s := ScoreCase(c, twoPairs(nil, []pipeline.FindingsCause{cause("a", "p", schema.TierReport), cause("b", "h1", schema.TierInfo)}), nil)
	if s.FalseAlarm != 1 || s.Pairs[1].FalseAlarms != 1 || s.Pairs[0].FalseAlarms != 0 {
		t.Fatalf("%+v", s)
	}
}

func TestScoreBugPairsElsewhereAreControls(t *testing.T) {
	s := ScoreCase(bugCase(schema.FamilyGecko, 3), twoPairs(
		[]pipeline.FindingsCause{cause("a", "div#target", schema.TierReport)},
		[]pipeline.FindingsCause{cause("b", "p", schema.TierReport)}), nil)
	if !s.Found || s.Pairs[1].FalseAlarms != 1 {
		t.Fatalf("a Report cause in a pair the bug does not live in is a false alarm: %+v", s)
	}
}

func TestScoreLabels(t *testing.T) {
	c := Case{ID: "r", Page: "https://example.org/", Kind: KindControl, Provenance: Provenance{Source: "labelled", Origin: OriginProject}}
	labels := func(engine string) map[string]string {
		if engine == "firefox" {
			return map[string]string{"a": LabelBug, "b": "capture", "c": LabelUnclear}
		}
		return nil
	}
	s := ScoreCase(c, twoPairs([]pipeline.FindingsCause{
		cause("a", "p", schema.TierReport), cause("b", "h1", schema.TierReport),
		cause("c", "nav", schema.TierReport), cause("d", "img", schema.TierReport),
	}, nil), labels)
	l := s.Pairs[0].Labelled
	if l == nil || l.Bug != 1 || l.NotBug != 1 || l.Unclear != 1 || l.Unlabelled != 1 || s.Pairs[0].FalseAlarms != 1 {
		t.Fatalf("labels: %+v, false alarms %d", l, s.Pairs[0].FalseAlarms)
	}
}
