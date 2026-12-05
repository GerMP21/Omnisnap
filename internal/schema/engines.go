package schema

// engineNames are the engine ids of discovery as people write them. The
// cause titles (internal/triage) and the PR comment (internal/cli) both use
// them, so a title says "Only in Chrome" where the comment says "Chrome on
// Linux".
var engineNames = map[string]string{
	"chrome":      "Chrome",
	"chrome-beta": "Chrome Beta",
	"chromium":    "Chromium",
	"edge":        "Edge",
	"brave":       "Brave",
	"opera":       "Opera",
	"vivaldi":     "Vivaldi",
	"firefox":     "Firefox",
	"firefox-esr": "Firefox ESR",
	"safari":      "Safari",
	"webkitgtk":   "WebKitGTK",
	"wpe":         "WPE WebKit",
}

// EngineName is an engine id as people write it; an id it does not know is
// returned as it is.
func EngineName(id string) string {
	if n, ok := engineNames[id]; ok {
		return n
	}
	return id
}
