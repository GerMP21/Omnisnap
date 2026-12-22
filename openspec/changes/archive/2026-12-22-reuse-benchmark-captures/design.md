# Design

## Context

- **What a report records today.** `internal/bench/report.go` `BuildInfo` gives the scoring build: `version` from `git describe --tags` at score time, and `commit` and `dirty` from the binary's VCS build information. Nothing records which build captured the bundles. Engine versions come from the captures themselves (`scorebundles.go`, with `meta.json` as a fallback).
- **Where captures are written.**
  - The mutation sessions (`omnisnap-lab session`) write one directory per site, with clean captures, mutants and `session.json` (`internal/groundtruth.SessionRecord`) when the site's session ends.
  - `bench run` writes `bundles/` under its `--out`, then scores them.
  - `bench score --set --bundles` scores bundles already on disk with no browser (capability `benchmark-harness`, "Scoring works on bundles already on disk"). Reuse is that command, run by a later build.
- **The first mutation measurement.** Run 2 (2026-12-17 17:07 to 2026-12-19 04:04) and run 1's 55 redone sites (2026-12-19) were captured by a lab built from `e202b5f` with a clean tree. That binary is kept read-only as `~/omnisnap-data/mutation/bin/omnisnap-lab-e202b5f`. The binary that captured run 1's other 245 sites was overwritten on 2026-12-17, while run 1 was still running on it.
- `benchmark-harness`'s main spec does not exist yet: `add-benchmark-harness` (14/14 tasks) has not been archived. It is archived first, so this delta lands on it.

## Goals / Non-Goals

**Goals:**
- Every capture taken after this change can be reused by a later build, and a report never hides which build captured what.
- Whether captures may be reused is decided by a command, not by reading a diff.

**Non-Goals:**
- Deciding to reuse. The check allows reuse; it never requires it. The owner may always capture again, for example when the pages are old.
- The publishing process and the page (`publish-benchmarks-on-website`), and labels (`measure-real-site-precision`).
- Comparing captures byte for byte, which would need the recapture that reuse avoids.

## Decisions

### 1. The capture build is written where the captures are

- A mutation session adds `capture: {version, commit, dirty}` to the site's `session.json`, from the same `BuildInfo` the reports use. Each site records its own build, because one run can span builds: run 1 did.
- `bench run` writes `capture.json` (the same object) inside `<out>/bundles/`, the directory `bench score --bundles` is given.
- A stamped record adds `"stamped": true` (decision 4).

