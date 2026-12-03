package triage

import (
	"reflect"
	"testing"
)

// Three elements inside one shadow tree share their host's selector: the
// cause lists it once (backlog B15).
func TestInstancesNameEachSelectorOnce(t *testing.T) {
	inst := []Finding{
		{Sel: "main > my-card"}, {Sel: "div#target"}, {Sel: "main > my-card"}, {Sel: "main > my-card"},
	}
	if got, want := distinctSelectors(inst, 50), []string{"main > my-card", "div#target"}; !reflect.DeepEqual(got, want) {
		t.Errorf("instances = %q; want %q", got, want)
	}
}

// The cap counts distinct selectors, and an empty cause gives an empty list,
// not nil (the schema's instances is an array).
func TestInstancesCapAndEmpty(t *testing.T) {
	var inst []Finding
	for _, s := range []string{"a", "a", "b", "c", "c", "d"} {
		inst = append(inst, Finding{Sel: s})
	}
	if got, want := distinctSelectors(inst, 3), []string{"a", "b", "c"}; !reflect.DeepEqual(got, want) {
		t.Errorf("capped = %q; want %q", got, want)
	}
	if got := distinctSelectors(nil, 50); got == nil || len(got) != 0 {
		t.Errorf("empty = %#v; want []string{}", got)
	}
}
