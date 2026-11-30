package branded

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestNeutralLaunchTable(t *testing.T) {
	switches, prefs := NeutralLaunch("brave")
	if len(switches) != 0 {
		t.Errorf("brave switches = %q, want none", switches)
	}
	got, err := json.Marshal(prefs)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"profile":{"content_settings":{"exceptions":{"shieldsAds":{"*,*":{"setting":1}},"trackers":{"*,*":{"setting":1}}}}}}`
	if string(got) != want {
		t.Errorf("brave prefs = %s\nwant          %s", got, want)
	}
	for _, id := range []string{"edge", "chrome", "chromium", "firefox", ""} {
		if s, p := NeutralLaunch(id); s != nil || p != nil {
			t.Errorf("%q = %q, %v; want no entry", id, s, p)
		}
	}
}

// A neutral launch changes the new profile only: no entry may point the
// browser at a directory of its own (the user's profile, a policy dir).
func TestNeutralLaunchStaysInTheProfile(t *testing.T) {
	for _, id := range []string{"brave", "edge", "chrome", "chromium"} {
		switches, prefs := NeutralLaunch(id)
		raw, _ := json.Marshal(prefs)
		for _, v := range append(switches, string(raw)) {
			for _, bad := range []string{"--user-data-dir", "--profile-directory", "--disk-cache-dir", "/", `\`, "~"} {
				// "*,*" patterns and JSON have no slashes; a path would.
				if strings.Contains(v, bad) {
					t.Errorf("%s: %q names a path (%q)", id, v, bad)
				}
			}
		}
	}
}

// Each call returns new values: a caller that changes them does not change
// the next launch.
func TestNeutralLaunchReturnsCopies(t *testing.T) {
	_, a := NeutralLaunch("brave")
	a["profile"] = "changed"
	if _, b := NeutralLaunch("brave"); b["profile"] == "changed" {
		t.Error("NeutralLaunch returned a shared map")
	}
}
