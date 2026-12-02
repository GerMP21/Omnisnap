package cli

import (
	"context"
	"errors"
)

// Exit codes are public API for the wrappers and the CI Action (SPEC-cli.md,
// "Exit codes"). Findings never change the code: Omnisnap is report-only.
const (
	ExitOK        = 0 // completed, with or without findings
	ExitUsage     = 1 // bad flag, unknown command, invalid job file
	ExitNoBrowser = 2 // no usable baseline (a single family exits 0 with a hint)
	ExitAllFailed = 3 // every capture of every page failed
	ExitInternal  = 4 // a bug: the message asks for a report; never an interrupt
	// ExitInterrupted: Ctrl-C, SIGTERM or SIGHUP stopped the command (backlog
	// B7 row 11, change settle-public-surface-questions). One code for every
	// stop signal: signal.NotifyContext does not say which one cancelled the
	// context, and Windows has no signal numbers for 128+n.
	ExitInterrupted = 130
)

// Interrupt messages. A run says how to finish its job; other commands just
// stop.
var (
	errRunInterrupted = errors.New("interrupted: run the same command with --resume to finish the job")
	errInterrupted    = errors.New("interrupted")
)

// interrupted reports whether err, or the command's context, is a
// cancellation: the command stopped because of an interrupt, not a failure.
func interrupted(ctx context.Context, err error) bool {
	return errors.Is(err, context.Canceled) || (ctx != nil && ctx.Err() != nil)
}

// exitFor reports err and returns the command's exit code: ExitInterrupted
// (reporting "interrupted") when the command was interrupted, otherwise
// otherwise. Every command maps its errors through it, so an interrupt never
// exits 4 (ExitInternal) or as a usage or browser error.
func (r *reporter) exitFor(ctx context.Context, err error, otherwise int) int {
	if interrupted(ctx, err) {
		r.fatal(errInterrupted)
		return ExitInterrupted
	}
	r.fatal(err)
	return otherwise
}

// interrupt reports an interrupted run (omnisnap <url>, omnisnap run): no
// summary.json was written, and --resume finishes the job.
func (r *reporter) interrupt() int {
	r.fatal(errRunInterrupted)
	return ExitInterrupted
}
