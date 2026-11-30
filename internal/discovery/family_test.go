package discovery

import (
	"testing"

	"github.com/GerMP21/Omnisnap/internal/schema"
)

func TestFamilyOf(t *testing.T) {
	for _, k := range catalog {
		if got := FamilyOf(k.id); got != k.family {
			t.Errorf("FamilyOf(%q) = %q; want %q", k.id, got, k.family)
		}
	}
	for id, want := range map[string]schema.Family{
		"chrome": schema.FamilyBlink, "edge": schema.FamilyBlink, "brave": schema.FamilyBlink,
		"firefox": schema.FamilyGecko, "firefox-esr": schema.FamilyGecko,
		"webkitgtk": schema.FamilyWebKit, "wpe": schema.FamilyWebKit,
		"safari": schema.FamilyWebKit, "webkit": schema.FamilyWebKit,
		"netscape": "", "": "",
	} {
		if got := FamilyOf(id); got != want {
			t.Errorf("FamilyOf(%q) = %q; want %q", id, got, want)
		}
	}
}
