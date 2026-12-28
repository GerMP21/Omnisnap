# Spec: cli

Module id: `cli` · Packages: `cmd/omnisnap`, `internal/cli` · Depends on: all runtime modules · Milestone: M0–M2 · Conventions: [CONVENTIONS.md](CONVENTIONS.md)

## Objective

One command a frontend developer can run with no setup and no test code:

```
omnisnap https://localhost:3000
```

It finds the installed browsers, captures every engine, compares them, writes the bundle and opens (or prints the path of) the report. The same binary is what the wrappers and the CI Action drive through `job.json`. Report-only: findings never make the command fail.

## Commands (the surface)

| Command | Does | Milestone |
|---|---|---|
| `omnisnap <url> [<url>...]` | capture + diff + report with defaults | M0 (capture + viewer), M1 (diff) |
| `omnisnap run <job.json>` | the same from a job file (wrappers, Action) | M0 |
| `omnisnap browsers [--json]` | list discovered browsers (`discovery`) | M0 |
| `omnisnap report <bundle>` | re-render `report.html` from a bundle | M1 |
| `omnisnap merge <bundle>... -o <dir> [--rename-hosts]` | combine bundles from several machines (`merge`); `--out` is `-o`'s long form, and `--rename-hosts` gives a second bundle from the same host the id `<id>-2` (then `-3`) instead of refusing it (`internal/cli/merge.go`) | M2 |
| `omnisnap comment <merged-bundle>` | render the PR comment (markdown) from a merged bundle | M2 |
| `omnisnap install firefox [--channel release\|esr] [--version V]` / `omnisnap uninstall firefox [--channel release\|esr]` | opt-in download (`install`): `--version` pins a Firefox version instead of the channel's latest. `uninstall` checks `--channel` and otherwise ignores it, since it removes every cached build (`internal/cli/install.go`) | M0 |
| `omnisnap warm <browser>` | build a warmed template profile (`branded`) | M1 |
| `omnisnap check-fonts` | font-parity pre-flight | M0 |
| `omnisnap version` | three lines: `omnisnap <tag>`; `schemas: capture/1 config/1 findings/1 host/1 job/1 progress/1 summary/1`; `model: trained 2026-12-03, 82 features, gbdt.json sha256 <12 hex>`. The first line never changes shape, since scripts and `tools/release` read it | M0 |

Every command answers `--help` or `-h`, anywhere among its arguments, with its own usage on stdout and exit 0, before anything else runs (no leftover sweep, no discovery). `omnisnap help`, `omnisnap --help` and a URL with `--help` print the top-level usage, which lists every command and every flag.

### Flags (for `<url>` and `run`; flags override the job file, which overrides the config file)

