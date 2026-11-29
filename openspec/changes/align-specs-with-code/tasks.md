# Tasks

For `v0.2.0-rc.6` (owner, 2026-11-29). Every group lands its own tests, spec edits and wiki pages (CONTRIBUTING rule 7). Group 9 corrects the specs that no code change makes true. Group 10 hands off to `release-v0-2-0`. Open Questions 1-5 in design.md are owner decisions. The tasks follow the recommendations, and the tasks named there change if the owner decides otherwise.

## 1. `omnisnap version` prints the schema and model versions

- [ ] 1.1 Add `schema.Names` (`capture`, `host`, `job`, `progress`, `summary`) to `internal/schema/schema.go`, and `TestNamesMatchSchemaFiles`, which compares it with the `schema/*.schema.json` file names. Verify: `go test ./internal/schema/ -run Names` passes, and fails when a name is removed from the list.
- [ ] 1.2 Add `triage.ModelVersion()`: `trained <date>, <n> features, gbdt.json sha256 <12 hex>`, from `modelassets.Meta` and `modelassets.GBDT`. Verify: a unit test checks the date and the feature count against `gbdt-meta.json`, and the digest against `sha256sum assets/model/gbdt.json | cut -c1-12`.
- [ ] 1.3 Make `runVersion` (`internal/cli/root.go`) print the two lines after the unchanged first line (design Decision 1). Update `TestMainExitCodesAndOutput`'s "version prints the version" case to check all three lines. Verify: `go test ./internal/cli/ -run MainExitCodes` passes, `go run ./cmd/omnisnap version` prints `omnisnap dev` and then the `schemas:` and `model:` lines, and `go run ./tools/release --version v0.0.0-test --dry-run` still accepts the output (its check at `tools/release/main.go:103-108`).
- [ ] 1.4 Docs: `specs/SPEC-cli.md`'s `version` row shows the output. The `omnisnap version` lines in `README.md` (`:63`, `:155`) say what it prints. Developer wiki: `CLI-and-Orchestration.md` (and any page `grep -rl 'internal/cli/root.go\|runVersion' docs/internals/` returns) and `Triage.md` for `ModelVersion`. Verify: `go test ./test/internals/` passes.

## 2. Brave and Edge warm on first use

- [ ] 2.1 `branded.Warm` returns an error and writes no template when no page navigated. Add `branded.Warmable(id)` (`brave`, `edge`). Verify: a unit test with a fake session whose every `Navigate` fails gets an error and no `<cache>/templates/brave-*` directory, and `TestTemplateFreshness` still passes.
- [ ] 2.2 Add the `warm` progress event: a `$defs/warm` in `schema/progress.schema.json` (`engine`, `status` started|done|failed, `version`, `pages`, `error` required when failed), `schema.WarmEvent` and `schema.NewWarmEvent` in `internal/schema/progress.go`, and valid and invalid fixtures under `testdata/schema/progress/`. Verify: `go test ./internal/schema/...` passes, the new invalid fixture (failed without `error`) is rejected, and every existing progress fixture is still valid.
- [ ] 2.3 Add the `template` and `warm` hooks to `env` (`internal/cli/env.go`, wired to `branded.Find` and `branded.Warm` in `defaultEnv`, recorded by `fakeMachine`). Add the `warmBranded` step to `runJob` (`internal/cli/run.go`) between `makePlan` and the first group (design Decision 2). The notice goes to stdout, or to stderr under `--quiet`, and the `warm` events with `--json`. Verify: `run_test.go` cases:
  - Brave with no template warms once, before the first `launch`.
  - Brave with a fresh template does not warm.
  - Chrome, Firefox and WebKitGTK alone never warm, and the progress stream equals `testdata/progress/three-engines-planted.ndjson` (the cap-live-browsers fixture test).
  - `--neutral` never warms.
  - A failed warm gives `warm` `failed`, and the job exits 0 with Brave captured.
  - `--quiet` prints the notice on stderr.
  - A cancel during the warm exits 4, with no summary and no template.
