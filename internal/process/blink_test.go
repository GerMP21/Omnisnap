package process

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// The launch flags are the spec's, exactly: they change what is measured
// (SPEC-process.md, "Ask first").
func TestBlinkArgsMatchTheSpec(t *testing.T) {
	spec, err := os.ReadFile("../../specs/SPEC-process.md")
	if err != nil {
		t.Fatal(err)
	}
	var row string
	for _, line := range strings.Split(string(spec), "\n") {
		if strings.HasPrefix(line, "| Blink |") {
			row = line
		}
	}
	if row == "" {
		t.Fatal("no Blink row in SPEC-process.md")
	}
	var want []string
	for _, m := range regexp.MustCompile("`([^`]+)`").FindAllStringSubmatch(row, -1) {
		want = append(want, strings.ReplaceAll(m[1], "<temp>", "/tmp/p"))
	}
	if got := blinkArgs("/tmp/p"); !slices.Equal(got, want) {
		t.Errorf("blinkArgs = %q\nspec      = %q", got, want)
	}
}

func TestNewTempDirHasOwnerLock(t *testing.T) {
	root := t.TempDir()
	d, err := newTempDir(root)
	if err != nil {
		t.Fatal(err)
	}
	base := filepath.Base(d.dir)
	if !strings.HasPrefix(base, "omnisnap-"+strconv.Itoa(os.Getpid())+"-") {
		t.Errorf("dir %s: want omnisnap-<pid>-<n>", base)
	}
	lock, err := os.ReadFile(filepath.Join(d.dir, ownerLock))
	if err != nil || strings.TrimSpace(string(lock)) != strconv.Itoa(os.Getpid()) {
		t.Errorf("owner.lock = %q, %v; want this pid", lock, err)
	}
	if info, err := os.Stat(d.profile()); err != nil || !info.IsDir() {
		t.Errorf("profile dir: %v", err)
	}
	if err := d.remove(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(d.dir); !os.IsNotExist(err) {
		t.Errorf("dir still exists after remove: %v", err)
	}
}

func TestParseDevToolsActivePort(t *testing.T) {
	got, err := parseDevToolsActivePort("43117\n/devtools/browser/0f2c-aa\n")
	if err != nil || got != "ws://127.0.0.1:43117/devtools/browser/0f2c-aa" {
		t.Errorf("got %q, %v", got, err)
	}
	for _, bad := range []string{"", "43117\n", "x\n/devtools/browser/1\n", "43117\nbrowser\n"} {
		if _, err := parseDevToolsActivePort(bad); err == nil {
			t.Errorf("%q: want an error", bad)
		}
	}
}

// Empty options are the plain launch, switch for switch, so a run without
// --neutral is unchanged by construction (implement-neutral-profile, task 2.1).
func TestBlinkOptionsKeepThePlainLaunch(t *testing.T) {
	for _, headless := range []bool{true, false} {
		if got, want := blinkLaunchArgs("/tmp/p", headless, BlinkOptions{}), blinkArgsMode("/tmp/p", headless); !slices.Equal(got, want) {
			t.Errorf("headless=%v: empty options = %q, want %q", headless, got, want)
		}
	}
	got := blinkLaunchArgs("/tmp/p", true, BlinkOptions{Switches: []string{"--a", "--b=1"}})
	if want := append(blinkArgs("/tmp/p"), "--a", "--b=1"); !slices.Equal(got, want) {
		t.Errorf("with switches = %q, want %q", got, want)
	}
}

func TestSeedPrefs(t *testing.T) {
	profile := t.TempDir()
	if err := seedPrefs(profile, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(profile, "Default")); !os.IsNotExist(err) {
		t.Fatalf("no prefs still created Default/: %v", err)
	}
	prefs := map[string]any{"profile": map[string]any{"content_settings": map[string]any{"exceptions": map[string]any{"trackers": map[string]any{"*,*": map[string]any{"setting": 1}}}}}}
	if err := seedPrefs(profile, prefs); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(profile, "Default", "Preferences"))
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"profile":{"content_settings":{"exceptions":{"trackers":{"*,*":{"setting":1}}}}}}`; string(b) != want {
		t.Errorf("Preferences = %s, want %s", b, want)
	}
}
