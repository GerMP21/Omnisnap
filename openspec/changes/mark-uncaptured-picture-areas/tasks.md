# Tasks

## 1. The picture

- [x] 1.1 Make `Stitch` draw only uncovered rows on a transparent canvas, and `ScrollAndStitch` stop when the position does not advance (design decisions 1 to 3). Verify: unit tests in `internal/drivers/stitch_test.go` cover overlapping frames, a page that does not move, a page wider than its frames, and an ordinary page without a transparent pixel; each fails on the code before the change.
- [x] 1.2 Add conformance pages (`browsers` tag) for a bottom bar on a 1000 px page, a fixed box in the middle, a page that does not scroll, and a page 1600 px wide. Verify: they pass in Chrome, Firefox, WebKitGTK and WPE.
- [x] 1.3 Update `specs/SPEC-drivers.md`, `specs/SPEC-capture.md` and the wiki page Drivers. Verify: `go test ./test/internals/` passes.

## 2. The comparison

- [x] 2.1 Add the check for a completely photographed box and use it in the ink evidence, the similarity of graphics and backgrounds, the recolouring and the displacement; skip transparent boxes in `painted.go` (design decision 4). Verify: a unit test for each reader with a transparent strip through the box, and one with an opaque picture whose result is unchanged.
- [x] 2.2 Add a page with a box past the right edge to the controls of the planted suite, or to an `e2e` test if the suite's manifest cannot hold it. Verify: no "Drawn differently" cause in WebKitGTK, and a moved box is still a cause. Result: `TestPlantedBeyondTheScreen` gives one cause, the moved box, in Firefox and in WebKitGTK; on the code before the change WebKitGTK had two more, "Drawn differently".
- [x] 2.3 Look at a report with a transparent area in the viewer, in its light and dark themes. Verify: the area can be told from a white page; the result is written on this line. Result (2026-12-28, `appearance-beyond-the-screen`, Chrome and WebKitGTK): the missing right side shows the panel colour, light grey next to the white page in the light theme and near black in the dark one, so no viewer change was needed.
- [x] 2.4 Update `specs/SPEC-appearance-diff.md`, the wiki pages Appearance-Diff, Triage and Capture-Pipeline, and the release notes. Verify: `go test ./test/internals/` passes.

## 3. Integration

- [x] 3.1 Compare the kept captures of the benchmark's development half with the build before and after. Verify: the causes are identical, because old pictures have no transparent pixel. Result: identical, 2705 causes in 118 cases, 2026-12-28.
- [x] 3.2 Run `go vet ./...`, `go test ./...`, the conformance suite and the planted gates. Verify: all pass, with the planted results no worse; stop for the owner if a gate moves. Result, 2026-12-28, on the tree with all four changes: vet (plain, `browsers`, `e2e`) and the unit tests pass; the driver suite passes in every engine; planted gates 24/24, with 0 control leaks and 0 budget breaks. In the planted suite, one Chrome page load (`audit-control-tooltip`) timed out while the machine's load was over 20; repeated alone it passed 3 of 3, and 3 of 3 with the old drivers.