- [ ] 2.4 Real browsers: a `browsers`-tagged test in `internal/cli` runs `omnisnap <planted page> --engines chrome,brave` (and `edge`) with an empty cache. Verify: it passes on the owner's machine, the template exists afterwards, and its wall time is recorded in this task's line.
- [ ] 2.5 Open Question 1 (recommended): add `--no-warm` to `internal/cli/options.go` (the usage text and `README.md`'s flags table), and have `action/action.yml` pass it when `--help` lists it, next to the `--max-browsers 4` case. Verify: a `run_test.go` case where `--no-warm` with Brave and no template does not warm, and the Action self-test log (`e2e-action.yml` on the pull request) shows no `warm` event on Windows and macOS. If the owner decides otherwise, this task records the decision and does what it says instead.
- [ ] 2.6 Measure the Action's cost either way: in the pull request's `e2e-action.yml` run, record per OS whether Edge warmed and how many seconds the capture step took, next to rc.5's run 46197780696. Verify: the run ID and the numbers are recorded in this task's line.
- [ ] 2.7 Docs:
  - `specs/SPEC-branded.md`, "Warmed template profiles": auto-warm, the notice and the event, the failure, neutral and interrupt rules, and the fixed settle instead of "until the blocking components report ready". Answer its CI open question with 2.5's outcome.
  - `specs/SPEC-cli.md`'s Boundaries "Never: download anything outside install", and `--no-warm` if 2.5 added it.
  - `specs/CONVENTIONS.md`'s Boundaries and "Nothing leaves the machine" (design Decision 9's row).
  - `specs/SPEC-bundle-schema.md`'s progress section: the `warm` event.
  - `README.md:236-243` and `docs/quickstart.md:57` and `:115` (design Decision 10).
  - The developer wiki: `Branded-Browsers.md`, `CLI-and-Orchestration.md`, `Data-Contracts.md` and `Extending-Omnisnap.md` (`grep -rl 'internal/cli/env.go\|internal/branded\|progress.schema.json' docs/internals/`).

  Verify: `go test ./test/internals/` passes, and `grep -n 'only network command\|only command that downloads\|Nothing else downloads' README.md docs/quickstart.md` finds nothing.

## 3. `host.json` records the profile and the blocking components

- [ ] 3.1 Measure what a warm adds: warm Brave and Edge on the owner's machine and diff the template's top-level directories against a fresh profile. Record each component directory, its version subdirectory and its `manifest.json` `name` in this task's line. Verify: the list is recorded, and design Decision 3's directory table is written from it.
- [ ] 3.2 Add `internal/branded/components.go` (the per-browser directory table from 3.1 and the scan). `branded.Warm` writes `omnisnap-template.json` before the `Chtimes`, `copyProfile` skips it, and `branded.Find` reads it into `Template.Components`. Verify: unit tests on a fake profile tree:
  - the scan picks the highest version and the manifest name;
  - a missing directory is skipped;
  - a template without the file gives no components;
  - the copy made for a capture has no `omnisnap-template.json`.
- [ ] 3.3 Add `components` to `schema/host.schema.json`'s `$defs/engine` and `schema.Component` and `HostEngine.Components` (`internal/schema/host.go`). Add a valid host fixture with components, and an invalid one (a component without `version`). Verify: `go test ./internal/schema/...` passes, and an rc.5 `host.json` fixture is still valid.
- [ ] 3.4 Per-engine profile (design Decision 3): `blinkEngine` reports `warm` and the components when `startBlink` copied a template. `restartable` keeps the value across a relaunch. `writeBundle` (`internal/cli/bundle.go`) writes each engine's own profile in `host.json`, in `summary.json`'s hosts and in each result's `engine.profile`. Under `--neutral` a copied template still records `warm` (Open Question 3). Verify: `run_test.go` or `bundle` tests:
  - Brave from a template records `warm` with its components, and Chrome records `fresh`;
  - `--neutral` with no template records `neutral` everywhere;
  - `--neutral` with a template records `warm` for Brave and `neutral` for Chrome;
  - `TestPipelineSummaryIsSchemaValid` passes.
- [ ] 3.5 Docs: `specs/SPEC-branded.md` ("Filter-list and component versions are recorded …" now true: name the field) and `specs/SPEC-bundle-schema.md`'s host section. The developer wiki: `Branded-Browsers.md` and `Data-Contracts.md`. Add a line to backlog B21 saying that its criterion 2's `warm` half shipped here. Verify: `go test ./test/internals/` passes, and `grep -n 'align-specs-with-code' tasks/backlog.md` finds the B21 line.

