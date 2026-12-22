# Tasks

## 1. Records

- [x] 1.1 Point backlog B22 to B27 at this change: each item's **Status** line in `tasks/backlog.md` becomes "planned, OpenSpec change [`fix-audit-code-bugs`](../openspec/changes/fix-audit-code-bugs/tasks.md) for `v0.3.0-rc.1` (owner, 2026-11-29)", followed by the task that closes it: B22 2.x, B23 3.x, B24 4.x, B25 5.x, B26 6.1 to 6.3, B27 6.4 and 6.5. B23 also loses "Fix after the `v0.3.0` tag": v0.3.0-rc.1 is a new candidate, so workflow logic may change in it. B27 records the owner's choice: hand-written types and a field test, no generator. Verify: `grep -n 'fix-audit-code-bugs' tasks/backlog.md` finds six Status lines, and `go test ./test/internals/` passes.

## 2. `--resume --retry-failed` retries failed captures (B22)

- [x] 2.1 Add `Failed bool` to `capture.PageState`, set by `ResumeState` (`internal/capture/resume.go`) when any of the given engines has an `<engine>-<run>.error.txt` for one of its runs (design decision 1). `Done` keeps its meaning. Verify: new cases in `internal/capture/resume_test.go`. A page with every capture present gives `Done` and not `Failed`. A page where `firefox-b` is an error file gives `Done` and `Failed`. A page where `firefox-a` failed and there is no `firefox-b` gives `Done` and `Failed`. An unreachable page gives `Unreachable` and not `Failed`.
- [x] 2.2 Change the `--resume` skip in `runJob` (`internal/cli/run.go:195`) so that with `--retry-failed` a page that is `Failed` or `Unreachable` is not skipped. Change the `--retry-failed` help string in `options.go` to "with --resume, retry failed captures and unreachable pages". Verify: a new `TestResumeRetriesFailedCaptures` in `internal/cli/run_test.go` with the fake machine. It runs a two-engine job, replaces `firefox-b.json` and `.png` with `firefox-b.error.txt`, then:
  - `--resume` gives no navigations;
  - `--resume --retry-failed` gives exactly one navigation, Firefox's, and `firefox-b.json` exists with no `firefox-b.error.txt`;
  - the other captures' modification times are unchanged.

  Also: `TestResumeSkipsUnreachableUnlessRetryFailed` still passes, and the test fails with `run.go`'s old condition.
- [x] 2.3 Cover a lost engine and a failed run a. One fake-machine case where a crash took an engine out of the job, so its later captures are "skipped" error files: `--resume --retry-failed` recaptures only that engine's pages. One case where run a failed, so there is no run b file: Firefox captures both runs. Also check engine groups: in `groups_test.go`, a failed capture in group 2 is the only page navigated again (`TestResumeRetryFailedPerGroup`). Group 1's engines still launch: under `--resume` every group launches its browsers before its pages are checked, with or without `--retry-failed`, and the owner chose on 2026-11-29 to keep that and test navigations only. Verify: `go test ./internal/cli/ -run 'Resume|Retry' -count=1` passes. Done 2026-11-29: `TestResumeRetriesLostEngine`, `TestResumeRetriesFailedRunA` and `TestResumeRetryFailedPerGroup` pass.
- [x] 2.4 Update the docs for B22:
  - `README.md`'s `--retry-failed` row;
  - `specs/SPEC-capture.md`'s Resume bullet (`:34`): `--retry-failed` takes failed and skipped captures again, as well as unreachable pages;
  - `specs/SPEC-cli.md`, if its flag list describes the flag;
  - `docs/internals/Capture-Pipeline.md:75`: check it against the new code and drop anything the fix made wrong;
  - `docs/internals/CLI-and-Orchestration.md`.

  Verify: `grep -rn 'retry pages marked unreachable' README.md specs docs internal` finds nothing, and `go test ./test/internals/` passes.

## 3. A candidate's release run leaves omnisnap.org alone after a stable (B23)

