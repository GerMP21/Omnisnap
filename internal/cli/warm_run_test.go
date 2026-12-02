package cli

import (
	"bufio"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/GerMP21/Omnisnap/internal/discovery"
	"github.com/GerMP21/Omnisnap/internal/schema"
	"github.com/GerMP21/Omnisnap/internal/schema/schematest"
)

// align-specs-with-code group 2: a run warms Brave and Edge on first use,
// before any capture browser launches (SPEC-branded.md).

func brandedMachine() *fakeMachine {
	return &fakeMachine{browsers: []discovery.Browser{blink("chrome"), blink("brave"), gecko("firefox")}}
}

func TestRunWarmsBraveBeforeTheFirstLaunch(t *testing.T) {
	m := brandedMachine()
	out := filepath.Join(t.TempDir(), "out")
	code, stdout, stderr := run(t, m, "https://example.com/", "--out", out)
	if code != ExitOK {
		t.Fatalf("exit %d; stderr %s", code, stderr)
	}
	if !slices.Equal(m.warmed, []string{"brave"}) {
		t.Fatalf("warmed %v; want brave once", m.warmed)
	}
	if m.log[0] != "warm brave" {
		t.Errorf("first machine call %q; want the warm before any launch (log %v)", m.log[0], m.log)
	}
	if !slices.Contains(m.launched, "brave") {
		t.Errorf("brave not captured: launched %v", m.launched)
	}
	for _, want := range []string{"warming brave 157.0", "https://example.com/ and https://www.wikipedia.org/", "about 16s", "--no-warm"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("stdout lacks %q:\n%s", want, stdout)
		}
	}
}

func TestRunWarmsOnlyWithoutAFreshTemplate(t *testing.T) {
	m := brandedMachine()
	m.templates = map[string]bool{"brave": true}
	if code, _, stderr := run(t, m, "https://example.com/", "--out", filepath.Join(t.TempDir(), "out")); code != ExitOK {
		t.Fatalf("exit %d; stderr %s", code, stderr)
	}
	if len(m.warmed) != 0 {
		t.Errorf("warmed %v with a fresh template", m.warmed)
	}
}

func TestRunNeverWarms(t *testing.T) {
	cases := map[string]struct {
		browsers []discovery.Browser
		args     []string
	}{
		"no branded browser": {[]discovery.Browser{blink("chrome"), blink("chromium"), gecko("firefox"), webkit("webkitgtk")}, nil},
		"--neutral":          {[]discovery.Browser{blink("chrome"), blink("brave"), blink("edge")}, []string{"--neutral"}},
		"--no-warm":          {[]discovery.Browser{blink("chrome"), blink("brave"), blink("edge")}, []string{"--no-warm"}},
		"opera":              {[]discovery.Browser{blink("chrome"), blink("opera"), blink("vivaldi")}, nil},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			m := &fakeMachine{browsers: tc.browsers}
			args := append([]string{"https://example.com/", "--out", filepath.Join(t.TempDir(), "out")}, tc.args...)
			code, stdout, stderr := run(t, m, args...)
			if code != ExitOK {
				t.Fatalf("exit %d; stderr %s", code, stderr)
			}
			if len(m.warmed) != 0 || strings.Contains(stdout, "warming") {
				t.Errorf("warmed %v; stdout:\n%s", m.warmed, stdout)
			}
			for _, n := range m.navs {
				if !strings.HasSuffix(n, " https://example.com/") {
					t.Errorf("visited a page outside the job: %s", n)
				}
			}
		})
	}
}

// --json: the warm events, every line valid, nothing else on stdout.
func TestRunWarmJSONEvents(t *testing.T) {
	m := brandedMachine()
	m.browsers = append(m.browsers, blink("edge"))
	m.failWarm = map[string]bool{"edge": true}
	code, stdout, stderr := run(t, m, "https://example.com/", "--json", "--out", filepath.Join(t.TempDir(), "out"))
	if code != ExitOK {
		t.Fatalf("exit %d; stderr %s", code, stderr)
	}
	var warms []string
	sc := bufio.NewScanner(strings.NewReader(stdout))
	for sc.Scan() {
		schematest.Validate(t, "progress", sc.Bytes())
		var h schema.Header
		if err := json.Unmarshal(sc.Bytes(), &h); err != nil {
			t.Fatalf("not JSON: %s", sc.Text())
		}
		if h.Type == schema.EventWarm {
			var ev schema.WarmEvent
			if err := json.Unmarshal(sc.Bytes(), &ev); err != nil {
				t.Fatal(err)
			}
			warms = append(warms, ev.Engine+" "+string(ev.Status))
			if ev.Status == schema.WarmStarted && len(ev.Pages) != 2 {
				t.Errorf("started event without the pages: %s", sc.Text())
			}
		}
	}
	want := []string{"brave started", "brave done", "edge started", "edge failed"}
	if !slices.Equal(warms, want) {
		t.Errorf("warm events %v; want %v", warms, want)
	}
}

