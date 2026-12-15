# Tasks

## 1. Templates and the generator

- [ ] 1.1 Define the template format: an HTML file with a metadata header (id, category, source link, expected ids, budget, intent flag), and a planted rule against a placeholder class (design decision 2). Add the loader to `internal/groundtruth`. Verify: unit tests load a valid template, and reject one without a source link and one without expected ids, naming the template.
- [ ] 1.2 Add `omnisnap-lab planted gen`. It writes, for each template, a Gecko page, a WebKit page, a Blink page and a control page, all with the user-agent script of design decision 1. It also writes `bench/sets/planted-engines/set.json`, with the held-out split of design decision 3. Verify:
  - a test regenerates everything into a temporary directory and finds it byte-identical to the committed files;
  - the command prints the counts per category and per half.
- [ ] 1.3 Check the user-agent script in real engines. In the `browsers`-tagged tests, capture one template's three engine pages and its control in Chrome, Firefox and WebKitGTK, and assert that each page sets exactly the expected class in each engine and no class in the others. Verify: `go test -tags browsers ./internal/groundtruth/... -run PlantedEngines` passes on Linux.

## 2. The pages

- [ ] 2.1 Write the first 20 bug templates, covering every category in the proposal at least once. Each template's source link names a documented cross-engine difference. Verify: `omnisnap-lab planted gen` succeeds and reports 20 templates, 80 pages and every category present.
- [ ] 2.2 Write 20 or more further bug templates, for at least 40, with at least two per category. Verify: the generator reports at least 40 templates, at least 120 bug pages and at least two templates per category.
- [ ] 2.3 Write at least 10 expected-difference pages (design decision 4) and enough hand-written controls that, with the generated ones, there are at least 30 controls. Verify: the set manifest has at least 30 `control` cases and at least 10 `expected-difference` cases.
- [ ] 2.4 Serve the new directory from `omnisnap-lab serve`, and check that the old suite's paths do not change. Verify:
  - `curl` returns a page under the new path and `/01-card-width.html` under the old one;
  - `go test -tags e2e ./test/e2e/... -run Planted` still passes.

## 3. First measurement

- [ ] 3.1 Run `omnisnap-lab bench run --set bench/sets/planted-engines --runs 2` on the maintainer's Linux machine with Chrome, Firefox and WebKitGTK. Look at the development half only, and record in this task's line every case where the template, not Omnisnap, is wrong (a planted rule that moves nothing, or an expected id that does not exist). Verify: the report has every case scored, and every template fix is named in this line.
- [ ] 3.2 Fix the templates found in 3.1, regenerate, and run again. Verify: no case in the new report fails because of a template error, and the report is committed under `bench/results/`.

## 4. Scheduled run

- [ ] 4.1 Add `.github/workflows/bench.yml` (design decision 5): weekly and `workflow_dispatch`, a Linux job (Chrome, Firefox, WebKitGTK) and a macOS job (Chrome, Firefox, Safari), each uploading its report. The threshold inputs start empty. Verify: actionlint reports nothing, and a manual run on the change's branch uploads two reports.
- [ ] 4.2 Document it. Add the workflow's row to `docs/internals/Testing-and-CI.md`, describe the suite in `Ground-Truth-and-the-Model.md` and `Benchmarks.md`, and name every new file in a page's `## Source files`. In `specs/SPEC-ground-truth.md`, update §1, Commands and Project structure, and answer the open question on WebKit-only variants. Verify: `go test ./test/internals/` passes, and `grep -n 'planted-engines' specs/SPEC-ground-truth.md` finds §1.
- [ ] 4.3 Ask the owner for the thresholds (Report-tier recall per engine pair; false alarms per page on controls and expected differences), using the two reports of 4.1 and 3.2. Write the answer and the date into this task's line and into the workflow's inputs. Verify: the workflow fails on a manual run with a threshold set above the measured value, and passes with the owner's values.

## 5. Integration

- [ ] 5.1 Confirm that nothing consuming the old suite changed: `git diff --stat` shows no change under `testdata/planted/` or `testdata/golden/planted/`, and none to `test/wrappers/check_summary.py`, `e2e-report.yml` or `e2e-action.yml`. Verify: that command's output, recorded in this task's line.
