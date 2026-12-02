package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GerMP21/Omnisnap/internal/schema"
)

const fixtures = "../../../../testdata/schema"

func runCmd(t *testing.T, args ...string) (int, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := run(args, &out, &errb)
	return code, out.String() + errb.String()
}

// TestValidateCommand: every valid fixture exits 0 with "ok", every invalid
// one exits 1 and names itself, by -schema; and the schema is picked from
// $schema, the bundle name and the .ndjson suffix.
func TestValidateCommand(t *testing.T) {
	for _, name := range schema.Names {
		for _, kind := range []string{"valid", "invalid"} {
			files, _ := filepath.Glob(filepath.Join(fixtures, name, kind, "*.json"))
			if len(files) == 0 {
				t.Errorf("no %s fixtures for %s", kind, name)
			}
			for _, f := range files {
				code, out := runCmd(t, "-schema", name, f)
				want := map[string]int{"valid": 0, "invalid": 1}[kind]
				if code != want {
					t.Errorf("%s: exit %d, want %d\n%s", f, code, want, out)
				}
				if kind == "valid" && !strings.Contains(out, "ok "+f) {
					t.Errorf("%s: no ok line: %s", f, out)
				}
				if kind == "invalid" && !strings.Contains(out, f+": not a valid "+name) {
					t.Errorf("%s: the file is not named: %s", f, out)
				}
			}
		}
	}

	t.Run("progress stream", func(t *testing.T) {
		// A stream of real events: the valid progress fixtures, one per line.
		// (testdata/progress/three-engines-planted.ndjson is not one: the e2e
		// test strips ts, ms and version before comparing, so the command
		// rightly rejects its lines.)
		files, _ := filepath.Glob(filepath.Join(fixtures, "progress", "valid", "*.json"))
		var lines []string
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			var buf bytes.Buffer
			if err := json.Compact(&buf, b); err != nil {
				t.Fatal(err)
			}
			lines = append(lines, buf.String())
		}
		if len(lines) < 3 {
			t.Fatalf("%d progress fixtures", len(lines))
		}
		dir := t.TempDir()
		good := filepath.Join(dir, "good.ndjson")
		if err := os.WriteFile(good, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if code, out := runCmd(t, good); code != 0 || out != "ok "+good+"\n" {
			t.Errorf("exit %d: %s", code, out)
		}
		lines[2] = `{"type":"engine","engine":"webkitgtk","status":"maybe"}`
		bad := filepath.Join(dir, "bad.ndjson")
		if err := os.WriteFile(bad, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		code, out := runCmd(t, bad)
		if code != 1 || !strings.Contains(out, bad+":3: not a valid progress") || strings.Contains(out, ":2:") {
			t.Errorf("exit %d, want 1 naming line 3 only: %s", code, out)
		}
	})

	t.Run("by name and $schema", func(t *testing.T) {
		dir := t.TempDir()
		host := readFixture(t, "host", "valid")
		summary := readFixture(t, "summary", "valid")
		capture := readFixture(t, "capture", "valid")
		findings := readFixture(t, "findings", "valid")
		config := readFixture(t, "config", "valid")
		write := func(name string, b []byte) string {
			p := filepath.Join(dir, name)
			if err := os.WriteFile(p, b, 0o644); err != nil {
				t.Fatal(err)
			}
			return p
		}
		files := []string{write("host.json", host), write("summary.json", summary), write("firefox-a.json", capture), write("findings.json", findings), write("omnisnap.config.json", config)}
		// A summary under another name still validates by its $schema.
		if bytes.Contains(summary, []byte(`"$schema"`)) {
			files = append(files, write("renamed.json", summary))
		}
		code, out := runCmd(t, files...)
		if code != 0 || strings.Count(out, "ok ") != len(files) {
			t.Errorf("exit %d: %s", code, out)
		}
		// -schema overrides the name: the capture is not a valid host.
		if code, out := runCmd(t, "-schema", "host", files[2]); code != 1 || !strings.Contains(out, "not a valid host") {
			t.Errorf("-schema host on a capture: exit %d: %s", code, out)
		}
	})

	t.Run("usage", func(t *testing.T) {
		dir := t.TempDir()
		unknown := filepath.Join(dir, "notes.json")
		if err := os.WriteFile(unknown, []byte(`{"a":1}`), 0o644); err != nil {
			t.Fatal(err)
		}
		if code, out := runCmd(t, unknown); code != 2 || !strings.Contains(out, "cannot tell the schema") {
			t.Errorf("unknown file: exit %d: %s", code, out)
		}
		if code, _ := runCmd(t); code != 2 {
			t.Errorf("no files: exit %d", code)
		}
		if code, out := runCmd(t, "-schema", "nope", unknown); code != 2 || !strings.Contains(out, `no schema "nope"`) {
			t.Errorf("bad -schema: exit %d: %s", code, out)
		}
		if code, _ := runCmd(t, filepath.Join(dir, "missing.json")); code != 2 {
			t.Errorf("missing file: exit %d", code)
		}
	})
}

// readFixture returns the first fixture of a schema's directory.
func readFixture(t *testing.T, name, kind string) []byte {
	t.Helper()
	files, _ := filepath.Glob(filepath.Join(fixtures, name, kind, "*.json"))
	if len(files) == 0 {
		t.Fatalf("no %s/%s fixture", name, kind)
	}
	b, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	return b
}
