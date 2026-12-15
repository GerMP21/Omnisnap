package bench

import (
	"strings"
	"testing"
)

const validSet = `{
  "name": "t", "version": "1", "source": "planted",
  "cases": [
    {"id": "bug-1", "page": "a.html", "kind": "bug", "engine": "gecko",
     "expect": ["#target"], "category": "sizing", "budget": 2,
     "provenance": {"source": "planted", "origin": "project"}},
    {"id": "control-1", "page": "b.html", "kind": "control",
     "provenance": {"source": "planted", "origin": "project"}},
    {"id": "wpt-1", "page": "c.html", "kind": "control",
     "provenance": {"source": "reference", "origin": "external", "licence": "BSD-3-Clause"}}
  ]
}`

func TestParseValid(t *testing.T) {
	s, err := Parse([]byte(validSet))
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Cases) != 3 || len(s.Hash) != 64 {
		t.Fatalf("cases %d, hash %q", len(s.Cases), s.Hash)
	}
}

func TestParseRejects(t *testing.T) {
	cases := []struct {
		name, from, to, want string
	}{
		{"bug without expected elements", `"expect": ["#target"], `, ``, `case "bug-1": missing expect`},
		{"unknown kind", `"kind": "control",
     "provenance": {"source": "planted", "origin": "project"}},
    {"id": "wpt-1"`, `"kind": "quiet",
     "provenance": {"source": "planted", "origin": "project"}},
    {"id": "wpt-1"`, `case "control-1": kind "quiet"`},
		{"duplicate id", `"id": "control-1"`, `"id": "bug-1"`, `case "bug-1": duplicate id`},
		{"external without licence", `, "licence": "BSD-3-Clause"`, ``, `case "wpt-1": missing licence`},
		{"bug without engine", `"engine": "gecko",`, ``, `case "bug-1": missing engine`},
		{"bug without budget", `, "budget": 2`, ``, `case "bug-1": missing budget`},
		{"unknown field", `"category": "sizing"`, `"category": "sizing", "colour": "red"`, `unknown field "colour"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc := strings.Replace(validSet, tc.from, tc.to, 1)
			if doc == validSet {
				t.Fatalf("the replacement did not apply")
			}
			_, err := Parse([]byte(doc))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err %v; want it to contain %q", err, tc.want)
			}
		})
	}
}
