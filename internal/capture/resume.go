package capture

import (
	"fmt"
	"os"
	"path/filepath"
)

// Resume (SPEC-capture.md): a page counts as done when every engine was
// attempted to the end — its last run captured or failed, or its run a failed
// (an engine that failed run a skips run b). An unreachable page is done too.
// --retry-failed retries unreachable pages and pages with failed captures
// (Failed); the capture lanes then take only the failed runs again.

// PageState is what the bundle says about one page.
type PageState struct {
	Done        bool
	Unreachable bool
	// Failed is true when one of the engines has an <engine>-<run>.error.txt
	// for one of its runs: a capture that failed, or one the failure policy
	// skipped. Done keeps its meaning; --retry-failed reads Failed.
	Failed bool
	Reason string // why it is unreachable
}

// ResumeState reads <out>/<slug> for the job's engines and run count.
func ResumeState(out, slug string, engines []string, runs int) PageState {
	if f, err := ReadFailure(out, slug); err == nil {
		return PageState{Done: true, Unreachable: true, Reason: f.Reason}
	}
	if runs < 1 {
		runs = 1
	}
	st := PageState{Done: true}
	for _, engine := range engines {
		done, failed := engineDone(out, slug, engine, runs)
		if failed {
			st.Failed = true
		}
		if !done {
			st.Done = false
		}
	}
	return st
}

// engineDone reports whether the engine's runs ended (every run has a capture
// or an error file, or an earlier run failed and the rest are skipped) and
// whether one of its runs has an error file.
func engineDone(out, slug, engine string, runs int) (done, failed bool) {
	complete := false
	for i := range runs {
		letter := string(rune('a' + i))
		base := filepath.Join(out, slug, engine+"-"+letter)
		captured := exists(base + ".json")
		failed := exists(base + ".error.txt")
		if captured {
			complete = true
			continue
		}
		if failed {
			return true, true // run 1..i are skipped by the failure policy
		}
		return false, false
	}
	return complete, false
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// ErrResumeSkipped marks a page skipped by --resume; the CLI reports it and
// moves on.
var ErrResumeSkipped = fmt.Errorf("resume: page already done")
