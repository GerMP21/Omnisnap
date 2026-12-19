# Tasks

## 1. Before starting

- [ ] 1.1 Archive `add-benchmark-harness` (14/14 tasks done) with its specs synced, so this change's `benchmark-harness` delta lands on that capability's main spec. Verify: `openspec/specs/benchmark-harness/spec.md` exists and `openspec validate reuse-benchmark-captures` passes.

## 2. Recording the capture build (design decisions 1 and 2)

- [ ] 2.1 Add `capture` (version, commit, dirty, stamped) to `internal/groundtruth.SessionRecord`, filled from `bench.BuildInfo` when a mutation session finishes a site, and write `capture.json` at the top of `bench run`'s `--out`. Verify: unit tests on a fixture session and a fixture `bench run` output find the build; a `session.json` written before this change still reads, with no build.
- [ ] 2.2 Add the optional `capture` array to `bench.Report` and `bench/report.schema.json`, filled by `bench score` from the bundles' records (one entry per distinct build, cases counted, an empty-commit entry for cases with no record) and omitted when the scoring build captured every case; add the "Captured with" line to `report.md`. Verify:
  - unit tests score fixture bundles captured by another build, by the scoring build, and with no record, and check the field and the Markdown line;
  - every committed `bench/results/*/report.json` still validates against the schema, and `bench score` twice on the same bundles still gives reports that differ only in date and timing.

## 3. The reuse check (design decision 3)

- [ ] 3.1 Write `bench/capture-paths.txt` (one glob per line, comments allowed, an exclusion only with its reason) and a coverage test: the module packages the lab's capture entry points import (`go list -deps`) must each be matched by a glob. Verify: the test passes on today's tree, and fails naming the package when a temporary change removes a needed glob.
- [ ] 3.2 Add `omnisnap-lab bench reuse-check --bundles <dir>`: per capture build, fail on a missing build, a dirty build, a commit that is not an ancestor of `HEAD`, a diff touching a listed path, or an engine whose version on this machine differs from the captures'; one line per build; exit 0 only when all pass. Verify: unit tests on a temporary git repository and fixture bundles cover a triage-only diff (passes), a diff under `internal/capture/` (fails naming the path), a changed engine version (fails naming both versions), bundles with no build (fail and point at `bench stamp`), and a dirty build.

## 4. Stamping older bundles (design decisions 4 and 5)

- [ ] 4.1 Add `omnisnap-lab bench stamp --bundles <dir> --binary <path> [--sites <file>]`: the build from the binary's `debug/buildinfo`, the version from `git describe --tags` of its revision, `stamped: true`; refuse a modified tree, a binary with no VCS information, and a site that started before the binary's modification time; never overwrite a recorded build. Verify: unit tests with clean, modified and missing build information, a site older than the binary, and a site that already has a build.
- [ ] 4.2 Stamp the first mutation measurement: run 2 whole, and run 1's 55 redone sites (`lost.txt`), from `~/omnisnap-data/mutation/bin/omnisnap-lab-e202b5f`; then run `bench reuse-check` on both at `HEAD`. Verify: run 2 passes or names what blocks it; run 1 fails naming 245 sites with no build. Record both outputs in this task's line.

## 5. Docs

- [ ] 5.1 Document the capture build, the report's `capture` field, `bench reuse-check`, `bench/capture-paths.txt` and `bench stamp` in `docs/internals/Benchmarks.md`, `bench/capture-paths.txt` in `docs/internals/Repository-Layout.md`, and the rule in `specs/SPEC-ground-truth.md`; name every new file in `## Source files`. Verify: `go test ./test/internals/` passes.
- [ ] 5.2 Run the checks: `go vet ./...`, `go test ./cmd/... ./internal/bench/... ./internal/groundtruth/ ./test/internals/`, and `openspec validate reuse-benchmark-captures`. Verify: all pass.

## Workflow follow-up

- `publish-benchmarks-on-website` uses `bench reuse-check` in its publishing process, and its page names the capture builds from the report's `capture` field.
- `measure-real-site-precision` carries labels over when the reuse check passes (its design decision 8).
- Archive this change once its tasks are done, before `publish-benchmarks-on-website` is applied.
