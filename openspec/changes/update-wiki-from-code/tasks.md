# Tasks

Apply after every other v0.3.0-rc.1 change has merged into `dev` (design decision 1). Each task first re-reads the code it cites. If an v0.3.0-rc.1 change already fixed the sentence, the task records "already fixed by `<change>`" and edits nothing. The audit's line numbers are at `44d8299` and only help find the text. After every task, `go test ./test/internals/` passes, and every new repository link is `blob/main` or `tree/main`, with no line anchor, to a path that exists.

## 1. Today's drift on the pages the audit flagged

- [ ] 1.1 `CLI-and-Orchestration.md`:
  - the flag list gains `--max-browsers` (`options.go`);
  - the `comment` row gains `[--limit N]` (`comment.go`, default 65000; the `root.go` usage line is B24's);
  - step 3: "With `--max-browsers` engines or fewer there is one group";
  - "How a job runs": `Main`'s context is cancelled by SIGINT, SIGTERM and SIGHUP on Unix (`signals_unix.go`) and by Ctrl-C on Windows (`signals_windows.go`);
  - step 5: "The `Outcome` callback prints …";
  - Tests: add `groups_test.go` (the engine groups under `--max-browsers`);
  - the exit-code table's row 2: no usable baseline, as SPEC-cli says after `align-specs-with-code` (design decision 5).

  Verify: `grep -n 'max-browsers\|"limit"\|os.Interrupt\|SIGHUP' internal/cli/options.go internal/cli/comment.go internal/cli/signals_*.go` backs each sentence, `ls internal/cli/groups_test.go` exists, and `go test ./internal/cli/ -run SingleFamilyHint` passes (exit 0 for one family).
- [ ] 1.2 `Architecture.md`, "One job, end to end":
  - step 3: "Each browser is wrapped in a `restartable` ([`restart.go`](…/internal/cli/restart.go))";
  - step 2: the exit-2 rule, worded as in 1.1.

  Verify: `grep -n 'type restartable' internal/cli/restart.go` finds it.
- [ ] 1.3 `Process-Management.md`:
  - delete the "No cap on live browsers" bullet from "Where the code differs from the spec", since the cap exists (`defaultMaxBrowsers` in `options.go`, the groups in `run.go`) and matches SPEC-process;
  - add a bullet that the real-browser launch and cleanup tests (`TestBlinkLaunchCloseCycles`, `TestWebKitCyclesLeaveNoProcesses`, the group kill) run in CI only on Windows, while SPEC-process names Linux, Windows and macOS;
  - in the WPE row, name the `OMNISNAP_WPE_DRIVER` and `OMNISNAP_WPE_BROWSER` overrides (`FindWPE` in `wpe.go`).

  Verify: `grep -n 'internal/process' .github/workflows/ci.yml` shows only the Windows step and the Linux `-run OOM` step, and `grep -n OMNISNAP_WPE internal/process/wpe.go` backs the row.
- [ ] 1.4 `Capture-Pipeline.md`:
  - Tests: the six unit tests link `capture_test.go`, with `fake_test.go` as the fake session they use;
  - Tests: both `TestLaneWallTime` and `TestPlantedDiskBudget` run only with `OMNISNAP_COST=1`;
  - Source files: `policy.go` writes `failed.json`, not `failure.json`.

  Leave the Resume paragraph's `--retry-failed` sentence to B22 (`fix-audit-code-bugs`). Only check it in 4.1. Verify: `grep -n 'func TestCaptureOnePage\|func TestRetryReplacesPreviousAttempt' internal/capture/capture_test.go` finds them, `grep -n OMNISNAP_COST internal/capture/cost_browsers_test.go` shows both skips, and `grep -n failed.json internal/capture/policy.go` matches.
- [ ] 1.5 `Testing-and-CI.md`:
  - the `ci.yml` row's test job gains "website build tests (`python3 -m unittest discover tools/site`, Linux)";
  - the conformance cell says which step runs where. On all three OSes: discovery and driver conformance. On Linux: the viewer in Chrome and the out-of-memory score. On Windows: process cleanup with Job Objects and `TerminateProcess`, the install fixtures and each extractor alone, and branded blocking. On macOS: enabling Safari;
  - the `release.yml` row: the `e2e-action` and `e2e-report` self-tests run after the release, and npm and PyPI (`packages`) wait for both;
  - the environment switches: the full list, split as design decision 4 says (the 13 that tests read, and the product switches that tests set);
  - Fixtures: a `testdata/progress` row (`three-engines-planted.ndjson`, read by `TestProgressStreamWithinTheCap`).

  Verify: `grep -n "if: runner.os\|unittest" .github/workflows/ci.yml` matches the cell, `grep -n 'needs:' .github/workflows/release.yml` shows `packages` needing both self-tests, `grep -rhoE 'Getenv\("[A-Z_]+"\)' --include='*_test.go' . | sort -u` lists no switch the page leaves out, and `ls testdata/progress` matches.
- [ ] 1.6 `Repository-Layout.md`:
  - the `assets/` row: `model/` holds `gbdt.json` (the model the binary evaluates), `gbdt.txt` (embedded, kept for provenance, never read), `gbdt-meta.json` and `fingerprints.json`, plus `kb/` if `align-specs-with-code` added it;
  - the `docs/` row gains `release-notes/` (the hand-written notes `release.yml` puts ahead of GitHub's generated ones; see Release process);
  - the `tasks/` row: `plan.md` and `todo.md` are "the original plan, written as v1, and its closed task record; its M2 shipped as 0.3.0" (the audit's `AGENTS.md:30` finding; `release-v0-3-0` 5.2 rewords `AGENTS.md` and the capability map);
  - the `test/` row: the missing comma before `wrappers/`.

  Verify: `grep -n 'gbdt' assets/model/embed.go internal/triage/model.go` backs the `assets/` row, `ls docs/release-notes` lists the notes, and `go test ./test/internals/` passes.
- [ ] 1.7 `Discovery.md`: the WPE source and "Choosing a WebKit" name `OMNISNAP_WPE_DRIVER` and `OMNISNAP_WPE_BROWSER`, which replace the known paths (`wpeSource` in `linux.go`), next to `OMNISNAP_WEBKIT`. If `align-specs-with-code` added the `webkit` alias, check that this page says how the alias resolves. Verify: `grep -n 'OMNISNAP_WPE' internal/discovery/linux.go` backs both names.
- [ ] 1.8 `GitHub-Action.md`:
  - step 5: the composite action's `allow-small-pages` input (default `false`; `e2e-action.yml` sets it; `report.yml` has no such input) and its `bundle` output;
  - step 2: the Ubuntu image also ships Chromium and Edge, so a slow mirror loses WebKitGTK only (README's `:314` finding, here for the wiki).

  Verify: `grep -n 'allow-small-pages\|^outputs\|bundle:' action/action.yml` and `grep -n allow-small-pages .github/workflows/e2e-action.yml .github/workflows/report.yml` back the sentences.
- [ ] 1.9 `Home.md`, "How this wiki is kept": the pages without a Source files list are Home, Glossary, `_Sidebar` and `_Footer`, as `exempt` in `test/internals/internals_test.go` says. Verify: the page names the same four as `exempt`.
- [ ] 1.10 `Ground-Truth-and-the-Model.md`, "Why the model only ranks": one sentence under the table says that `gbdt-meta.json`'s `cv.trees_at_rules_recall` (686 false alarms, 1.50 per clean page) is the superseded one-global-threshold number, and that the table's row is the per-slice re-measure from `docs/status-2026-11-19.md`. Verify: `python3 -c "import json;print(json.load(open('assets/model/gbdt-meta.json'))['cv']['trees_at_rules_recall'])"` prints the numbers the sentence quotes.

## 2. The areas the audit did not cover

Each task lists every claim in the named section, compares it with the code or run, records "matches" or what it fixed in its own line, and fixes the page (design decision 2). A code bug goes to the backlog (decision 3).

- [ ] 2.1 `Process-Management.md`, "Per family": check each row against the code.
  - Blink against `blink.go`: every flag, and `OMNISNAP_NO_SANDBOX`.
  - Gecko against `prefs.go` and `gecko.go`: each `user.js` pref, and the Snap profile path.
  - WebKitGTK against `webkit.go`: the environment (`GSK_RENDERER`, `WEBKIT_DISABLE_DMABUF_RENDERER`, `GDK_DEBUG`, `GDK_BACKEND`, `WAYLAND_DISPLAY`), the Weston arguments, `WEBKIT_HEADLESS`, and the font arguments.
  - WPE against `wpe.go`: `--headless`, `--size`, and the config file.
  - Safari against `safari_darwin.go`.

  Verify: `go test ./internal/process/ -run 'BlinkArgsMatchTheSpec|GeckoPrefsGolden|WebKitFontArgs|GDKDebugNoPortals'` passes, and each row's result is recorded here.
- [ ] 2.2 `Drivers.md`: compare the capability table and the "reported honestly" list with `Capabilities()` in `internal/drivers/cdp/session.go`, `bidi/session.go` and `classic/session.go`, field by field (and per browser where `classic` differs between WebKitGTK, WPE and Safari). Check its "Nothing found" against SPEC-drivers' per-protocol table too. Verify: every field of `drivers.Capabilities` (`driver.go`) appears in the table with each session's value, and the result is recorded here.
- [ ] 2.3 `Install.md`:
  - the measured sizes ("82 MB download, 310 MB unpacked (3.78x)" on 153.8.0esr) against `TestInstallESRFromMozilla`'s log line in the newest green "Install (network)" run on Linux. Update the numbers, the version and the run ID if they moved;
  - the Windows chain (`find7z`'s start-header checks, `carve7z`, `extract7z`'s order: `%SystemRoot%\System32\tar.exe` by full path, then `7z` on `PATH`, then `%ProgramFiles%\7-Zip\7z.exe`, with the temp dir emptied between attempts, and the error text) against `sfx.go`;
  - the `diskFactor` values against `install.go`. `harden-install` may change these.

  Verify: `gh run list --workflow install.yml --limit 5` and that run's log (`gh run view <id> --log | grep -i unpacked`) give the numbers, and the run ID is recorded here.
- [ ] 2.4 `Merge-and-PR-Comment.md`:
  - "Deterministic" (sort keys, `generated` from the newest input) against `Merge` in `merge.go`;
  - the file-copy layout (`<host>/<page>/…` and what `Apply` copies or links) against `Apply`;
  - the refusal rules ("Same job", schema majors, host-id collisions and the `--rename-hosts` suffixes).

  Verify: `go test ./internal/merge/` passes, and every rule the page states is matched to a line of `merge.go`, recorded here.
- [ ] 2.5 `Viewer.md`, "How it works":
  - synced proportional scrolling and the "programmatic scroll marks its pane" guard;
  - the numbered boxes and cause click;
  - the host selector and its `localStorage` key;
  - the theme toggle;
  - the keys;
  - the `h` helper's `null` handling;
  - `textContent` only, and `http(s)`-only links.

  Check each against `internal/viewer/app.js` and `viewer.go`. Verify: each behaviour is matched to a function in `app.js` (`grep -n` recorded here), and `go test ./internal/viewer/` passes.
- [ ] 2.6 `Website.md`, "The hero and the screenshot":
  - the selector, `boxes` (206×162.8 and 206×138), `dh` −24.8, `dln` −1, the 23.25 px line height, and `consensus: engine-odd`, against `linux-amd64/corrosion-vst.org/findings.json` in release run 46175620749's `omnisnap-merged` artifact (`gh run download 46175620749 -n omnisnap-merged`), or the newest release run if that one has expired (design: Risks);
  - the docs-rendering steps against `tools/site/build.py`, by function, not only by name.

  Verify: the numbers on the page equal the artifact's fields, the run ID used is recorded here, and `python3 -m unittest discover tools/site` passes.
- [ ] 2.7 `Glossary.md` and `Triage.md`:
  - the Glossary's probe definitions (`lh` whole-pixel line heights, `font` one monospace font with fixed advances and no ligatures, `controls` `appearance: none` with fixed padding and border, `all`) against `assets/inject/probes.js`;
  - Triage's consequence thresholds (`clipped` within one viewport, 2000 px on y; `structural` at `max(8 px, 10%)`, non-inline) and the order the mechanism tries probes in, against `consequences.go` and `evidence/mechanism.go`.

  Verify: `grep -n 'reach = 2000\|math.Max(8, 0.1' internal/triage/consequences.go` and the `probes.js` rules match the text, recorded here.

## 3. Pages v0.3.0-rc.1 rewrote

- [ ] 3.1 For each page an v0.3.0-rc.1 code change touched under rule 7, check that the change's own update happened. Run `git diff 44d8299 -- docs/internals/` against `git diff --stat 44d8299 -- internal/ cmd/ tools/ assets/ action/ .github/workflows/ packages/`, and run `grep -rl '<path>' docs/internals/` for every code path in the second list. That covers B22's resume sentence and B25's `--stage` sentence (`Capture-Pipeline`, `Release-Process`), B23's deploy rule (`Release-Process`, `Website`), and the moved bullets in `Appearance-Diff`, `Branded-Browsers` and `Triage`. A page that names changed code and was not updated is fixed here, and its change is named in this task's line. Verify: every code path in the diff maps to a page that was updated or recorded as still true, and the list is recorded here.

## 4. Final check and hand-off

- [ ] 4.1 Final pass against the v0.3.0-rc.1 code, right before the tag. Run `go test ./test/internals/`, and re-run tasks 1.1 to 1.10's Verify commands on the tree that will be tagged. Confirm that `wiki.yml` will publish the pages: the workflow triggers on `docs/internals/**` on `main`. Verify: the test passes, every Verify above still holds, and the commit checked is recorded here.
- [ ] 4.2 Hand off to `release-v0-3-0`: record in its `v0.3.0-rc.1` candidate task that `update-wiki-from-code` is merged into `dev` and was the last v0.3.0-rc.1 change, with the commit. This change tags nothing. Verify: `openspec validate update-wiki-from-code --strict` passes, and the `release-v0-3-0` task names this change.

## Workflow follow-up

- After `v0.3.0-rc.1` reaches `main`, check that `wiki.yml` ran green and the GitHub Wiki shows the new pages.
- Archive this change after the v0.3.0-rc.1 tag. It has no delta specs.
