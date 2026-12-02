package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/GerMP21/Omnisnap/internal/schema"
)

// reporter prints progress: NDJSON events (--json, schema/progress.schema.json)
// or one human line per event. With --json nothing else goes to stdout.
type reporter struct {
	out   io.Writer
	err   io.Writer
	json  bool
	quiet bool
	now   func() time.Time
}

// event reports ev (nil: a human line only).
func (r *reporter) event(ev any, human string) {
	if r.json {
		if ev == nil {
			return
		}
		b, _ := json.Marshal(ev) // event structs always marshal
		fmt.Fprintf(r.out, "%s\n", b)
		return
	}
	if !r.quiet && human != "" {
		fmt.Fprintln(r.out, human)
	}
}

// warn reports a warning, hint or skip note that does not stop the run: the
// human line as it always was, and under --json a warning event whose message
// is that line without its indentation (backlog B7 row 1). engine and page
// name what it is about, when it is one engine or one page.
func (r *reporter) warn(human, engine, page string) {
	r.event(schema.NewWarningEvent(r.now(), strings.TrimSpace(human), engine, page), human)
}

// fatal reports an error that ends the run.
func (r *reporter) fatal(err error) {
	if r.json {
		r.event(schema.NewErrorEvent(r.now(), err.Error()), "")
	}
	fmt.Fprintln(r.err, "omnisnap:", err)
}
