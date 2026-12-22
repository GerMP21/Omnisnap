# Design

## Context

See proposal.md for why. What shapes the approach:

- **Each spec has a fixed set of sections** (Objective, Behaviour, Commands, Project structure, Code style, Testing strategy, Boundaries, Success criteria, Open questions, and sometimes Decisions). The findings fall into a few of them: Project structure (ten specs), Code style (signatures, check types, pinned actions), the Behaviour tables (ids, flags, fields) and the Open questions.
- **Observed at `44d8299`, by `ls` and `grep`:**
  - `internal/capture/` has `capture.go`, `crash.go`, `evidence.go`, `fonts.go`, `lanes.go`, `page.go`, `painted.go`, `policy.go`, `probes.go`, `resume.go` and `write.go`. There is no `inject.go`, and `testdata/jobs/` does not exist.
  - `internal/process/` has no `display_linux.go`: Weston is started in `webkit.go`. `testdata/process/` does not exist.
  - `internal/drivers/` also has `scale.go`, `wsrpc/` and `replaytest/`. `testdata/drivers/` holds only `transcripts/`.
  - `internal/merge/` is `merge.go` and its test. There is no `testdata/merge/`.
  - `testdata/viewer/` is `m0.json` and `merged.json`.
  - `internal/layoutdiff/` has no `causes.go` or `result.go`. Its constants are `TolAbs`, `TolRel`, `TolPos`, `TolOvf` and `TolOvfDelta` (`match.go`).
  - `internal/appearance/` is `graphics.go`, `ink.go` and `ssim.go`, with `NoiseFloor` in `ink.go`.
  - `internal/domaudit/checks.go` types a check as `func(*walker) []Finding`. There is no `testdata/domaudit/`.
  - `internal/groundtruth/` has no `gates.go`: the gates are `TestPlantedGates` in `test/e2e/planted_test.go`. `cmd/omnisnap-lab` also has `serve`, `fingerprints`, `diff` and `version`.
  - `internal/discovery/discovery.go` declares `scan(ctx context.Context, e *env) []Browser`, with no error.
  - `catalog.go` defines the id `wpe`.
  - The PowerShell VERSIONINFO read is in `internal/discovery/winversion_windows.go`.
  - `internal/triage/kb.go` titles K8 "Form control default size differs".
  - `internal/install/mozilla.go` `ParseChannel` maps `""`, `release` and `latest` to release.
  - `.github/workflows/` holds 11 files. They also use `actions/cache@v6` (with `cache/restore` and `cache/save`) and `golangci/golangci-lint-action@v9`.
  - `report.yml` downloads `${{ inputs.artifact-prefix }}-*-latest`.
- **Other v0.3.0-rc.1 changes edit the same files.** `align-specs-with-code` rewrites parts of SPEC-cli, SPEC-capture, SPEC-process, SPEC-branded, SPEC-triage, SPEC-ground-truth, SPEC-bundle-schema, SPEC-appearance-diff, SPEC-ci-action and CONVENTIONS. Its code changes also add files: the knowledge base moves to `assets/kb/`, `internal/schema/cmd/validate` is new, and auto-warm and the filter-list versions touch `internal/branded`. `fix-audit-code-bugs`, `fix-lab-labels`, `fix-selector-and-triage-noise` and `harden-install` can add files to the packages these lists name.
- **Wiki pages report two of these drifts.** `docs/internals/Viewer.md` ("Keyboard keys") and `docs/internals/Ground-Truth-and-the-Model.md` (the §4 and `tools/sites.py` bullets) list them under "Where the code differs from the spec". Once the spec is right, those bullets are wrong.

## Goals / Non-Goals

**Goals:**
- Every name, path, count and list in the touched spec sections can be checked with one `ls`, `grep` or `go run` at the v0.3.0-rc.1 code.
- The edits are as small as the findings: one sentence or one list per finding, and no rewording of sections the audit did not flag.

**Non-Goals:**
- Spec-vs-code mismatches rated blocks-stable or should-fix. Those belong to `align-specs-with-code`, or to `release-v0-3-0` tasks 5.1 to 5.3.
- Any requirement change, and any edit to `openspec/specs/website/spec.md`.
- A test that checks spec project-structure lists against the tree (see Open Questions).

## Decisions

### 1. Run after the v0.3.0-rc.1 code changes, against the tree they leave