`--engines chrome,firefox,webkit` (`webkit` = this platform's WebKit: Safari on macOS, WebKitGTK else WPE on Linux; skipped with a reason on Windows) · `--baseline chrome` · `--out <dir>` (default `./omnisnap-out`) · `--runs 2` · `--viewport 1280x800` (repeatable: every page at each viewport, see Viewports) · `--neutral` · `--no-probes` (not implemented yet: the job file's `"probes": false` turns probes off) · `--no-audit` · `--no-warm` (no warm of Brave or Edge before the captures, `SPEC-branded.md`) · `--brave-screen` (default true; `false` leaves Brave's screen protection on, Linux only, `SPEC-branded.md`) · `--timeout 30s` · `--resume` · `--retry-failed` · `--allow-small-pages` · `--max-browsers 3` (live browsers at once; more engines run in groups, `SPEC-process.md` Resources) · `--host-id <label>` (names the machine: `host.json`'s `machine.id` and every result's `host.id`, which merge uses instead of `<os>-<arch>`; the job field `hostId`; 1 to 40 lowercase letters, digits, `.`, `_` and `-`, starting with a letter or digit, else exit 1 before discovery) · `--config <path>` (the config file to read instead of `./omnisnap.config.json`; a missing file exits 1) · `--no-config` (read no config file; with `--config`, exit 1) · `--open` (open the report when done; default on for a TTY; not implemented yet) · `--json` (NDJSON progress on stdout, human output off) · `--quiet` · `--verbose`.

`omnisnap comment` takes its own flags: `--report-url <url>` (link to the merged report), `--run-url <url>` (link to the workflow run) and `--limit <chars>` (markdown length cap, default 65,000 — GitHub's comment cap is 65,536). The bundle directory may come before or after the flags.

M0 (Task 15) implements `<url>`, `run`, `browsers`, `version` and the flags `--engines`, `--baseline`, `--out`, `--runs`, `--viewport`, `--timeout`, `--json`, `--quiet`, `--verbose`. The others come with their modules: `--resume` (Task 26), `--no-probes` (Task 27), `--no-audit` (Task 34), `--neutral` (Task 68), `--open`. `report` and `merge` come with the viewer and the merge module (Tasks 60, 77) and `comment` with the Action (Task 80). `--allow-small-pages` drops the bot-wall rule (under 50 elements with an empty or challenge title, `SPEC-capture.md`) and the small-page warning for planted and test pages; the timeout and navigation rules still apply.

### Config file

A job's settings come from the flags, then the job file given to `omnisnap run`, then the config file, then the built-in defaults, in that order. The config file is `omnisnap.config.json` in the working directory when it exists (parent directories are not searched), or the file `--config <path>` names; `--no-config` reads none, and no other file (such as an `omnisnap.json`) is read for settings. It holds the job file's settings without `pages` and `output`: `engines`, `baseline`, `runs`, `viewport` or `viewports`, `timeouts`, `probes`, `fontParity`, `neutral`, `hostId` and `$schema`, under `https://omnisnap.org/schema/config/1.json` (`schema/config.schema.json`). An unknown field, `pages`, `output`, a value out of the job schema's bounds or a missing `--config` file exits 1 (usage) before discovery, naming the file and the field. The run names the file it read: a `config: <path>` line in the human output and the `job` event's `config` field. Since `v0.3.0-rc.1` (backlog B7, row 5); `internal/cli/config.go`, applied in `root.go` before the flags.

### Viewports

A job captures every page at each of its viewports: `--viewport WxH`, which may be repeated and then replaces the job's `viewport` or `viewports`; else the job file's or the config file's `viewport` or `viewports` (1 to 8; both in one file exits 1); else 1280×800 at scale 1. Each viewport is width 200 to 2560, height 200 to 16000, scale up to 4; the same viewport twice, more than 8, or a value out of bounds exits 1 before discovery. With one viewport nothing changes. With several, each (page, viewport) is a page of the bundle: its slug is the page's slug plus `--<w>x<h>`, plus `-<scale>x` when the scale is not 1 (`example.com--390x844-3x`), the base trimmed to keep the slug within 100 characters; two pages that would share a slug that way exit 1, naming both URLs. The page loop runs over (page, viewport), each with its own reachability decision and `--resume` state; the browser is resized between viewports, not relaunched. Each result carries its `viewport`, the summary's `job.viewport` is the first and `job.viewports` lists them all, the `job` event's `pages` counts (page, viewport) pairs, and the report and the comment show the viewport next to the URL. Since `v0.3.0-rc.1` (backlog B7, row 9); `internal/cli/viewports.go`.

### Exit codes

| Code | Meaning |
|---|---|
| 0 | completed (with or without findings: report-only) |
| 1 | usage error (bad flag, invalid job file) |
| 2 | no usable baseline: no Blink browser, the baseline is missing or not Blink, or it did not start (`check-fonts`: no engine found; `warm`: the browser is not installed). A run with a single engine family is not an error: it exits 0 with a hint to install another (`omnisnap install firefox`) |
| 3 | every capture of every page failed |
| 4 | internal error (bug; message asks for a report). Never an interrupt |
| 130 | interrupted (Ctrl-C, SIGTERM, SIGHUP): no `summary.json`, every browser closed; `--resume` finishes the job |

An interrupt ends every command with 130, on every OS, wherever it arrives: while engines launch (the baseline included), between engine groups, before or during a page's captures, or during an install's download, whose partial file stays in `downloads/` for the next attempt. The message is "interrupted: run the same command with --resume to finish the job" (other commands: "interrupted"), on stderr and, under `--json`, as the last event, an `error` event; no `done` event follows. ~~Whether interrupts get their own code is open (backlog B7).~~ Answered 2026-11-30 (backlog B7, change settle-public-surface-questions): 130, one code for every stop signal, since the process cannot tell which signal stopped it and Windows has no signal numbers.

### Output

- TTY: a compact live table (page × engine: capturing / ok / failed), then a summary (Report causes per page, report path).
- `--json`: progress events from `SPEC-bundle-schema.md`, one per line; the last event is `done` with the summary path.
- Errors go to stderr as one line each; `--verbose` adds driver and timing detail.

## Tech stack

Standard library `flag` with subcommands (no CLI framework: ask first to add one); everything else via the runtime modules.

## Project structure

`cmd/omnisnap/main.go` (only calls `cli.Main(os.Args, os.Stdout, os.Stderr) int`); `internal/cli/{root.go, help.go, options.go, config.go, viewports.go, run.go, bundle.go, env.go, restart.go, signals_unix.go, signals_windows.go, webkit_engine.go, webkit_linux.go, webkit_darwin.go, webkit_other.go, browsers.go, report.go, merge.go, comment.go, install.go, warm.go, fonts.go, progress.go, exit.go}`: `options.go` holds the run flags and the job checks, `config.go` the config file, `viewports.go` a job's viewports (each page captured at each one), `bundle.go` writes the bundle (`writeBundle`), `env.go` the machine the commands run on (tests replace it), `restart.go` the crash policy's relaunch, and the `webkit_*.go` files the WebKit lane per OS.

## Code style

Per conventions. `cli.Main` returns an exit code and never calls `os.Exit` (testable); every subcommand is a function from parsed options to an error mapped to a code.

## Testing strategy

- **Unit:** flag parsing, job/flag precedence, exit-code mapping, progress encoding (golden NDJSON), TTY vs non-TTY output.
- **e2e (`e2e` tag, `go test -tags e2e ./test/e2e/...`):** `TestPipelineSummaryIsSchemaValid` (the bundle of the planted pages is schema-valid), `TestPlantedGates` (the planted gates pass), `TestProgressStreamWithinTheCap` (the `--json` stream of the served planted pages in Chrome, Firefox and WebKitGTK); `omnisnap <url>` on the local planted server with Chrome + Firefox; killed with SIGINT mid-run leaves no processes and a resumable bundle.
- **Help:** `TestEveryCommandAnswersHelp` (every command, with `--help` and `-h`, also after other arguments: exit 0, its usage on stdout, nothing on stderr, no discovery) and `TestUsageListsEveryFlag` (every flag of the `run`/`<url>` and `comment` flag sets, and each hand-parsed flag, is in its command's usage).

## Boundaries

- **Always:** exit 0 when the job completed, whatever was found; print the report path.
- **Ask first:** new subcommands or flags (each is public API for the wrappers); changing exit codes.
- **Never:** download anything outside `install` and the warm of a branded browser (`warm`, or automatically before a run that includes Brave or Edge, unless `--no-warm` or `--neutral`; `SPEC-branded.md`); open a browser window for the report in `--json` mode or without a TTY.

## Success criteria

1. On a machine with Chrome and Firefox, `omnisnap https://example.com` writes a valid bundle and report in ≤ 60 s.
2. `omnisnap run` on the planted job passes the planted gates.
3. Exit codes match the table in tests for each condition.
4. `--json` output: every line validates against the progress schema; nothing else is written to stdout.
5. SIGINT stops within 5 s, cleans up (`SPEC-process.md`), and `--resume` completes the job afterwards.

## Open questions

- ~~Should `omnisnap <url>` with only Blink browsers installed (no Firefox) suggest `omnisnap install firefox`, with exit code 2?~~ Answered by the code (align-specs-with-code, 2026-11-29): it prints the hint and exits 0; exit code 2 is for no usable baseline.
- ~~Config file (`omnisnap.json` in the project) in v1, or job files only?~~ Answered 2026-11-30 (backlog B7, change settle-public-surface-questions): now, `omnisnap.config.json` (see Config file above); not `omnisnap.json`, which projects use for job files.
