package groundtruth

import (
	"bufio"
	"crypto/sha256"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// The planted-engines suite (capability planted-suite, change
// expand-planted-suite): templates in testdata/planted-engines/templates,
// each generated as one page per engine family that plants its bug in that
// family only, plus a control with the bug switched off. Pages are generated
// by `omnisnap-lab planted gen` and committed; a test keeps them current.

// EnginesDir is the suite's directory, relative to the repository root.
const EnginesDir = "testdata/planted-engines"

// Engine classes: the pages' user-agent script adds exactly one of these to
// <html> (design decision 1). A template's planted rule is written against
// PlantedClass, and the generator rewrites it for each family.
const (
	ClassGecko   = "gk"
	ClassWebKit  = "wk"
	ClassBlink   = "bl"
	PlantedClass = "html.planted"
)

// EngineScript sets the engine class from the user agent: "Firefox/" is
// Gecko; "Chrome/" or "Chromium/" (Edge, Brave and headless Chrome
// included) is Blink; any other "AppleWebKit/" (Safari, WebKitGTK, WPE) is
// WebKit. Firefox's user agent has no "AppleWebKit/", and Blink's has both
// "AppleWebKit/" and "Chrome/", so the order matters.
const EngineScript = `(function(){var u=navigator.userAgent,c=/Firefox\//.test(u)?"gk":/Chrom(e|ium)\//.test(u)?"bl":/AppleWebKit\//.test(u)?"wk":"";if(c)document.documentElement.classList.add(c)})();`

// Template kinds.
const (
	TemplateBug      = "bug"
	TemplateControl  = "control"
	TemplateExpected = "expected-difference"
)

// TemplateCategories are the categories the suite covers (the proposal's
// list), each with at least two bug templates.
var TemplateCategories = []string{
	"flex", "grid", "table", "positioning", "sizing", "overflow", "typography", "forms",
	"images", "transforms", "sticky", "multicol", "writing-modes", "intent", "appearance",
}

// Template is one template file: its metadata header, its CSS (with the
// planted rule between the /* planted */ markers, for a bug) and its body.
type Template struct {
	ID       string
	Kind     string
	Category string
	Source   string   // where the modelled difference is documented
	Models   string   // the real-world cross-engine difference, in one sentence
	Expect   []string // element ids, any one of which is a hit
	Budget   int
	Intent   bool
	Dir      string // "rtl" or empty
	CSS      string // the template's own CSS, planted block included
	Planted  string // the planted block, without its markers
	Body     string
	File     string // the template's path, for errors
}

var idPattern = regexp.MustCompile(`^pe-[a-z0-9]+(-[a-z0-9]+)*$`)

// LoadTemplates reads every *.html template in dir, sorted by id.
func LoadTemplates(dir string) ([]Template, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.html"))
	if err != nil {
		return nil, err
	}
	var out []Template
	seen := map[string]string{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		t, err := ParseTemplate(filepath.ToSlash(f), string(b))
		if err != nil {
			return nil, err
		}
		if prev, ok := seen[t.ID]; ok {
			return nil, fmt.Errorf("groundtruth: template %s: id %q is also %s", f, t.ID, prev)
		}
		seen[t.ID] = f
		out = append(out, t)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("groundtruth: no templates in %s", dir)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// ParseTemplate reads one template:
//
//	<!--
//	id: pe-flex-gap
//	kind: bug                      (bug, control or expected-difference; default bug)
//	category: flex
//	source: https://…              (required for a bug)
//	models: the difference, in one sentence
//	expect: target other           (element ids; a cause on any one is a hit)
//	budget: 3
//	intent: false
//	dir: rtl                       (optional)
//	-->
//	<style>… /* planted */ html.planted #target { … } /* /planted */ …</style>
//	…the body's main content…
func ParseTemplate(file, text string) (Template, error) {
	t := Template{File: file, Kind: TemplateBug}
	fail := func(format string, a ...any) (Template, error) {
		return Template{}, fmt.Errorf("groundtruth: template %s: %s", file, fmt.Sprintf(format, a...))
	}
	text = strings.TrimSpace(text)
	if !strings.HasPrefix(text, "<!--") {
		return fail("no metadata header (an HTML comment first)")
	}
	head, rest, ok := strings.Cut(text[4:], "-->")
	if !ok {
		return fail("the metadata header is not closed")
	}
	seen := map[string]bool{}
	sc := bufio.NewScanner(strings.NewReader(head))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			return fail("header line %q is not key: value", line)
		}
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		if seen[k] {
			return fail("%s is given twice", k)
		}
		seen[k] = true
		switch k {
		case "id":
			t.ID = v
		case "kind":
			t.Kind = v
		case "category":
			t.Category = v
		case "source":
			t.Source = v
		case "models":
			t.Models = v
		case "expect":
			t.Expect = strings.Fields(v)
		case "budget":
			n, err := strconv.Atoi(v)
			if err != nil || n < 1 {
				return fail("budget %q is not a positive integer", v)
			}
			t.Budget = n
		case "intent":
			b, err := strconv.ParseBool(v)
			if err != nil {
				return fail("intent %q is not true or false", v)
			}
			t.Intent = b
		case "dir":
			if v != "rtl" && v != "ltr" {
				return fail("dir %q is not rtl or ltr", v)
			}
			t.Dir = v
		default:
			return fail("unknown header key %q", k)
		}
	}
	rest = strings.TrimSpace(rest)
	if !strings.HasPrefix(rest, "<style>") {
		return fail("no <style> after the header")
	}
	css, body, ok := strings.Cut(rest[len("<style>"):], "</style>")
	if !ok {
		return fail("the <style> is not closed")
	}
	t.CSS, t.Body = strings.TrimSpace(css), strings.TrimSpace(body)
	if t.Body == "" {
		return fail("no body")
	}
	start, end := strings.Index(t.CSS, "/* planted */"), strings.Index(t.CSS, "/* /planted */")
	if start >= 0 && end > start {
		t.Planted = strings.TrimSpace(t.CSS[start+len("/* planted */") : end])
	}

	switch {
	case !idPattern.MatchString(t.ID):
		return fail("missing id, or %q is not pe-<words>", t.ID)
	case filepath.Base(file) != t.ID+".html":
		return fail("the file name must be %s.html", t.ID)
	case t.Kind != TemplateBug && t.Kind != TemplateControl && t.Kind != TemplateExpected:
		return fail("kind %q is not bug, control or expected-difference", t.Kind)
	case t.Category == "":
		return fail("missing category")
	case t.Models == "":
		return fail("missing models (the difference it models)")
	}
	if t.Kind != TemplateBug {
		if t.Planted != "" || len(t.Expect) > 0 {
			return fail("a %s template has no planted rule and no expected ids", t.Kind)
		}
		return t, nil
	}
	switch {
	case !knownCategory(t.Category):
		return fail("category %q is not one of %s", t.Category, strings.Join(TemplateCategories, ", "))
	case !strings.HasPrefix(t.Source, "https://"):
		return fail("missing source link (where the difference is documented)")
	case len(t.Expect) == 0:
		return fail("missing expect (expected ids)")
	case t.Budget == 0:
		return fail("missing budget")
	case t.Planted == "":
		return fail("no planted rule between /* planted */ and /* /planted */")
	case !strings.Contains(t.Planted, PlantedClass):
		return fail("the planted rule does not select %s", PlantedClass)
	}
	for _, id := range t.Expect {
		if !strings.Contains(t.Body, `id="`+id+`"`) {
			return fail("expected id %q is not in the body", id)
		}
	}
	return t, nil
}

func knownCategory(c string) bool {
	for _, k := range TemplateCategories {
		if k == c {
			return true
		}
	}
	return false
}

// HeldOut reports whether a template is in the held-out half: the first byte
// of SHA-256 of its id is odd (design decision 3). Adding a template never
// moves another.
func HeldOut(id string) bool {
	return sha256.Sum256([]byte(id))[0]%2 == 1
}

// EnginePage is one generated page.
type EnginePage struct {
	ID       string // the page's case id, and its file name without .html
	Template *Template
	Class    string // the engine class it plants in; "" for a control or an expected difference
}

// EnginePages lists the pages of a set of templates, in a fixed order: for
// each bug template its Gecko, WebKit, Blink and control pages; for any other
// template one page.
func EnginePages(ts []Template) []EnginePage {
	var out []EnginePage
	for i := range ts {
		t := &ts[i]
		if t.Kind != TemplateBug {
			out = append(out, EnginePage{ID: t.ID, Template: t})
			continue
		}
		for _, c := range []string{ClassGecko, ClassWebKit, ClassBlink} {
			out = append(out, EnginePage{ID: t.ID + "-" + c, Template: t, Class: c})
		}
		out = append(out, EnginePage{ID: t.ID + "-control", Template: t})
	}
	return out
}

// Render writes a page: the shared shell (header, navigation and footer, as
// the original planted pages have), the user-agent script, the template's CSS
// with the planted rule for p.Class (or without it), and the body.
func (p EnginePage) Render() []byte {
	t := p.Template
	css := t.CSS
	if t.Planted != "" {
		block := css[strings.Index(css, "/* planted */"):]
		block = block[:strings.Index(block, "/* /planted */")+len("/* /planted */")]
		if p.Class == "" {
			css = strings.Replace(css, block, "", 1)
		} else {
			css = strings.Replace(css, block, strings.ReplaceAll(t.Planted, PlantedClass, "html."+p.Class), 1)
		}
	}
	dir := ""
	if t.Dir != "" {
		dir = ` dir="` + t.Dir + `"`
	}
	var b strings.Builder
	b.WriteString(`<!doctype html><html lang="en"` + dir + `><head><meta charset="utf-8"><title>` + p.ID + `</title>`)
	b.WriteString(`<script>` + EngineScript + `</script><style>` + "\n")
	b.WriteString(shellCSS)
	b.WriteString(strings.TrimSpace(css) + "\n")
	b.WriteString(`</style></head><body>` + shellHeader + `<main>` + "\n")
	b.WriteString(t.Body + "\n")
	b.WriteString(`</main>` + shellFooter + `</body></html>` + "\n")
	return []byte(b.String())
}

// The shell every page shares: the planted suite's header, navigation and
// footer, so pages carry the element counts and layout context of the
// original pages.
const shellCSS = `* { box-sizing: border-box; }
body { margin: 0; font: 16px/1.5 sans-serif; color: #222; }
header { display: flex; align-items: center; justify-content: space-between; padding: 16px 32px; border-bottom: 1px solid #ddd; }
header nav { display: flex; gap: 16px; }
main { max-width: 1100px; margin: 0 auto; padding: 32px; }
section { margin: 32px 0; }
footer { padding: 32px; border-top: 1px solid #ddd; text-align: center; color: #666; }
`

const shellHeader = `<header><strong>Acme</strong><nav id="nav"><a href="#home">Home</a><a href="#docs">Docs</a><a href="#pricing">Pricing</a><a href="#blog">Blog</a><a href="#about">About</a></nav></header>`

const shellFooter = `<footer>© 2026 Acme Inc. · <a href="#privacy">Privacy</a> · <a href="#terms">Terms</a></footer>`

// NewEnginesHandler serves the planted-engines pages of dir (EnginesDir) at
// /<page id>.html. Like NewHandler it reads every page up front, and only the
// pages the templates generate are reachable.
func NewEnginesHandler(dir string) (http.Handler, error) {
	ts, err := LoadTemplates(filepath.Join(dir, "templates"))
	if err != nil {
		return nil, err
	}
	html := map[string][]byte{}
	for _, p := range EnginePages(ts) {
		b, err := os.ReadFile(filepath.Join(dir, "pages", p.ID+".html"))
		if err != nil {
			return nil, fmt.Errorf("groundtruth: %w (run `omnisnap-lab planted gen`)", err)
		}
		html[p.ID] = b
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, ok := html[strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/"), ".html")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(b)
	}), nil
}
