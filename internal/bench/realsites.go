package bench

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/GerMP21/Omnisnap/internal/groundtruth"
)

// RealSitesSet builds the labelled real-site set (design decision 6 of
// measure-real-site-precision): the clean pages of a mutation run, one case
// per site that finished, split in halves by a hash of the domain. No site may
// be in the training list.
func RealSitesSet(run, sites, training string) (*Set, error) {
	b, err := os.ReadFile(sites)
	if err != nil {
		return nil, fmt.Errorf("bench: %w", err)
	}
	var list groundtruth.SiteList
	if err := json.Unmarshal(b, &list); err != nil {
		return nil, fmt.Errorf("bench: %s: %w", sites, err)
	}
	trained, err := readLines(training)
	if err != nil {
		return nil, err
	}
	set := &Set{Name: "real-sites", Version: "1", Source: "labelled",
		Description: "Clean pages of real sites that share no domain or brand with the training crawl, from the first run of the mutation benchmark. A sample of their causes is labelled in labels.json, for precision only: never for training or tuning. Written by `omnisnap-lab bench real-sites-set`.",
	}
	for _, s := range groundtruth.SortedSites(list.Sites) {
		rec, ok, err := groundtruth.ReadSession(run, s.Slug)
		if err != nil {
			return nil, err
		}
		if !ok || rec.Status == groundtruth.SessionExcluded {
			continue
		}
		domain := strings.TrimPrefix(s.Slug, "t-")
		if trained[domain] || trained[s.Slug] {
			return nil, fmt.Errorf("bench: %s is a training site", domain)
		}
		split := SplitDevelopment
		if groundtruth.HeldOut(domain) {
			split = SplitHeldOut
		}
		set.Cases = append(set.Cases, Case{ID: s.Slug, Page: s.URL, Kind: KindClean, Split: split,
			Provenance: Provenance{Source: "labelled", Origin: OriginExternal,
				Ref: filepath.ToSlash(sites) + "#" + s.Slug, Licence: "third-party page, captured and not redistributed"}})
	}
	if err := set.Validate(); err != nil {
		return nil, err
	}
	return set, nil
}

// readLines is the set of a file's lines, without comments.
func readLines(path string) (map[string]bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("bench: %w", err)
	}
	defer func() { _ = f.Close() }()
	out := map[string]bool{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if l := strings.TrimSpace(sc.Text()); l != "" && !strings.HasPrefix(l, "#") {
			out[l] = true
		}
	}
	return out, sc.Err()
}