## 4. The graphics check covers background images

- [ ] 4.1 Open Question 2 (recommended): in `assets/inject/extract.js` and `spikes/layout-diff/inject/extract.js`, mark `node.bg = 1` when the computed `background-image` contains `url(`. Regenerate `assets/inject/SHA256SUMS`. Add `bg` to `schema/capture.schema.json`'s node and `Bg Flag` to `schema.Node`. Verify: `go test ./assets/inject/ ./internal/schema/...` passes. `TestCaptureFlag` gets a `bg` case, the spike capture goldens still validate (`TestCaptureGoldenValidates`), and `go test -tags e2e ./test/e2e/ -run GoldenGeometry` passes.
- [ ] 4.2 `appearance.Detect` (`internal/appearance/graphics.go`) takes `bg` nodes. `ssim.go` gains a `Similarity` variant with hole boxes that it paints with the crop's background luma (design Decision 4), and `Detect` fills the holes from the descendants with own text or graphics tags. Verify: unit tests in `internal/appearance`:
  - two crops that differ only inside a painted-out text box have SSIM ≥ 0.90;
  - two crops with different background bitmaps have SSIM < 0.90;
  - a node without `bg` and without a graphics tag is never compared.
- [ ] 4.3 Planted pages: add `testdata/planted/appearance-background-swap.html` (a `div` whose `background-image` differs under the `.ff` rule) and `appearance-control-background.html` (a heading over a background image, and a gradient panel), with entries in `appearance-expectations.json`. Verify: `go test -tags e2e ./test/e2e/ -run Appearance` passes, with the swap reported at that `div` and 0 appearance causes on the control in Chrome, Firefox and WebKitGTK.
- [ ] 4.4 Measure gradients: on the control page's gradient panel, record the SSIM between Chrome and Firefox and between Chrome and WebKitGTK (a throwaway test or the `OMNISNAP_COST`-style switch, kept out of the shipped code). Verify: the values are recorded in this task's line, with the recommendation for a later change: gradients in if every value is ≥ 0.97.
- [ ] 4.5 Golden expectations: `TestGoldenCauseParity`, `TestPlantedGates` and `TestGoldenTriageParity` read spike captures without `bg`, so they must pass unchanged. Verify: `go test -tags e2e ./test/e2e/...` and `go test ./internal/triage/...` pass with no golden file edited (`git diff --stat testdata/golden/` is empty).
- [ ] 4.6 Live planted run: `omnisnap run` on the 31 planted pages and the appearance pages with Chrome, Firefox and WebKitGTK. Verify: 24/24 planted findings, 0 Report causes on the control and KB pages, and 0 appearance causes on every control, recorded in this task's line. If a control fails, apply design Decision 4's fallback (only `bg` elements with no own-text descendants), record it, and run again.
- [ ] 4.7 Docs: `specs/SPEC-appearance-diff.md` (Graphics SSIM: `url()` backgrounds, the paint-out, gradients excluded; close the open question; the planted pages). Check that `README.md:401-403` now matches. The developer wiki: `Appearance-Diff.md`, `Capture-Pipeline.md` (`extract.js`) and `Data-Contracts.md`. Verify: `go test ./test/internals/` passes.

## 5. `webkit` names this platform's WebKit

- [ ] 5.1 Resolve `webkit` in `makePlan` (`internal/cli/run.go`) as design Decision 5 says, with the platform passed in, so it can be tested on any OS. Verify: `run_test.go` table cases:
  - linux with webkitgtk and wpe gives webkitgtk;
  - linux with wpe only gives wpe;
  - darwin with safari gives safari;
  - windows gives skipped with the reason;
  - `chrome,webkitgtk,webkit` captures WebKitGTK once;
  - every capture file, the `job` event and `summary.json` use the resolved id.