The project-structure lists and the Code-style lines describe files, so they are written against the tree as it is after `align-specs-with-code`, `fix-audit-code-bugs`, `fix-lab-labels`, `fix-selector-and-triage-noise` and `harden-install` have merged. Each task's Verify runs `ls` on that tree. If a polish edit were written first, a later code change would have to redo it, and the two changes would conflict on the same lines.

*Alternative:* land it now, at rc.5's tree, and let each v0.3.0-rc.1 change fix the lists it affects. Rejected: rule 7 covers the wiki, not the specs' file lists. The audit found exactly this kind of drift, and it would come back.

### 2. One task per spec file, cited by section and quoted text, not by line number

The audit cites line numbers at `44d8299`. `align-specs-with-code` and `release-v0-3-0` 5.x edit the same files first, so those line numbers will move. Each task names the section and quotes the text it replaces, so it can still be applied after those edits. One task per file keeps each spec's diff reviewable on its own. It also follows the owner's request (one task per spec file).

### 3. A project-structure list names what exists: non-test files and real fixture directories

For each list, the rule is this: name the package directory and its non-test source files (Go, plus embedded `.js`, `.html` and `.css` where the package has them). Name the subpackages, and only the `testdata/` directories that exist. Drop names of files that were planned and never written. Where a planned fixture directory never existed (`testdata/jobs/`, `testdata/process/`, `testdata/merge/`, `testdata/domaudit/`, `testdata/appearance/`, `testdata/triage/`), the list names where those tests really get their inputs (fake sessions, golden captures, generated summaries), so a reader is not sent to a missing directory. `CONVENTIONS.md`'s tree follows the same rule at directory level: add `test/internals/`, `test/wrappers/`, `site/`, `src/worker.js`, `wrangler.json` and `.github/workflow-templates/`.

The lists the audit did not flag (SPEC-cli, SPEC-discovery, SPEC-install, SPEC-branded, SPEC-bundle-schema, SPEC-triage, SPEC-wrappers, SPEC-ci-action, SPEC-website) are checked by the same rule in the last task. A list that `align-specs-with-code` already rewrote is only checked, not rewritten again.

*Alternative:* replace file lists with a pointer to the wiki page's "Source files", which `test/internals` already checks. It would stop the drift for good, but it changes the shape of every spec, and the owner has not asked for that. It is left as an open question.

### 4. A closed open question moves to Decisions, dated and with its evidence

SPEC-install's "Release or ESR by default?" is answered by the code (`ParseChannel`: an empty channel is release). It moves to the spec's "Decisions" section as a dated entry that cites `mozilla.go`, in the same shape as the entry already there. It is not deleted outright, so the record of the choice stays. The audit did not find that the owner ever made this call explicitly, so the entry says the default "was implemented as release, the proposed default", not that it was decided at a date it wasn't.

### 5. Wiki bullets that only reported this drift are removed in the same task

Rule 7 (CONTRIBUTING) asks a change to update every wiki page that describes what it touched. The SPEC-viewer task removes `Viewer.md`'s "Keyboard keys" bullet. The SPEC-ground-truth task removes the `tools/sites.py` bullet and the "ships empty" half of the §4 bullet from `Ground-Truth-and-the-Model.md`. The `leaves` half of that bullet is `align-specs-with-code`'s: if that change has not removed it yet, it stays. The test in `test/internals/` must still pass.

## Risks / Trade-offs

- [`align-specs-with-code` slips, and this change waits on it] → The tasks that touch no file `align-specs-with-code` edits (SPEC-discovery, SPEC-drivers, SPEC-install, SPEC-merge, SPEC-viewer, SPEC-layout-diff, SPEC-dom-audit) can go first. Their lists still get checked again in the last task.
- [A quote from the GitHub docs changes again] → Task 3.2 fetches the page when the task is done and quotes it as it reads then, with the date, as the spec's other sources do.
- [A list goes stale again after v0.3.0-rc.1] → It can. Only a test would stop that, and that is the open question below. The last task re-runs every list against the tree just before the hand-off to `release-v0-3-0`.

## Migration Plan

Docs only. It merges into `dev` before `v0.3.0-rc.1` is tagged, and `release-v0-3-0` tags the candidate. Rollback is a revert. Nothing reads these files at run time.

## Open Questions

- **Should specs keep file-level project-structure lists?** They drift with every refactor, and nothing checks them. The wiki's "Source files" sections cover the same ground and are tested. Recommendation: keep the lists for this change, as the audit's fix asks. After `v0.3.0`, either shorten them to package directories with a pointer to the wiki page, or add the specs to `test/internals`' path check (a backlog item). Either can be decided later without changing these tasks.
