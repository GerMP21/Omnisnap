package triage

import "testing"

// A cause's title is plain words: the kinds that end in an engine id name the
// browser as people write it, and overflow says which way (a PR comment showed
// "only in chrome" and "Width differs + overflow y", run 47356638015).
func TestTitleOfNamesEveryKind(t *testing.T) {
	for _, tc := range []struct {
		kinds []string
		want  string
	}{
		{[]string{"width"}, "Width differs"},
		{[]string{"only-in-chrome"}, "Only in Chrome"},
		{[]string{"hidden-in-firefox"}, "Hidden in Firefox"},
		{[]string{"truncated-in-webkitgtk"}, "Truncated in WebKitGTK"},
		{[]string{"width", "overflow-y"}, "Width differs + Overflows downwards"},
		{[]string{"height", "overflow-x"}, "Height differs + Overflows sideways"},
		{[]string{"only-in-b"}, "Only in b"},
		{[]string{"some-new-kind"}, "some new kind"},
	} {
		if got := titleOf(tc.kinds); got != tc.want {
			t.Errorf("titleOf(%v) = %q; want %q", tc.kinds, got, tc.want)
		}
	}
}
