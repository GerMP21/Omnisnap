# Proposal

## Why

From `v0.3.0` on, a `0.3.x` patch must not rename, remove or change the meaning of anything on the public surface: the CLI's flags and exit codes, the bundle and job schemas, the `--json` progress events, the Action's and `report.yml`'s inputs, and the npm and PyPI APIs (`specs/CONVENTIONS.md`, "Versioning"). Backlog B7 lists eleven open spec questions whose answers would change one of these (two more are already struck through). An answer that is not additive and comes after `v0.3.0` costs a breaking minor, `0.4.0`.

B7 was retargeted to `0.3.0` on 2026-11-25. On 2026-11-29 the owner put every change from the documentation audit, this one included, into a new candidate, `v0.2.0-rc.6`; on 2026-11-30 the owner skipped the `v0.2.0` stable and made that candidate `v0.3.0-rc.1`. So a row decided "now" ships in `v0.3.0` itself, before the `0.3.x` promise starts, and is a change from `v0.2.0-rc.5` and from `0.1.x` that the `v0.3.0` release notes must name. A row decided "additive, later" must name the additive form it will take, so a `0.3.x` patch can add it.

## What Changes

- **Every open row of B7 gets a recorded answer in its spec.** Each question in a spec's Open questions is struck through with the answer and the date, as the specs already do. The two rows that came from the dated status report (`docs/status-2026-11-19.md`, which stays as written) are recorded in `specs/SPEC-bundle-schema.md`. The proposed answers, with the options and what each changes, are in design.md:

  | Row | Proposed answer |
  |---|---|
  | Warnings as a progress event | additive, later: a new `warning` event type |
  | Full evidence in `findings.json` | additive, later: new optional fields |
  | Host ids on merge | answered by the code (`<os>-<arch>`); `--host-id` additive, later |
  | Merge deduplicates findings in the comment | answered by the code (since 1ea9ef4, 2026-11-24) |
  | A config file (`omnisnap.json`) | now: flags and job files only in `0.3.x` |
  | Only Blink: exit 2 | answered by change `align-specs-with-code`: exit 0 with a hint |
  | Small pages as bot walls | now: the 50-element rule stays for `0.3.x` |
  | Discovery lists browsers it cannot drive | answered by the code: listed, with a note where discovery can tell |
  | Viewports beyond 1280×800 | now: one configurable viewport per job in `0.3.x` |
  | WebKitGTK as "same-engine only" | answered by B19 (won't do): compared, with its viewport note |
  | Interrupts exit 4 | now: interrupts get their own exit code, 130 |

- **BREAKING (exit codes, `v0.3.0-rc.1`), if the owner confirms it:** an interrupt (Ctrl-C, SIGTERM, SIGHUP) ends a run with exit code **130** instead of 4, so 4 means only "a bug, please report it". Everything else about an interrupt stays: no `summary.json`, every browser closed, `--resume` finishes the job. A script or wrapper caller that treats 4 as "interrupted" has to check for 130. The Action and `report.yml` are unaffected: they report any non-zero exit as a warning.
- **Three behaviours are pinned for `0.3.x`** without code changes: configuration comes only from flags and job files; a job has one viewport; a baseline under 50 elements means a bot wall unless `--allow-small-pages`.
- **Every row decided "now" is the owner's call.** The first task records the owner's decision per row; the implementation tasks of a "now" row start only after it. If the owner answers a row differently from the proposal, the specs and tasks of this change are revised first.

## Capabilities

### New Capabilities

- `run-interruption`: how a command that is stopped by an interrupt ends: its exit code, what it leaves on disk, and how the job is resumed.
- `job-configuration`: where a job's settings come from (flags, the job file, built-in defaults, and no project config file) and that a job captures one viewport.
- `page-reachability`: when a page counts as unreachable instead of being compared, including the bot-wall rule and its opt-out.

### Modified Capabilities

None. No existing OpenSpec capability covers exit codes, job settings or page reachability; `browser-concurrency`'s "Reachability is decided once, by the baseline" keeps its meaning, and `page-reachability` states the rule that decision applies. The normative project specs are updated in the same change: the Open questions of `specs/SPEC-cli.md`, `SPEC-merge.md`, `SPEC-capture.md`, `SPEC-discovery.md` and `SPEC-bundle-schema.md`, and, for the exit code, `SPEC-cli.md`'s exit-code table.

## Impact

- **Code (only for the interrupt row, if the owner decides "now"):** `internal/cli/exit.go` (a new `ExitInterrupted = 130`), `internal/cli/run.go` (the interrupt paths that return `ExitInternal` today: between groups, while the baseline launches, when a group's launches fail, before a page), the other commands that take the interrupt's context (`browsers`, `install`, `uninstall`, `check-fonts`, `report`, `merge`, `warm`), and their tests (`internal/cli/groups_test.go` `TestInterruptBetweenGroups`, `run_test.go`).
- **Public surface:**
  - CLI exit codes: **BREAKING** for the interrupt row, as above.
  - Everything else: unchanged. The "now" rows without code pin today's behaviour, and the "additive, later" rows change nothing until a patch adds them.
- **Wrappers:** no API change. Their typed error carries the exit code as today; the npm and PyPI READMEs, which list the exit codes, say 130 for an interrupt.
- **CI:** no workflow changes. The unit jobs run the updated CLI tests.
- **Docs and specs:** the specs above; `README.md` (the exit-code table); `packages/npm/omnisnap/README.md` and `packages/pypi/README.md` (the exit-code sentence); the developer wiki pages that describe the touched files: `docs/internals/CLI-and-Orchestration.md` (exit codes, the group loop's interrupt sentence) and any other page `grep -rl 'exit.go\|ExitInternal\|exit 4' docs/internals/` finds; `docs/release-notes/v0.3.0.md` (Upgrading).
- **Records:** `tasks/backlog.md` B7's Status line points at this change, and its "What to do" and success criteria say `v0.3.0-rc.1` (it already names `0.3.0`, which is now that release).
- **Release:** ships in `v0.3.0-rc.1`, handed to `release-v0-3-0`; this change tags nothing.
- **Out of scope:** implementing the "additive, later" rows, and the questions B7 lists as changing no public surface (clock control, A/B variants, a move detector, iframes, the viewer's diff overlay, Playwright and pytest integrations).
