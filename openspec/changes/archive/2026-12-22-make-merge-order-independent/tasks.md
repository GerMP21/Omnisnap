# Tasks

## 1. Records

- [x] 1.1 Point backlog B32 and B33 at this change (in progress, for `v0.3.0-rc.2`; owner 2026-12-02: union of engines, the merge's output, the newest tool). Verify: `grep -n 'make-merge-order-independent' tasks/backlog.md` finds both Status lines.
  - Note 2026-12-02: backlog Status lines point here.

## 2. Merge

- [x] 2.1 Sort the inputs canonically, and build the merged job's `engines` and `output`, `tool` and `schema` as design decisions 1 to 4 say. Verify: `TestMergeOrderIndependent` merges inputs with different engines, outputs and tool versions in several orders and gets byte-identical summaries; a unit test of the version order (`0.3.0` after `0.3.0-rc.2`, `0.3.0-rc.10` after `0.3.0-rc.2`); `go test ./internal/merge/` passes.
  - Note 2026-12-02: Inputs sorted by (hostID, Dir); engines union, output o.Out, newest tool (compareVersions) and schema. TestMergeOrderIndependent (four orders, marshalled after each merge) and TestCompareVersions. The test found a pre-existing bug: Merge rewrote screenshot paths through the input's shared Shots pointer, so a second in-process merge prefixed twice (the old test marshalled both results after both merges and missed it); Merge now copies Shots. Each fix fails its test when reverted.
- [x] 2.2 `--rename-hosts` reserves every input id (design decision 5). Verify: a test with `a`, `a`, `a-2` gives `a`, `a-2`, `a-3` with distinct file destinations.
  - Note 2026-12-02: TestRenameHostsReservesInputIDs: a, a, a-2 give a, a-2, a-3 with nine distinct destinations.
- [x] 2.3 `Apply` refuses a destination written twice (design decision 6). Verify: a test hands `Apply` a plan with one destination twice and gets an error, with the first file unchanged.
  - Note 2026-12-02: TestApplyRefusesADuplicateDestination: the whole plan is checked before anything is written; the error names both sources, the destination and summary are untouched.

## 3. Docs and verification

- [x] 3.1 SPEC-merge says what the merged job's `engines` and `output`, the `tool` and `schema` are, and how renamed ids are chosen; the wiki's `Merge-and-PR-Comment.md` says the same and loses its B32 and B33 entries. Verify: `go test ./test/internals/` passes.
  - Note 2026-12-02: SPEC-merge Conflicts and Output; Merge-and-PR-Comment.md (sort, rename, Apply guard, merged job and tool, tests) loses its differs section. go test ./test/internals/ ok.
- [x] 3.2 Run `go vet ./...` and `go test ./...`. Verify: both pass.
  - Note 2026-12-02: go vet ./... (also with -tags browsers e2e) and go test ./... pass on the rc.2 working tree (2026-12-02).
- [x] 3.3 Hand off to `release-v0-3-0` task 3.12: the release-note lines (merge gives the same result in any order; the merged job lists every host's engines and names the merged bundle as its output; `--rename-hosts` never repeats an id). Backlog B32 and B33 become done when rc.2 ships. Verify: `grep -n 'make-merge-order-independent' openspec/changes/release-v0-3-0/tasks.md` finds it.
  - Note 2026-12-02: release-v0-3-0 3.12 lists the change and its lines.
