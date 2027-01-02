package drivers

import "testing"

func TestOnlyFragmentDiffers(t *testing.T) {
	for _, c := range []struct {
		from, to string
		want     bool
	}{
		{"", "https://a.example/#x", false},
		{"https://a.example/p#x", "https://a.example/p#x", true},
		{"https://a.example/p#/one", "https://a.example/p#/two", true},
		{"https://a.example/p", "https://a.example/p#x", true},
		{"https://a.example/p", "https://a.example/p#", true},
		// Without a fragment the browser loads the page again.
		{"https://a.example/p#x", "https://a.example/p", false},
		{"https://a.example/p", "https://a.example/p", false},
		{"https://a.example/p#x", "https://a.example/q#x", false},
		{"https://a.example/p?a#x", "https://a.example/p?b#x", false},
	} {
		if got := OnlyFragmentDiffers(c.from, c.to); got != c.want {
			t.Errorf("OnlyFragmentDiffers(%q, %q) = %v; want %v", c.from, c.to, got, c.want)
		}
	}
}
