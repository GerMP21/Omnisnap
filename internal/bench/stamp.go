package bench

import (
	"bufio"
	"debug/buildinfo"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/GerMP21/Omnisnap/internal/groundtruth"
)

// BinaryBuild reads a lab binary's own build information: the commit it was
// built from and whether its tree was modified. The version is `git
// describe` of that commit in repo, as BuildInfo gives it.
func BinaryBuild(binary, repo string) (groundtruth.CaptureBuild, error) {
	bi, err := buildinfo.ReadFile(binary)
	if err != nil {
		return groundtruth.CaptureBuild{}, fmt.Errorf("bench: %s: %w", binary, err)
	}
	var cb groundtruth.CaptureBuild
	modified := ""
	for _, s := range bi.Settings {
		switch s.Key {
		case "vcs.revision":
			cb.Commit = s.Value
		case "vcs.modified":
			modified = s.Value
		}
	}
	if cb.Commit == "" || modified == "" {
		return groundtruth.CaptureBuild{}, fmt.Errorf("bench: %s has no VCS build information", binary)
	}
	cb.Dirty = modified == "true"
	out, err := exec.Command("git", "-C", repo, "describe", "--tags", "--always", cb.Commit).Output()
	if err != nil {
		return groundtruth.CaptureBuild{}, fmt.Errorf("bench: git describe %s: %w", short(cb.Commit), err)
	}
	cb.Version = strings.TrimSpace(string(out))
	return cb, nil
}

// Stamp records binary's build as the capture build of a session run's
// sites (every site, or the slugs listed in sites), marked as stamped. It
// refuses a binary from a modified tree, a listed site with no finished
// session, a site that already names a build, and a site whose session
// started before the binary file was written; it writes nothing unless every
// site passes. It returns how many sites it stamped.
func Stamp(run, binary, repo string, sites []string) (int, error) {
	cb, err := BinaryBuild(binary, repo)
	if err != nil {
		return 0, err
	}
	if cb.Dirty {
		return 0, fmt.Errorf("bench: %s was built from a modified tree (commit %s): no commit holds the code that captured with it", binary, short(cb.Commit))
	}
	st, err := os.Stat(binary)
	if err != nil {
		return 0, fmt.Errorf("bench: %w", err)
	}
	built := st.ModTime()
	if sites == nil {
		entries, err := os.ReadDir(run)
		if err != nil {
			return 0, fmt.Errorf("bench: %w", err)
		}
		for _, e := range entries {
			if _, ok, _ := groundtruth.ReadSession(run, e.Name()); e.IsDir() && ok {
				sites = append(sites, e.Name())
			}
		}
	}
	cb.Stamped = true
	recs := make([]groundtruth.SessionRecord, 0, len(sites))
	var problems []string
	for _, slug := range sites {
		rec, ok, err := groundtruth.ReadSession(run, slug)
		switch {
		case err != nil:
			return 0, err
		case !ok:
			problems = append(problems, slug+": no finished session")
			continue
		case rec.Capture != nil:
			problems = append(problems, fmt.Sprintf("%s: already names build %s", slug, short(rec.Capture.Commit)))
			continue
		}
		started, err := time.Parse(time.RFC3339, rec.Started)
		if err != nil {
			problems = append(problems, slug+": no session start time")
			continue
		}
		if started.Before(built) {
			problems = append(problems, fmt.Sprintf("%s: its session started %s, before the binary was written (%s)",
				slug, started.UTC().Format(time.RFC3339), built.UTC().Format(time.RFC3339)))
			continue
		}
		rec.Capture = &cb
		recs = append(recs, rec)
	}
	if len(problems) > 0 {
		return 0, fmt.Errorf("bench: stamp: nothing written:\n  %s", strings.Join(problems, "\n  "))
	}
	for i, rec := range recs {
		if err := groundtruth.WriteSession(run, sites[i], rec); err != nil {
			return i, err
		}
	}
	return len(recs), nil
}

// ReadSiteList reads one slug per line; blank lines and # comments are skipped.
func ReadSiteList(file string) ([]string, error) {
	f, err := os.Open(filepath.Clean(file))
	if err != nil {
		return nil, fmt.Errorf("bench: %w", err)
	}
	defer func() { _ = f.Close() }()
	var out []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if line := strings.TrimSpace(sc.Text()); line != "" && !strings.HasPrefix(line, "#") {
			out = append(out, line)
		}
	}
	return out, sc.Err()
}
