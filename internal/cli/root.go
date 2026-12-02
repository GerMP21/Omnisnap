// Package cli implements the omnisnap command line. Main returns an exit code
// instead of calling os.Exit, so every command can be tested in-process.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os/signal"
	"strings"
	"time"

	"github.com/GerMP21/Omnisnap/internal/process"
	"github.com/GerMP21/Omnisnap/internal/schema"
	"github.com/GerMP21/Omnisnap/internal/triage"
)

// Version is the release version, set at build time with
// -ldflags "-X github.com/GerMP21/Omnisnap/internal/cli.Version=v0.1.0".
var Version = "dev"

// Main runs the command named in args (args[0] is the program name) and
// returns the process exit code. Ctrl-C cancels the run; deferred cleanup
// still closes every browser.
func Main(args []string, stdout, stderr io.Writer) int {
	ctx, stop := signal.NotifyContext(context.Background(), stopSignals()...)
	defer stop()
	return main0(ctx, args, stdout, stderr, defaultEnv())
}

func main0(ctx context.Context, args []string, stdout, stderr io.Writer, e env) (code int) {
	defer func() {
		if p := recover(); p != nil {
			fmt.Fprintf(stderr, "omnisnap: internal error: %v\nThis is a bug: please report it with the command you ran (omnisnap %s).\n", p, Version)
			code = ExitInternal
		}
	}()
	if len(args) < 2 {
		fmt.Fprint(stderr, usage)
		return ExitUsage
	}
	cmd, rest := args[1], args[2:]
	// `<command> --help` (backlog B24): the command's usage on stdout, before
	// the sweep and before any parser sees the arguments.
	if cmd == "help" || wantsHelp(args[1:]) {
		fmt.Fprint(stdout, commandUsage(cmd))
		return ExitOK
	}
	// Cleanup layer 3: recover from a previous SIGKILL or power loss before
	// launching anything (SPEC-process.md). Never fatal.
	if cmd != "version" && !strings.HasPrefix(cmd, "-") {
		process.SweepLeftovers()
	}
	switch cmd {
	case "version":
		return runVersion(rest, stdout, stderr)
	case "browsers":
		return runBrowsers(ctx, newReporter(stdout, stderr, options{}), e, rest)
	case "check-fonts":
		return runCheckFonts(ctx, newReporter(stdout, stderr, options{}), e, rest)
	case "report":
		return runReport(ctx, newReporter(stdout, stderr, options{}), rest)
	case "merge":
		return runMerge(ctx, newReporter(stdout, stderr, options{}), rest)
	case "comment":
		return runComment(rest)
	case "warm":
		return runWarm(ctx, newReporter(stdout, stderr, options{}), e, rest)
	case "install":
		return runInstall(ctx, newReporter(stdout, stderr, options{}), e, rest)
	case "uninstall":
		return runUninstall(ctx, newReporter(stdout, stderr, options{}), e, rest)
	case "run":
		o, pos, err := parseArgs(rest)
		if err != nil {
			return usageError(stderr, err)
		}
		if len(pos) != 1 {
			return usageError(stderr, usageErr("run takes one job file"))
		}
		j, err := readJob(pos[0])
		if err != nil {
			return usageError(stderr, err)
		}
		if o.configRead, err = applyConfig(o, j); err != nil {
			return usageError(stderr, err)
		}
		if err := o.apply(j); err != nil {
			return usageError(stderr, err)
		}
		return runJob(ctx, j, o, newReporter(stdout, stderr, o), e)
	}
	if !strings.Contains(cmd, "://") && !strings.HasPrefix(cmd, "-") {
		fmt.Fprintf(stderr, "omnisnap: unknown command %q\n\n%s", cmd, usage)
		return ExitUsage
	}
	o, urls, err := parseArgs(args[1:])
	if err != nil {
		return usageError(stderr, err)
	}
	if len(urls) == 0 {
		return usageError(stderr, usageErr("no URL given"))
	}
	j := jobFromURLs(urls)
	if o.configRead, err = applyConfig(o, j); err != nil {
		return usageError(stderr, err)
	}
	if err := o.apply(j); err != nil {
		return usageError(stderr, err)
	}
	return runJob(ctx, j, o, newReporter(stdout, stderr, o), e)
}

func newReporter(stdout, stderr io.Writer, o options) *reporter {
	return &reporter{out: stdout, err: stderr, json: o.json, quiet: o.quiet, now: time.Now}
}

func usageError(stderr io.Writer, err error) int {
	msg := err.Error()
	if errors.Is(err, errUsage) {
		msg = strings.TrimPrefix(msg, errUsage.Error()+": ")
	}
	fmt.Fprintf(stderr, "omnisnap: %s\n(omnisnap --help for usage)\n", msg)
	return ExitUsage
}

func runVersion(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 {
		fmt.Fprintln(stderr, "omnisnap: version takes no arguments")
		return ExitUsage
	}
	// The first line stays `omnisnap <tag>`: scripts and tools/release read it.
	fmt.Fprintf(stdout, "omnisnap %s\n", Version)
	var schemas []string
	for _, n := range schema.Names {
		schemas = append(schemas, n+"/"+schema.Major)
	}
	fmt.Fprintf(stdout, "schemas: %s\n", strings.Join(schemas, " "))
	fmt.Fprintf(stdout, "model: %s\n", triage.ModelVersion())
	return ExitOK
}
