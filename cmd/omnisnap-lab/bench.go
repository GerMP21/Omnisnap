package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/GerMP21/Omnisnap/internal/bench"
	"github.com/GerMP21/Omnisnap/internal/fsutil"
	"github.com/GerMP21/Omnisnap/internal/groundtruth"
)

// benchCmd is `omnisnap-lab bench` (SPEC-ground-truth.md, "Benchmarks"):
// generate the planted set, score bundles on disk, or capture and score a set.
func benchCmd(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("bench needs a subcommand: planted-set, score, run or check")
	}
	switch args[0] {
	case "planted-set":
		return benchPlantedSet(args[1:])
	case "score":
		return benchScore(args[1:])
	case "run":
		return benchRun(ctx, args[1:])
	case "check":
		return benchCheck(args[1:])
	case "mutation-set":
		return benchMutationSet(args[1:])
	default:
		return fmt.Errorf("bench: unknown subcommand %q (planted-set, mutation-set, score, run, check)", args[0])
	}
}

// benchPlantedSet writes the planted set from testdata/planted/expectations.json.
func benchPlantedSet(args []string) error {
	fs := flag.NewFlagSet("bench planted-set", flag.ContinueOnError)
	dir := fs.String("dir", bench.PlantedDir, "planted pages directory")
	out := fs.String("out", filepath.Join("bench", "sets", "planted", "set.json"), "manifest to write")
	if err := fs.Parse(args); err != nil {
		return err
	}
	pages, err := groundtruth.LoadPlanted(*dir)
	if err != nil {
		return err
	}
	s, err := bench.PlantedSet(pages)
	if err != nil {
		return err
	}
	b, err := bench.Marshal(s)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		return err
	}
	if err := fsutil.WriteAtomic(*out, func(w io.Writer) error {
		_, err := w.Write(b)
		return err
	}); err != nil {
		return err
	}
	fmt.Printf("bench: wrote %s (%d cases)\n", *out, len(s.Cases))
	return nil
}

// benchMutationSet writes the mutation set's manifest from a finished run of
// `omnisnap-lab session` (design decision 5 of benchmark-mutation-recall).
func benchMutationSet(args []string) error {
	fs := flag.NewFlagSet("bench mutation-set", flag.ContinueOnError)
	bundles := fs.String("bundles", "", "the run's session directory (run-1)")
	out := fs.String("out", bench.MutationSetPath, "manifest to write")
	sites := fs.String("sites", filepath.Join("bench", "sets", "mutation", "sites.json"), "the site list the run used")
	training := fs.String("training", filepath.Join("assets", "model", "training-sites.txt"), "the training site list")
	mutateJS := fs.String("mutate-js", filepath.Join("internal", "groundtruth", "inject", "mutate.js"), "the injected script")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *bundles == "" {
		return fmt.Errorf("bench mutation-set needs --bundles")
	}
	s, err := bench.MutationSet(*bundles, bench.MutationInputs{Sites: *sites, Training: *training, MutateJS: *mutateJS})
	if err != nil {
		return err
	}
	b, err := bench.Marshal(s)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		return err
	}
	if err := fsutil.WriteAtomic(*out, func(w io.Writer) error {
		_, err := w.Write(b)
		return err
	}); err != nil {
		return err
	}
	bugs, clean, ineffective := 0, 0, 0
	for _, c := range s.Cases {
		if c.Kind == bench.KindBug {
			bugs++
		} else {
			clean++
		}
	}
	for _, by := range s.Mutation.Ineffective {
		for _, n := range by {
			ineffective += n
		}
	}
	fmt.Printf("bench: wrote %s: %d effective mutants, %d clean pages, %d ineffective mutants, %d sites left out\n",
		*out, bugs, clean, ineffective, len(s.Mutation.Excluded))
	return nil
}

// benchScore scores bundles already on disk, without a browser.
func benchScore(args []string) error {
	fs := flag.NewFlagSet("bench score", flag.ContinueOnError)
	setDir := fs.String("set", "", "benchmark set directory (holds set.json)")
	bundles := fs.String("bundles", "", "bundle directory: run-1, run-2, … or one run's <case id>/ directories")
	out := fs.String("out", "", "directory for report.json and report.md")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *setDir == "" || *bundles == "" || *out == "" {
		return fmt.Errorf("bench score needs --set, --bundles and --out")
	}
	r, err := bench.Score(*setDir, *bundles, commandLine(), ".", time.Now())
	if err != nil {
		return err
	}
	if err := bench.WriteReport(*out, r); err != nil {
		return err
	}
	printSummary(*out, r)
	return nil
}

// commandLine is the command as typed, for the report.
func commandLine() string {
	return strings.Join(append([]string{"omnisnap-lab"}, os.Args[1:]...), " ")
}

