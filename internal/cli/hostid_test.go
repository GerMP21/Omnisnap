package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GerMP21/Omnisnap/internal/schema"
)

// settle-public-surface-questions group 5 (backlog B7 row 3): --host-id and
// the job field hostId name the machine in host.json and in every result.

func TestHostIDFlag(t *testing.T) {
	m := &fakeMachine{browsers: fiveEngines()[:2]}
	out := t.TempDir()
	if code, _, stderr := run(t, m, "https://example.com/", "--out", out, "--quiet", "--runs", "1", "--host-id", "laptop"); code != ExitOK {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	b, err := os.ReadFile(filepath.Join(out, "host.json"))
	if err != nil {
		t.Fatal(err)
	}
	var h schema.Host
	if err := json.Unmarshal(b, &h); err != nil {
		t.Fatal(err)
	}
	if h.ID != "laptop" {
		t.Errorf("host.json machine id %q; want laptop", h.ID)
	}
	s := readSummary(t, out)
	if len(s.Results) == 0 {
		t.Fatal("no results")
	}
	for _, r := range s.Results {
		if r.Host.ID != "laptop" {
			t.Errorf("result %s/%s host id %q; want laptop", r.Page.Slug, r.Engine.Engine, r.Host.ID)
		}
	}
}

// The flag wins over the job file's hostId; without either, no id.
func TestHostIDFromTheJobFile(t *testing.T) {
	dir := t.TempDir()
	job := filepath.Join(dir, "job.json")
	if err := os.WriteFile(job, []byte(`{"pages":[{"url":"https://example.com/"}],"runs":1,"hostId":"ci-runner"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		args []string
		want string
	}{{nil, "ci-runner"}, {[]string{"--host-id", "laptop"}, "laptop"}} {
		m := &fakeMachine{browsers: fiveEngines()[:2]}
		out := t.TempDir()
		args := append([]string{"run", job, "--out", out, "--quiet"}, tc.args...)
		if code, _, stderr := run(t, m, args...); code != ExitOK {
			t.Fatalf("%v: exit %d: %s", tc.args, code, stderr)
		}
		if got := readSummary(t, out).Results[0].Host.ID; got != tc.want {
			t.Errorf("%v: host id %q; want %q", tc.args, got, tc.want)
		}
	}
	m := &fakeMachine{browsers: fiveEngines()[:2]}
	out := t.TempDir()
	if code, _, stderr := run(t, m, "https://example.com/", "--out", out, "--quiet", "--runs", "1"); code != ExitOK {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	b, err := os.ReadFile(filepath.Join(out, "host.json"))
	if err != nil {
		t.Fatal(err)
	}
	var h schema.Host
	if err := json.Unmarshal(b, &h); err != nil {
		t.Fatal(err)
	}
	if h.ID != "" {
		t.Errorf("host.json has machine id %q without --host-id", h.ID)
	}
}

func TestInvalidHostIDIsAUsageError(t *testing.T) {
	for _, id := range []string{"Laptop", "-x", "a b", strings.Repeat("a", 41), "café"} {
		m := &fakeMachine{browsers: fiveEngines()}
		code, _, stderr := run(t, m, "https://example.com/", "--out", t.TempDir(), "--host-id", id)
		if code != ExitUsage || !strings.Contains(stderr, "host id") {
			t.Errorf("--host-id %q: exit %d, stderr %q; want %d naming the host id", id, code, stderr, ExitUsage)
		}
		if len(m.launched) != 0 {
			t.Errorf("--host-id %q: launched %v; want nothing", id, m.launched)
		}
	}
}