- [x] 3.1 Write the two `jq` expressions of design decision 3: the release job's "published stable releases" count, and `deploy.yml`'s no-tag pick (newest non-prerelease release with `SHA256SUMS`, else the newest with `SHA256SUMS`). Before they go into the workflows, run each, in a scratch directory outside the repository, against four hand-written release lists:
  - only candidates;
  - a stable release and a newer candidate;
  - a draft stable release and candidates;
  - a stable release with no `SHA256SUMS` yet, and an older stable release with it.

  Verify: the four results, as the expected tag or count, are recorded in this task's line.

  Done 2026-11-29 with jq 1.8.2. `gh api --paginate --jq` applies the filter per page, so a `| length` would print one count per page. The release job therefore lists the stable tags (`.[] | select((.draft or .prerelease) | not) | .tag_name`) and tests for an empty list. The deploy pick is `[.[] | select(.draft | not) | select(any(.assets[]; .name == "SHA256SUMS"))] | (map(select(.prerelease | not)) + .)[0].tag_name`. Results:

  | Release list | Stable releases | Pick |
  |---|---|---|
  | only candidates | none (the site follows a candidate) | `v0.2.0-rc.5` |
  | stable `v0.2.0`, newer candidate `v0.3.0-rc.1` | `v0.2.0` (a candidate run skips the deploy) | `v0.2.0` |
  | draft stable, candidate `v0.2.0-rc.6` | none | `v0.2.0-rc.6` |
  | stable `v0.2.1` without `SHA256SUMS`, older stable `v0.2.0` with it | `v0.2.1` | `v0.2.0` |
- [x] 3.2 In `.github/workflows/release.yml`: add the step to the `release` job that sets the output `site` (design decision 3, with a `::notice::` when it is `false`), declare `outputs: site` on the job, and give the `deploy` job `if: needs.release.outputs.site == 'true'`. Update the header diagram's comment for `deploy`. Verify: `actionlint .github/workflows/release.yml` reports nothing new. Then on the v0.3.0-rc.1 release run (task 7.2), the step logs that the site follows `v0.3.0-rc.1` because no stable release exists, and the deploy job runs.
  - Note 2026-12-02: on the v0.3.0-rc.1 release run 46965047819, `build and publish` logged "omnisnap.org follows v0.3.0-rc.1: no stable release is published yet", and the deploy jobs ran (`build and deploy` green, attempt 2 after a macOS runner shortage in attempt 1).
- [x] 3.3 In `.github/workflows/deploy.yml`: replace the no-tag pick with task 3.1's expression, and replace the comment "every release so far is a prerelease" with the rule. A tag given as input is still deployed as given. Verify: `actionlint .github/workflows/deploy.yml` reports nothing new, and `gh api "repos/GerMP21/Omnisnap/releases?per_page=20" --jq '<the expression>'` prints `v0.2.0-rc.5` today (no stable release yet).
- [x] 3.4 Update the docs for B23:
  - `specs/SPEC-website.md`'s Deploy bullet (`:60`): a candidate deploys only while no stable release exists; the manual default picks the newest stable release;
  - `docs/internals/Release-Process.md:51`: the `deploy` job's condition;
  - `docs/internals/Website.md:112`: the manual pick;
  - `docs/internals/Testing-and-CI.md`, if its `release.yml` row names the deploy.

  Verify: `go test ./test/internals/` passes, and every scenario in `specs/website/spec.md` of this change has a matching sentence in `SPEC-website.md`.

## 4. `omnisnap <command> --help` (B24)

- [x] 4.1 Add `internal/cli/help.go` (design decision 2): `commandUsage` with one block per command, the top-level `usage` built from it, and `wantsHelp`. `comment`'s line gains `[--limit N]`. Move `parseArgs`'s flag definitions into a function that returns the `FlagSet`, with no change in behaviour. Verify: `go vet ./internal/cli/` is clean, and `go test ./internal/cli/ -count=1` passes unchanged, the existing `TestMainExitCodesAndOutput` included.
- [x] 4.2 In `main0` (`internal/cli/root.go`), check `wantsHelp(args[1:])` before `process.SweepLeftovers()`. Print the command's usage, or the top-level usage for a URL, a flag or an unknown command, on stdout and return `ExitOK`. Verify: a new table test, `TestEveryCommandAnswersHelp` in `internal/cli/root_test.go`. It covers `run`, `report`, `merge`, `comment`, `browsers`, `check-fonts`, `warm`, `install`, `uninstall`, `version` and `https://example.com/`, each with `--help`, with `-h`, and with `--help` after other arguments (`run job.json --help`, `warm brave --help`). Every row exits 0 with the command's usage on stdout and an empty stderr, and the fake machine records no discovery and no launch. The test fails on the old `root.go`.
- [x] 4.3 Add `TestUsageListsEveryFlag`. Every flag in `parseArgs`'s and `commentFlags`'s `FlagSet` (`VisitAll`), and each hand-parsed flag (`merge -o`, `--rename-hosts`; `install --channel`, `--version`; `uninstall --channel`), appears as `--<name>` or `-<name>` in its command's usage. Verify: the test passes, and removing `[--limit N]` from the `comment` usage makes it fail.
- [x] 4.4 Update the docs for B24:
  - `specs/SPEC-cli.md`: every command answers `--help`/`-h` with its usage and exit 0, and "Help text snapshot tests" becomes the two tests above;
  - `README.md`'s Commands block: the `comment` line with `[--limit N]`, and a sentence that `omnisnap <command> --help` prints a command's usage;
  - `docs/internals/CLI-and-Orchestration.md`: help handling in `main0`, `help.go` in its `## Source files`;
  - `docs/internals/Merge-and-PR-Comment.md`, if it quotes the usage.

  Verify: `go test ./test/internals/` passes (`TestEverySourceFileIsNamed` sees `help.go`), and `go run ./cmd/omnisnap merge --help; echo $?` prints the merge usage and `0`.

