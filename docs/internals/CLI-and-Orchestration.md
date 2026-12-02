# CLI and orchestration

**Role.** The `omnisnap` command: parse the arguments, build the job, run every runtime module in order, report progress, and map the outcome to an exit code. Module `cli`, package [`internal/cli`](https://github.com/GerMP21/Omnisnap/tree/main/internal/cli), with the analysis glue in [`internal/pipeline`](https://github.com/GerMP21/Omnisnap/tree/main/internal/pipeline).

## Commands

From the usage text in [`help.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/help.go) (`omnisnap <command> --help` prints one line of it):

| Command | Does | Code |
|---|---|---|
| `omnisnap <url> [<url>...] [flags]` | a job from URLs | [`root.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/root.go) |
| `omnisnap run <job.json> [flags]` | a job from a file; flags override it | [`root.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/root.go) |
| `omnisnap report <bundle-dir>` | re-render `report.html` from a bundle's `summary.json` | [`report.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/report.go) |
| `omnisnap merge <bundle-dir>... -o <dir> [--rename-hosts]` | one bundle from several machines | [`merge.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/merge.go) |
| `omnisnap comment <merged-bundle> [--report-url U] [--run-url U] [--limit N]` | the PR comment as Markdown | [`comment.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/comment.go) |
| `omnisnap browsers [--json]` | discovery's result | [`browsers.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/browsers.go) |
| `omnisnap check-fonts` | the font-parity table | [`fonts.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/fonts.go) |
| `omnisnap warm <browser>` | warm a branded browser's template | [`warm.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/warm.go) |
| `omnisnap install firefox`, `uninstall firefox` | [Install](Install) | [`install.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/install.go) |
| `omnisnap version` | the tag, then `schemas:` (`schema.Names` at `schema.Major`) and `model:` ([`triage.ModelVersion`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/model.go): training date, feature count, `gbdt.json`'s SHA-256 prefix) | [`root.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/root.go) |

Flags for `<url>` and `run`: `--engines`, `--baseline`, `--out`, `--runs`, `--viewport` (repeatable), `--timeout`, `--resume`, `--retry-failed`, `--allow-small-pages`, `--no-audit`, `--no-warm`, `--neutral`, `--json`, `--quiet`, `--verbose`, `--max-browsers`, `--host-id`, `--config`, `--no-config` ([`options.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/options.go)).

## How a job runs

[`Main`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/root.go) sets up a context that SIGINT, SIGTERM and SIGHUP cancel on Unix ([`signals_unix.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/signals_unix.go)) and Ctrl-C cancels on Windows ([`signals_windows.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/signals_windows.go)), answers help first, runs the **sweeper** before any command but `version` ([Process management](Process-Management)), and dispatches. Help comes before the sweeper and before any parser: when the command is `help` or any argument is `-h`, `-help` or `--help` ([`wantsHelp`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/help.go)), it prints that command's usage (`commandUsage`; the top-level usage for a URL, a flag or `help`) and exits 0. The top-level usage is built from the same command list, and `TestUsageListsEveryFlag` checks that it names every flag. `main` in [`cmd/omnisnap`](https://github.com/GerMP21/Omnisnap/blob/main/cmd/omnisnap/main.go) only calls `os.Exit(cli.Main(...))`, so every command is a function from arguments to an exit code, and tests call it directly.

For `<url>` and `run`, the job is built ([`jobFromURLs`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/options.go) or [`readJob`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/options.go), which reads strictly), [`applyConfig`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/config.go) fills what the job leaves unset from `omnisnap.config.json` in the working directory (or `--config`'s file; none with `--no-config`), checking it strictly and against `resolve`'s bounds so an error names the file before discovery, the flags that were **set** override it ([`apply`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/options.go)), and [`runJob`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/run.go) runs:

1. [`resolve`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/options.go): defaults, URL checks, slugs, the host id's form (`--host-id` or `hostId`, which `writeBundle` writes as `host.json`'s `machine.id` and every result's `host.id`), and the viewports ([`resolveViewports`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/viewports.go): bounds, duplicates, 1 to 8, slugs that would meet after the viewport suffix).
2. Discovery, then [`makePlan`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/run.go): the baseline is the job's (which must be an installed Blink browser), else `chrome`, else the first Blink found. The engines are the job's, or every discovered browser. The id `webkit` becomes this platform's WebKit first ([`resolveWebKit`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/run.go): `safari` on macOS, `webkitgtk` then `wpe` on Linux, skipped with a reason on Windows); an engine named both ways runs once, and the job records the resolved ids. An engine that is not installed, or whose family has no driver, is **skipped** with the reason, and listed in `summary.json`.
   Then [`warmBranded`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/run.go): a planned Brave or Edge with no fresh template is warmed first, through `env.template` and `env.warm`, unless the job is neutral (a neutral launch never copies a template) or `--no-warm` is set ([Branded browsers](Branded-Browsers)). Only an interrupt stops the run here.
3. Launch the engines in **groups** of at most `--max-browsers` live browsers (default 3; [`options.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/options.go)), in job order with the baseline first. A failed launch does not count toward the cap. With `--max-browsers` engines or fewer there is one group, and the steps below run exactly as without the cap; with more, steps 3 to 5 repeat per group, each group's browsers closed before the next launches. Each browser starts through [`env.launch`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/env.go) with the job's `launchOptions` (today only `Neutral`, from `--neutral`): CDP for Blink, from a warmed template for branded ones, or under `Neutral` from a new profile with `branded.NeutralLaunch`'s settings; BiDi for Gecko; Classic for WebKit. Each is wrapped in a [`restartable`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/restart.go): `NewSession` opens a page, `Relaunch` closes a dead browser and launches a fresh one the same way and with the same options, which is the capture's crash retry. The `restartable` keeps how the first launch started the profile (`warm` from a template, `neutral` after a neutral launch, else `fresh`), and the run records it in `plan.profiles` for the bundle's labels ([Branded browsers](Branded-Browsers)). `check-fonts` launches with empty options. After every new session, `env.oom` re-applies the Linux out-of-memory score to the launched trees ([Process management](Process-Management)). A browser that fails to launch is skipped. If the baseline did not start, exit 2, unless the run was interrupted while it launched. A Ctrl-C between groups, or one that makes the baseline's or a whole group's launches fail, ends the run like any interrupt (exit 130, no summary): those engines are not broken, and a summary would pass the job off as finished.
4. The font pre-flight for the group's engines, against the baseline's report kept from the first group (its browser is closed by then), and a hint naming `omnisnap install firefox` when only one engine family is left.
5. Per page, `capture.RunPage` ([Capture pipeline](Capture-Pipeline)) with the group's engines. Only the first group carries the baseline and its failure policy; later groups skip the pages it found unreachable. `--resume` asks `capture.ResumeState` with the group's engine ids. With several viewports the pages are (page, viewport) pairs ([`pagesOf`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/viewports.go)): each its own slug (`<slug>--<w>x<h>`), reachability decision and `--resume` state, and the plan's viewport is set per pair, so the browser is resized, not relaunched; `writeBundle` loops over the same list and gives each result its `viewport`. Each page gets one `page-start` before its first capture and one `page-done` after its last: right after the page with one group, after the last group otherwise. The `Outcome` callback prints a line or an event per capture, a `LOST` line for a lost engine, and "(in a fresh browser: the first attempt crashed)" after a successful retry.
6. [`writeBundle`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/bundle.go): the analysis of every page and engine, `findings.json`, `host.json`, `summary.json`, `report.html` ([Architecture](Architecture)). Each pair gets the other engines as thirds with their families (from discovery), so design intent and consensus hear one engine per other family ([Layout diff](Layout-Diff)).

## Progress

The [`reporter`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/progress.go) prints either one human line per event, or with `--json` one NDJSON event per line and nothing else on stdout ([Data contracts](Data-Contracts), progress events). `--quiet` prints only the report path and errors. `reporter.warn(human, engine, page)` is for warnings, hints and skip notes: the human line as before, and under `--json` a `warning` event whose message is that line without its indentation.

## Exit codes

[`exit.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/exit.go):

| Code | Meaning |
|---|---|
| 0 | the job completed, with or without findings (report-only) |
| 1 | usage error: a bad flag, an unknown command, an invalid job file, nothing to capture |
| 2 | no usable baseline: no Blink browser, the baseline is missing or not Blink, or it did not start (`check-fonts`: no engine; `warm`: not installed). A single engine family exits 0 with an install hint |
| 3 | every capture of every page failed |
| 4 | internal error: a bug; the message asks for a report. Never an interrupt |
| 130 | interrupted (Ctrl-C, SIGTERM, SIGHUP): no summary, every browser closed, "run the same command with --resume to finish the job" |

[`exit.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/exit.go) holds the codes and the one mapping every command uses: `reporter.exitFor(ctx, err, otherwise)` returns 130 when the error is a cancellation or the context is cancelled, and `reporter.interrupt()` is the run's interrupt, with the `--resume` message. `runJob` also checks the context after the last group, since an interrupt during a page's captures is recorded as failed captures rather than returned.

## Tests

- [`run_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/run_test.go) with a fake environment: usage errors, exit codes 2, 3 and 4, the default baseline (`chrome`, else the first Blink browser), a URL run writing a bundle, a job file's interleaving, flags after the URL, resume, check-fonts, the font pre-flight, install and uninstall (also of only an interrupted install's leftovers), the single-family hint, merge, the neutral profile (`TestNeutralProfile`: Chromium `neutral`, Firefox `fresh`; `TestNeutralFlagOverridesTheJobFile`: `--neutral` wins over a job file's `"neutral": false`). [`intent_family_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/intent_family_test.go): with Chrome, Brave, Edge, Firefox and WebKitGTK, the Chrome-Firefox result's `keptBy` never names Brave or Edge. [`profile_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/profile_test.go): each engine's own profile label, and the neutral launch skipping the template, crash relaunch included.
- [`root_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/root_test.go): `TestMainExitCodesAndOutput`.
- [`hostid_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/hostid_test.go): `--host-id` in `host.json` and every result, the flag over the job's `hostId`, no id without either, and an invalid label as a usage error before anything launches.
- [`warning_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/warning_test.go): a skipped engine, a resumed page and the single-family hint are `warning` events under `--json`, and every line validates against `progress/1.json`.
- [`config_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/config_test.go): each scenario of the config file: read from the working directory and named, under a flag and under the job file, `--no-config`, `omnisnap.json` ignored, `--config`, every invalid file a usage error before discovery, and the `job` event's `config`.
- [`viewports_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/viewports_test.go): one viewport keeps the slugs; two give each page a slug per viewport and `resolve` accepts its own output; the suffix with a scale and the 100-character trim; duplicate, nine, out-of-bounds and malformed viewports, `viewport` with `viewports` in a job file or config file, and slugs that meet after the suffix are usage errors; `--viewport` replaces a job's list; a run of two pages at two viewports writes four slugs and four results in one browser per engine, and a resumed run captures only the slug that was removed.
- [`botwall_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/botwall_test.go): a small page under a real title is compared and every result carries the small-page warning (none under `--allow-small-pages`); under a challenge title it is a bot wall, and `failed.json` names the count and the title.
- [`groups_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/groups_test.go): the engine groups under `--max-browsers`: the flag, groups in job order with the baseline launched first, failed launches not using the cap, a page unreachable in the first group skipped later, the font check, page events and `--resume` (with `--retry-failed`) per group, the out-of-memory score after every session, and every browser closed on an early exit.
- [`interrupt_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/interrupt_test.go) and `TestInterruptBetweenGroups` ([`groups_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/groups_test.go)): an interrupt exits 130 while the baseline launches, between groups and mid-page, with no summary and the `--json` stream ending in an `error` event; `check-fonts`, `warm` and `install` exit 130 too, and an interrupted install keeps its partial download.
- [`deps_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/deps_test.go): `TestValidatorNotShipped`, the binary links no JSON Schema validator.
- [`crash_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/crash_test.go): a crashed engine leaves the job with one message and one `engine failed` event.
- [`comment_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/comment_test.go), [`report_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/report_test.go).
- [`TestWalkingSkeleton`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/e2e_browsers_test.go) (`browsers` tag): a real job end to end.

## Where the code differs from the spec

- **`--no-probes` and `--open` do not exist.** `SPEC-cli.md` lists both. Probes can be turned off only in the job file (`"probes": false`). The report is never opened automatically; the CLI prints its path.

## Spec

[`specs/SPEC-cli.md`](https://github.com/GerMP21/Omnisnap/blob/main/specs/SPEC-cli.md).

## Source files

- [`cmd/omnisnap/main.go`](https://github.com/GerMP21/Omnisnap/blob/main/cmd/omnisnap/main.go): the released binary's entry point: calls `cli.Main` and exits with its code
- [`internal/cli/root.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/root.go): `Main`: help, command dispatch, the progress reporter choice, `omnisnap version` (three lines; the first stays `omnisnap <tag>`)
- [`internal/cli/help.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/help.go): the usage text, one block per command, and `wantsHelp`
- [`internal/cli/options.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/options.go): flag parsing (`runFlags` defines the `<url>`/`run` flags), building a job from URLs or reading a job file
- [`internal/cli/config.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/config.go): `applyConfig`: the config file under the job file and over the defaults; the run names it in the `job` event and a `config:` line
- [`internal/cli/viewports.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/viewports.go): `pagesOf` (every page at every viewport, with its slug), `resolveViewports` (bounds, duplicates, the count, `viewport` first and `viewports` only when there are several), `parseViewport` and `eitherViewport`
- [`internal/cli/run.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/run.go): `runJob`, `makePlan` and `warmBranded`: discovery, the plan, the warm on first use, the engine groups, each page, the bundle
- [`internal/cli/env.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/env.go): `canDrive` and `launch`: which engines can run here and how each starts; the `template` and `warm` hooks
- [`internal/cli/restart.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/restart.go): a session that can be relaunched after a crash
- [`internal/cli/bundle.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/bundle.go): `writeBundle`: summary.json, the audit findings, the report
- [`internal/cli/progress.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/progress.go): the human and JSON progress reporters
- [`internal/cli/exit.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/exit.go): the exit codes, public API for the wrappers and the Action, and `exitFor`, which maps an interrupt to 130
- [`internal/cli/browsers.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/browsers.go): `omnisnap browsers`
- [`internal/cli/report.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/report.go): `omnisnap report`: re-render report.html from a bundle
- [`internal/cli/fonts.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/fonts.go): `omnisnap check-fonts`
- [`internal/cli/signals_unix.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/signals_unix.go): the signals that stop a run, on Unix
- [`internal/cli/signals_windows.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/signals_windows.go): the signals that stop a run, on Windows
- [`internal/cli/webkit_engine.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/webkit_engine.go): a WebKit session that owns its driver process (Linux and macOS)
- [`internal/cli/webkit_linux.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/webkit_linux.go): `launchWebKit` on Linux: WPE or WebKitGTK
- [`internal/cli/webkit_darwin.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/webkit_darwin.go): `launchWebKit` on macOS: Safari
- [`internal/cli/webkit_other.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/webkit_other.go): `launchWebKit` elsewhere: not available
- [`internal/pipeline/diff.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/pipeline/diff.go): `pipeline.Run`: layout diff, appearance and triage for one page pair
- [`internal/pipeline/findings.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/pipeline/findings.go): findings.json: the causes and findings per pair
- [`internal/pipeline/intent.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/pipeline/intent.go): intent violations joined into the findings' words
- [`internal/fsutil/atomic.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/fsutil/atomic.go): `WriteAtomic`: every bundle file is written whole or not at all