// A failed warm does not stop the run: the engine is captured from a fresh
// profile and the exit code is that of the captures.
func TestRunWarmFailureKeepsGoing(t *testing.T) {
	m := brandedMachine()
	m.failWarm = map[string]bool{"brave": true}
	out := filepath.Join(t.TempDir(), "out")
	code, stdout, stderr := run(t, m, "https://example.com/", "--out", out)
	if code != ExitOK {
		t.Fatalf("exit %d; stderr %s", code, stderr)
	}
	if !strings.Contains(stdout, "brave: warm failed, capturing it from a fresh profile") {
		t.Errorf("no failure line:\n%s", stdout)
	}
	if !slices.Contains(m.launched, "brave") {
		t.Errorf("brave not captured after a failed warm: %v", m.launched)
	}
	s := readSummary(t, out)
	for _, r := range s.Results {
		if r.Engine.Engine == "brave" {
			return
		}
	}
	t.Errorf("no brave result in the summary")
}

func TestRunWarmQuiet(t *testing.T) {
	m := brandedMachine()
	m.failWarm = map[string]bool{"brave": true}
	code, stdout, stderr := run(t, m, "https://example.com/", "--quiet", "--out", filepath.Join(t.TempDir(), "out"))
	if code != ExitOK {
		t.Fatalf("exit %d; stderr %s", code, stderr)
	}
	for _, want := range []string{"warming brave 157.0", "brave: warm failed"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr lacks %q under --quiet:\n%s", want, stderr)
		}
		if strings.Contains(stdout, want) {
			t.Errorf("stdout has %q under --quiet", want)
		}
	}
}

// Ctrl-C while warming: exit 130, no summary, no template, nothing launched.
func TestRunWarmInterrupted(t *testing.T) {
	m := brandedMachine()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	m.cancel, m.cancelAt = cancel, "warm brave"
	out := filepath.Join(t.TempDir(), "out")
	var stdout, stderr strings.Builder
	code := main0(ctx, []string{"omnisnap", "https://example.com/", "--out", out}, &stdout, &stderr, m.env())
	if code != ExitInterrupted {
		t.Fatalf("exit %d; want %d (stderr %s)", code, ExitInterrupted, stderr.String())
	}
	if len(m.launched) != 0 {
		t.Errorf("launched %v after the interrupt", m.launched)
	}
	if m.templates["brave"] {
		t.Error("a template was recorded for the interrupted warm")
	}
	if _, err := os.Stat(filepath.Join(out, "summary.json")); err == nil {
		t.Error("summary.json written after the interrupt")
	}
}

// implement-neutral-profile task 2.4: a neutral run never copies a template,
// so it does not warm one: no warm call, no warm event, no template written.
// The same run without --neutral warms Brave first.
func TestNeutralRunDoesNotWarm(t *testing.T) {
	for _, neutral := range []bool{true, false} {
		m := brandedMachine()
		args := []string{"https://example.com/", "--json", "--out", filepath.Join(t.TempDir(), "out"), "--runs", "1"}
		if neutral {
			args = append(args, "--neutral")
		}
		code, stdout, stderr := run(t, m, args...)
		if code != ExitOK {
			t.Fatalf("neutral=%v: exit %d; stderr %s", neutral, code, stderr)
		}
		warmEvents := 0
		sc := bufio.NewScanner(strings.NewReader(stdout))
		for sc.Scan() {
			var h schema.Header
			if err := json.Unmarshal(sc.Bytes(), &h); err == nil && h.Type == schema.EventWarm {
				warmEvents++
			}
		}
		if neutral {
			if len(m.warmed) != 0 || warmEvents != 0 || len(m.templates) != 0 {
				t.Errorf("--neutral: warmed %v, %d warm events, templates %v; want none", m.warmed, warmEvents, m.templates)
			}
		} else if !slices.Equal(m.warmed, []string{"brave"}) || warmEvents == 0 || !m.templates["brave"] {
			t.Errorf("without --neutral: warmed %v, %d warm events, templates %v; want brave warmed", m.warmed, warmEvents, m.templates)
		}
	}
}
