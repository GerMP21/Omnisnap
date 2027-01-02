package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/GerMP21/Omnisnap/internal/bench"
)

// labelCmd is `omnisnap-lab label` (capability real-site-precision): export
// packets for a model, import its labels, and review them. The lab calls no
// model.
func labelCmd(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("label needs a subcommand: export, import or review")
	}
	switch args[0] {
	case "export":
		return labelExport(args[1:])
	case "import":
		return labelImport(args[1:])
	case "review":
		return labelReview(ctx, args[1:])
	default:
		return fmt.Errorf("label: unknown subcommand %q (export, import, review)", args[0])
	}
}

var defaultLabels = filepath.Join(filepath.FromSlash(bench.RealSitesDir), bench.LabelsFileName)

func labelExport(args []string) error {
	fs := flag.NewFlagSet("label export", flag.ContinueOnError)
	o := bench.ExportOptions{Repo: ".", Sizes: bench.DefaultSampleSizes}
	fs.StringVar(&o.SetDir, "set", filepath.FromSlash(bench.RealSitesDir), "labelled set directory (holds set.json)")
	fs.StringVar(&o.Bundles, "bundles", "", "the captures: one run's directory, or the one that holds run-1")
	fs.StringVar(&o.Out, "out", "", "new directory for packets.jsonl and crops/; never commit it")
	fs.StringVar(&o.Labels, "labels", "", "labels.json to bring up to date (default: in the set's directory)")
	fs.StringVar(&o.Seed, "seed", "real-sites-1", "sample seed, for a new labels.json")
	fs.IntVar(&o.Sizes.HeldOut, "held-out", o.Sizes.HeldOut, "Report causes per pair from the held-out half")
	fs.IntVar(&o.Sizes.Development, "development", o.Sizes.Development, "Report causes per pair from the development half")
	fs.IntVar(&o.Sizes.Info, "info", o.Sizes.Info, "Info causes per pair from the held-out half")
	fs.IntVar(&o.Workers, "workers", 1, "sites compared at once")
	fs.BoolVar(&o.NewRound, "new-round", false, "the labels are for a new report: the finished ones count as carried over")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if o.Bundles == "" || o.Out == "" {
		return fmt.Errorf("label export needs --bundles and --out")
	}
	if o.Labels == "" {
		o.Labels = filepath.Join(o.SetDir, bench.LabelsFileName)
	}
	res, err := bench.ExportPackets(o)
	if err != nil {
		return err
	}
	for _, id := range res.Carried {
		fmt.Println("label: already labelled:", id)
	}
	for _, g := range res.Labels.Groups {
		fmt.Printf("label: %s, %s, %s: %d of %d causes\n", g.Engine, g.Split, g.Tier, g.Sample, g.Population)
	}
	fmt.Printf("label: %d packets in %s, %d causes already labelled; wrote %s\n", res.Packets, o.Out, len(res.Carried), o.Labels)
	return nil
}

func labelImport(args []string) error {
	fs := flag.NewFlagSet("label import", flag.ContinueOnError)
	lines := fs.String("labels", "", "the model's labels, one JSON object per line")
	file := fs.String("into", defaultLabels, "labels.json to merge them into")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *lines == "" {
		return fmt.Errorf("label import needs --labels")
	}
	f, err := os.Open(*lines)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	merged, rejected, err := bench.ImportLabels(*file, ".", f, time.Now())
	if err != nil {
		return err
	}
	for _, e := range rejected {
		fmt.Fprintf(os.Stderr, "label: %s: %v\n", *lines, e)
	}
	fmt.Printf("label: merged %d labels into %s\n", merged, *file)
	if len(rejected) > 0 {
		return fmt.Errorf("label import: %d line(s) rejected", len(rejected))
	}
	return nil
}

func labelReview(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("label review", flag.ContinueOnError)
	packets := fs.String("packets", "", "the directory `label export` wrote")
	file := fs.String("labels", defaultLabels, "labels.json; every decision is written to it at once")
	blind := fs.Bool("blind", false, "label the blind sample, without the model's labels")
	without := fs.Bool("without-blind", false, "review before the blind sample is finished; the report then has no agreement figure")
	port := fs.Int("port", 0, "port on 127.0.0.1 (default: any free one)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *packets == "" {
		return fmt.Errorf("label review needs --packets")
	}
	r, err := bench.NewReview(*file, *packets, *blind, *without)
	if err != nil {
		return err
	}
	ln, err := bench.ListenReview(*port)
	if err != nil {
		return err
	}
	left, total := r.Left()
	fmt.Printf("label: %d of %d left; open http://%s/ (Ctrl+C to stop; run it again to go on)\n", left, total, ln.Addr())
	srv := &http.Server{Handler: r.Handler(), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		_ = srv.Close()
	}()
	if err := srv.Serve(ln); err != http.ErrServerClosed {
		return err
	}
	left, _ = r.Left()
	fmt.Printf("\nlabel: stopped with %d of %d left\n", left, total)
	return nil
}
