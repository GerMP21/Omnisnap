package branded

import (
	"slices"
	"testing"
)

func TestScreenSwitches(t *testing.T) {
	if got, want := ScreenSwitches("linux", "brave"), []string{"--disable-features=BraveBlockScreenFingerprinting"}; !slices.Equal(got, want) {
		t.Errorf("brave on Linux = %q, want %q", got, want)
	}
	for _, c := range [][2]string{{"darwin", "brave"}, {"windows", "brave"}, {"linux", "chrome"}, {"linux", "edge"}, {"linux", "chromium"}} {
		if got := ScreenSwitches(c[0], c[1]); got != nil {
			t.Errorf("%s on %s = %q, want none", c[1], c[0], got)
		}
	}
}
