package bench

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestRecomputedMutantsMatchTheSession scores every mutant of a real
// mutation run with this build and compares its positive causes with the
// causes the session stored in labels.json (reuse-benchmark-captures task
// 3.3). It runs only when OMNISNAP_MUTATION_RUN names a run directory.
// OMNISNAP_WORKERS sites are scored at once (4 by default), and
// OMNISNAP_RECOMPUTE_OUT, when set, receives one line per mutant with the
// recomputed causes, sorted, so two recomputations can be compared.
func TestRecomputedMutantsMatchTheSession(t *testing.T) {
	run := os.Getenv("OMNISNAP_MUTATION_RUN")
	if run == "" {
		t.Skip("set OMNISNAP_MUTATION_RUN to a mutation run directory")
	}
	workers := 4
	if w, err := strconv.Atoi(os.Getenv("OMNISNAP_WORKERS")); err == nil && w > 0 {
		workers = w
	}
	entries, err := os.ReadDir(run)
	if err != nil {
		t.Fatal(err)
	}
	var sites []string
	for _, e := range entries {
		if e.IsDir() {
			sites = append(sites, e.Name())
		}
	}
	start := time.Now()
	var mu sync.Mutex
	var mutants, compared, noCauses, differ int
	var lines []string
	jobs := make(chan string)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for site := range jobs {
				m, c, nc, d, ls := recomputeSite(t, filepath.Join(run, site), site)
				mu.Lock()
				mutants, compared, noCauses, differ = mutants+m, compared+c, noCauses+nc, differ+d
				lines = append(lines, ls...)
				mu.Unlock()
			}
		}()
	}
	for _, s := range sites {
		jobs <- s
	}
	close(jobs)
	wg.Wait()
	if out := os.Getenv("OMNISNAP_RECOMPUTE_OUT"); out != "" {
		sort.Strings(lines)
		if err := os.WriteFile(out, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Logf("%d mutants, %d compared, %d the session could not diff, %d differ, in %s with %d workers",
		mutants, compared, noCauses, differ, time.Since(start).Round(time.Second), workers)
}

// recomputeSite scores one site's mutants and compares each with its stored
// causes. It returns the counts and one "<mutant>\t<causes>" line per mutant.
func recomputeSite(t *testing.T, page, site string) (mutants, compared, noCauses, differ int, lines []string) {
	entries, err := os.ReadDir(page)
	if err != nil {
		t.Error(err)
		return
	}
	var scorer *MutantScorer
	for _, e := range entries {
		if !e.IsDir() || !strings.Contains(e.Name(), "~") {
			continue
		}
		dir := filepath.Join(page, e.Name())
		l, err := readMutantLabel(dir)
		if err != nil {
			continue // a failed injection: no labels, not a mutant
		}
		mutants++
		if l.Causes == nil {
			noCauses++ // the session could not diff it
			continue
		}
		parts := strings.Split(e.Name(), "~")
		engine := parts[len(parts)-2]
		mutated, err := ReadCapture(filepath.Join(dir, engine+"-a.json"))
		if err != nil {
			t.Errorf("%s: %v", dir, err)
			continue
		}
		if scorer == nil {
			if scorer, err = NewMutantScorer(page, site); err != nil {
				t.Error(err)
				return
			}
		}
		v, err := scorer.Score(engine, dir, mutated, l.answerKey())
		if err != nil {
			t.Errorf("%s: %v", dir, err)
			continue
		}
		compared++
		got, _ := json.Marshal(v.Positives)
		lines = append(lines, fmt.Sprintf("%s/%s\t%s", site, e.Name(), got))
		want := slices.Sorted(slices.Values(*l.Causes))
		if !slices.Equal(v.Positives, want) {
			differ++
			stored, _ := json.Marshal(want)
			t.Errorf("%s: recomputed %s, stored %s", dir, got, stored)
		}
	}
	return
}
