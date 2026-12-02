package cli

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/GerMP21/Omnisnap/internal/schema/schematest"
)

// settle-public-surface-questions group 4 (backlog B7 row 1): the messages
// the human output prints as warnings, hints or skip notes are also warning
// events under --json.

// warnings validates every line of a --json stream and returns its warning
// events.
func warnings(t *testing.T, stdout string) []struct{ Message, Engine, Page string } {
	t.Helper()
	var got []struct{ Message, Engine, Page string }
	for _, l := range strings.Split(strings.TrimSpace(stdout), "\n") {
		schematest.Validate(t, "progress", []byte(l))
		var ev struct{ Type, Message, Engine, Page string }
		if err := json.Unmarshal([]byte(l), &ev); err != nil {
			t.Fatalf("%s: %v", l, err)
		}
		if ev.Type == "warning" {
			got = append(got, struct{ Message, Engine, Page string }{ev.Message, ev.Engine, ev.Page})
		}
	}
	return got
}

func TestSkippedEngineIsAWarningEvent(t *testing.T) {
	m := &fakeMachine{browsers: fiveEngines()}
	code, stdout, stderr := run(t, m, "https://example.com/", "--out", t.TempDir(), "--json", "--runs", "1", "--engines", "chrome,firefox,opera")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	found := false
	for _, w := range warnings(t, stdout) {
		if w.Engine == "opera" && strings.HasPrefix(w.Message, "skipped opera: ") {
			found = true
		}
	}
	if !found {
		t.Errorf("no warning event for the skipped opera in:\n%s", stdout)
	}
}

func TestResumedPageIsAWarningEvent(t *testing.T) {
	m := &fakeMachine{browsers: fiveEngines()}
	out := t.TempDir()
	if code, _, stderr := run(t, m, "https://example.com/", "--out", out, "--quiet", "--runs", "1"); code != ExitOK {
		t.Fatalf("first run: exit %d: %s", code, stderr)
	}
	code, stdout, stderr := run(t, m, "https://example.com/", "--out", out, "--json", "--runs", "1", "--resume")
	if code != ExitOK {
		t.Fatalf("resumed run: exit %d: %s", code, stderr)
	}
	// One note per engine group, as in the human output (five engines, at
	// most three live: two groups).
	skips := 0
	for _, w := range warnings(t, stdout) {
		if w.Page != "" {
			skips++
			if w.Page != "example.com" || w.Message != "skip example.com: already done" {
				t.Errorf("warning %+v; want page example.com, already done", w)
			}
		}
	}
	if skips == 0 {
		t.Errorf("no warning event for the resumed page in:\n%s", stdout)
	}
}

func TestSingleFamilyHintIsAWarningEvent(t *testing.T) {
	m := &fakeMachine{browsers: fiveEngines()[:1]}
	code, stdout, stderr := run(t, m, "https://example.com/", "--out", t.TempDir(), "--json", "--runs", "1")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	found := false
	for _, w := range warnings(t, stdout) {
		found = found || (strings.HasPrefix(w.Message, "hint: only one engine family") && w.Engine == "" && w.Page == "")
	}
	if !found {
		t.Errorf("no warning event for the single-family hint in:\n%s", stdout)
	}
}
