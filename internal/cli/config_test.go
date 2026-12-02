package cli

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GerMP21/Omnisnap/internal/discovery"
	"github.com/GerMP21/Omnisnap/internal/schema"
	"github.com/GerMP21/Omnisnap/internal/schema/schematest"
)

// settle-public-surface-questions group 8 (backlog B7 row 5): the settings
// come from the flags, then the job file, then omnisnap.config.json in the
// working directory, then the defaults (the job-configuration delta).

// inProject makes a fresh working directory holding the given files.
func inProject(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)
	return dir
}

// runsOf runs omnisnap with args and returns the job's runs from summary.json
// and the human output.
func runsOf(t *testing.T, args ...string) (int, string) {
	t.Helper()
	out := filepath.Join(t.TempDir(), "out")
	m := &fakeMachine{browsers: fiveEngines()}
	code, stdout, stderr := run(t, m, append(args, "--out", out, "--max-browsers", "5")...)
	if code != ExitOK {
		t.Fatalf("exit %d; stderr %s", code, stderr)
	}
	return *readSummary(t, out).Job.Runs, stdout
}

func TestConfigFileInTheWorkingDirectory(t *testing.T) {
	inProject(t, map[string]string{configName: `{"runs": 3}`})
	out := filepath.Join(t.TempDir(), "out")
	m := &fakeMachine{browsers: fiveEngines()}
	code, stdout, stderr := run(t, m, "https://localhost:3000/", "--out", out, "--max-browsers", "5")
	if code != ExitOK {
		t.Fatalf("exit %d; stderr %s", code, stderr)
	}
	if runs := *readSummary(t, out).Job.Runs; runs != 3 {
		t.Errorf("runs %d; want the config's 3", runs)
	}
	navs := map[string]int{}
	for _, n := range m.navs {
		navs[strings.Fields(n)[0]]++
	}
	for _, b := range fiveEngines() {
		if navs[b.ID] != 3 {
			t.Errorf("%s navigated %d times; want 3 (navs %v)", b.ID, navs[b.ID], m.navs)
		}
	}
	if !strings.Contains(stdout, "config: "+configName) {
		t.Errorf("the run does not name the config file:\n%s", stdout)
	}
}

func TestConfigPrecedence(t *testing.T) {
	cases := map[string]struct {
		files map[string]string
		args  []string
		want  int
	}{
		"a flag overrides the config":       {map[string]string{configName: `{"runs": 3}`}, []string{"https://localhost:3000/", "--runs", "1"}, 1},
		"the job file overrides the config": {map[string]string{configName: `{"runs": 3}`, "job.json": `{"pages":[{"url":"https://localhost:3000/"}],"runs":1}`}, []string{"run", "job.json"}, 1},
		"the config fills the job file":     {map[string]string{configName: `{"runs": 3}`, "job.json": `{"pages":[{"url":"https://localhost:3000/"}]}`}, []string{"run", "job.json"}, 3},
		"--no-config":                       {map[string]string{configName: `{"runs": 3}`}, []string{"https://localhost:3000/", "--no-config"}, 2},
		"omnisnap.json is not a config":     {map[string]string{"omnisnap.json": `{"runs": 5}`}, []string{"https://localhost:3000/"}, 2},
		"--config names another file":       {map[string]string{"ci.json": `{"runs": 4}`, configName: `{"runs": 3}`}, []string{"https://localhost:3000/", "--config", "ci.json"}, 4},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			inProject(t, tc.files)
			got, stdout := runsOf(t, tc.args...)
			if got != tc.want {
				t.Errorf("runs %d; want %d", got, tc.want)
			}
			if strings.Contains(name, "no-config") || strings.Contains(name, "omnisnap.json") {
				if strings.Contains(stdout, "config:") {
					t.Errorf("names a config file it did not read:\n%s", stdout)
				}
			}
		})
	}
}

// Every config problem exits 1 before discovery, naming the file (and the
// field, where there is one).
func TestInvalidConfigIsAUsageError(t *testing.T) {
	cases := map[string]struct {
		files map[string]string
		args  []string
		want  []string
	}{
		"an unknown field":   {map[string]string{configName: `{"run": 3}`}, nil, []string{configName, `"run"`}},
		"pages":              {map[string]string{configName: `{"pages": [{"url": "https://example.com/"}]}`}, nil, []string{configName, `"pages"`}},
		"output":             {map[string]string{configName: `{"output": "x"}`}, nil, []string{configName, `"output"`}},
		"runs out of bounds": {map[string]string{configName: `{"runs": 11}`}, nil, []string{configName, "runs 11"}},
		"a bad host id":      {map[string]string{configName: `{"hostId": "Laptop"}`}, nil, []string{configName, "host id"}},
		"not JSON":           {map[string]string{configName: `runs: 3`}, nil, []string{configName}},
		"a missing --config": {nil, []string{"--config", "nope.json"}, []string{"nope.json"}},
		"both config flags":  {nil, []string{"--config", "a.json", "--no-config"}, []string{"--no-config"}},
		"in a run of a job":  {map[string]string{configName: `{"run": 3}`, "job.json": `{"pages":[{"url":"https://localhost:3000/"}]}`}, []string{"run", "job.json"}, []string{configName}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			inProject(t, tc.files)
			m := &fakeMachine{browsers: fiveEngines()}
			e := m.env()
			found := false
			e.find = func(context.Context) ([]discovery.Browser, error) { found = true; return m.browsers, nil }
			args := tc.args
			if len(args) == 0 || args[0] != "run" {
				args = append([]string{"https://localhost:3000/"}, args...)
			}
			var stdout, stderr bytes.Buffer
			code := main0(context.Background(), append([]string{"omnisnap"}, args...), &stdout, &stderr, e)
			if code != ExitUsage {
				t.Fatalf("exit %d; want %d (stderr %s)", code, ExitUsage, stderr.String())
			}
			if found {
				t.Error("discovery ran before the config error")
			}
			for _, w := range tc.want {
				if !strings.Contains(stderr.String(), w) {
					t.Errorf("stderr %q does not name %q", stderr.String(), w)
				}
			}
		})
	}
}

// Under --json the job event names the config file, and every line validates.
func TestJobEventNamesTheConfig(t *testing.T) {
	inProject(t, map[string]string{configName: `{"runs": 1}`})
	m := &fakeMachine{browsers: fiveEngines()}
	code, stdout, stderr := run(t, m, "https://localhost:3000/", "--json", "--out", filepath.Join(t.TempDir(), "out"), "--max-browsers", "5")
	if code != ExitOK {
		t.Fatalf("exit %d; stderr %s", code, stderr)
	}
	sc := bufio.NewScanner(strings.NewReader(stdout))
	for sc.Scan() {
		schematest.Validate(t, "progress", sc.Bytes())
		var ev schema.JobEvent
		if json.Unmarshal(sc.Bytes(), &ev) == nil && ev.Type == schema.EventJob {
			if ev.Config != configName {
				t.Errorf("job event config %q; want %q", ev.Config, configName)
			}
			return
		}
	}
	t.Error("no job event")
}
