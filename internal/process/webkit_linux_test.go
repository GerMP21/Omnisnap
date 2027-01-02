//go:build linux

package process

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestWebKitFontArgs(t *testing.T) {
	got := strings.Join(webkitFontArgs(false), " ")
	want := "--automation --default-font-family=Liberation Serif --serif-font-family=Liberation Serif " +
		"--sans-serif-font-family=Liberation Sans --monospace-font-family=Noto Sans Mono"
	if got != want {
		t.Errorf("webkitFontArgs =\n  %s\nwant\n  %s", got, want)
	}
	if got := strings.Join(webkitFontArgs(true), " "); got != "--automation" {
		t.Errorf("webkitFontArgs(no parity) = %q", got)
	}
}

// The private display has no desktop session, so GDK must not wait on portals;
// a developer's own GDK_DEBUG flags are kept.
func TestGDKDebugNoPortals(t *testing.T) {
	for _, tc := range []struct{ inherited, want string }{
		{"", "GDK_DEBUG=no-portals"},
		{"misc", "GDK_DEBUG=misc,no-portals"},
		{"events:dnd", "GDK_DEBUG=events:dnd,no-portals"},
	} {
		if got := gdkDebugNoPortals(tc.inherited); got != tc.want {
			t.Errorf("gdkDebugNoPortals(%q) = %q, want %q", tc.inherited, got, tc.want)
		}
	}
}

// The environment decides what is measured (SPEC-process.md): GTK must not
// read the desktop's settings, with or without a private display.
func TestWebKitEnvIgnoresTheDesktop(t *testing.T) {
	for name, d := range map[string]*Display{"desktop": nil, "private display": {socket: "s", runtime: "r"}} {
		if env := webkitEnv(d); !slices.Contains(env, "GSETTINGS_BACKEND=memory") {
			t.Errorf("%s: env %q does not keep GTK from the desktop's settings", name, env)
		}
	}
}

// fakeWeston puts a weston that prints help on PATH, and counts its runs.
func fakeWeston(t *testing.T, help string) (runs func() int) {
	t.Helper()
	dir := t.TempDir()
	script := "#!/bin/sh\necho run >> " + dir + "/runs\necho '" + help + "'\n"
	if err := os.WriteFile(filepath.Join(dir, "weston"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv(headlessEnv, "")
	return func() int {
		b, _ := os.ReadFile(filepath.Join(dir, "runs"))
		return strings.Count(string(b), "run")
	}
}

func TestPointerWarning(t *testing.T) {
	runs := fakeWeston(t, "  --height=HEIGHT")
	for range 2 {
		if w := PointerWarning(); !strings.Contains(w, "webkitgtk") || !strings.Contains(w, "Weston 15") {
			t.Errorf("without the option: %q", w)
		}
	}
	if runs() != 1 {
		t.Errorf("weston --help ran %d times; want once per process", runs())
	}
	t.Setenv(headlessEnv, "0")
	if w := PointerWarning(); w != "" {
		t.Errorf("on the desktop: %q", w)
	}
	fakeWeston(t, "  --fake-seat  Use a fake seat for compatibility")
	if w := PointerWarning(); w != "" {
		t.Errorf("with the option: %q", w)
	}
}

func TestEnglishEnv(t *testing.T) {
	if got := englishEnv("linux"); !slices.Equal(got, []string{"LC_ALL=en_US.UTF-8", "LANG=en_US.UTF-8", "LANGUAGE=en_US"}) {
		t.Errorf("englishEnv(linux) = %q", got)
	}
	if got := englishEnv("darwin"); got != nil {
		t.Errorf("englishEnv(darwin) = %q", got)
	}
}