- [ ] 5.2 `schema/job.schema.json`'s `engineId` description: "a browser id from discovery (chrome, firefox, firefox-esr, webkitgtk, wpe, safari, edge, brave, …), or webkit for this platform's WebKit". Verify: `go test ./internal/schema/...` passes, and `git diff schema/job.schema.json` changes only the description.
- [ ] 5.3 Docs: `specs/SPEC-cli.md` (`--engines`), `specs/SPEC-bundle-schema.md:29` and `specs/SPEC-wrappers.md:25` (keep `webkit`, and say it is an alias), the `--engines` row in `README.md`, and `docs/quickstart.md:65-66`. The developer wiki: `CLI-and-Orchestration.md`, `Discovery.md` and `Data-Contracts.md`. Verify: `go test ./test/internals/` passes.

## 6. The knowledge base becomes data in `assets/kb/`

- [ ] 6.1 Copy today's `triage.Match` verbatim to `internal/triage/kb_legacy_test.go` as `legacyMatch`. Verify: `go test ./internal/triage/...` passes.
- [ ] 6.2 Add `assets/kb/{K1,K2,K4,K5,K8}.json` and `assets/kb/embed.go`, in the format of design Decision 6. Fill `validatedOn` from `testdata/golden/planted/meta.json` and `fixture` from the planted page each entry is checked on. Verify: the files decode with `DisallowUnknownFields` in a loader test, and every `order` and `id` is unique.
- [ ] 6.3 Add `internal/triage/kbrules.go` (the five rules, with params in place of the literals) and the template renderer. Make `Match` load the entries and evaluate them in `order`. Verify:
  - `TestKBDataParity`: the golden pairs and the boundary table, deep-equal to `legacyMatch` (design Decision 6);
  - `TestK4Bound` and `TestGoldenTriageParity` pass;
  - loader tests reject an unknown rule, an unknown field and a placeholder the rule does not provide.
- [ ] 6.4 Docs: `specs/SPEC-triage.md` §1 (data plus named rules, the file format, `revision`, `validatedOn`), its project structure (`assets/kb/*.json`, no `testdata/triage/`) and its Code style line. `specs/CONVENTIONS.md:31` (`assets/kb/`). The developer wiki: `Triage.md`, `Extending-Omnisnap.md` (how to add an entry: data for an existing rule, Go for a new one), `Repository-Layout.md` and `Architecture.md`. Verify: `go test ./test/internals/` passes, and `grep -rn 'kb.go' docs/internals/` names only the rules file or the history.

## 7. `go run ./internal/schema/cmd/validate`

