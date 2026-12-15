package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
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
		return fmt.Errorf("bench needs a subcommand: planted-set, score or run")
	}
	switch args[0] {
	case "planted-set":
		return benchPlantedSet(args[1:])
	case "score":
		return benchScore(args[1:])
	case "run":
		return benchRun(ctx, args[1:])
	default:
		return fmt.Errorf("bench: unknown subcommand %q (planted-set, score, run)", args[0])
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
