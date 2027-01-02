package groundtruth

import (
	"strings"
	"testing"
)

const validTemplate = `<!--
id: pe-flex-gap
category: flex
source: https://developer.mozilla.org/en-US/docs/Web/CSS/gap
models: Safari before 14.1 ignored gap on flex containers.
expect: target
budget: 3
intent: false
-->
<style>
.toolbar { display: flex; gap: 12px; }
/* planted */
html.planted #target { gap: 0; }
/* /planted */
</style>
<section><div class="toolbar" id="target"><button>A</button><button>B</button></div></section>`

func TestParseTemplate(t *testing.T) {
	tp, err := ParseTemplate("templates/pe-flex-gap.html", validTemplate)
	if err != nil {
		t.Fatal(err)
	}
	if tp.ID != "pe-flex-gap" || tp.Category != "flex" || tp.Budget != 3 || len(tp.Expect) != 1 || tp.Planted != "html.planted #target { gap: 0; }" {
		t.Fatalf("%+v", tp)
	}
	pages := EnginePages([]Template{tp})
	var ids []string
	for _, p := range pages {
		ids = append(ids, p.ID)
	}
	if strings.Join(ids, " ") != "pe-flex-gap-gk pe-flex-gap-wk pe-flex-gap-bl pe-flex-gap-control" {
		t.Fatalf("pages %v", ids)
	}
	wk, ctl := string(pages[1].Render()), string(pages[3].Render())
	if !strings.Contains(wk, "html.wk #target { gap: 0; }") || strings.Contains(wk, "planted") {
		t.Errorf("the WebKit page does not plant in WebKit only:\n%s", wk)
	}
	if strings.Contains(ctl, "gap: 0") || strings.Contains(ctl, "planted") {
		t.Errorf("the control keeps the planted rule:\n%s", ctl)
	}
	if !strings.Contains(ctl, EngineScript) || !strings.Contains(ctl, `id="target"`) {
		t.Error("the control lacks the engine script or the body")
	}
}

func TestParseTemplateRejects(t *testing.T) {
	for name, c := range map[string]struct {
		edit func(string) string
		want string
	}{
		"no source": {func(s string) string {
			return strings.Replace(s, "source: https://developer.mozilla.org/en-US/docs/Web/CSS/gap\n", "", 1)
		}, "source"},
		"no expect":    {func(s string) string { return strings.Replace(s, "expect: target\n", "", 1) }, "expect"},
		"absent id":    {func(s string) string { return strings.Replace(s, "expect: target", "expect: elsewhere", 1) }, `"elsewhere"`},
		"no planted":   {func(s string) string { return strings.Replace(s, "html.planted #target", "#target", 1) }, "html.planted"},
		"bad category": {func(s string) string { return strings.Replace(s, "category: flex", "category: misc", 1) }, "misc"},
		"unknown key":  {func(s string) string { return strings.Replace(s, "intent: false", "intent: false\ncolour: red", 1) }, "colour"},
	} {
		_, err := ParseTemplate("templates/pe-flex-gap.html", c.edit(validTemplate))
		if err == nil || !strings.Contains(err.Error(), "pe-flex-gap") || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %v; want one naming the template and %s", name, err, c.want)
		}
	}
}

func TestHeldOutIsFixedByID(t *testing.T) {
	// SHA-256("pe-flex-gap") and ("pe-grid-subgrid") are fixed: the split
	// never moves a template.
	if first, again := HeldOut("pe-a"), HeldOut("pe-a"); first != again {
		t.Fatal("not deterministic")
	}
	dev, held := 0, 0
	for i := 0; i < 200; i++ {
		if HeldOut("pe-t" + string(rune('a'+i%26)) + strings.Repeat("x", i/26)) {
			held++
		} else {
			dev++
		}
	}
	if dev < 70 || held < 70 {
		t.Errorf("200 ids: %d development, %d held out; want roughly half each", dev, held)
	}
}
