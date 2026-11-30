package branded

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/GerMP21/Omnisnap/internal/process"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

// componentDirs lists, per browser, the directories of a warmed profile (from
// the user-data directory) where the component updater keeps the blocking
// components: each holds one <version>/ subdirectory per downloaded version,
// with a manifest.json. Measured on real warms (align-specs-with-code task
// 3.1, Brave 1.100.59 and Edge 157.0.4341.60 on Linux); a browser without an
// entry records no components.
var componentDirs = map[string][]string{
	// Brave names its components by extension id, the same on every
	// platform: the Shields ad-block lists, then the Shields data files and
	// the query filter.
	"brave": {
		"iodkpdagapdfkphljnddpjlldadblomo", // Brave Default Adblock Filters
		"kihnoaefogbkmblfimmibknnmkllbhlf", // Brave Default Privacy Filters
		"adcocjohghhfpidemphmcmlmhnfgikei", // Brave First Party Adblock Filters
		"jmfhneobcdckobmonkfjkbknnjjnegoh", // Allow Facebook Embeds
		"gkboaolpopklhgplhaaiboijnklogmbc", // Regional Catalog
		"mfddibmblmbccpadfndgakiopmmhebop", // Resources
		"afalakplffnnnlkncjhbmahjfjhmlkal", // Brave Local Data Files Updater
		"cemdlagocoimleflkfkjoihojfainiho", // Query Filter
	},
	// Edge's tracking prevention lists. On Linux the directory stays empty,
	// so Edge records an empty list there (it blocked nothing: SPEC-branded).
	"edge": {"Trust Protection Lists"},
}

// templateMeta is omnisnap-template.json, written into a template when it is
// warmed: what host.json records about it.
type templateMeta struct {
	Browser    string             `json:"browser"`
	Version    string             `json:"version"`
	Built      time.Time          `json:"built"`
	Components []schema.Component `json:"components,omitzero"`
}

// scanComponents reads the blocking components of a warmed profile: for each
// of the browser's component directories, the highest version subdirectory
// and its manifest's name. A directory that is missing is left out. It is nil
// for a browser with no component directories, and empty (not nil) for one
// whose directories hold nothing yet.
func scanComponents(profile, browser string) []schema.Component {
	dirs, ok := componentDirs[browser]
	if !ok {
		return nil
	}
	out := []schema.Component{}
	for _, rel := range dirs {
		dir := filepath.Join(profile, filepath.FromSlash(rel))
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		best := ""
		for _, e := range entries {
			if !e.IsDir() || !isVersion(e.Name()) {
				continue
			}
			if _, err := os.Stat(filepath.Join(dir, e.Name(), "manifest.json")); err != nil {
				continue
			}
			if best == "" || compareVersions(e.Name(), best) > 0 {
				best = e.Name()
			}
		}
		if best == "" {
			continue
		}
		name := filepath.Base(dir)
		var m struct {
			Name string `json:"name"`
		}
		if b, err := os.ReadFile(filepath.Join(dir, best, "manifest.json")); err == nil && json.Unmarshal(b, &m) == nil && m.Name != "" {
			name = m.Name
		}
		out = append(out, schema.Component{Name: name, Version: best})
	}
	return out
}

// isVersion reports whether s is a dotted version: digits and dots, starting
// and ending with a digit.
func isVersion(s string) bool {
	if s == "" || strings.HasPrefix(s, ".") || strings.HasSuffix(s, ".") || strings.Contains(s, "..") {
		return false
	}
	return strings.Trim(s, "0123456789.") == ""
}

// compareVersions compares two dotted versions part by part, numerically.
func compareVersions(a, b string) int {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := range max(len(pa), len(pb)) {
		var x, y int
		if i < len(pa) {
			x, _ = strconv.Atoi(pa[i])
		}
		if i < len(pb) {
			y, _ = strconv.Atoi(pb[i])
		}
		if x != y {
			return x - y
		}
	}
	return 0
}

// writeTemplateMeta writes omnisnap-template.json into a template directory.
func writeTemplateMeta(dir string, m templateMeta) error {
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, process.TemplateMetaFile), append(b, '\n'), 0o644)
}

// readTemplateMeta reads a template's omnisnap-template.json; ok is false for
// a template without one (warmed before v0.3.0-rc.1) or with an unreadable one.
func readTemplateMeta(dir string) (templateMeta, bool) {
	b, err := os.ReadFile(filepath.Join(dir, process.TemplateMetaFile))
	if err != nil {
		return templateMeta{}, false
	}
	var m templateMeta
	if err := json.Unmarshal(b, &m); err != nil {
		return templateMeta{}, false
	}
	return m, true
}
