package bench

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/GerMP21/Omnisnap/internal/groundtruth"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

// CapturePathsFile lists what decides a capture's content.
const CapturePathsFile = "bench/capture-paths.txt"

// CapturePaths is bench/capture-paths.txt: directory prefixes and path
// patterns, and the packages the coverage test leaves out with a reason.
type CapturePaths struct {
	entries  []string
	Excluded map[string]string // package dir -> why
}

// LoadCapturePaths reads a capture path list.
func LoadCapturePaths(file string) (*CapturePaths, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, fmt.Errorf("bench: %w", err)
	}
	defer func() { _ = f.Close() }()
	cp := &CapturePaths{Excluded: map[string]string{}}
	sc := bufio.NewScanner(f)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if rest, ok := strings.CutPrefix(line, "!"); ok {
			pkg, why, _ := strings.Cut(rest, " ")
			if strings.TrimSpace(why) == "" {
				return nil, fmt.Errorf("bench: %s:%d: an exclusion needs its reason", file, n)
			}
			cp.Excluded[pkg] = strings.TrimSpace(why)
			continue
		}
		if _, err := path.Match(line, ""); err != nil {
			return nil, fmt.Errorf("bench: %s:%d: %w", file, n, err)
		}
		cp.entries = append(cp.entries, line)
	}
	return cp, sc.Err()
}

// Match reports whether a repository path (slash-separated) is listed.
func (cp *CapturePaths) Match(p string) bool {
	for _, e := range cp.entries {
		if strings.HasSuffix(e, "/") {
			if strings.HasPrefix(p, e) {
				return true
			}
			continue
		}
		if ok, _ := path.Match(e, p); ok {
			return true
		}
	}
	return false
}

// Covers reports whether every file of a package directory is listed: a
// directory entry covers it, file patterns do not.
func (cp *CapturePaths) Covers(pkgDir string) bool {
	if _, ok := cp.Excluded[pkgDir]; ok {
		return true
	}
	for _, e := range cp.entries {
		if strings.HasSuffix(e, "/") && strings.HasPrefix(pkgDir+"/", e) {
			return true
		}
	}
	return false
}

// BuildCheck is the reuse check's verdict on one capture build.
type BuildCheck struct {
	Build groundtruth.CaptureBuild
	Sites int // site directories this build captured
	// Problem says why the build cannot be reused; empty when it can.
	Problem string
	Paths   []string // listed paths changed since the build's commit
	Engines []string // "firefox: captured 151.0, this machine 152.0"
}

// ReuseResult is `bench reuse-check`'s answer.
type ReuseResult struct {
	Builds []BuildCheck
	// Unrecorded counts site directories that name no capture build.
	Unrecorded int
}

// OK is true when every capture build can be reused and every site names one.
func (r ReuseResult) OK() bool {
	if r.Unrecorded > 0 || len(r.Builds) == 0 {
		return false
	}
	for _, b := range r.Builds {
		if b.Problem != "" {
			return false
		}
	}
	return true
}

