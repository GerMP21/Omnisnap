package cli

import "strings"

// Help (backlog B24): `omnisnap <command> --help` prints that command's usage
// and exits 0. main0 asks wantsHelp before the leftover sweep and before any
// command parser sees the arguments, so no parser handles help itself.

// command is one line of the usage and the text `<command> --help` prints.
type command struct {
	name  string // the word after omnisnap; "" for `omnisnap <url>...`
	line  string // the synopsis after "omnisnap "
	about string // one sentence for `<command> --help`
}

// commands are in the order the top-level usage lists them.
var commands = []command{
	{"", "<url> [<url>...] [flags]", "Capture each page in every installed engine and write a report."},
	{"run", "run <job.json> [flags]", "Capture the pages of a job file in every installed engine and write a report."},
	{"report", "report <bundle-dir>", "Re-render a bundle's report.html from its summary.json."},
	{"merge", "merge <bundle-dir>... -o <merged-dir> [--rename-hosts]", "Merge bundles from several machines into one bundle and report."},
	{"comment", "comment <merged-bundle> [--report-url U] [--run-url U] [--limit N]", "Print the pull-request comment for a merged bundle as Markdown."},
	{"browsers", "browsers [--json]", "List the browsers found on this machine."},
	{"check-fonts", "check-fonts", "Compare the fonts each engine family resolves (the font-parity pre-flight)."},
	{"warm", "warm <browser>", "Prepare Brave's or Edge's blocking profile (filter lists and components)."},
	{"install", "install firefox [--channel release|esr] [--version v]", "Download a Firefox into Omnisnap's browser cache."},
	{"uninstall", "uninstall firefox [--channel release|esr]", "Remove a Firefox from Omnisnap's browser cache."},
	{"version", "version", "Print the version."},
}

// runFlagsHelp documents the flags of `<url>` and `run` (parseArgs).
const runFlagsHelp = `Flags (for <url> and run; they override the job file, which overrides
omnisnap.config.json in the working directory):
  --engines a,b,c     engines to capture (default: every discovered one)
  --baseline id       baseline engine, a Blink browser (default chrome, else the first Blink)
  --out dir           output directory (default ./omnisnap-out)
  --runs n            captures per engine and page (default 2)
  --viewport WxH      viewport (default 1280x800); repeat it for several
  --timeout d         navigation timeout (default 30s)
  --resume            skip pages already captured to the end
  --retry-failed      with --resume, retry failed captures and unreachable pages
  --allow-small-pages no bot-wall rule for small pages, and no small-page warning
  --no-audit          skip the single-engine layout audit
  --no-warm           do not warm Brave or Edge first (no visits outside the job)
  --neutral           fresh profiles, branded blocking disabled where possible
  --brave-screen=false  keep the made-up screen that Brave shows pages (default true:
                      on Linux it reports 1920x1200, like the other engines)
  --json              NDJSON progress on stdout, nothing else
  --quiet             print only the report path and errors
  --verbose           more detail on errors
  --max-browsers n    browsers alive at once; more engines run in groups (default 3)
  --host-id label     name this machine in the bundle and in merge (default <os>-<arch>)
  --config path       read this config file (default ./omnisnap.config.json when it exists)
  --no-config         read no config file
`

// usage is the top-level usage, built from commands so the two cannot
// disagree.
var usage = func() string {
	var b strings.Builder
	for i, c := range commands {
		if i == 0 {
			b.WriteString("usage: omnisnap ")
		} else {
			b.WriteString("       omnisnap ")
		}
		b.WriteString(c.line + "\n")
	}
	b.WriteString("\n" + commands[0].about + "\n")
	b.WriteString("omnisnap <command> --help prints one command's usage.\n\n")
	b.WriteString(runFlagsHelp)
	return b.String()
}()

// commandUsage is what `omnisnap <name> --help` prints. A URL, a flag or an
// unknown word gets the top-level usage.
func commandUsage(name string) string {
	for _, c := range commands[1:] {
		if c.name != name {
			continue
		}
		s := "usage: omnisnap " + c.line + "\n\n" + c.about + "\n"
		if name == "run" {
			s += "\n" + runFlagsHelp
		}
		return s
	}
	return usage
}

// wantsHelp is true when an argument asks for help: the spellings Go's flag
// package treats as help.
func wantsHelp(args []string) bool {
	for _, a := range args {
		switch a {
		case "-h", "-help", "--help":
			return true
		}
	}
	return false
}
