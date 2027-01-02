package main

import (
	"flag"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/GerMP21/Omnisnap/internal/bench"
	"github.com/GerMP21/Omnisnap/internal/pipeline"
)

// diff (Task 74's prerequisite): run the M1 comparison over bundle directories
// the crawler wrote and write findings.json next to the captures. Without it
// the lab has geometry and screenshots but nothing the dataset can label.
func diffBundles(args []string) error {
	fs := flag.NewFlagSet("diff", flag.ContinueOnError)
	bundles := fs.String("bundles", "", "comma-separated bundle directories (or page directories)")
	baseline := fs.String("baseline", "", "baseline engine id (default: the first Blink capture found)")
	only := fs.String("only", "", "only page slugs containing this")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *bundles == "" {
		return fmt.Errorf("diff needs --bundles")
	}
	pages, engines := 0, 0
	for _, root := range strings.Split(*bundles, ",") {
		dirs, err := pageDirs(strings.TrimSpace(root))
		if err != nil {
			return err
		}
		for _, dir := range dirs {
			base, err := readPageMeta(dir)
			if err != nil {
				return err
			}
			if base.Group == "mut" {
				continue // mutants get their findings from mutate
			}
			if *only != "" && !strings.Contains(base.Slug, *only) {
				continue
			}
			pairs, err := diffPage(dir, base, *baseline)
			if err != nil {
				fmt.Printf("  %s: %v\n", base.Slug, err)
				continue
			}
			if len(pairs) == 0 {
				continue
			}
			// WriteFindings joins out + slug: hand it the parent so the file
			// lands next to the captures.
			root, slug := filepath.Dir(strings.TrimSuffix(dir, "/")), filepath.Base(strings.TrimSuffix(dir, "/"))
			if _, err := pipeline.WriteFindings(root, slug, base.URL, pairs); err != nil {
				return err
			}
			pages++
			engines += len(pairs)
		}
	}
	fmt.Printf("diff: %d pages, %d engine pairs\n", pages, engines)
	return nil
}

// diffPage compares one page's engines against its baseline.
func diffPage(dir string, base pageMeta, baselineID string) ([]pipeline.FindingsPair, error) {
	caps, err := bench.PageCaptures(dir)
	if err != nil {
		return nil, err
	}
	baselineID = bench.PickBaseline(caps, baselineID)
	if baselineID == "" {
		return nil, fmt.Errorf("no baseline capture")
	}
	a, a2 := caps[baselineID][0], caps[baselineID][1]
	if a == nil {
		return nil, fmt.Errorf("baseline %s has no run a", baselineID)
	}
	var pairs []pipeline.FindingsPair
	for _, engine := range bench.SortedEngines(caps) {
		if engine == baselineID || caps[engine][0] == nil {
			continue
		}
		_, pair := bench.Compare(dir, dir, base.Slug, baselineID, engine, a, a2, caps[engine][0], caps[engine][1], caps)
		pairs = append(pairs, pair)
	}
	return pairs, nil
}
