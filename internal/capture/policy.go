package capture

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/GerMP21/Omnisnap/internal/drivers"
	"github.com/GerMP21/Omnisnap/internal/fsutil"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

// The failure policy of SPEC-capture.md, live pages only (planted pages are
// always fully captured: Plan.FullCapture):
//
//   - the baseline's run a fails with a timeout or a network error, or returns
//     fewer than BotWallNodes elements under a title that is empty or a
//     challenge or error title (a bot wall) -> the page is unreachable:
//     failed.json, no other engine captures it, run b is skipped;
//   - a small page under any other title is compared, and its results say so
//     (SmallPageWarning);
//   - an engine that failed run a skips its run b.

// BotWallNodes: below this element count a page may be a bot wall (the
// spike: challenge pages render a handful of nodes). The count alone is not
// enough: on the 500-site crawl 20 of the 78 baselines under it were real
// small pages (backlog B7, row 7).
const BotWallNodes = 50

// wallTitles are case-insensitive substrings of the titles challenge and
// error pages use, each seen on the crawl (settle-public-surface-questions,
// design Row 7). A wall this list misses is compared and may report noise;
// adding a title is a fix, not a change of meaning.
var wallTitles = []string{
	"just a moment",      // chatgpt.com
	"attention required", // sourceforge.net
	"access denied",      // adobe.com
	"forbidden", "403",   // launchpad.net
	"429", "too many requests", // torob.com
	"503", "service unavailable", // lookmovie2.to
	"captcha",                        // 2gis.com
	"are you a robot",                // redfin.com
	"confirm you are human",          // siemens.com
	"client challenge",               // slideshare.net
	"request could not be satisfied", // checkpoint.com
	"has been blocked",               // uidai.gov.in
	"temporarily unavailable",        // sedo.com
}

// wallTitle reports whether a small page's title marks it as a bot wall:
// empty (a blank shell), or containing an entry of wallTitles.
func wallTitle(title string) bool {
	t := strings.ToLower(strings.TrimSpace(title))
	if t == "" {
		return true
	}
	for _, w := range wallTitles {
		if strings.Contains(t, w) {
			return true
		}
	}
	return false
}

// SmallPageWarning is the warning a compared page's results carry when the
// baseline rendered fewer than BotWallNodes elements, "" otherwise.
func SmallPageWarning(nodes int) string {
	if nodes >= BotWallNodes {
		return ""
	}
	return fmt.Sprintf("small page: %d elements on the baseline", nodes)
}

// Failure is <slug>/failed.json: why a page is unreachable.
type Failure struct {
	Slug   string    `json:"slug"`
	URL    string    `json:"url"`
	Reason string    `json:"reason"`
	At     time.Time `json:"at"`
}

// unreachable reports whether the baseline's run a means the page cannot be
// compared: a timeout or navigation error, or a bot wall. allowSmall drops the
// bot-wall rule, not the error rules (a small page still has to load).
func unreachable(res Result, err error, allowSmall bool) (string, bool) {
	switch {
	case err == nil && !allowSmall && res.Nodes < BotWallNodes && wallTitle(res.Title):
		title := "with no title"
		if t := strings.TrimSpace(res.Title); t != "" {
			title = fmt.Sprintf("titled %q", t)
		}
		return fmt.Sprintf("baseline rendered %d elements %s: a bot wall or an error page", res.Nodes, title), true
	case errors.Is(err, drivers.ErrTimeout):
		return "baseline timed out: " + err.Error(), true
	case errors.Is(err, drivers.ErrNavigation):
		return "baseline could not load the page: " + err.Error(), true
	}
	return "", false
}

// WriteFailure writes <out>/<slug>/failed.json atomically.
func WriteFailure(out string, page schema.PageRef, reason string) error {
	dir := filepath.Join(out, page.Slug)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("capture: %w", err)
	}
	f := Failure{Slug: page.Slug, URL: page.URL, Reason: reason, At: time.Now().UTC()}
	return fsutil.WriteAtomic(filepath.Join(dir, "failed.json"), func(w io.Writer) error {
		return json.NewEncoder(w).Encode(f)
	})
}

// ReadFailure reads <out>/<slug>/failed.json; fs.ErrNotExist when the page is
// not marked unreachable.
func ReadFailure(out, slug string) (Failure, error) {
	b, err := os.ReadFile(filepath.Join(out, slug, "failed.json"))
	if err != nil {
		return Failure{}, err
	}
	var f Failure
	if err := json.Unmarshal(b, &f); err != nil {
		return Failure{}, fmt.Errorf("capture: %s/failed.json: %w", slug, err)
	}
	return f, nil
}
