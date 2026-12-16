package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"

	"github.com/GerMP21/Omnisnap/internal/bench"
	"github.com/GerMP21/Omnisnap/internal/fsutil"
	"github.com/GerMP21/Omnisnap/internal/groundtruth"
)

// plantedCmd is `omnisnap-lab planted gen` (change expand-planted-suite):
// generate the planted-engines pages and their benchmark set from the
// templates. Run from the repository root; the output is committed, and
// TestPlantedEnginesAreCurrent fails when it is stale.
func plantedCmd(args []string) error {
	if len(args) == 0 || args[0] != "gen" {
		return fmt.Errorf("planted needs a subcommand: gen")
	}
	fs := flag.NewFlagSet("planted gen", flag.ContinueOnError)
	root := fs.String("root", ".", "repository root")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	ts, err := groundtruth.LoadTemplates(filepath.Join(*root, groundtruth.EnginesDir, "templates"))
	if err != nil {
		return err
	}
	files, err := bench.EnginesFiles(ts)
	if err != nil {
		return err
	}
	// Pages no template generates any more are removed, so the directory
	// holds exactly the generated set.
	pagesDir := filepath.Join(*root, groundtruth.EnginesDir, "pages")
	if err := os.MkdirAll(pagesDir, 0o755); err != nil {
		return err
	}
	old, _ := filepath.Glob(filepath.Join(pagesDir, "*.html"))
	for _, f := range old {
		rel, _ := filepath.Rel(*root, f)
		if _, ok := files[filepath.ToSlash(rel)]; !ok {
			if err := os.Remove(f); err != nil {
				return err
			}
			fmt.Printf("planted: removed %s\n", rel)
		}
	}
	paths := make([]string, 0, len(files))
	for p := range files {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		dest := filepath.Join(*root, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		b := files[p]
		if err := fsutil.WriteAtomic(dest, func(w io.Writer) error {
			_, err := w.Write(b)
			return err
		}); err != nil {
			return err
		}
	}
	fmt.Printf("planted: wrote %d files\n%s", len(files), bench.EnginesCounts(ts))
	return nil
}