func printSummary(out string, r *bench.Report) {
	for _, s := range r.Sets {
		m := s.Metrics
		fmt.Printf("bench: %s: recall %d/%d, false alarms %d over %d cases, %d missing\n",
			s.Name, m.Recall.Report.K, m.Recall.Report.N, m.FalseAlarms.Count, m.FalseAlarms.Cases, len(s.Missing))
	}
	fmt.Printf("bench: wrote %s\n", filepath.Join(out, "report.json"))
}

// benchRun captures every case of a set --runs times, in every engine, with
// the crawl's capture path, then scores the captures as `bench score` does.
// Local pages are served from the set's pages directory on a free loopback
// port. The captures stay in <out>/bundles and are never committed.
func benchRun(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("bench run", flag.ContinueOnError)
	setDir := fs.String("set", "", "benchmark set directory (holds set.json)")
	out := fs.String("out", "", "directory for report.json, report.md and the captures (bundles/)")
	// Chrome is the baseline every published number is measured against;
	// left to discovery, the first Blink browser found (Brave, say) would be.
	engines := fs.String("engines", "chrome,firefox,webkitgtk", "engines to capture, by id or family")
	runs := fs.Int("runs", 2, "runs per case (2 or more measure stability)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *setDir == "" || *out == "" {
		return fmt.Errorf("bench run needs --set and --out")
	}
	if *runs < 1 {
		return fmt.Errorf("bench run: --runs must be at least 1")
	}
	// The manifest is checked before any browser starts.
	set, err := bench.Load(*setDir)
	if err != nil {
		return err
	}
	bundles := filepath.Join(*out, "bundles")
	if _, err := os.Stat(bundles); err == nil {
		return fmt.Errorf("bench run: %s exists; use a new --out", bundles)
	}
	h, err := bench.PageHandler(set)
	if err != nil {
		return err
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	srv := &http.Server{Handler: h, ReadHeaderTimeout: 10 * time.Second}
	go func() { _ = srv.Serve(ln) }()
	defer func() { _ = srv.Close() }()
	base := "http://" + ln.Addr().String() + "/"

	capturePage, closer, err := newCapturer(*engines)
	if err != nil {
		return err
	}
	defer closer()
	failed := 0
	for r := 1; r <= *runs; r++ {
		dir := filepath.Join(bundles, fmt.Sprintf("run-%d", r))
		for i, c := range set.Cases {
			if err := ctx.Err(); err != nil {
				return err
			}
			url := c.Page
			if !c.Remote() {
				url = base + filepath.ToSlash(filepath.Clean(c.Page))
			}
			fmt.Printf("bench: run %d/%d, case %d/%d: %s\n", r, *runs, i+1, len(set.Cases), c.ID)
			if err := capturePage(ctx, dir, "bench", groundtruth.Site{Slug: c.ID, URL: url}); err != nil {
				failed++
				fmt.Printf("  %s: %v\n", c.ID, err)
			}
		}
	}
	rep, err := bench.Score(*setDir, bundles, commandLine(), ".", time.Now())
	if err != nil {
		return err
	}
	if err := bench.WriteReport(*out, rep); err != nil {
		return err
	}
	if failed > 0 {
		fmt.Printf("bench: %d capture(s) failed; their cases may be listed as missing\n", failed)
	}
	printSummary(*out, rep)
	return nil
}

// benchCheck is `bench check`: compare a report with the scheduled run's
// thresholds (expand-planted-suite task 4.3). An empty threshold is not
// checked, so the command only prints the measured values until the owner
// sets them.
func benchCheck(args []string) error {
	fs := flag.NewFlagSet("bench check", flag.ContinueOnError)
	report := fs.String("report", "", "report.json to check")
	minRecall := fs.String("min-recall", "", "lowest Report-tier recall allowed in any engine pair (empty: not checked)")
	maxFA := fs.String("max-false-alarms", "", "most false alarms per page allowed on controls and expected differences (empty: not checked)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *report == "" {
		return fmt.Errorf("bench check: --report is required")
	}
	b, err := os.ReadFile(*report)
	if err != nil {
		return err
	}
	var r bench.Report
	if err := json.Unmarshal(b, &r); err != nil {
		return fmt.Errorf("bench check: %s: %w", *report, err)
	}
	var th bench.Thresholds
	for _, f := range []struct {
		name, v string
		dst     **float64
	}{{"--min-recall", *minRecall, &th.MinRecall}, {"--max-false-alarms", *maxFA, &th.MaxFalseAlarms}} {
		if strings.TrimSpace(f.v) == "" {
			continue
		}
		x, err := strconv.ParseFloat(strings.TrimSpace(f.v), 64)
		if err != nil {
			return fmt.Errorf("bench check: %s %q is not a number", f.name, f.v)
		}
		*f.dst = &x
	}
	measured, failures := bench.Check(&r, th)
	for _, m := range measured {
		fmt.Println(m)
	}
	for _, f := range failures {
		fmt.Println("FAIL:", f)
	}
	if len(failures) > 0 {
		return fmt.Errorf("bench check: %d threshold(s) not met", len(failures))
	}
	return nil
}
