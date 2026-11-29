package branded

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/GerMP21/Omnisnap/internal/process"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

// writeTree writes files (path -> body) under root.
func writeTree(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// withComponentDirs replaces the component table for one test.
func withComponentDirs(t *testing.T, dirs map[string][]string) {
	t.Helper()
	orig := componentDirs
	componentDirs = dirs
	t.Cleanup(func() { componentDirs = orig })
}

func TestScanComponents(t *testing.T) {
	withComponentDirs(t, map[string][]string{"edge": {"Trust Protection Lists", "Missing Lists", "Nameless"}})
	profile := t.TempDir()
	writeTree(t, profile, map[string]string{
		// The highest version wins, compared by number (1.0.0.62 > 1.0.0.9),
		// and only a version directory with a manifest counts.
		"Trust Protection Lists/1.0.0.9/manifest.json":  `{"name": "Old"}`,
		"Trust Protection Lists/1.0.0.62/manifest.json": `{"name": "Trust Protection Lists"}`,
		"Trust Protection Lists/1.0.0.70/readme.txt":    "no manifest",
		"Trust Protection Lists/latest/manifest.json":   `{"name": "Not a version"}`,
		"Trust Protection Lists/1.0.0.99.tmp/x":         "",
		"Nameless/2.1/manifest.json":                    `{}`,
		"Unlisted Component/9.9/manifest.json":          `{"name": "Unlisted"}`,
	})
	got := scanComponents(profile, "edge")
	want := []schema.Component{{Name: "Trust Protection Lists", Version: "1.0.0.62"}, {Name: "Nameless", Version: "2.1"}}
	if !slices.Equal(got, want) {
		t.Errorf("scan = %v; want %v", got, want)
	}
	if got := scanComponents(t.TempDir(), "edge"); got == nil || len(got) != 0 {
		t.Errorf("a profile with no component directories = %#v; want empty, not nil", got)
	}
	if got := scanComponents(profile, "opera"); got != nil {
		t.Errorf("a browser without a table = %v; want nil", got)
	}
}

func TestCompareVersions(t *testing.T) {
	for _, tc := range []struct {
		a, b string
		sign int
	}{{"1.0.0.62", "1.0.0.9", 1}, {"1.2", "1.2.0", 0}, {"1.10", "1.9.9", 1}, {"0.9", "1", -1}} {
		got := compareVersions(tc.a, tc.b)
		if (got > 0) != (tc.sign > 0) || (got < 0) != (tc.sign < 0) {
			t.Errorf("compareVersions(%q, %q) = %d; want sign %d", tc.a, tc.b, got, tc.sign)
		}
	}
}

// A warm records the components in omnisnap-template.json, which Find reads
// and the copy made for a capture leaves out.
func TestWarmRecordsComponents(t *testing.T) {
	withComponentDirs(t, map[string][]string{"brave": {"adblock"}})
	cache := t.TempDir()
	profile := t.TempDir()
	writeTree(t, profile, map[string]string{"adblock/1.0.40/manifest.json": `{"name": "Brave Ad Block Updater"}`})
	withFakeWarm(t, &fakeWarm{profile: profile})
	o := warmOpts(cache)
	tpl, err := Warm(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	want := []schema.Component{{Name: "Brave Ad Block Updater", Version: "1.0.40"}}
	if !slices.Equal(tpl.Components, want) {
		t.Errorf("Warm components = %v; want %v", tpl.Components, want)
	}
	if info, err := os.Stat(tpl.Dir); err != nil || !info.ModTime().Equal(o.Now) {
		t.Errorf("template mtime %v, %v; want the warm time %v (the file is written before Chtimes)", info.ModTime(), err, o.Now)
	}
	got, err := Find(cache, "brave", o.Version, o.Now.Add(time.Hour))
	if err != nil || got == nil || !slices.Equal(got.Components, want) {
		t.Fatalf("Find = %+v, %v; want components %v", got, err, want)
	}
	run := filepath.Join(t.TempDir(), "run")
	if err := process.CopyProfile(tpl.Dir, run); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(run, process.TemplateMetaFile)); err == nil {
		t.Error("the copy made for a capture has omnisnap-template.json")
	}
	if _, err := os.Stat(filepath.Join(run, "adblock", "1.0.40", "manifest.json")); err != nil {
		t.Errorf("the component was not copied: %v", err)
	}
}

// A template warmed before the file existed (v0.2.0-rc.5) has no components.
func TestFindWithoutTemplateMeta(t *testing.T) {
	cache := t.TempDir()
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	dir := TemplateDir(cache, "edge", "157.0.4341.60")
	writeTree(t, dir, map[string]string{"Local State": "{}"})
	if err := os.Chtimes(dir, now, now); err != nil {
		t.Fatal(err)
	}
	got, err := Find(cache, "edge", "157.0.4341.60", now.Add(time.Hour))
	if err != nil || got == nil {
		t.Fatalf("Find = %v, %v", got, err)
	}
	if got.Components != nil {
		t.Errorf("components %v; want none", got.Components)
	}
}
