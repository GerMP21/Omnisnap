package cli

import (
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

// align-specs-with-code Decision 3: each engine records its own profile,
// warm (with the template's components) when its browser ran from a copy of
// a warmed template, else fresh. Under --neutral (implement-neutral-profile
// task 2.5) every Blink engine is neutral, a template or not, and Gecko and
// WebKit, whose launch neutral mode does not change, are fresh.
func TestPerEngineProfile(t *testing.T) {
	cases := map[string]struct {
		templates map[string]bool
		args      []string
		want      map[string]schema.Profile
	}{
		"brave from a template": {map[string]bool{"brave": true}, nil,
			map[string]schema.Profile{"chrome": schema.ProfileFresh, "brave": schema.ProfileWarm, "firefox": schema.ProfileFresh}},
		"--neutral, no template": {nil, []string{"--neutral"},
			map[string]schema.Profile{"chrome": schema.ProfileNeutral, "brave": schema.ProfileNeutral, "firefox": schema.ProfileFresh}},
		"--neutral with a template": {map[string]bool{"brave": true}, []string{"--neutral"},
			map[string]schema.Profile{"chrome": schema.ProfileNeutral, "brave": schema.ProfileNeutral, "firefox": schema.ProfileFresh}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			m := brandedMachine()
			m.templates = tc.templates
			out := filepath.Join(t.TempDir(), "out")
			args := append([]string{"https://example.com/", "--out", out, "--runs", "1"}, tc.args...)
			if code, _, stderr := run(t, m, args...); code != ExitOK {
				t.Fatalf("exit %d; stderr %s", code, stderr)
			}
			if len(m.warmed) != 0 {
				t.Fatalf("warmed %v", m.warmed)
			}
			raw, err := os.ReadFile(filepath.Join(out, "host.json"))
			if err != nil {
				t.Fatal(err)
			}
			var host schema.Host
			if err := json.Unmarshal(raw, &host); err != nil {
				t.Fatal(err)
			}
			schematest.Validate(t, "host", raw)
			s := readSummary(t, out)
			if len(s.Hosts) != 1 || !slices.EqualFunc(s.Hosts[0].Engines, host.Engines, func(a, b schema.HostEngine) bool {
				return a.ID == b.ID && a.Profile == b.Profile && slices.Equal(a.Components, b.Components)
			}) {
				t.Errorf("summary hosts %+v differ from host.json %+v", s.Hosts, host.Engines)
			}
			for _, e := range host.Engines {
				if e.Profile != tc.want[e.ID] {
					t.Errorf("host.json %s: profile %q; want %q", e.ID, e.Profile, tc.want[e.ID])
				}
				wantComps := []schema.Component(nil)
				if e.Profile == schema.ProfileWarm {
					wantComps = fakeComponents
				}
				if !slices.Equal(e.Components, wantComps) {
					t.Errorf("host.json %s: components %v; want %v", e.ID, e.Components, wantComps)
				}
			}
			if len(s.Results) != 2 {
				t.Fatalf("%d results; want brave and firefox", len(s.Results))
			}
			for _, r := range s.Results {
				if r.Engine.Profile != tc.want[r.Engine.Engine] {
					t.Errorf("result %s: profile %q; want %q", r.Engine.Engine, r.Engine.Profile, tc.want[r.Engine.Engine])
				}
			}
		})
	}
}

// A crash relaunch keeps the first launch's profile: the bundle labels the
// engine the way its first captures were taken.
func TestRestartableKeepsTheProfile(t *testing.T) {
	m := &fakeMachine{}
	fresh := func(context.Context, discovery.Browser, launchOptions) (engine, error) {
		return &fakeEngine{m: m, id: "brave"}, nil
	}
	r := newRestartable(blink("brave"), fresh, launchOptions{}, &warmFakeEngine{fakeEngine{m: m, id: "brave"}}, nil)
	if err := r.Relaunch(context.Background()); err != nil {
		t.Fatal(err)
	}
	if prof, comps := r.Profile(); prof != schema.ProfileWarm || !slices.Equal(comps, fakeComponents) {
		t.Errorf("after a relaunch: %q %v; want warm %v", prof, comps, fakeComponents)
	}
	if prof, comps := newRestartable(blink("chrome"), fresh, launchOptions{}, &fakeEngine{m: m, id: "chrome"}, nil).Profile(); prof != schema.ProfileFresh || comps != nil {
		t.Errorf("an engine without Profile: %q %v; want fresh", prof, comps)
	}
}

// implement-neutral-profile task 2.3: under --neutral a Blink browser never
// runs from its warmed template, and a crash relaunch is neutral too; without
// it the template is used as before.
func TestNeutralLaunchSkipsTheTemplate(t *testing.T) {
	for _, neutral := range []bool{true, false} {
		m := brandedMachine()
		m.templates = map[string]bool{"brave": true}
		m.crash = map[string]bool{"brave": true} // every page crashes it: one relaunch, then out
		args := []string{"https://example.com/", "--out", filepath.Join(t.TempDir(), "out"), "--runs", "1"}
		if neutral {
			args = append(args, "--neutral")
		}
		if code, _, stderr := run(t, m, args...); code != ExitOK {
			t.Fatalf("neutral=%v: exit %d; stderr %s", neutral, code, stderr)
		}
		braveLaunches := 0
		for _, id := range m.launched {
			if id == "brave" {
				braveLaunches++
			}
		}
		if braveLaunches != 2 {
			t.Fatalf("neutral=%v: brave launched %d times; want 2 (the first browser and the relaunch)", neutral, braveLaunches)
		}
		if neutral {
			if len(m.templateLaunches) != 0 {
				t.Errorf("--neutral: template launches %v; want none", m.templateLaunches)
			}
			if want := []string{"chrome", "brave", "firefox", "brave"}; !slices.Equal(m.neutralLaunches, want) {
				t.Errorf("--neutral: neutral launches %v; want %v (the relaunch included)", m.neutralLaunches, want)
			}
		} else {
			if want := []string{"brave", "brave"}; !slices.Equal(m.templateLaunches, want) {
				t.Errorf("without --neutral: template launches %v; want %v", m.templateLaunches, want)
			}
			if len(m.neutralLaunches) != 0 {
				t.Errorf("without --neutral: neutral launches %v; want none", m.neutralLaunches)
			}
		}
	}
}

// align-browser-environment, design decision 4: Brave gets every engine's
// screen unless --brave-screen=false, in a relaunch after a crash too.
func TestBraveScreenFlag(t *testing.T) {
	for flag, own := range map[string]bool{"": false, "--brave-screen": false, "--brave-screen=true": false, "--brave-screen=false": true} {
		m := brandedMachine()
		m.crash = map[string]bool{"brave": true}
		args := []string{"https://example.com/", "--out", filepath.Join(t.TempDir(), "out"), "--runs", "1", "--no-warm"}
		if flag != "" {
			args = append(args, flag)
		}
		if code, _, stderr := run(t, m, args...); code != ExitOK {
			t.Fatalf("%q: exit %d; stderr %s", flag, code, stderr)
		}
		if n := strings.Count(strings.Join(m.ownScreens, " "), "brave"); own && n != 2 || !own && n != 0 {
			t.Errorf("%q: launches with Brave's own screen: %v", flag, m.ownScreens)
		}
	}
}