## 5. `tools/release --stage` checks the Action pins (B25)

- [x] 5.1 Extend `checkPackageVersions` (`tools/release/main.go`) with the three pinned files of design decision 4. The `version` input's `default:` in `action/action.yml` and in `.github/workflows/report.yml` is read with an indentation-aware line scan. The `report-comment.yml@` ref is read from `.github/workflow-templates/omnisnap-fork-comment.yml`. A missing pin is reported as a problem. Update the function's comment and the `run` comment above its call. Verify: `go vet ./tools/release/` is clean, `go.mod` is unchanged, and `TestCheckPackageVersions` still passes on the repository (every file says rc.5 today).
- [x] 5.2 Add `TestCheckActionPins` in `tools/release/main_test.go`, on a minimal tree in `t.TempDir()`. Cases: every file at one tag passes; a stale `action/action.yml` default fails and the error names the file, the stale value and the tag; a stale fork template pin fails the same way; a `report.yml` with no `version` input fails with "no version default found"; a stale npm version and a stale Action default are both listed in one error. Verify: `go test ./tools/release/ -count=1` passes, and the stale-default case fails without task 5.1's code.
- [x] 5.3 Update `docs/internals/Release-Process.md:16`: list what `--stage` checks (the npm and PyPI files and the three Action pins). In the bump checklist, keep the `git grep` for the files the check does not read (docs, READMEs, the site). Verify: `go test ./test/internals/` passes.

## 6. The wrappers: options and types (B26, B27)

- [x] 6.1 npm (design decision 5): `jobOf` copies `neutral` when it is defined, and `run()` passes `--max-browsers <n>` when `maxBrowsers` is defined. `RunOptions` in `index.d.ts` gains `maxBrowsers?: number` and `neutral?: boolean`, with a doc comment each and one on `cwd`: the directory the binary starts in; `out` is resolved against the caller's working directory. Verify: new cases in `packages/npm/omnisnap/test/api.test.mjs` check `stub-args.json` and `omnisnap-job.json` with each option set and unset. A call with neither option gives the same arguments and job as before. `cd packages/npm/omnisnap && npm test` passes.
- [x] 6.2 PyPI (design decision 5): `run()` gains the keyword-only `max_browsers` and `neutral`, and `_job_of` copies `neutral`. Correct `resolve_binary`'s docstring to the order the code uses. Verify: new parametrized cases in `packages/pypi/omnisnap/test/test_api.py`, mirroring 6.1, and `cd packages/pypi && python -m pytest -q` passes.
- [x] 6.3 An invalid cap reaches the binary. In each wrapper, one test runs the stub in a mode that exits 1 for `--max-browsers 0` with a stderr line naming the flag, as the binary does, and asserts the typed error carries code 1 and that stderr. Verify: both suites pass.
- [x] 6.4 Rewrite the two schema tests as exact name comparisons in both directions (design decision 6): `Summary`, `Result` and `Cause` against `properties` of the schema root, `$defs.result` and `$defs.cause`. Each mismatch names the type and the field. Before adding any field, run them on today's types. Verify: the npm test fails naming `Cause.blockedBy`. The Python test fails naming `Cause.blockedBy` and `Cause.kbDetail`, and `Summary.$schema` once the alias mapping is removed. Record the failures in this task's line. Done 2026-11-29, on today's types: the npm test failed with `Cause.blockedBy is in the schema but not in index.d.ts` (12 pass, 1 fail). The Python test failed with `Summary.$schema` missing, `Summary.schema` extra, and `Cause.blockedBy` and `Cause.kbDetail` missing. The Python test compares `__required_keys__ | __optional_keys__`, so no alias mapping is left to remove.
- [x] 6.5 Fix the types and their headers:
  - add `blockedBy` (both `Cause` types) and `kbDetail` (Python `Cause`, `NotRequired`);
  - move the Python `Summary` to the functional `TypedDict` form with the key `$schema`;
  - replace both headers: written by hand, checked against `schema/summary.schema.json` by the wrapper tests, updated in the same change as the schema.

  Verify: `npm test` and `python -m pytest -q` pass, and `git grep -n 'packages/types\|drift check' packages/` finds nothing. Done 2026-11-29: npm 13 pass, pytest 17 pass, the grep finds nothing. The Python optional keys use a `total=False` subclass of a total base instead of `NotRequired`: `typing.NotRequired` is 3.11+ (the package supports 3.10), and under `TYPE_CHECKING` it left `Cause.__optional_keys__` empty and `get_type_hints` failing at runtime.
