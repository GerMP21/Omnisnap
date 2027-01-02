# Proposal

## Why

The planted suite is the only benchmark Omnisnap publishes, and it is too narrow to say much:
- 24 bugs, 4 controls and 2 knowledge-base fixtures.
- Every bug is planted in **Firefox only**: a script adds `ff` to `<html>` when the user agent contains "Firefox", and each page's `.ff` rule plants the bug. A bug that lives in WebKit (Safari) or in the baseline's own engine (Blink) is never tested. `SPEC-ground-truth.md` has carried this as an open question since M1: "add WebKit-only planted variants so the suite tests both pairs symmetrically?".
- Four control pages cannot show a false-alarm rate. One false alarm moves it by 25 points.
- The pages were written alongside the rules they test. A 24/24 on them says the rules fit the pages, not that they generalise.

## What Changes

- **Bugs in every engine family.** At least 40 bug templates, each generated three times: planted in Gecko (Firefox), in WebKit (WebKitGTK, WPE, Safari) and in Blink (Chrome, Edge, Brave, Chromium). That gives at least 120 bug cases.
  - Every template names the real-world cross-engine difference it models (a browser bug, an MDN compatibility note, or a documented interoperability issue).
  - Every template has a category:
    - flex, grid, table, positioning, sizing, overflow, typography and wrapping, forms;
    - images and aspect ratio, transforms, sticky, multi-column, writing modes and right-to-left;
    - design intent, and appearance.
- **Real controls and expected differences.**
  - At least 30 control pages: realistic layouts with no planted bug, including several built from the same templates with the rule switched off.
  - At least 10 expected-difference pages: differences that are real but acceptable, such as native form controls, scrollbars and font rasterisation, which must not reach the Report tier.
- **Generated, not hand-written.** Templates live in the repository, and the lab generates the pages (`omnisnap-lab planted gen`). The generated pages are committed, and a test checks that they are current.
- **A held-out half.** Templates are split into a development half and a held-out half, fixed by the template's id.
  - Triage work may be tuned only on the development half.
  - The held-out half is reported on its own, so its numbers say how the rules generalise.
- **A benchmark set and a scheduled run.** The suite becomes the set `bench/sets/planted-engines` (format from `add-benchmark-harness`). A scheduled workflow runs `omnisnap-lab bench run --runs 2` weekly and by hand:
  - on Linux with Chrome, Firefox and WebKitGTK;
  - on macOS with Chrome, Firefox and Safari.

  It uploads the report as an artifact. It gates nothing until the owner sets the thresholds from the first measurements.
- **The existing 31 pages stay as they are**, with the same slugs, the same expectations and the same golden captures. `TestPlantedGates`, the wrapper checks and the self-tests keep using them.

## Capabilities

### New Capabilities

- `planted-suite`: the synthetic pages with known answers. This covers which engines bugs are planted in, how pages are generated and kept current, the coverage of categories, controls and expected differences, the held-out split, and the scheduled live run.

### Modified Capabilities

None. The `benchmark-harness` capability (change `add-benchmark-harness`) is used as it stands. The normative spec `specs/SPEC-ground-truth.md` §1 is updated in this change, and its open question about WebKit-only variants is answered.

## Impact

- **Code:**
  - `cmd/omnisnap-lab` (the `planted gen` command) and `internal/groundtruth` (template loading and generation);
  - the planted server, so it serves the new directory;
  - the engine-detection script in the generated pages.

  The user binary does not change.
- **New files:**
  - `testdata/planted-engines/templates/` (one file per template);
  - `testdata/planted-engines/pages/` (generated);
  - `bench/sets/planted-engines/set.json` (generated);
  - `.github/workflows/bench.yml`.
- **Repository size:** no golden captures for the new pages. They are about 400 KB per page and engine set (`testdata/golden/planted` is 11 MB for 32 pages), so 160 more pages would add about 60 MB. The new suite is captured live instead.
- **CI:** one new scheduled and manual workflow, Linux and macOS, about 160 pages × 3 engines × 2 runs per job. It is not required on pull requests.
- **Docs:**
  - `specs/SPEC-ground-truth.md` §1, Commands, Project structure and Open questions;
  - the wiki pages `Ground-Truth-and-the-Model.md`, `Benchmarks.md` (from `add-benchmark-harness`) and `Testing-and-CI.md` (the new workflow).
- **Depends on:** `add-benchmark-harness`.
