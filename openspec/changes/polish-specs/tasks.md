# Tasks

Every task in groups 1 to 3 edits one spec file (plus, in 1.9 and 2.5, the wiki page that reported the drift). Apply them after `align-specs-with-code` and the other v0.3.0-rc.1 code changes have merged (design decision 1). Cite each spot by section and quoted text, since line numbers will have moved (decision 2). The audit's line numbers at `44d8299` are given only to help find the text. Tasks 1.2, 1.6, 1.7, 1.8, 1.9, 2.1 and 2.3 touch no file that `align-specs-with-code` edits, and can go first.

## 1. Project tree and module specs

- [ ] 1.1 `specs/CONVENTIONS.md`, "Project structure" (audit `:37`): add the missing entries `test/internals/` (the wiki's checks, which `AGENTS.md` requires to pass), `test/wrappers/`, `site/`, `src/worker.js` and `wrangler.json` (the website and its Worker), and `.github/workflow-templates/` (the fork comment template). Change the `tools/` line from "Python training and crawl tooling" to what it holds: `train.py`, and `release/`, `site/` and `smoke/` (the crawl is `omnisnap-lab sites`, Go). Leave the `assets/kb/` and `assets/model/` lines and the dependency list as `align-specs-with-code` left them. Verify: every top-level directory and file that `git ls-files | cut -d/ -f1 | sort -u` lists is in the tree or covered by a broader entry, and every path in the tree exists (`ls -d` on each).
- [ ] 1.2 `specs/SPEC-discovery.md` (audit `:21`, `:63`):
  - add `wpe` to the `Browser.ID` comment, and add the WPE paths to the Linux sources row, from `wpe` in `internal/discovery/catalog.go` and `wpeSource` in `linux.go` (with its `OMNISNAP_WPE_BROWSER` and `OMNISNAP_WPE_DRIVER` overrides);
  - in "Code style", replace `source.scan(ctx) ([]Browser, error)` with the real `scan(ctx context.Context, e *env) []Browser`, and say that a source returns what it can and never fails the whole discovery (the interface's own comment);
  - add the PowerShell VERSIONINFO sentence that task 1.5 moves out of SPEC-process, citing `winversion_windows.go`.

  Verify: `grep -n 'scan(ctx' internal/discovery/discovery.go` matches the spec's signature, and `grep -c wpe specs/SPEC-discovery.md` is at least 2.
- [ ] 1.3 `specs/SPEC-cli.md` (audit `:23`): add the flags that `--help` and the code accept to the command table:
  - `merge ... -o <dir> [--rename-hosts]` (and `--out` as `-o`'s long form, `internal/cli/merge.go`);
  - `install firefox [--channel release|esr] [--version V]` (`install.go`);
  - `uninstall firefox [--channel ...]`, noting that the channel is accepted and ignored, since `Uninstall` removes every cached build (`docs/internals/Install.md` says so).

  Leave the `version` row and the exit codes to `align-specs-with-code`. Leave the `comment --limit` usage line, which is code, to B24 (`fix-audit-code-bugs`). Verify: each flag in the table appears in `go run ./cmd/omnisnap --help` or is parsed in the named file (`grep -n '"--rename-hosts"\|"--out"\|"--version"\|"--channel"' internal/cli/merge.go internal/cli/install.go`).
- [ ] 1.4 `specs/SPEC-capture.md` (audit `:50`, `:26`):
  - "Project structure": `internal/capture/{capture.go, crash.go, evidence.go, fonts.go, lanes.go, page.go, painted.go, policy.go, probes.go, resume.go, write.go}` and `assets/inject/{stabilize,extract,probes}.js`; drop `inject.go` and `testdata/jobs/`, and name the fake session in `fake_test.go` and the planted pages as the tests' inputs;
  - "Runs, lanes and timing": `OMNISNAP_COST=1` is a switch of the capture cost tests (`TestLaneWallTime` and `TestPlantedDiskBudget` in `cost_browsers_test.go`), not of the binary.

  Verify: every file named exists (`ls internal/capture/<each>`), every non-test file in `internal/capture/` is named, and `grep -rn OMNISNAP_COST internal/ cmd/ --include='*.go' | grep -v _test.go` finds nothing.
- [ ] 1.5 `specs/SPEC-process.md` (audit `:60`, `:21`):
  - "Project structure": the real files of `internal/process/` (`launch.go` with `launch_linux.go`, `launch_unix.go` and `launch_windows.go`; `blink.go`, `gecko.go`, `prefs.go`, `webkit.go` (which starts Weston), `wpe.go`, `safari_darwin.go`, `driver.go`, `profile.go`, `template.go`, `sweep.go`, `job_windows.go`, `pgroup_unix.go`, `pgroup_windows.go`, `oom_other.go`, `wait_linux.go`, `wait_other.go`, `blink_visible_*.go`); drop `display_linux.go` and `testdata/process/`;
  - the Blink row of "Launch configuration per family": `OMNISNAP_NO_SANDBOX=1` adds `--no-sandbox --disable-dev-shm-usage` for restricted hosts (`blink.go`), and the product never sets it itself;
  - "Tech stack": move the PowerShell VERSIONINFO sentence to SPEC-discovery (task 1.2). Leave "Xvfb as fallback" to `align-specs-with-code`.

  Verify: every file named exists, every non-test file in `internal/process/` is named, `grep -n 'no-sandbox' internal/process/blink.go` matches the row, and `grep -n PowerShell specs/SPEC-process.md` finds nothing.
- [ ] 1.6 `specs/SPEC-drivers.md` (audit `:59`, `:86`):
  - "Project structure": add `scale.go`, `wsrpc/` and `replaytest/`; drop `testdata/drivers/pages/`, since the conformance pages are served by `conformanceServer` in `conformance_test.go`;
  - success criterion 3: leaks are checked by the in-house `TestNoGoroutineLeak` in `cdp/session_test.go` and `bidi/session_test.go`, which count goroutines before and after `Close`, and by `conformance_test.go`. `goleak` was never approved, and asking for it stays a dependency question (CONVENTIONS "Dependencies").

  Verify: `ls internal/drivers testdata/drivers` matches the list, `grep -rln NumGoroutine internal/drivers` names the tests the criterion cites, and `grep -c goleak go.mod` is 0.
- [ ] 1.7 `specs/SPEC-install.md` (audit `:60`, `:24`):
  - move "Release or ESR by default?" from "Open questions" to "Decisions": the default was implemented as release, the proposed default. An empty `--channel`, `release` or `latest` gives release (`ParseChannel` in `internal/install/mozilla.go`). Design decision 4 has the wording.
  - make the "Commands" comment and the Testing-strategy line agree with `install.yml`'s triggers: pull requests that touch `internal/install/`, `internal/discovery/` or the workflow file, weekly, and by hand.

  Verify: `grep -n 'paths' -A4 .github/workflows/install.yml` lists the same paths as both spec lines, and "Release or ESR" no longer appears under "Open questions".
- [ ] 1.8 `specs/SPEC-merge.md` (audit `:32`): "Project structure" becomes `internal/merge/merge.go` (`Merge` and `Apply`) and the CLI side in `internal/cli/merge.go`. Drop `paths.go`, `conflicts.go` and `testdata/merge/`, and say that `merge_test.go` builds its bundles in temporary directories (`makeBundle`). Verify: `ls internal/merge` and `ls testdata` match, and `grep -n 'makeBundle(t, t.TempDir()' internal/merge/merge_test.go` finds the generated inputs.
- [ ] 1.9 `specs/SPEC-viewer.md` (audit `:23`, `:35`):
  - "Theming and accessibility": `j` and `k` move to the next and previous result, Home and End to the first and last (`app.js`), and Enter or Space activates a focused cause. There are no arrow-key handlers. Light and dark follow `prefers-color-scheme`, with a toggle kept in `localStorage`;
  - "Project structure": `testdata/viewer/` holds `m0.json` and `merged.json`, and the 50-page report is generated by `render_browsers_test.go`;
  - in `docs/internals/Viewer.md`, remove the "Keyboard keys" bullet from "Where the code differs from the spec" (design decision 5).

  Verify: `grep -n "e.key ===\|localStorage" internal/viewer/app.js` matches the spec's keys and toggle, `ls testdata/viewer` matches, and `go test ./test/internals/` passes.

## 2. Analysis specs

- [ ] 2.1 `specs/SPEC-layout-diff.md` (audit `:78`): rename the tolerance table's constants and the mention in the table rule to `TolAbs`, `TolRel`, `TolPos`, `TolOvf` and `TolOvfDelta` (`internal/layoutdiff/match.go`). The values stay. "Project structure" becomes the real files: `analyze.go`, `deltas.go`, `intent.go`, `lineinfo.go`, `masks.go`, `match.go`, `pairing.go`, `pitch.go`, `severity.go`, `tables.go` and `warnings.go`, plus `internal/selector/selector.go` and `testdata/golden/`. Drop `causes.go` and `result.go`. Verify: `grep -n 'Tol[A-Z]' internal/layoutdiff/match.go` lists the five names with the spec's values, and every non-test file in `internal/layoutdiff/` is named.
- [ ] 2.2 `specs/SPEC-appearance-diff.md` (audit `:42`): "Project structure" becomes `internal/appearance/{graphics.go, ink.go, ssim.go}`, with `NoiseFloor` in `ink.go` and the planted pages `testdata/planted/appearance-*.html` with `appearance-expectations.json`. Drop `crop.go`, `floor.go` and `testdata/appearance/`. If `align-specs-with-code`'s background-image work added a file, name it. Verify: `ls internal/appearance` and `ls testdata/planted/appearance-*` match the list, and `grep -n 'func NoiseFloor' internal/appearance/ink.go` finds it.
- [ ] 2.3 `specs/SPEC-dom-audit.md` (audit `:38`): a check is `func(*walker) []Finding` (`internal/domaudit/checks.go`). "Project structure" drops `testdata/domaudit/` and names the inputs the tests really use: the planted `audit-*.html` pages and captures built in `audit_test.go`. Verify: `grep -n 'func(\*walker)' internal/domaudit/checks.go` matches, and `ls testdata/planted/audit-*` lists the pages the spec names.
- [ ] 2.4 `specs/SPEC-triage.md` (audit `:21`): K8's title in the KB table becomes "Form control default size differs", the shipped title. After `align-specs-with-code` that title lives in the `assets/kb/` data file, so check it there. Verify: `grep -rn 'Form control default size differs' assets/kb/ internal/triage/` finds the title, and `grep -n 'Form-control default' specs/SPEC-triage.md` finds nothing.
- [ ] 2.5 `specs/SPEC-ground-truth.md` (audit `:79`, `:37`, `:58`):
  - "Project structure": `cmd/omnisnap-lab/` with all its commands (`version`, `serve`, `sites`, `crawl`, `fingerprints`, `mutate`, `diff`, `dataset`), and the real files of `internal/groundtruth/`, among them `crawl.go`, `sites.go`, `tranco.go`, `labels.go`, `probe.go` and whatever `fix-lab-labels` added. Drop `gates.go`, and say the gates are `TestPlantedGates` in `test/e2e/planted_test.go`;
  - §3's heading and text: the crawl list comes from `omnisnap-lab sites` (`internal/groundtruth/sites.go`) only, since `tools/sites.py` does not exist;
  - §4: the frequency table ships with 300 fingerprints over 457 pages, as SPEC-triage says. An empty table still means novelty is absent;
  - in `docs/internals/Ground-Truth-and-the-Model.md` "Where the code differs from the spec", remove the `tools/sites.py` bullet and the "ships empty" half of the §4 bullet. Leave its `leaves` half if `align-specs-with-code` has not removed it (design decision 5).

  Verify: `go run ./cmd/omnisnap-lab 2>&1 | head` lists the same commands, `python3 -c "import json;d=json.load(open('assets/model/fingerprints.json'));print(len(d['fingerprints']), d['total'])"` prints the numbers in the spec (`300 457` at `44d8299`), and `go test ./test/internals/` passes.

## 3. Contracts and CI specs

- [ ] 3.1 `specs/SPEC-bundle-schema.md` (audit `:77`): add `dpr`, `title`, `ua`, `url` and `mutation` to the capture `meta` list. Verify: `python3 -c "import json;s=json.load(open('schema/capture.schema.json'));print(sorted(s['\$defs']['meta']['properties']))"` lists no field the spec leaves out.
- [ ] 3.2 `specs/SPEC-ci-action.md` (audit `:126`, `:175`, `:194`, `:65`):
  - "Merge job" step 1: the download pattern is `<artifact-prefix>-*-latest` (`report.yml`), not `omnisnap-*`;
  - "Code style": the list of pinned actions also has `actions/cache@v6` (with `cache/restore` and `cache/save`) and `golangci/golangci-lint-action@v9`, and "across seven workflows" becomes the real count (11 at `44d8299`);
  - success criterion 1 and the Linux bullet of "Prepare engines" (audit `:94`): Linux captures with the image's Chrome, Chromium, Edge and Firefox (and WebKitGTK when set up), macOS with Chrome, Edge, Firefox and Safari, and Windows with Chrome, Edge and Firefox (`ci.yml`'s expected lists, `action/action.yml`'s comment, self-test run 46197780696);
  - the source under the `job.workflow_repository` quote: link `https://docs.github.com/en/actions/learn-github-actions/contexts#job-context`, and quote the sentence word for word as the page reads on the day of the edit ("This example reusable workflow uses …"), with that date.

  Leave the objective (`:7`), the Safari smoke line (`:184`) and the decision log (`:202`) to `align-specs-with-code` and `release-v0-3-0` 5.2. Verify: `grep -n pattern .github/workflows/report.yml` matches step 1; `ls .github/workflows | wc -l` matches the count; `grep -rhoE 'uses: [^ ]+' .github/workflows action | sort -u` lists no third-party or `actions/*` action the list leaves out; the quoted sentence is found on the linked page (`curl -s <url> | grep -c 'This example reusable workflow uses'` is at least 1).

## 4. Check and hand off

- [ ] 4.1 Re-check every spec's "Project structure" against the tree, the lists this change did not edit included: SPEC-cli, SPEC-discovery, SPEC-install, SPEC-branded, SPEC-bundle-schema, SPEC-triage, SPEC-wrappers, SPEC-ci-action and SPEC-website (design decision 3). Fix a path that does not exist and add a non-test source file that is missing, unless another v0.3.0-rc.1 change still has that spec open. In that case note it on that change's task instead. Verify: for each spec, every path in its "Project structure" exists (`ls -d`), and the result per spec ("matches" or what was fixed) is recorded in this task's line.
- [ ] 4.2 Hand off to `release-v0-3-0`: record in its `v0.3.0-rc.1` candidate task that `polish-specs` is merged into `dev`, with the commit. This change tags nothing. Verify: `openspec validate polish-specs --strict` and `go test ./test/internals/` pass, and the `release-v0-3-0` task names this change.

## Workflow follow-up

- Archive this change after `v0.3.0-rc.1` is tagged. It has no delta specs, so archiving copies nothing into `openspec/specs/`.
- If the owner picks a way to keep project-structure lists from drifting (design: Open Questions), it becomes a backlog item, not a task here.