- [x] 6.6 Update the docs for B26 and B27:
  - `packages/npm/omnisnap/README.md`: `maxBrowsers`, `neutral` and `cwd`;
  - `packages/pypi/README.md`: `max_browsers` and `neutral`;
  - `specs/SPEC-wrappers.md`: the two options in "API"; "Types" says hand-written and checked by the wrapper tests; the `packages/types/` entry goes from "Project structure"; "Type drift check" becomes the field test; success criterion 3 is reworded the same way. `align-specs-with-code` also corrects the Types wording; whichever change lands second keeps one version, naming the field test of task 6.4;
  - `docs/internals/Wrappers.md:28` and `:34`: the options and the tests.

  Verify: `go test ./test/internals/` passes, and `grep -n 'generated\|packages/types' specs/SPEC-wrappers.md` finds nothing about the types. Done 2026-11-29: the internals test passes and the grep finds nothing. `align-specs-with-code` has not landed, so its Types task keeps this wording, which names the field test of task 6.4.

## 7. Integration and hand-off

- [x] 7.1 CI on the pull request that carries this change: the unit jobs on Linux, Windows and macOS, the npm and PyPI unit steps and `wiki`'s internals test are green, and `openspec validate fix-audit-code-bugs --strict` passes. Verify: the run IDs are recorded in this task's line.
  Note 2026-11-30: PR #27 at decd8e3, 2026-11-30: CI 46468709171: `go test ./...` passed on `ubuntu-latest` and `windows-latest`, but both unit jobs are red on golangci-lint (QF1001 at `internal/cli/run.go:217`; `uncTimeout` and `uncBudget` unused off Windows), fixed in the working tree and not yet pushed; the three macOS jobs were cancelled after 15 min, never acquired by a hosted runner (GitHub's macOS capacity), so no macOS unit run yet. The `packages` jobs (npm and PyPI unit steps) passed on Linux and Windows, and `test/internals` passed inside both unit jobs. Still open: the unit jobs green on all three OSes, and macOS `packages`.
  Note 2026-11-30 (PR #27 at de889e3): CI 46474777850 is green: `test` on `ubuntu-latest`, `windows-latest` and `macos-latest` (golangci-lint included), driver conformance and `packages` on all three, and the planted gates; the npm and PyPI unit steps passed in `packages` on all three OSes, and `test/internals` passed inside the three unit jobs. `openspec validate fix-audit-code-bugs --strict` passes.
- [x] 7.2 Hand off to `release-v0-3-0`: this change ships in `v0.3.0-rc.1`, which that change tags and checks. Its v0.3.0-rc.1 notes name the user-visible fixes: `--retry-failed` retries failed captures, `<command> --help` works, and the wrappers' `maxBrowsers`/`max_browsers` and `neutral`. On the v0.3.0-rc.1 release run, record here:
  - the release job's site decision ("no stable release yet", deploy ran);
  - that `tools/release --stage` passed with the three pins at v0.3.0-rc.1.

  Verify: the release run ID and both log lines are recorded in this task's line.
  Note 2026-12-02 (not ticked): the hand-off part is written under `release-v0-3-0` task 3.10: the release-note lines for B22, B24, B26 and B23/B25, and the two checks to record here. This box waits for the v0.3.0-rc.1 release run's ID and those two log lines.
  - Note 2026-12-02: release run 46965047819 (tag `v0.3.0-rc.1` on `d956dbe`): the site decision is "omnisnap.org follows v0.3.0-rc.1: no stable release is published yet", and the deploy ran; `go run ./tools/release --version "$TAG" --stage` passed in `build and publish` (its `staged-binaries` artifact was uploaded after it), with the three pins at `v0.3.0-rc.1`. The rc.1 notes name the user-visible fixes (`docs/release-notes/v0.3.0-rc.1.md`).

## Workflow follow-up

- The candidate-after-stable path of B23 can first be watched on the first candidate after `v0.3.0`. On that release run, check that the deploy job is skipped with the notice and that `omnisnap.org` still names `v0.3.0`, and record it in backlog B23 (design: Risks).
- Archive the change once `v0.3.0` is out. B22 to B27 then close in `tasks/backlog.md`, pointing at the archived change.
