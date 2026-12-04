# Tasks

Apply after every other v0.3.0-rc.1 change has merged into `dev` (design decision 1). Each task first re-reads the code it cites. If an v0.3.0-rc.1 change already fixed the sentence, the task records "already fixed by `<change>`" and edits nothing. The audit's line numbers are at `44d8299` and only help find the text. After every task, `go test ./test/internals/` passes, and every new repository link is `blob/main` or `tree/main`, with no line anchor, to a path that exists.

## 1. Today's drift on the pages the audit flagged

- [x] 1.1 `CLI-and-Orchestration.md`:
  - the flag list gains `--max-browsers` (`options.go`);
  - the `comment` row gains `[--limit N]` (`comment.go`, default 65000; the `root.go` usage line is B24's);
  - step 3: "With `--max-browsers` engines or fewer there is one group";
  - "How a job runs": `Main`'s context is cancelled by SIGINT, SIGTERM and SIGHUP on Unix (`signals_unix.go`) and by Ctrl-C on Windows (`signals_windows.go`);
  - step 5: "The `Outcome` callback prints …";
  - Tests: add `groups_test.go` (the engine groups under `--max-browsers`);
  - the exit-code table's row 2: no usable baseline, as SPEC-cli says after `align-specs-with-code` (design decision 5).

  Verify: `grep -n 'max-browsers\|"limit"\|os.Interrupt\|SIGHUP' internal/cli/options.go internal/cli/comment.go internal/cli/signals_*.go` backs each sentence, `ls internal/cli/groups_test.go` exists, and `go test ./internal/cli/ -run SingleFamilyHint` passes (exit 0 for one family).
  - Note 2026-12-02: three items were already fixed by other rc.1 changes. The flag list names `--max-browsers` (it also gained `--host-id`, `--config` and `--no-config` from `settle-public-surface-questions`). The `comment` row has `[--limit N]` (`fix-audit-code-bugs`, `comment.go:68`). Exit row 2 says "no usable baseline", with the single-family hint (`align-specs-with-code`). Fixed here:
    - step 3 says "With `--max-browsers` engines or fewer";
    - `Main`'s context names the signals per OS (SIGINT, SIGTERM, SIGHUP in `signals_unix.go:13`; `os.Interrupt` only in `signals_windows.go:23`);
    - step 5 says "The `Outcome` callback prints";
    - Tests gains a `groups_test.go` bullet for the twelve group tests (it was named only for `TestInterruptBetweenGroups`).

    `go test ./internal/cli/ -run SingleFamilyHint` and `go test ./test/internals/` pass.
- [x] 1.2 `Architecture.md`, "One job, end to end":
  - step 3: "Each browser is wrapped in a `restartable` ([`restart.go`](…/internal/cli/restart.go))";
  - step 2: the exit-2 rule, worded as in 1.1.

  Verify: `grep -n 'type restartable' internal/cli/restart.go` finds it.
  - Note 2026-12-02: fixed. Step 3 says "Each browser is wrapped in a `restartable` ([`restart.go`](…))", without the doubled "each", and the link moved from `run.go` (`type restartable struct` is at `restart.go:15`). Step 2's exit-2 rule is worded as in 1.1: no usable baseline, and a single family exits 0 with a hint. `go test ./test/internals/` passes.
- [x] 1.3 `Process-Management.md`:
  - delete the "No cap on live browsers" bullet from "Where the code differs from the spec", since the cap exists (`defaultMaxBrowsers` in `options.go`, the groups in `run.go`) and matches SPEC-process;
  - add a bullet that the real-browser launch and cleanup tests (`TestBlinkLaunchCloseCycles`, `TestWebKitCyclesLeaveNoProcesses`, the group kill) run in CI only on Windows, while SPEC-process names Linux, Windows and macOS;
  - in the WPE row, name the `OMNISNAP_WPE_DRIVER` and `OMNISNAP_WPE_BROWSER` overrides (`FindWPE` in `wpe.go`).

  Verify: `grep -n 'internal/process' .github/workflows/ci.yml` shows only the Windows step and the Linux `-run OOM` step, and `grep -n OMNISNAP_WPE internal/process/wpe.go` backs the row.
  - Note 2026-12-02: fixed in three places.
    - "Where the code differs from the spec": the "No cap on live browsers" bullet is gone. The cap is `defaultMaxBrowsers` in `options.go:52`, with the groups in `run.go`.
    - A new bullet there says the real-browser process tests run in CI only on Windows. `ci.yml:185` runs `./internal/process/...` only in "Process cleanup (Job Objects)", and `:196` runs only `-run OOM` on Linux, while SPEC-process `:73` and `:86` name Linux, Windows and macOS.
    - The WPE row names `OMNISNAP_WPE_DRIVER` and `OMNISNAP_WPE_BROWSER` and links `FindWPE` (`wpe.go:100-101`).

    `go test ./test/internals/` passes.
- [x] 1.4 `Capture-Pipeline.md`:
  - Tests: the six unit tests link `capture_test.go`, with `fake_test.go` as the fake session they use;
  - Tests: both `TestLaneWallTime` and `TestPlantedDiskBudget` run only with `OMNISNAP_COST=1`;
  - Source files: `policy.go` writes `failed.json`, not `failure.json`.

  Leave the Resume paragraph's `--retry-failed` sentence to B22 (`fix-audit-code-bugs`). Only check it in 4.1. Verify: `grep -n 'func TestCaptureOnePage\|func TestRetryReplacesPreviousAttempt' internal/capture/capture_test.go` finds them, `grep -n OMNISNAP_COST internal/capture/cost_browsers_test.go` shows both skips, and `grep -n failed.json internal/capture/policy.go` matches.
  - Note 2026-12-02: fixed.
    - Tests: the unit-test bullet links `capture_test.go` (`TestCaptureOnePage` at :42, `TestRetryReplacesPreviousAttempt` at :196), with `fake_test.go` named as the fake session.
    - Tests: both cost tests now say they run only with `OMNISNAP_COST=1` (`cost_browsers_test.go:128` and `:191`), and the bullet links that file.
    - Source files: `policy.go` writes `failed.json` (`policy.go:79`, `:106`).

    The Resume paragraph was left to B22, as the task says. `go test ./test/internals/` passes.
- [x] 1.5 `Testing-and-CI.md`:
  - the `ci.yml` row's test job gains "website build tests (`python3 -m unittest discover tools/site`, Linux)";
  - the conformance cell says which step runs where. On all three OSes: discovery and driver conformance. On Linux: the viewer in Chrome and the out-of-memory score. On Windows: process cleanup with Job Objects and `TerminateProcess`, the install fixtures and each extractor alone, and branded blocking. On macOS: enabling Safari;
  - the `release.yml` row: the `e2e-action` and `e2e-report` self-tests run after the release, and npm and PyPI (`packages`) wait for both;
  - the environment switches: the full list, split as design decision 4 says (the 13 that tests read, and the product switches that tests set);
  - Fixtures: a `testdata/progress` row (`three-engines-planted.ndjson`, read by `TestProgressStreamWithinTheCap`).

  Verify: `grep -n "if: runner.os\|unittest" .github/workflows/ci.yml` matches the cell, `grep -n 'needs:' .github/workflows/release.yml` shows `packages` needing both self-tests, `grep -rhoE 'Getenv\("[A-Z_]+"\)' --include='*_test.go' . | sort -u` lists no switch the page leaves out, and `ls testdata/progress` matches.
  - Note 2026-12-02: fixed.
    - `ci.yml` row: the test job names the website build tests on Linux (`ci.yml:49-53`) and marks the planted-fixture check Linux-only too (`:47`). The conformance cell is split by OS from the `if: runner.os` lines (`:113-212`): all three OSes run discovery and conformance; Linux runs the viewer and OOM; Windows runs Job Objects with `TerminateProcess`, the install fixtures and branded; macOS enables Safari.
    - `release.yml` row: it names both self-tests and says `packages` waits for them (`release.yml:204`, `needs: [release, e2e-action, e2e-report]`), while the deploy does not.
    - Switches: the sentence became two lists. Tests read 13 (`CI`, `OMNISNAP_EXPECT_BROWSERS`, `_EXPECT_ENGINES`, `_COST`, `_GOLDEN_WEBKIT`, `_WEBKIT_CONFORMANCE`, `_WEBKIT_VIEWPORT`, `_CHROME`, `_FIREFOX`, `_WEBKIT_DRIVER`, `_WEBKIT_BROWSER`, `_SAFARIDRIVER`, `WEBKIT_HEADLESS`), which is the `grep -rhoE Getenv` list, each with the file that reads it. The product reads `OMNISNAP_NO_SANDBOX`, `OMNISNAP_WEBKIT`, `OMNISNAP_WPE_*` and `WEBKIT_HEADLESS`, and `OMNISNAP_BINARY` (wrappers, set by the packages job).
    - Fixtures: a `testdata/progress` row (`three-engines-planted.ndjson`, `TestProgressStreamWithinTheCap`).

    `go test ./test/internals/` passes.
- [x] 1.6 `Repository-Layout.md`:
  - the `assets/` row: `model/` holds `gbdt.json` (the model the binary evaluates), `gbdt.txt` (embedded, kept for provenance, never read), `gbdt-meta.json` and `fingerprints.json`, plus `kb/` if `align-specs-with-code` added it;
  - the `docs/` row gains `release-notes/` (the hand-written notes `release.yml` puts ahead of GitHub's generated ones; see Release process);
  - the `tasks/` row: `plan.md` and `todo.md` are "the original plan, written as v1, and its closed task record; its M2 shipped as 0.3.0" (the audit's `AGENTS.md:30` finding; `release-v0-3-0` 5.2 rewords `AGENTS.md` and the capability map);
  - the `test/` row: the missing comma before `wrappers/`.

  Verify: `grep -n 'gbdt' assets/model/embed.go internal/triage/model.go` backs the `assets/` row, `ls docs/release-notes` lists the notes, and `go test ./test/internals/` passes.
  - Note 2026-12-02: fixed.
    - `assets/` row: `model/` now names `gbdt.json` (evaluated: `model.go:145`, `embed.go:10`), `gbdt.txt` (embedded for provenance, never read: `embed.go:2`, `:32`), `gbdt-meta.json` (`embed.go:16`) and `fingerprints.json`. `kb/` was already in the row.
    - `docs/` row: it gains `release-notes/` (`release.yml:111-112`), linking Release process.
    - `tasks/` row: `plan.md` and `todo.md` are the original plan written as v1 and its closed task record, and the plan's M2 ships as the 0.3.0 stable. "Ships" rather than "shipped", because the stable is not tagged yet.
    - `test/` row: the comma before `wrappers/` is added.

    `ls docs/release-notes` lists four notes. `go test ./test/internals/` passes.
- [x] 1.7 `Discovery.md`: the WPE source and "Choosing a WebKit" name `OMNISNAP_WPE_DRIVER` and `OMNISNAP_WPE_BROWSER`, which replace the known paths (`wpeSource` in `linux.go`), next to `OMNISNAP_WEBKIT`. If `align-specs-with-code` added the `webkit` alias, check that this page says how the alias resolves. Verify: `grep -n 'OMNISNAP_WPE' internal/discovery/linux.go` backs both names.
  - Note 2026-12-02: fixed.
    - The WPE source in the Linux row now names WPEWebDriver and MiniBrowser at the known paths, or `OMNISNAP_WPE_DRIVER` and `OMNISNAP_WPE_BROWSER` instead (`linux.go:254`, `:266`).
    - "Choosing a WebKit" says each override replaces the search for its file (`wpeSource`), and that the launch reads the same two (`FindWPE`, `wpe.go:100-101`).
    - The `webkit` alias (align-specs-with-code Decision 5, `run.go:404`): the Out line now says what it resolves to (`safari`; `webkitgtk` then `wpe`; none on Windows, from `webkitIDs`) and still links CLI and orchestration, which describes `resolveWebKit`.

    `go test ./test/internals/` passes.
- [x] 1.8 `GitHub-Action.md`:
  - step 5: the composite action's `allow-small-pages` input (default `false`; `e2e-action.yml` sets it; `report.yml` has no such input) and its `bundle` output;
  - step 2: the Ubuntu image also ships Chromium and Edge, so a slow mirror loses WebKitGTK only (README's `:314` finding, here for the wiki).

  Verify: `grep -n 'allow-small-pages\|^outputs\|bundle:' action/action.yml` and `grep -n allow-small-pages .github/workflows/e2e-action.yml .github/workflows/report.yml` back the sentences.
  - Note 2026-12-02: fixed.
    - Step 5 names the `allow-small-pages` input (`action.yml:45-47`, default `false`, added at `:236` with no `--help` check). `e2e-action.yml:86` sets it, and `report.yml` has no such input. It also names the `bundle` output (`action.yml:52-55`, written at `:241`).
    - Step 2: the image ships Chrome, Edge and Firefox, so a slow mirror loses WebKitGTK only. Chromium is not named. The repository backs only the three that `ci.yml:157` expects on Ubuntu (`OMNISNAP_EXPECT_BROWSERS` = `chrome,edge,firefox`).

    `go test ./test/internals/` passes.
- [x] 1.9 `Home.md`, "How this wiki is kept": the pages without a Source files list are Home, Glossary, `_Sidebar` and `_Footer`, as `exempt` in `test/internals/internals_test.go` says. Verify: the page names the same four as `exempt`.
  - Note 2026-12-02: fixed. "How this wiki is kept" names the four pages without a Source files list: Home, Glossary, `_Sidebar` and `_Footer`. These match `exempt` at `internals_test.go:37`, and the page links that file.
- [x] 1.10 `Ground-Truth-and-the-Model.md`, "Why the model only ranks": one sentence under the table says that `gbdt-meta.json`'s `cv.trees_at_rules_recall` (686 false alarms, 1.50 per clean page) is the superseded one-global-threshold number, and that the table's row is the per-slice re-measure from `docs/status-2026-11-19.md`. Verify: `python3 -c "import json;print(json.load(open('assets/model/gbdt-meta.json'))['cv']['trees_at_rules_recall'])"` prints the numbers the sentence quotes.
  - Note 2026-12-02: fixed. Under the table, one sentence says `cv.trees_at_rules_recall` is the superseded one-global-threshold number. The script prints `fp` 686 and `reports_per_clean_page` 1.501. The sentence also says the table's row (1022/4644, 2.20) is the per-slice re-measure from `docs/status-2026-11-19.md` (`:388`, `:400-405`). The sentence says "natural causes reported" to match the table's column, where the task wrote "false alarms".

## 2. The areas the audit did not cover

Each task lists every claim in the named section, compares it with the code or run, records "matches" or what it fixed in its own line, and fixes the page (design decision 2). A code bug goes to the backlog (decision 3).

- [x] 2.1 `Process-Management.md`, "Per family": check each row against the code.
  - Blink against `blink.go`: every flag, and `OMNISNAP_NO_SANDBOX`.
  - Gecko against `prefs.go` and `gecko.go`: each `user.js` pref, and the Snap profile path.
  - WebKitGTK against `webkit.go`: the environment (`GSK_RENDERER`, `WEBKIT_DISABLE_DMABUF_RENDERER`, `GDK_DEBUG`, `GDK_BACKEND`, `WAYLAND_DISPLAY`), the Weston arguments, `WEBKIT_HEADLESS`, and the font arguments.
  - WPE against `wpe.go`: `--headless`, `--size`, and the config file.
  - Safari against `safari_darwin.go`.

  Verify: `go test ./internal/process/ -run 'BlinkArgsMatchTheSpec|GeckoPrefsGolden|WebKitFontArgs|GDKDebugNoPortals'` passes, and each row's result is recorded here.
  - Note 2026-12-02: checked row by row; the four named tests pass.
    - Blink: matches. All nine flags are in order (`blink.go:26-37`), and `OMNISNAP_NO_SANDBOX` adds `--no-sandbox --disable-dev-shm-usage` (`:44-45`); the product never sets it (`:39-43`).
    - Gecko: the prefs and the Snap path match (`prefs.go:23-43`, `gecko.go:97-119`). Fixed: the row now names `--no-remote` and `--profile <temp>` (`gecko.go:17-22`).
    - WebKitGTK: the port, the font arguments and the visible fallback match. Fixed: the GPU and portal variables are set only on the Weston display (`webkit.go:158-178`), together with `WAYLAND_DISPLAY`, `XDG_RUNTIME_DIR`, `GDK_BACKEND=wayland` and an emptied `DISPLAY`. `no-portals` is added to the inherited `GDK_DEBUG` (`gdkDebugNoPortals`). The row now gives Weston's arguments (`:65-66`) and says `OMNISNAP_NO_SANDBOX` sets `WEBKIT_DISABLE_SANDBOX_THIS_IS_DANGEROUS=1` (`:155-157`, `wpe.go:47-49`).
    - WPE: the config file and the missing compositor match. Fixed: the launch is `--automation --headless --size=1280x800`, since `StartWebKit` never passes a size (`webkit.go:138-139`, `wpe.go:36-39`, `:55`), and the session then sets the viewport (`classic/session.go:181`). The driver gets `WEBKIT_DISABLE_DMABUF_RENDERER=1` (`wpe.go:46`).
    - Safari: matches (`safari_darwin.go:11`, `:34-38`).

    No code bug found. `NoFontParity` is set only inside `internal/process`, so "always on in the product" holds.
- [x] 2.2 `Drivers.md`: compare the capability table and the "reported honestly" list with `Capabilities()` in `internal/drivers/cdp/session.go`, `bidi/session.go` and `classic/session.go`, field by field (and per browser where `classic` differs between WebKitGTK, WPE and Safari). Check its "Nothing found" against SPEC-drivers' per-protocol table too. Verify: every field of `drivers.Capabilities` (`driver.go`) appears in the table with each session's value, and the result is recorded here.
  - Note 2026-12-02: checked field by field.
    - All four `Capabilities` fields (`driver.go:67-75`) are in the table.
    - CDP is all true (`cdp/session.go:239`): matches.
    - Classic is all false and the same for WebKitGTK, WPE and Safari (`classic/session.go:149-151`): matches.
    - BiDi `Preload` and `NavigationErrors` are true (`bidi/session.go:194`): matches.
    - Fixed, BiDi `NetworkIdle`: it is false only when the one `session.subscribe` at session start fails (`bidi/session.go:83-91`).
    - Fixed, BiDi `FullPageScreenshot`: it is `!s.stitch`, so it reads true until a document-origin capture is refused, then false while the session stitches (`bidi/screenshot.go:20-34`, ESR note `:16`).
    - Fixed, Classic `NavigationErrors`: the cell says it holds for all three browsers, and that a driver error still comes back as `ErrNavigation` (`classic/session.go:79-84`).
    - "Nothing found" holds against SPEC-drivers' per-protocol table (`SPEC-drivers.md:36-46`). The BiDi stitching fallback is at `:91` and Classic `NavigationErrors: false` at `:73`.

    No code bug found. `go test ./test/internals/` passes.
- [x] 2.3 `Install.md`:
  - the measured sizes ("82 MB download, 310 MB unpacked (3.78x)" on 153.8.0esr) against `TestInstallESRFromMozilla`'s log line in the newest green "Install (network)" run on Linux. Update the numbers, the version and the run ID if they moved;
  - the Windows chain (`find7z`'s start-header checks, `carve7z`, `extract7z`'s order: `%SystemRoot%\System32\tar.exe` by full path, then `7z` on `PATH`, then `%ProgramFiles%\7-Zip\7z.exe`, with the temp dir emptied between attempts, and the error text) against `sfx.go`;
  - the `diskFactor` values against `install.go`. `harden-install` may change these.

  Verify: `gh run list --workflow install.yml --limit 5` and that run's log (`gh run view <id> --log | grep -i unpacked`) give the numbers, and the run ID is recorded here.
  - Note 2026-12-02: checked against run 46888053284, the newest green "Install (network)" run (head 2adff95).
    - Sizes: matches. Linux job 143484337000 installed 153.8.0esr and logged `download 82 MB, unpacked 310 MB: 3.78x` (`network_test.go:54`). The page now also gives Windows' `86 MB, 341 MB, 3.96x` from the same run, and cites the run.
    - Windows chain: the order matches (tar.exe by full path, then 7-Zip; `unpack_windows.go:32-50`), and so do `core/firefox.exe` (`sfx.go:147`), `carve7z` (`:91-117`) and the error text (`:157`). Fixed:
      - `find7z` has a fourth check, a next header that is not empty (`sfx.go:36-41`).
      - 7-Zip is looked for as `7z`, `7zz` or `7za` on PATH, then under `%ProgramFiles%` or `%ProgramW6432%` (`sevenZipPath`, `:195-209`).
      - The temp dir is emptied of all but the archive before each attempt and after the last failed one (`clearExcept`, `:139`, `:153`).
    - `diskFactor`: 6 on Windows and 5 elsewhere match (`install.go:178-183`), and so does `nearestExisting` (`:192-203`). Fixed: the check is skipped when `HEAD` gives no size or `freeDisk` fails (`install.go:104-114`). Before, the page said it was skipped only when no parent could be measured.

    No code bug found. `go test ./test/internals/` passes.
- [x] 2.4 `Merge-and-PR-Comment.md`:
  - "Deterministic" (sort keys, `generated` from the newest input) against `Merge` in `merge.go`;
  - the file-copy layout (`<host>/<page>/…` and what `Apply` copies or links) against `Apply`;
  - the refusal rules ("Same job", schema majors, host-id collisions and the `--rename-hosts` suffixes).

  Verify: `go test ./internal/merge/` passes, and every rule the page states is matched to a line of `merge.go`, recorded here.
  - Note 2026-12-02: checked; `go test ./internal/merge/` passes.
    - Deterministic: the sort by slug, URL, host and engine (`merge.go:156-168`), hosts by id (`:169`) and `generated` from the newest input (`:300-309`) match. Fixed: "the same inputs give a byte-identical summary" holds only in the same order. Schema, tool and job, with its engines and output, come from `bundles[0]` (`:93-98`), and the comparison leaves engines and output out (`:231-232`). This is a code bug, recorded as backlog **B32**.
    - Files: match. Copies go to `<out>/<hostID>/<slug>/` (`:134-148`), and `Apply` hard-links, falling back to a copy (`:187-192`). The paths are rewritten (`:119-125`).
    - Refusals: the schema major (`:71-73`), the host collision (`:81-83`), `<os>-<arch>` (`:273-289`) and the merged job with no `hostId` (`:99`) match. Fixed: the error does not name a field, because `sameJob` always returns `"job"` (`:222-227`). The page now gives the `--rename-hosts` suffixes (`:86`). A renamed id is never recorded, so `a`, `a`, `a-2` gives two `a-2` hosts; this is backlog **B33**.
    - Also fixed, in the PR comment: the page table follows the summary's page order, which is sorted in a merged bundle (`comment.go:313-315`, `merge.go:326`).
- [x] 2.5 `Viewer.md`, "How it works":
  - synced proportional scrolling and the "programmatic scroll marks its pane" guard;
  - the numbered boxes and cause click;
  - the host selector and its `localStorage` key;
  - the theme toggle;
  - the keys;
  - the `h` helper's `null` handling;
  - `textContent` only, and `http(s)`-only links.

  Check each against `internal/viewer/app.js` and `viewer.go`. Verify: each behaviour is matched to a function in `app.js` (`grep -n` recorded here), and `go test ./internal/viewer/` passes.
  - Note 2026-12-02: checked against `app.js` and `viewer.go`; `go test ./internal/viewer/` passes.
    - Matches:
      - the data island (`viewer.go:30-42`);
      - synced scrolling with the `ignore` guard (`syncPanes`, `app.js:88`);
      - the cause click (`activateCause`, `:233`);
      - `h` skipping `null` (`:10-18`);
      - `http(s)`-only links (`link`, `:28`);
      - `viewportText`;
      - Report first and Info in a `<details>`;
      - the shading, warnings and audit.
    - Fixed:
      - Boxes are not numbered, and other instances get none (`renderBox`, `:186`).
      - The evidence is chips with no verified fix or noise floor (`renderEvidence`, `:155-163`; `summary.go:201-208`).
      - ×count is an "N instances" list of up to 50 (`:271-273`).
      - The table always has a host column (`:70`, `:82`).
      - The host key is `omnisnap-host-filter` (`:54`), and it is not applied under a `#rN` hash.
      - Theme: the stored choice or the system theme at load, key `omnisnap-theme` (`:33`, `:48`).
      - Keys: `j`/`k`/Home/End over the visible results, and Enter or Space on a cause or its box (`:200`, `:275`, `:425-438`).
      - Strings go in as text nodes (`createTextNode`, `:18`), not `textContent`.
    - Backlog: **B36** for the keyboard handler, which acts with a `<select>` or pane focused and with modifiers. **B37** for the gap with SPEC-viewer `:15-16`: numbered boxes, boxes for other instances, the verified fix and the noise floor.
- [x] 2.6 `Website.md`, "The hero and the screenshot":
  - the selector, `boxes` (206×162.8 and 206×138), `dh` −24.8, `dln` −1, the 23.25 px line height, and `consensus: engine-odd`, against `linux-amd64/corrosion-vst.org/findings.json` in release run 46175620749's `omnisnap-merged` artifact (`gh run download 46175620749 -n omnisnap-merged`), or the newest release run if that one has expired (design: Risks);
  - the docs-rendering steps against `tools/site/build.py`, by function, not only by name.

  Verify: the numbers on the page equal the artifact's fields, the run ID used is recorded here, and `python3 -m unittest discover tools/site` passes.
  - Note 2026-12-02: checked against release run 46175620749 (v0.2.0-rc.4), whose `omnisnap-merged` artifact has not expired. `python3 -m unittest discover tools/site` passes (45 tests).
    - Hero: these match `linux-amd64/corrosion-vst.org/findings.json`, so the hero SVG needs no change: the selector, `boxes` `[129, 834.4, 206, 162.8]` and `[129, 718, 206, 138]`, `dh` −24.8, `dln` −1, `consensus: engine-odd`, and `#r4`. Fixed: the line counts and the line height are not in `findings.json`. The page now says they are the paragraph's `ln` 7 and `lh` 23.25 in `chrome-a.json`, and `ln` 6 and `lh` 23.25 in `webkitgtk-a.json`. 138 / 23.25 is 5.94, so they are not the height divided by the line height either.
    - Docs rendering, checked by function in `build.py`: `build`'s order (`:550-570`), `rewrite_links`, `fix_anchors`, `focusable`, `toc_html`, `guide_nav` and `_safe` match. Fixed:
      - `github_renderer` fails on an HTTP or network error (`:185-205`), not on "any response other than 200".
      - `article` keeps the inside of GitHub's `<article>`, and `build_docs` wraps it in its own (`:211`, `:364`).
      - `toc` takes the heading's own id first (`:294`).
      - The narrow-screen `<details>` is written open and closed by `site.js` (`build.py:362`, `site.js:107-108`).

    No code bug found.
- [x] 2.7 `Glossary.md` and `Triage.md`:
  - the Glossary's probe definitions (`lh` whole-pixel line heights, `font` one monospace font with fixed advances and no ligatures, `controls` `appearance: none` with fixed padding and border, `all`) against `assets/inject/probes.js`;
  - Triage's consequence thresholds (`clipped` within one viewport, 2000 px on y; `structural` at `max(8 px, 10%)`, non-inline) and the order the mechanism tries probes in, against `consequences.go` and `evidence/mechanism.go`.

  Verify: `grep -n 'reach = 2000\|math.Max(8, 0.1' internal/triage/consequences.go` and the `probes.js` rules match the text, recorded here.
  - Note 2026-12-02: checked against `probes.js`, `consequences.go`, `kbrules.go`, `tier.go` and `mechanism.go`.
    - Glossary, Probe: the four probes match. The row now gives the rules in full (`probes.js:14`, `:16`, `:41-44`). `lh` is rounded with `normal` counted as 1.2 × the font size. `font` sets zero letter and word spacing and leaves SVG alone. `controls` sets `font: inherit`, 2px 4px padding, a 1 px border, radius 0 and `border-box`.
    - Mechanism order: `lh`, `font`, `controls`, then `all`, then `layout` (`mechanism.go:17`, `:115-140`). Matches.
    - Fixed in Triage:
      - `clipped` uses the wider engine's viewport on x (`consequences.go:94-101`; `reach = 2000` at `:97`).
      - `protrusion` is the right edge past the viewport + 1 px (`:127-132`).
      - `structural` uses `math.Max(8, 0.1*size)` (`:162`), of the width for x and width and of the height for y and height. The element's own check has no inline guard (`:164`); only a `children-moved` parent's children skip inline elements (`:170`).
      - The weight is 1 for both demotions (`tier.go:133-135`).
      - K1 has no same-text check, and its band is 0.05–1 px (`kbrules.go:57-81`, `assets/kb/K1.json:8`).
      - K8 matches any native control whose size differs (`kbrules.go:125-133`).
    - Backlog: **B34**, because `structural` has no inline guard while SPEC-triage `:37` says non-inline. **B35**, because K8 has no explicit-size check while SPEC-triage `:31` says "no explicit size". K1's "same text" was the page's alone (SPEC-triage `:27` does not say it), so it is not a bug.

    `go test ./test/internals/` passes.

## 3. Pages v0.3.0-rc.1 rewrote

- [x] 3.1 For each page an v0.3.0-rc.1 code change touched under rule 7, check that the change's own update happened. Run `git diff 44d8299 -- docs/internals/` against `git diff --stat 44d8299 -- internal/ cmd/ tools/ assets/ action/ .github/workflows/ packages/`, and run `grep -rl '<path>' docs/internals/` for every code path in the second list. That covers B22's resume sentence and B25's `--stage` sentence (`Capture-Pipeline`, `Release-Process`), B23's deploy rule (`Release-Process`, `Website`), and the moved bullets in `Appearance-Diff`, `Branded-Browsers` and `Triage`. A page that names changed code and was not updated is fixed here, and its change is named in this task's line. Verify: every code path in the diff maps to a page that was updated or recorded as still true, and the list is recorded here.
  - Note 2026-12-02: checked on the working tree (HEAD `d81f588` plus this change's edits).
    - `git diff --name-only 44d8299` gives 99 non-test code files under `internal/ cmd/ tools/ assets/ action/ .github/workflows/ packages/`. The script and the list are in the session scratchpad (`map31.txt`).
    - Every page that names one of them by path was updated since `44d8299` (25 pages). No page names changed code without having been updated.
    - Eight files are named by no page by path: `assets/kb/K{1,2,4,5,8}.json`, `packages/npm/omnisnap/{README.md,package.json}` and `packages/pypi/README.md`. Their directories are named: `assets/kb/` by Triage, Repository-Layout and Extending-Omnisnap, and the packages by Wrappers. The KB files are new, from align-specs-with-code (`0a2d67b`).
    - The named items hold:
      - B22's resume sentence in Capture-Pipeline matches `Failed` and `Plan.done` (fix-audit-code-bugs 2.1-2.4).
      - B25's `--stage` list is in Release-Process `:13-16`.
      - B23's deploy rule is in Release-Process `:51` and Website `:112`, matching `release.yml:133-166` (the `site` output). fix-audit-code-bugs 3.2 stays open only for its check on the tag.
      - The moved bullets in Appearance-Diff and Branded-Browsers still hold. Appearance-Diff's DSSIM bullet matches SPEC-appearance-diff `:25`.
    - Fixed here: "Where the code differs from the spec" was empty on Triage at HEAD. It now lists B34 and B35. Merge-and-PR-Comment said "Nothing found" and now lists B32 and B33 against SPEC-merge `:21`, `:43` and `:54`. Viewer gains B37.

    `go test ./test/internals/` passes.

## 4. Final check and hand-off

- [x] 4.1 Final pass against the v0.3.0-rc.1 code, right before the tag. Run `go test ./test/internals/`, and re-run tasks 1.1 to 1.10's Verify commands on the tree that will be tagged. Confirm that `wiki.yml` will publish the pages: the workflow triggers on `docs/internals/**` on `main`. Verify: the test passes, every Verify above still holds, and the commit checked is recorded here.
  - Note 2026-12-02 (not ticked): pre-check only, on the working tree over `d81f588`.
    - `go test ./test/internals/` passes.
    - Tasks 1.1-1.10's Verify commands were run as each task closed.
    - `openspec validate --all --strict` passes (18).
    - `wiki.yml` triggers on `docs/internals/**` for `main` (`:10-13`).

    Still open: the task is the pass on the tree that will be tagged. release-v0-3-0 3.10 (the version bump and the rc.1 notes) has not landed yet, so re-run this after that commit and record its hash.
  - Note 2026-12-02 (not ticked): second pre-check, on the working tree with release-v0-3-0 3.10's bump and notes (over `b43ecad`): `go test ./test/internals/` passes; 1.1-1.10's Verify commands re-run and all hold (the four switches with values, `OMNISNAP_COST=1` and the like, are on `Testing-and-CI.md`; `report.yml` still has no `allow-small-pages`; `gbdt-meta.json` still says 686 and 1.50); the Resume paragraph's `--retry-failed` sentence matches B22's fix; `Home.md` now calls `tasks/plan.md` the first plan (5.2). Record the commit hash once the owner commits.
  - Note 2026-12-02: final pass: the tree checked is `662162e` (the rc.1 bump, over `b43ecad`), merged into `main` as `d956dbe`, the commit to be tagged `v0.3.0-rc.1`. `go test ./test/internals/` passes, 1.1-1.10's Verify commands hold (previous note), and `wiki.yml` ran green on the merge (run 46935424090, job `publish`).
- [x] 4.2 Hand off to `release-v0-3-0`: record in its `v0.3.0-rc.1` candidate task that `update-wiki-from-code` is merged into `dev` and was the last v0.3.0-rc.1 change, with the commit. This change tags nothing. Verify: `openspec validate update-wiki-from-code --strict` passes, and the `release-v0-3-0` task names this change.
  - Note 2026-12-02 (not ticked): waiting. The change is not committed or merged into `dev` yet (AGENTS: the owner commits). `openspec validate update-wiki-from-code --strict` passes. Once the owner commits, record the hash in release-v0-3-0 3.10.
  - Note 2026-12-02: merged into `dev` in `b43ecad` and into `main` by PR #27 (`d956dbe`); it was the last v0.3.0-rc.1 change. release-v0-3-0 task 3.10 names this change and the commits. `openspec validate update-wiki-from-code --strict` passes.

## Workflow follow-up

- After `v0.3.0-rc.1` reaches `main`, check that `wiki.yml` ran green and the GitHub Wiki shows the new pages.
- Archive this change after the v0.3.0-rc.1 tag. It has no delta specs.