// ReuseCheck decides whether the bundles may be scored again by the build at
// repo's HEAD (reuse-benchmark-captures, design decision 3). machine maps each
// engine id to its version on this machine.
func ReuseCheck(bundles, repo string, cp *CapturePaths, machine map[string]string) (ReuseResult, error) {
	runs, err := RunDirs(bundles)
	if err != nil {
		return ReuseResult{}, err
	}
	top, err := ReadCaptureBuild(bundles)
	if err != nil {
		return ReuseResult{}, err
	}
	var res ReuseResult
	byBuild := map[groundtruth.CaptureBuild]*BuildCheck{}
	captured := map[groundtruth.CaptureBuild]map[string]map[string]bool{} // build -> engine -> versions
	for _, run := range runs {
		entries, err := os.ReadDir(run)
		if err != nil {
			return ReuseResult{}, fmt.Errorf("bench: %w", err)
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			site := filepath.Join(run, e.Name())
			cb := top
			if rec, ok, err := groundtruth.ReadSession(run, e.Name()); err != nil {
				return ReuseResult{}, err
			} else if ok {
				cb = rec.Capture
			}
			if cb == nil {
				res.Unrecorded++
				continue
			}
			bc := byBuild[*cb]
			if bc == nil {
				bc = &BuildCheck{Build: *cb}
				byBuild[*cb] = bc
				captured[*cb] = map[string]map[string]bool{}
			}
			bc.Sites++
			versions, err := siteEngineVersions(site)
			if err != nil {
				return ReuseResult{}, err
			}
			for engine, v := range versions {
				if captured[*cb][engine] == nil {
					captured[*cb][engine] = map[string]bool{}
				}
				captured[*cb][engine][v] = true
			}
		}
	}
	for cb, bc := range byBuild {
		switch {
		case cb.Dirty:
			bc.Problem = "captured from a modified tree: no commit holds that code"
		case cb.Commit == "":
			bc.Problem = "no commit recorded"
		default:
			if err := gitOK(repo, "merge-base", "--is-ancestor", cb.Commit, "HEAD"); err != nil {
				bc.Problem = "commit " + short(cb.Commit) + " is not an ancestor of HEAD"
				break
			}
			out, err := exec.Command("git", "-C", repo, "diff", "--name-only", cb.Commit, "HEAD").Output()
			if err != nil {
				return ReuseResult{}, fmt.Errorf("bench: git diff %s HEAD: %w", short(cb.Commit), err)
			}
			for _, p := range strings.Fields(string(out)) {
				if cp.Match(p) {
					bc.Paths = append(bc.Paths, p)
				}
			}
		}
		for engine, vs := range captured[cb] {
			now, ok := machine[engine]
			for v := range vs {
				switch {
				case !ok:
					bc.Engines = append(bc.Engines, fmt.Sprintf("%s: captured %s, not found on this machine", engine, v))
				case v != now:
					bc.Engines = append(bc.Engines, fmt.Sprintf("%s: captured %s, this machine %s", engine, v, now))
				}
			}
		}
		sort.Strings(bc.Paths)
		sort.Strings(bc.Engines)
		if bc.Problem == "" && (len(bc.Paths) > 0 || len(bc.Engines) > 0) {
			bc.Problem = "the capture side changed"
		}
		res.Builds = append(res.Builds, *bc)
	}
	sort.Slice(res.Builds, func(i, j int) bool {
		a, b := res.Builds[i].Build, res.Builds[j].Build
		if a.Commit != b.Commit {
			return a.Commit < b.Commit
		}
		return !a.Stamped && b.Stamped
	})
	return res, nil
}

func gitOK(repo string, args ...string) error {
	return exec.Command("git", append([]string{"-C", repo}, args...)...).Run()
}

// siteEngineVersions reads the engine and version of each clean capture in a
// site directory, from the capture's meta only.
func siteEngineVersions(dir string) (map[string]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("bench: %w", err)
	}
	out := map[string]string{}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, "-a.json") {
			continue
		}
		m, err := readCaptureMeta(filepath.Join(dir, name))
		if err != nil {
			return nil, err
		}
		id := m.Engine
		if id == "" {
			id = strings.TrimSuffix(name, "-a.json")
		}
		out[id] = m.Version
	}
	return out, nil
}

// readCaptureMeta decodes a capture's meta, which comes first, without
// reading its tree.
func readCaptureMeta(file string) (schema.Meta, error) {
	f, err := os.Open(file)
	if err != nil {
		return schema.Meta{}, fmt.Errorf("bench: %w", err)
	}
	defer func() { _ = f.Close() }()
	dec := json.NewDecoder(f)
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return schema.Meta{}, fmt.Errorf("bench: %s: not a capture", file)
	}
	for dec.More() {
		t, err := dec.Token()
		if err != nil {
			return schema.Meta{}, fmt.Errorf("bench: %s: %w", file, err)
		}
		if t == "meta" {
			var m schema.Meta
			if err := dec.Decode(&m); err != nil {
				return schema.Meta{}, fmt.Errorf("bench: %s: %w", file, err)
			}
			return m, nil
		}
		var skip json.RawMessage
		if err := dec.Decode(&skip); err != nil && err != io.EOF {
			return schema.Meta{}, fmt.Errorf("bench: %s: %w", file, err)
		}
	}
	return schema.Meta{}, fmt.Errorf("bench: %s: no meta", file)
}

// Print writes the check's answer, one line per capture build.
func (r ReuseResult) Print(w io.Writer) {
	for _, b := range r.Builds {
		name := b.Build.Version + ", commit " + short(b.Build.Commit)
		if b.Build.Stamped {
			name += ", stamped"
		}
		if b.Problem == "" {
			fmt.Fprintf(w, "reuse: %s (%d sites): can be scored again\n", name, b.Sites)
			continue
		}
		fmt.Fprintf(w, "reuse: %s (%d sites): no: %s\n", name, b.Sites, b.Problem)
		for _, p := range b.Paths {
			fmt.Fprintf(w, "  changed: %s\n", p)
		}
		for _, e := range b.Engines {
			fmt.Fprintf(w, "  engine: %s\n", e)
		}
	}
	if r.Unrecorded > 0 {
		fmt.Fprintf(w, "reuse: %d sites name no capture build; record one with `omnisnap-lab bench stamp` from the lab binary that captured them\n", r.Unrecorded)
	}
	if len(r.Builds) == 0 && r.Unrecorded == 0 {
		fmt.Fprintln(w, "reuse: no captured sites found")
	}
}