*Alternative:* a field in every capture bundle (`schema.Capture`'s meta). Rejected: the bundle format is the product's public schema, and the capture build is a benchmark concern.

### 2. The report lists capture builds only when they differ

`report.json` gains an optional `capture` array of `{version, commit, dirty, stamped, cases}`, one entry per distinct capture build. It is omitted when every case was captured by the scoring build, so `bench run` reports and the committed reports keep their form and `bench-report/1` stays the schema (the field is optional, and `report.schema.json` allows it). Cases with no recorded build count under an entry with an empty commit. `report.md` adds one line under the version line: "Captured with: `e202b5f` (300 cases, stamped)".

*Alternative:* a `bench-report/2` schema. Not needed for an optional field, and it would break the site build's schema check for no gain.

### 3. The reuse check is a path list, a diff and the engine versions

`omnisnap-lab bench reuse-check --bundles <dir>`:
1. reads the capture builds the bundles name, per site;
2. fails on any site with no build, on any dirty build, and on any build whose commit is not an ancestor of `HEAD`;
3. for each distinct commit, runs `git diff --name-only <commit> HEAD` and fails on any path matched by a glob in `bench/capture-paths.txt`;
4. compares each engine's version recorded in the captures with the version discovery finds on this machine, and fails on a difference;
5. prints one line per capture build: passed, or what blocked it (paths, engines, missing builds by count).

Its exit status is 0 only when everything passed.

`bench/capture-paths.txt` holds one glob per line, with comments. It covers what decides a capture's content:
- the capture pipeline and its scripts: `internal/capture/`, `internal/groundtruth/inject/`, `internal/domaudit/`;
- the drivers and discovery: `internal/drivers/`, `internal/discovery/`, `internal/process/`;
- the lab's capture and session code: `cmd/omnisnap-lab/capture.go`, `session.go`, `mutate.go`, and the capture, session and labelling files of `internal/groundtruth/` (`label.go` holds the answer key, decision 5);
- the set manifests and page sources: `bench/sets/`;
- the engine setup scripts.

The exact list is settled when it is written, against the coverage test.

**The coverage test** loads the module packages that the capture packages import (`go list -deps` of `internal/capture`, `internal/drivers/...`, `internal/discovery` and the inject packages), and fails when one is matched by no glob. `internal/groundtruth` and `cmd/omnisnap-lab` are covered file by file instead: both mix capture code with labelling and scoring code, and their package dependencies reach triage, which a release must be free to change. A package can be excluded only on a line that says why.

*Alternatives:*
- The owner reads the diff: quick, but nothing stops a capture change from slipping into a reused measurement.
- Every Go file the lab imports: the lab imports triage and comparison too, so nothing would ever be reused.

### 4. Stamping old bundles from the binary that captured them

`omnisnap-lab bench stamp --bundles <dir> --binary <path> [--sites <file>]`:
- reads the binary's build information with `debug/buildinfo` (what `go version -m` prints): `vcs.revision`, `vcs.modified`;
- refuses a modified tree, or a binary with no VCS information;
- refuses, naming it, any site whose `session.json` `started` is earlier than the binary file's modification time, since that binary did not exist yet;
- writes the build into each site's `session.json` with `"stamped": true`, for the sites listed in `--sites` (one slug per line) or every site;
- never overwrites a recorded build (stamped or not).

The version is computed as `BuildInfo` does, with `git describe --tags` of the revision. A stamp is the owner's statement that this binary captured these sites. The mtime check catches some mistakes but not all: a binary replaced while an old process keeps running, as happened in run 1, is not detectable. So the report says the build was stamped.

### 5. Scoring re-runs Omnisnap on mutants; the answer key stays as captured

Today `scoreMutant` (`internal/bench/mutation.go`) reads the mutant's `findings.json` and `labels.json` `causes`, both written by the lab during the session (`cmd/omnisnap-lab/mutate.go`, `mutantFindings`). Clean pages, by contrast, are compared again by `bench score`. So rescoring kept mutation bundles would keep the capture build's triage for mutants.

A mutant's verdict has two parts:
- **the answer key**: which elements the mutation changed and whether it was effective. `groundtruth.LabelMutant` computes it from the same engine's clean and mutated captures, and `labels.json` stores it (`positives`, `positiveUids`, `effective`). `bench mutation-set` builds the set manifest from it, so it is part of the set;
- **what Omnisnap reports**: the cross-engine diff of the mutant (`bench.Compare` against the baseline engine's clean run), the clean diff it is compared with, and the join of their causes to the answer key (`groundtruth.PositiveCauses`).

`bench score` recomputes the second part from the captures with the scoring build, and reads the first from `labels.json`. One function in `internal/bench` does it, and the lab's `mutantFindings` calls the same function, so capture time and scoring time cannot drift apart. The clean diff is computed once per page and engine.

`findings.json` and `labels.json` `causes` stay in the bundles. The lab still writes them, and the training dataset reads them (`groundtruth.RowsFromBundle`), but the report no longer does.

Because the answer key is fixed at capture, `internal/groundtruth/label.go`, where `LabelMutant` lives, is on the capture path list. That also holds `PositiveCauses`, so a change to the join blocks reuse too; that is accepted rather than splitting the file now.

*Alternatives:*
- Recompute the answer key as well: a release that changes `layoutdiff` would change which mutants are effective, and with them the set's cases, which the committed manifest fixes.
- Keep reading the stored causes: the report would name the release but show the capture build's mutant recall.

### 6. Scoring sites in parallel

Scoring again now runs Omnisnap on every mutant: about 5,200 for one mutation run, at roughly 13 seconds each on the maintainer's machine under load, so 10 to 20 hours for one run scored on one core. `bench score` and `bench run` take `--workers <n>`:
- the cases are grouped by site in manifest order (a site's clean page and its mutants share one group, and one `MutantScorer`, so the page's clean captures and clean diff are read once);
- a pool of `n` workers scores the groups, each with its own engine map and scorer cache;
- each case's outcome goes to its manifest position, and the engine maps are merged in group order with the existing rule, so the report does not depend on which worker finished first;
- the first error in group order is returned.

The default stays 1 because the report publishes time per page, and parallel workers compete for the CPU and memory, which inflates the diff-and-triage times. When `n` is more than 1, `report.json` records `workers` and `report.md` says the times were measured with that many workers in parallel. Memory bounds `n`: each worker holds up to four pages' captures, and the maintainer's machine has 15 GB and 8 logical CPUs, so 4 is the practical choice there.

*Alternatives:*
- Parallelise inside one page (the pairs, or the mutants of one page): less to gain, and the clean diff a page's mutants share would be computed per goroutine or behind a lock.
- Keep one worker and accept the hours: the reuse check exists to make releases cheap, and a day of scoring undoes most of it.

### 7. What this means for the first mutation measurement

- Run 2: stamped whole from `omnisnap-lab-e202b5f`. It can be reused.
- Run 1: its 55 redone sites (`lost.txt`) can be stamped, but its other 245 cannot, so `reuse-check` fails on run 1 as a whole.
- Whether the release recaptures run 1, or scores run 2 with run 1 as the stability run, is decided in `publish-benchmarks-on-website` (its open question) when the release is prepared. This change only makes either possible.

## Risks / Trade-offs

- [A capture change outside the path list] → The coverage test on the capture code's imports, and the list is reviewed with every change to it. Reuse saves time and never decides a figure: when in doubt, capture again.
- [Mutant scoring takes longer] → Each mutant's diff is computed again: about 4,000 diffs for the first measurement, an hour or two, against seconds for reading files. The clean diff is shared per page and engine.
- [The recomputed scoring differs from the session's for the same build] → Task 3.3 recomputes every mutant of run 2 with the capture build's code and compares with the stored `causes`; any difference is a bug to fix before reuse is trusted.
- [Non-Go inputs to a capture: browser flags, fonts installed on the machine, the profile] → The flags and profile live in the covered packages. Fonts and other system state are not in any diff; the engine-version check catches browser updates, not system font changes. This is the same limit two runs on one machine already have, and the stability measure shows it.
- [A wrong stamp] → Only the owner stamps, the binary must be clean, the mtime check catches binaries newer than the sites, and the report says "stamped".
- [Old pages] → The reports already give each run's dates. Reuse is a choice, never forced.

## Migration Plan

- Archive `add-benchmark-harness` first (task 1.1).
- The fields are additive. Bundles and reports written before this change are read as having no capture build, and still score as before.
- Rollback: revert the commit. Older builds read `session.json` without rejecting unknown fields, so the kept runs stay readable; a committed report with a `capture` field would fail the reverted schema, so none is committed until this change is archived.