- [ ] 7.1 Open Question 4 (recommended): move the compile step of `schematest` into `schematest.Compile()`, and add `internal/schema/cmd/validate/main.go` (design Decision 7). Verify: `TestValidateCommand` passes on every `testdata/schema/*/valid` file (exit 0) and every `invalid` one (exit 1), an NDJSON file with one bad line names that line, a file with no known schema exits 2, and `go run ./internal/schema/cmd/validate testdata/progress/three-engines-planted.ndjson` prints `ok`.
- [ ] 7.2 Guard the shipped binary: a test runs `go list -deps ./cmd/omnisnap` with `GOOS` linux, darwin and windows, and fails if `santhosh-tekuri/jsonschema` is listed. Verify: the test passes, and fails when `cmd/omnisnap` imports `schematest` as a trial.
- [ ] 7.3 Docs: `specs/SPEC-bundle-schema.md` (the command is real, `schematest` instead of `Validate`, the fixtures at `testdata/schema/<name>/{valid,invalid}/`, the validator adopted). `specs/CONVENTIONS.md:17` (design Decision 9's row). The developer wiki: `Data-Contracts.md`, `Testing-and-CI.md` and `Repository-Layout.md`. Verify: `go test ./test/internals/` passes, and `grep -n 'leaves' specs/CONVENTIONS.md` finds nothing.

## 8. B19 closes as won't do

- [ ] 8.1 Pin the behaviour with a fake-session test in `internal/capture` (a `SetViewport` that returns 671×680 gives `meta.vw` 671 and the `shotNote`) and a `pipeline.Run` test, where a 671-wide capture against a 1280-wide one still gives a result with "layout viewport differs" and causes. Verify: `go test ./internal/capture/ ./internal/pipeline/` passes.
- [ ] 8.2 `specs/SPEC-capture.md` §1 Normalize and success criterion 2, and `specs/SPEC-drivers.md:72`, say what the `capture-viewport` spec says. Backlog B19's **Status**: "won't do (owner, 2026-11-29): a lane that cannot be sized keeps being compared, with its viewport note; recorded in OpenSpec change [`align-specs-with-code`](../openspec/changes/align-specs-with-code/tasks.md) task 8.2". B7's row "WebKitGTK as a same-engine only engine" is struck through with that answer. The developer wiki: `Capture-Pipeline.md`. Verify: `go test ./test/internals/` passes, and `grep -n 'B19' tasks/backlog.md` shows the new Status.

## 9. Correct the specs that the code does not change

Each row of design Decision 9 that is not marked "now real". In each task, Verify includes `go test ./test/internals/` and the stated `grep` finding nothing.

- [ ] 9.1 `specs/SPEC-cli.md`:
  - exit code 2's row and the open question (a single-family run exits 0 with a hint);
  - the comment at `internal/cli/exit.go:8`;
  - the e2e plan (`TestPlantedGates`, `TestPipelineSummaryIsSchemaValid`, `TestProgressStreamWithinTheCap`);
  - strike B7's row "With only Blink browsers … exit code 2" with the answer.

  Verify: `grep -n 'fewer than two engine families\|testdata/jobs' specs/SPEC-cli.md internal/cli/exit.go` finds nothing.
- [ ] 9.2 `specs/SPEC-capture.md:45` (`omnisnap run <job.json> --allow-small-pages`), and the `testdata/jobs/` mentions on the lines this change edits. Verify: `grep -n 'omnisnap capture\|testdata/jobs' specs/SPEC-capture.md` finds nothing.
- [ ] 9.3 `specs/SPEC-process.md:13` (drop Xvfb). Verify: `grep -n Xvfb specs/SPEC-process.md` finds only B19's history, if anything.
- [ ] 9.4 macOS in CI: `specs/SPEC-discovery.md:70` and `:81`, `specs/SPEC-merge.md:52`, `specs/SPEC-ci-action.md:7` and `:184`. `specs/SPEC-drivers.md:92`: Safari conformance is closed. Verify: `grep -n 'no macOS runner\|macOS is opt-in\|not written yet' specs/` finds nothing.
- [ ] 9.5 `specs/SPEC-wrappers.md:45`, `:63`, `:73` and success criterion 3: the types are hand-written (B27), and the field-name test comes from `fix-audit-code-bugs`. Verify: `grep -n 'generated\|packages/types\|drift' specs/SPEC-wrappers.md` finds nothing.
- [ ] 9.6 The model: `specs/SPEC-triage.md:57`, `specs/SPEC-ground-truth.md:56` and `:72-73` (`--out ~/omnisnap-data/dataset.csv`, `--models assets/model`), and `specs/CONVENTIONS.md:31`'s `assets/model/` line. Verify: `grep -rn 'leaves\|--out assets/model' specs/` finds nothing, and `python3 tools/train.py --help` lists `--models` and no `--out`.

## 10. Integration and hand-off

- [ ] 10.1 CI on the change's pull request: the unit tests on Linux, Windows and macOS, the conformance job, the `packages` job, and `e2e-action.yml` dispatched by hand. Verify: the run IDs are recorded in this task's line, and `openspec validate align-specs-with-code --strict` passes.
- [ ] 10.2 Hand off to `release-v0-2-0`'s rc.6 candidate. Do not tag anything here. Give it:
  - the release-note lines: `omnisnap version`'s new lines; the auto-warm, its network access, the notice and `--no-warm` if added; the `warm` profile and `components`; background images in the graphics check; the `webkit` alias; the KB as data, with no behaviour change; the dev validator;
  - the reconciliation of its task 5.3 bullets ("Engine id `webkit`", "Network access", "`--neutral`"), as design Open Questions 3 and 5 say.

  Verify: `release-v0-2-0`'s tasks name this change in the rc.6 task, and its 5.3 bullets match what shipped here.

## Workflow follow-up

- Ships in `v0.2.0-rc.6`. The stable `v0.2.0` is cut from that candidate (`release-v0-2-0`).
- `update-wiki-from-code` checks every wiki page against the rc.6 tag, including the ones this change edits.
- Archive the change once `v0.2.0` is out and the rc.6 planted gates have held.
