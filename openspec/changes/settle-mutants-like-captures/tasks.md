# Tasks

## 1. Loading

- [x] 1.1 Export the loading step of `internal/capture` and use it in `CaptureBaseline` through the options (design decision 1), and delete the copied steps. Verify: `go list` shows that `groundtruth` does not import `capture`; a unit test with a fake session finds the same calls, in the same order, for a clean capture and for a page to be mutated, and one finds the error for an empty field.
- [x] 1.2 Add a page that adds a block 1 s after its load event to the mutation browser tests. Verify: the clean capture and the mutant's hold it in Firefox and WebKitGTK; it fails in WebKitGTK on the code before the change, or this line says that it does not. Result: `TestMutateStrictAndLatePages` passes in Brave, Firefox and WebKitGTK. It does not fail with the loading steps from before the change: `stabilize.js` waits long enough for this block.
- [x] 1.3 Capture 5 development sites with 4 mutants per engine, with the build before and after. Verify: the heights that differ from the clean run, before and after, and the time per site are on this line. Result (2026-12-28; mapbox.com, hetzner.com, git-scm.com, nodejs.org, tawk.to and miro.com; akismet.com is excluded by both builds): on the first five every height that differs from the clean run is the bug's own, before and after. miro.com serves one of two pages per visit (8314 or 9120 px), in every engine and with both builds, so its mutants can be on the other one: 3 of 8 had no labels after for that reason, 0 of 8 before. Four sites took 25 min before and 24 after, and tawk.to with miro.com 17 and 21. No site here showed content that only the old mutants lacked.
- [x] 1.4 Update `specs/SPEC-ground-truth.md` and the wiki pages Ground-Truth-and-the-Model and Capture-Pipeline. Verify: `go test ./test/internals/` passes.

## 2. The answer key

- [x] 2.1 Translate the causes' nodes to run a before the answer key reads them (design decision 2). Verify: unit tests with runs that number their nodes differently, for the baseline side of the mutant's comparison and for both sides of the clean one, fail on the code before the change; one covers a node without a match in run a.
- [x] 2.2 Score the kept mutation runs with the build before and after, on disk and with one job at a time. Verify: the recall per engine before and after is on this line and in backlog B59.
  Closed 2027-01-01 with a partial result, by the owner's decision: 737 of the mutants of run 1 (2026-12-23) that were compared with a run b, not both runs. Found in the Report tier before and after: Firefox 229 and 261 of 374, WebKitGTK 233 and 264 of 363. These are only mutants the fix can affect, so this is not the recall of an engine. One Firefox mutant went from found to missed: its old match was a cause on an unrelated element.
- [x] 2.3 Update the wiki pages Benchmarks and Ground-Truth-and-the-Model. Verify: `go test ./test/internals/` passes.

## 3. Integration

- [x] 3.1 Run `go vet ./...`, `go test ./...` and the lab's browser tests. Verify: all pass. Result, 2026-12-28, on the tree with all four changes: all pass.

## Workflow follow-up

- Recapture the benchmark sets once, from a clean build, after this change, `mark-uncaptured-picture-areas`, `align-browser-environment` and `capture-through-dialogs-and-csp` are all committed.
