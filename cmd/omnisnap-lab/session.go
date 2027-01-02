package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/GerMP21/Omnisnap/internal/bench"
	"github.com/GerMP21/Omnisnap/internal/groundtruth"
)

// session runs the mutation benchmark's sessions (capability
// mutation-benchmark, design decision 4 of benchmark-mutation-recall): for each
// site of the list, the clean captures in every engine and then the mutants in
// the compared engines, before the next site starts. The same command resumes
// an interrupted run; the whole set is run twice, into two output directories.
func session(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("session", flag.ContinueOnError)
	list := fs.String("list", filepath.Join("bench", "sets", "mutation", "sites.json"), "site list")
	out := fs.String("out", "", "bundle directory for this run (one per run: run-1, run-2)")
	engines := fs.String("engines", "chrome,firefox,webkitgtk", "engines to capture clean, by id or family")
	mutateEngines := fs.String("mutate", "firefox,webkitgtk", "engines to inject mutants in, by id or family")
	perEngine := fs.Int("per-engine", 12, "mutants per site and mutated engine")
	limit := fs.Int("limit", 0, "sites, in rank order (0: all)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *out == "" {
		return fmt.Errorf("session needs --out")
	}
	b, err := os.ReadFile(*list)
	if err != nil {
		return err
	}
	var doc groundtruth.SiteList
	if err := json.Unmarshal(b, &doc); err != nil {
		return fmt.Errorf("%s: %w", *list, err)
	}

	capturePage, closer, err := newCapturer(*engines)
	if err != nil {
		return err
	}
	defer closer()
	running, err := mutantEngines(ctx, *mutateEngines)
	if err != nil {
		return err
	}
	defer closeEngines(running)
	if want := len(splitList(*mutateEngines)); len(running) != want {
		return fmt.Errorf("session: %d of the %d engines in --mutate %s could be launched", len(running), want, *mutateEngines)
	}

	step := func(ctx context.Context, s groundtruth.Site) (groundtruth.SessionOutcome, error) {
		var o groundtruth.SessionOutcome
		if err := capturePage(ctx, *out, "crawl", s); err != nil {
			return o, err
		}
		dir := filepath.Join(*out, s.Slug)
		caps, err := bench.PageCaptures(dir)
		if err != nil {
			return o, err
		}
		o.Nodes = map[string]int{}
		for id, c := range caps {
			if c[0] != nil {
				o.Nodes[id] = c[0].Meta.Nodes
			}
		}
		if reason, ok := groundtruth.NodesAgree(o.Nodes); !ok {
			o.Excluded, o.Reason = true, reason
			return o, nil
		}
		base, err := readPageMeta(dir)
		if err != nil {
			return o, err
		}
		o.Mutants = map[string]groundtruth.SessionMutants{}
		for _, slot := range running {
			if ctx.Err() != nil {
				return o, ctx.Err()
			}
			e := slot.e
			// --require-effective stays off: it biases the set (SPEC-ground-truth.md §2).
			st, err := mutateOne(ctx, dir, base, slot, *perEngine, false)
			m := groundtruth.SessionMutants{Mutants: st.mutants, Effective: st.effective}
			if err != nil {
				m.Error = err.Error()
			}
			o.Mutants[e.id] = m
		}
		return o, nil
	}
	fmt.Printf("session: %d site(s) in %s, into %s\n", len(doc.Sites), *list, *out)
	// Every session.json names the build that captured it, so a later build
	// can score the site again (bench reuse-check).
	build := bench.BuildInfo(".").CaptureBuild()
	res, err := groundtruth.RunSessions(ctx, doc.Sites, groundtruth.SessionOptions{Out: *out, Limit: *limit, Build: &build}, step,
		func(format string, a ...any) { fmt.Printf(format+"\n", a...) })
	fmt.Printf("session: %d done, %d excluded, %d already finished, %d restarted\n", res.Done, res.Excluded, res.Skipped, res.Restarted)
	return err
}

func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
