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
- `bench run` writes `capture.json` (the same object) at the top of its `--out`, beside `bundles/`.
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
- the lab's capture and session code: `cmd/omnisnap-lab/capture.go`, `session.go`, `mutate.go`, and the mutation code in `internal/groundtruth/`;
- the set manifests and page sources: `bench/sets/`;
- the engine setup scripts.

The exact list is settled when it is written, against the coverage test.

**The coverage test** loads the packages the capture code imports (`go list -deps` of the lab's capture entry points, limited to this module), and fails when one is matched by no glob. A package can be excluded only on a line that says why.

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

### 5. What this means for the first mutation measurement

- Run 2: stamped whole from `omnisnap-lab-e202b5f`. It can be reused.
- Run 1: its 55 redone sites (`lost.txt`) can be stamped, but its other 245 cannot, so `reuse-check` fails on run 1 as a whole.
- Whether the release recaptures run 1, or scores run 2 with run 1 as the stability run, is decided in `publish-benchmarks-on-website` (its open question) when the release is prepared. This change only makes either possible.

## Risks / Trade-offs

- [A capture change outside the path list] → The coverage test on the capture code's imports, and the list is reviewed with every change to it. Reuse saves time and never decides a figure: when in doubt, capture again.
- [Non-Go inputs to a capture: browser flags, fonts installed on the machine, the profile] → The flags and profile live in the covered packages. Fonts and other system state are not in any diff; the engine-version check catches browser updates, not system font changes. This is the same limit two runs on one machine already have, and the stability measure shows it.
- [A wrong stamp] → Only the owner stamps, the binary must be clean, the mtime check catches binaries newer than the sites, and the report says "stamped".
- [Old pages] → The reports already give each run's dates. Reuse is a choice, never forced.

## Migration Plan

- Archive `add-benchmark-harness` first (task 1.1).
- The fields are additive. Bundles and reports written before this change are read as having no capture build, and still score as before.
- Rollback: revert the commit. Older builds read `session.json` without rejecting unknown fields, so the kept runs stay readable; a committed report with a `capture` field would fail the reverted schema, so none is committed until this change is archived.
