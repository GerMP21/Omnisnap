# Tasks

## 1. Before the candidate: release notes and the written promise

- [x] 1.1 In `.github/workflows/release.yml`, "Publish the release": when `docs/release-notes/$TAG.md` exists, the create path passes its content with `--notes` next to `--generate-notes`. The re-run path (`gh release upload --clobber`) does not touch the notes. Update the workflow's header comment. Verify: `actionlint .github/workflows/release.yml` reports nothing new, and the step's shell, run locally with `gh` replaced by `echo`, prints `--notes` only when the file exists.
  - Done 2026-11-26: `actionlint` clean. The step's shell, with `gh` stubbed to echo its arguments: `v0.2.0` with a notes file passes `--generate-notes --notes <file content as one argument>`; `v0.2.0-rc.1` with no file passes `--generate-notes --prerelease` and no `--notes`; a re-run calls only `gh release upload --clobber`.
  - Added in review, 2026-11-26 (owner's call: "next, after the stable"): the npm publish step tags a candidate `next` once the package has a stable version on npm, and `latest` before that, so rc.1 is still `latest` and no workflow logic changes between `v0.2.0-rc.1` and `v0.2.0` (the spec's "a stable release was first a candidate"). Checked with `npm` stubbed: rc.1 with only candidates on npm -> latest; `0.2.1-rc.1` after `0.2.0` -> next; `0.2.0` -> latest; a new package -> latest. The spec requirement, CONVENTIONS and Release-Process say the same.
  - Corrected in the release review, 2026-11-26 (ZANZIBAR-41): the stub run above had no `0.0.0`, but npm lists `omnisnap@0.0.0`, the deprecated name reservation, so the version-list check would have sent rc.1 to `next` on the main package and to `latest` on the five platform packages. The step now reads `npm view <pkg> dist-tags.latest`: a candidate is `latest` when that is empty (E404, a new package) or a candidate, `next` when it is a stable version; any other `npm view` failure stops the job. Checked with `npm` stubbed: latest=0.1.0-rc.7 -> latest, a new package -> latest, 0.2.0 -> latest, 0.2.1-rc.1 after 0.2.0 -> next; a 404 for real gives `latest`, an unreachable registry stops. The real `dist-tags.latest` is `0.1.0-rc.7` for all six packages today. `actionlint` clean.
- [x] 1.2 Add a "Versioning" section to `specs/CONVENTIONS.md` (design decision 4). It covers tag spellings per channel, a stable release as the default everywhere, candidates as prereleases, patches keeping the public surface (and listing what that surface is), minors carrying move notes, schema majors never being edited, tags never being moved, and stable releases cut from a candidate's code. Verify: each requirement in `openspec/changes/release-v0-3-0/specs/release-versioning/spec.md` has a counterpart sentence, and `go test ./test/internals/` passes.
  - Done 2026-11-26: `specs/CONVENTIONS.md` "Versioning" has one bullet per requirement (tags and spellings, stable as default, candidate as pre-release, patches keep the surface, minors say how to move, schema majors, tags never moved, stable from a candidate). `go test ./test/internals/` passes.
- [x] 1.3 Document the notes file in `docs/internals/Release-Process.md`: step 3 gets the `docs/release-notes/<tag>.md` rule, and step 1 says that a stable release is cut from a candidate's code (design decision 1). Verify: `go test ./test/internals/` passes, and `grep -rl 'release.yml' docs/internals/` lists no page that still describes notes as generated only.
  - Done 2026-11-26: Release-Process step 1 gives the stable spelling, points at CONVENTIONS "Versioning" and says a stable release is cut from a candidate's code (its PyPI candidate spelling is corrected to `X.Y.ZrcN`); step 3 has the notes-file rule and the re-run keeping the notes. `go test ./test/internals/` passes; of the pages naming `release.yml` (Release-Process, Testing-and-CI, Website), none describes the notes as generated only.
- [x] 1.4 In `tasks/backlog.md`: set B1's status to done (Task 90, 2026-11-25). Point B3 at this change, and rewrite its text from `v0.1.0` to `v0.2.0` with the owner's decision. B2, B4, B5 and B6 are pointed at their changes by those changes' own tasks. Retarget B7 to `0.3.0`. Verify: `grep -n 'v0\.1\.0' tasks/backlog.md` hits only history (the rc tags) and evidence.
  - Done 2026-11-26: B1 done (Task 90, 2026-11-25); B3 points at this change and is rewritten for `v0.2.0` through `v0.2.0-rc.1`, with B2, B4, B5 and B6 as the blocking list; B4's status names its change and `v0.2.0` (it said "Blocks `v0.1.0`"); B7 retargeted to `0.3.0` (its B2 row struck through as answered); B6's open question no longer says `0.1.x`. `grep -n 'v0\.1\.0' tasks/backlog.md` hits only the rc tags, their evidence, and B3's "not `v0.1.0`" decision.

## 2. Housekeeping (any time before `v0.2.0`)

- [x] 2.1 The owner removes the stale npm `next` dist-tag from the six packages with their own login (design decision 7 has the loop). Verify: for each package, `npm view <pkg> dist-tags` shows only `latest`.
  - Done by the owner; checked 2026-11-26: `npm view <pkg> dist-tags` is `{"latest":"0.1.0-rc.7"}` for `omnisnap` and the five `@omnisnap/*` platform packages, with no `next`.
- [x] 2.2 Confirm `add-developer-wiki` task 7.6 (the `wiki` workflow published from `main` after #12, with the run ID), tick it, and archive the change. Verify: `openspec list --json` no longer lists `add-developer-wiki`, and `openspec/changes/archive/` holds it.
  - Done 2026-11-25 (backlog B3): archived as `openspec/changes/archive/2026-11-25-add-developer-wiki`.
- [x] 2.3 Close `add-omnisnap-website`:
  - check 5.4 against `ci.yml` (do the site tests run?) and tick it, or do it;
  - check 1.2 and 6.1 against the rc.7 deploy run, and tick them with the run ID;
  - the owner does 1.1 (Workers Builds disconnected) and 6.2 (the demo reviewed);
  - archive the change.

  Verify: `openspec list --json` no longer lists `add-omnisnap-website`.
  - Done 2026-11-25 (backlog B3): archived as `openspec/changes/archive/2026-11-25-add-omnisnap-website`.

## 3. The candidates (`v0.2.0-rc.1` to `rc.5`, then `v0.3.0-rc.1`)

- [x] 3.1 Confirm the four changes are merged on `main`: `fix-windows-firefox-install`, `run-self-tests-on-release`, `fix-selector-sibling-index` and `cap-live-browsers`. Verify: each change's `tasks.md` has every box ticked except the ones that wait for this tag, and `main`'s CI is green.
  - Done 2026-11-26: all four are on `main` (PR #21, merge e52dd42). `fix-windows-firefox-install`, `fix-selector-sibling-index` and `cap-live-browsers` are 19/19, 17/17 and 17/17; `run-self-tests-on-release` is 17/19, its open 5.3 and 5.4 wait for this tag. `main`'s CI (run 45926072781), Walkthrough (45926072786) and wiki (45926072824) are green on e52dd42.
- [x] 3.2 Bump every version file to `v0.2.0-rc.1` (Release-Process step 1):
  - the six npm `package.json` files and their pins
  - `packages/pypi/pyproject.toml` and `__init__.py`, and `packages/pypi/omnisnap/test/test_api.py`'s `test_version_exposed` (added in the release review, 2026-11-26: CI's `packages` job fails on a bump that misses it, and the rc.7 grep does not find the PyPI spelling)
  - the `version` defaults in `action/action.yml` and `report.yml`
  - the fork template
  - every pinned tag in `README.md`, `action/README.md` (added in the release review: its examples and inputs table pin rc.7 three times), the three guides and `SPEC-ci-action.md` (which holds the fork template's spec since 2026-11-28; it was `SPEC-ci-action-fork-template.md` at rc.1)
  - `docs/internals/GitHub-Action.md`

  Add the rc.1 entry to the decision log in `SPEC-ci-action.md`. The README status block names the candidate, and `--pre` stays (a candidate needs it). Verify: `go run ./tools/release --version v0.2.0-rc.1 --dry-run --stage` passes, and the design decision 5 grep for `v0.1.0-rc.7` finds only history text.
  - Release review, 2026-11-26, before the bump: `go run ./tools/release --version v0.2.0-rc.1 --dry-run` and `--version v0.2.0 --dry-run` both build (recorded in `tasks/todo.md` Task 95 until 2026-11-28).
  - Done 2026-11-26: 24 files bumped (PR #22, commit 0f48d91; all 19 checks green): the rc.7 bump's 23 plus `CONVENTIONS.md`, with the decision-log entry, the README status line (the candidate for `v0.2.0`; minors may change an interface until `v1`) and CONVENTIONS' npm sentence, which no longer names a version. `go run ./tools/release --version v0.2.0-rc.1 --dry-run --stage` passes (and refuses `v0.2.0-rc.2`, naming each file); the built binary prints `omnisnap v0.2.0-rc.1`. npm (9 pass) and PyPI (9 passed) wrapper tests, `tools/site`, `go test ./test/internals/ ./tools/release/` and `openspec validate --all` pass. The grep finds `v0.1.0-rc.7` only in history and in format examples (`tools/release` and `tools/site` tests, `Website.md`, the website spec's scenarios, the backlog's B7, the decision log). Workflow diff: version strings only.
- [x] 3.3 The owner merges the bump and pushes `v0.2.0-rc.1`. Verify: the release run is green with every job (`release`, `deploy`, `e2e-action`, `e2e-report`, `packages`); the GitHub release is marked pre-release; `npm view omnisnap version` is `0.2.0-rc.1`; `pip index versions --pre omnisnap` lists `0.2.0rc1`. Record the run ID here.
  - Done 2026-11-27: the tag is annotated, on `0931a83` (the merge of PR #22). Release run 46005759495 is green with every job: build and publish, the deploy, both self-tests and the npm and PyPI publish. The GitHub release is a pre-release with the five binaries and `SHA256SUMS`. `npm view <pkg> dist-tags` is `{"latest":"0.2.0-rc.1"}` for `omnisnap` and the five platform packages; `@omnisnap/linux-x64` showed it about 5 minutes after its publish (13:24:39 to 13:29:10 UTC), the others at once. `pip index versions --pre omnisnap` lists `0.2.0rc1`.
- [x] 3.4 The owner dispatches "Install (network)" on the tag. Verify: green on `ubuntu-latest` and `windows-latest`. Record the run ID here and in the B4 change.
  - `v0.2.0-rc.1`, 2026-11-27: run 46008712513 passed on `ubuntu-latest` and failed on `windows-latest` twice, neither time from the install (backlog B16). Attempt 1: the runner image's own Firefox wrote its `HKCU\Software\Mozilla` Launcher keys between the registry snapshots. Attempt 2: the registry check passed, and `Uninstall`, run right after the browser closed, hit "Access is denied" on `firefox.exe`. Owner's call (ZANZIBAR-47): fix the test and cut `v0.2.0-rc.2` (task 3.6); this task is checked on rc.2's tag. CONVENTIONS ("Versioning") freezes Go between a candidate and its stable release, so the owner chose a new candidate over re-running the job until it was green (backlog B16).
  - Done on `v0.2.0-rc.2`, 2026-11-27: run 46019957093 is green on both OSes. Each installed Firefox 153.8.0esr from Mozilla, discovered it through the cache source, launched it and uninstalled it leaving nothing. On Windows the registry check logged `the install changed none of the Mozilla and Uninstall keys` and the uninstall passed (21.4 s, download 86 MB, unpacked 341 MB); Linux took 8.0 s. Recorded in the B4 change.
- [x] 3.5 Check the candidate as a user would. `npx omnisnap@0.2.0-rc.1 version`, and `omnisnap version` from `pip install --pre omnisnap==0.2.0rc1`, both print `v0.2.0-rc.1` on Linux. `omnisnap.org` names `v0.2.0-rc.1`. Look at how the generated release notes read (design: Risks). Verify: the outputs are recorded here, and a decision on `--notes-start-tag` for the stable release is noted.
  - 2026-11-27, on Linux: `npx omnisnap@0.2.0-rc.1 version` and a plain `npm i omnisnap` print `omnisnap v0.2.0-rc.1`; `pip install --pre omnisnap==0.2.0rc1` gives `omnisnap v0.2.0-rc.1` and `__version__` `0.2.0rc1`; `omnisnap.org` names `v0.2.0-rc.1` and `0.2.0rc1`. The generated notes list PRs #18 to #22 against `v0.1.0-rc.7`; the owner adds hand-written notes in the GitHub release. Left: the `--notes-start-tag` decision for `v0.2.0`, whose generated notes would list only the bump PR against rc.1.
  - `--notes-start-tag`, 2026-11-27: not used for `v0.2.0`. Adding it changes `release.yml`'s logic between `v0.2.0-rc.2` and the stable, which CONVENTIONS ("Versioning") forbids. The full notes go in `docs/release-notes/v0.2.0.md` instead (task 4.1), which the release puts ahead of the generated list; that list will name only the bump PR. rc.1's and rc.2's notes were written by hand in their GitHub releases.
- [x] 3.6 The candidate `v0.2.0-rc.2` (owner's call, 2026-11-27, ZANZIBAR-47): rc.1's code plus the B16 fixes in `internal/install` (the network test's registry check blames only HKLM, the Uninstall keys and lines naming the cache; `Uninstall` retries its removals for about a second) and the bump to rc.2. Verify: the pull request's CI is green, "Install (network)" on Windows included (the PR touches `internal/install/`); after the owner tags it, the release run is green with every job, npm `latest` is `0.2.0-rc.2` on all six packages and PyPI lists `0.2.0rc2`; "Install (network)" on the tag is green on both OSes (which closes 3.4); `npx omnisnap@0.2.0-rc.2 version` and `pip install --pre omnisnap==0.2.0rc2` print `v0.2.0-rc.2`. Record the run IDs here.
  - PR #23, 2026-11-27: all 21 checks green on ed0c5e3 (CI 46013639570). On its first commit, "Install (network)" passed on both OSes (46011265903): on Windows the registry check logged no change by the install, and the uninstall passed. The first CI run's Windows conformance job failed in `TestTerminatingOmnisnapKillsEveryBrowser` on a reused parent id (backlog B16, third flake) and passed on re-run; ed0c5e3 hardens that check, and it passed there (31 processes).
  - Released 2026-11-27: the tag is annotated, on `8cde695` (the merge of PR #23; tree = ed0c5e3). Release run 46015577224 is green with every job, and its re-run (attempt 2) too (run-self-tests-on-release task 5.4). The GitHub release is a pre-release with the five binaries, `SHA256SUMS` and the hand-written notes. npm: `dist-tags.latest` is `0.2.0-rc.2` on `omnisnap` and the five platform packages, and `omnisnap@0.2.0-rc.2` pins them at `0.2.0-rc.2`. PyPI: `0.2.0rc2` with its five wheels. `omnisnap.org` names only `v0.2.0-rc.2`. "Install (network)" on the tag: run 46019957093, green on both OSes (task 3.4).
  - Not run on rc.2: `npx` and `pip install` on the owner's laptop, which was out of memory (systemd-oomd was closing its apps). The registries were checked instead, as above. The npm launcher and the PyPI wheel are unchanged since rc.1, where both printed the version on this laptop (task 3.5); rc.2 changes only `internal/install` and Windows tests.

- [x] 3.7 The candidate `v0.2.0-rc.3` (owner's call, 2026-11-27, ZANZIBAR-58): rc.2's code plus two fixes found on omnisnap.org after rc.2's release re-run, and the bump to rc.3.
  - Backlog B17 (ZANZIBAR-56): on macOS runner image 20261117.0516.1, Safari 27.2 laid every demo page out but painted no text or images; the captures were compared as `ok`, made false "Drawn differently" causes, and the Action self-test passed with the same blank capture. `internal/capture/painted.go` fails a capture whose browser painted none of the page's text (the owner's rule and numbers, ZANZIBAR-56: ink = a channel range over 24 levels; at least 10 visible text boxes, under 10% inked), before the re-measure and the probes; `e2e-action.yml` and `e2e-report.yml` fail when a bundle holds such a capture. Measured on the rc.1 and rc.2 bundles: all 31 good captures pass; the 5 blank Safari ones (0 of 49 to 272 boxes inked) fail.
  - Backlog B18 (ZANZIBAR-57): the viewer printed `null` in every screenshot pane and under the summary table when no engine was skipped (native `append` of a `null`), since the M0 viewer.
  - The release notes ship in `docs/release-notes/v0.2.0-rc.3.md`.

  Verify: the pull request's CI is green, the `browsers` conformance jobs included (the planted suite in every engine passes the painted check); after the owner tags it, the release run is green with every job and its Safari screenshots show the pages (the self-tests now check it); npm `latest` is `0.2.0-rc.3` on all six packages and PyPI lists `0.2.0rc3`; omnisnap.org shows Safari screenshots and no `null`. Record the run IDs here.
  - Tagged 2026-11-27. Release run 46070636019 failed: Safari painted no text on every macOS runner, on both images, so the painted check failed the self-tests and npm and PyPI were not published (ZANZIBAR-63). The GitHub release is a pre-release with its assets, and omnisnap.org names rc.3 with Safari listed as failed. Superseded by 3.8.
  - Note 2026-12-02: superseded by 3.8 (release run 46070636019 failed; task 5.1's bookkeeping line).

- [x] 3.8 The candidate `v0.2.0-rc.4` (owner's call, 2026-11-28, ZANZIBAR-67): rc.3's code plus the retake of unpainted screenshots, and the bump to rc.4.
  - Diagnosis run 46165615017 (branch `diagnose-safari-paint`, 6 jobs on both images, Safari 27.2): Safari's window held no text in every job, a screen capture included; turning off `WebKitDebugAcceleratedDrawingEnabled`, or an element screenshot of `<html>`, painted 60 of 60 text boxes in every job (backlog B17).
  - `drivers.ElementScreenshotter`, implemented by the Classic session (`ElementScreenshot` stitches `GET /element/{id}/screenshot` of `<html>`); `capture.Evidence` retakes a screenshot that fails the painted check with it, keeps a painted retake with a `shotNote`, and fails as before otherwise. Tests: `TestElementScreenshotStitchesHTML` (transcript), `TestPageRetakesUnpaintedWithElementScreenshots` (fake), and the conformance subtest "element screenshots stitch the page with its text" (passes on WebKitGTK locally; both were checked to fail when the fallback or the scroll is broken).
  - The release notes ship in `docs/release-notes/v0.2.0-rc.4.md`.

  Verify: the pull request's CI is green, the macOS conformance job included (its runner has the fault, so the new subtest checks the retake path for real); after the owner tags it, the release run is green with every job and its Safari screenshots show the pages; npm `latest` is `0.2.0-rc.4` on all six packages and PyPI lists `0.2.0rc4`; omnisnap.org shows Safari screenshots and no `null`. Record the run IDs here.
  - PR #25, 2026-11-28: all checks green on 3ad7c36 (CI 46173869634). On macOS (image 20261123.0526, Safari 27.2) the subtest "element screenshots stitch the page with its text" ran and passed, so element screenshots stitch in place with their text in real Safari. Safari's window painted in this run: the report self-test (46173869654, which runs the released rc.3 binary) captured Safari `ok` with no `shotNote`. So the retake path in capture was not exercised on a runner with the fault; the unit tests cover it.
  - Released 2026-11-28: the tag is annotated, on `4d68f82`. Release run 46175620749 is green with every job. On the macOS runners Safari's window was blank again, and the retake was used: the self-test's Safari capture and every Safari page of the omnisnap.org demo carry the shotNote "the window screenshot held none of the page's text: taken with element screenshots of `<html>`", are `ok`, and show the pages (text and images; corrosion-vst.org checked by eye). The rendered demo has no `null`. The GitHub release is a pre-release with the five binaries and `SHA256SUMS`. npm: `dist-tags.latest` is `0.2.0-rc.4` on `omnisnap` and the five platform packages (win32-x64 showed up in the registry about two minutes after the others), and `omnisnap@0.2.0-rc.4` pins them at `0.2.0-rc.4`. PyPI: `0.2.0rc4` with five files. `npx omnisnap@0.2.0-rc.4 version` and `pip install --pre omnisnap==0.2.0rc4` print `v0.2.0-rc.4` on the owner's laptop. Between the PR and the tag, the PR's report self-test (46174920559, which runs the released rc.3 binary) failed on the same blank Safari, as rc.3 does.
  - Superseded by 3.9 for the stable (owner's call, 2026-11-28: v0.2.0 waits for the website redesign).

- [x] 3.9 The candidate `v0.2.0-rc.5` (owner's call, 2026-11-28): rc.4's code plus the omnisnap.org redesign (OpenSpec change `redesign-website`), and the bump to rc.5. The binary, the packages and the Action are unchanged from rc.4; the site's build, pages, stylesheet, script, fonts and screenshot change.
  - The release notes ship in `docs/release-notes/v0.2.0-rc.5.md`.

  Verify: the pull request's CI is green; after the owner tags it, the release run is green with every job; npm `latest` is `0.2.0-rc.5` on all six packages and PyPI lists `0.2.0rc5`; omnisnap.org serves the redesigned pages and names rc.5 (the live checks are `redesign-website` task 6.3). Record the run IDs here.
  - PR #26, 2026-11-28: all checks green on 2da7b79 (CI 46192091876, report self-test 46192091897, walkthrough 46192091957).
  - Released 2026-11-28: the tag is annotated and signed, on `234b957`. Release run 46197887129 is green with every job (build and publish, both self-tests on three OSes, the deploy with the demo on three hosts, npm and PyPI); CI 46197790965 and Walkthrough 46197791016 on `main` are green. The GitHub release is a pre-release with the five binaries and `SHA256SUMS`. npm: `dist-tags.latest` is `0.2.0-rc.5` on `omnisnap` and the five platform packages, and `omnisnap@0.2.0-rc.5` pins them at `0.2.0-rc.5`. PyPI: `0.2.0rc5` with five files. omnisnap.org serves the redesigned pages, names rc.5, and its demo is rc.5's with no `null`; the schema headers and the www redirect hold. The live pages were checked with axe and screenshots, with no sideways scroll (History ZANZIBAR-84; `redesign-website` task 6.3).

- [ ] 3.10 The candidate `v0.3.0-rc.1` (owner's call, 2026-11-30: no `v0.2.0` stable; every planned change goes into this candidate, and a fix it needs becomes `v0.3.0-rc.2`; design decision 1).
  - Confirm the twelve changes of design decision 1 are merged on `main`, `update-wiki-from-code` last. Each change's `tasks.md` has every box ticked except the ones that wait for this tag, and its hand-off task has named here what it gives this candidate: its release-note lines and the checks to run on the tag.
  - Bump every version file to `v0.3.0-rc.1`, the same list as 3.2: the six npm `package.json` files and their pins, `packages/pypi/pyproject.toml`, `__init__.py` and `test_api.py`, the `version` defaults in `action/action.yml` and `report.yml`, the fork template, and every pinned tag in `README.md`, `action/README.md`, the three guides, `SPEC-ci-action.md`, `docs/internals/GitHub-Action.md` and `Release-Process.md`'s example.
  - The README status block names the candidate for `v0.3.0`; it says "the candidate for `v0.2.0`" today. `--pre` stays, since a candidate needs it.
  - Add the rc.1 entry to the decision log in `SPEC-ci-action.md`: no `v0.2.0` stable, and why (proposal).
  - Write `docs/release-notes/v0.3.0-rc.1.md` from the hand-off lines. The stable's notes are task 4.1.
  - Hand-off from `settle-public-surface-questions` (2026-12-01, its task 10.4; backlog B7, every row answered). Release-note lines:
    - **BREAKING: an interrupt exits 130**, not 4 (Ctrl-C, SIGTERM, SIGHUP; every command). What to do: a script or CI step that treated 4 as "interrupted" checks for 130; 4 now always means a bug to report. The wrappers' typed error carries 130.
    - **BREAKING: a small page is a bot wall only by its title.** Under 50 elements, a page is unreachable only when its title is empty or names a challenge or error page ("Just a moment...", "Access denied", …); any other small page is compared, and each of its results carries `small page: N elements on the baseline`. What to do: nothing for most users; a page that came back unreachable before may now be compared, and `--allow-small-pages` drops the warning for test pages.
    - **BREAKING: `omnisnap.config.json` is read** from the working directory when it exists (schema `config/1.json`: the job's settings without `pages` and `output`; flags > job file > config file > defaults). What to do: a project with a file of that name that is not an Omnisnap config passes `--no-config` (or `config: false` / `config=False`); an invalid file exits 1 before discovery, naming the file and the field. The Action's `baseline` and `runs` inputs still win over it.
    - New: several viewports per job (`viewports`, `--viewport` repeated, the Action's and `report.yml`'s `viewports` input, the wrappers' `viewports`); each (page, viewport) gets its own slug (`<slug>--390x844`), each result its `viewport`, and the report and comment show it. One viewport changes nothing.
    - New: a `warning` progress event under `--json` (and `WarningEvent` in the wrappers' types).
    - New: `--host-id` and the job field `hostId` name the machine in `host.json`, every result and `omnisnap merge`.
    - New: `findings.json` carries perception and ink per cause, and has a published schema, `findings/1.json`, under the `0.3.x` promise.
    - `omnisnap version` lists seven schemas: `capture/1 config/1 findings/1 host/1 job/1 progress/1 summary/1`.
  - Checks on the tag, from that change: `e2e-report.yml` rejects `bot-wall.html` on every OS (the comment's Not checked table names it) and compares `03-overflow` on every host; `01-card-width` (47 elements, a real title) should come back compared with a small-page warning on every host, which a pull request's run cannot show because it uses the newest published binary, so look for it on this tag's run; the Windows unit job runs the interrupt tests (exit 130).
  - Hand-off from `polish-specs` (2026-12-02, its task 4.2): merged into `dev` with the commit that ticks its task 4.2. It edits `specs/*.md` text only (project-structure lists, the closed Release-or-ESR question, stale names and quotes) and two wiki bullets, so it gives this candidate no release-note line and no check on the tag. It tags nothing. Archive it after this tag.
  - Hand-off from `update-records-and-user-docs` (2026-12-02, its task 4.1): merged into `dev` in 2adff95 (with this task's 5.3). On that commit CI 46888053326, the report self-test 46888053682, Walkthrough 46888053445 and Install (network) 46888053284 are green.
    - It changes docs, records and package metadata only, and no behaviour.
    - Release-note lines:
      - The quickstart and omnisnap.org's Binary tab check the download against the release's `SHA256SUMS`.
      - The quickstart has a package-manager section (`npx omnisnap`, `pip install --pre omnisnap`).
      - `--help`, the README and the Action docs give `--baseline`'s default: `chrome`, else the first Blink browser found.
      - The PyPI package has keywords and classifiers (`Development Status :: 4 - Beta`, the owner's pick, ZANZIBAR-145), and the npm package has keywords.
    - The bump: the pinned tags it added are the quickstart's `SHA256SUMS` download (`docs/quickstart.md:12`), pinned to `v0.2.0-rc.5` like the block's other lines. They are in this task's list (the three guides) and the Verify grep finds them. The site's new lines use `{{version}}`.
    - Check on the tag: the quickstart's checksum lines against the rc.1 assets (`sha256sum -c --ignore-missing SHA256SUMS` prints `OK`). The macOS `shasum -a 256 -c` line has not been run on a Mac yet.
    - For the stable (task 4.2): the quickstart's `pip install --pre` drops `--pre`.
    - It tags nothing.
  - Hand-off from `harden-install` (2026-12-02, its task 5.4): ready. Tasks 1.1 to 5.3 are done. On 2adff95, CI 46888053326 names the Windows lock and UNC tests passing, and "Install (network)" 46888053284 is green on `ubuntu-latest` and `windows-latest`. No flag, exit code, schema, event, input or wrapper API changes. Release-note lines:
    - **Windows: the Firefox install retries a held file** (B9). When the move into Omnisnap's cache fails because a file is held (an antivirus scan, for example), it is retried for about five seconds before the install fails with the original error.
    - **The free-space check runs on a first install** (B10). It measures the nearest existing parent of the cache directory. The draft `v0.2.0.md` already carries this line, in its Firefox-install bullet.
    - **A killed install no longer leaves an install nothing can see or remove** (B11). "Already installed" needs a valid `omnisnap-source.json`, and a version directory without one is installed again. `omnisnap uninstall firefox` also removes such directories and `install-*` leftovers, and reports what it removed.
    - **Windows: a UNC path on `PATH` is read from its share** (B14; the owner chose support, 2026-11-30). Shares are asked within a time budget (100 ms each, 200 ms for all), so an unreachable share cannot slow discovery past its budget.
    - Check on the tag: the "Install (network)" dispatch of task 3.11 covers the four fixes. It tags nothing.
  - Hand-off from `implement-neutral-profile` (2026-12-02, its tasks 4.2 and 5.1): ready. This change has no hand-off task: its **BREAKING** line ("`--neutral` now launches Brave and Edge with their blocking off") is already in the draft `docs/release-notes/v0.2.0.md`, which task 4.1 renames. CI 46888053326 is green, with the "Branded blocking (Edge)" step. Edge 158 blocks 0 trackers as shipped, so the neutral case cannot be judged on a hosted runner. It tags nothing.
  - Hand-off from `fix-lab-labels` (2026-12-02, its task 5.2): ships in this candidate. It is lab tooling only (`internal/groundtruth`, `cmd/omnisnap-lab`): no release-note line and no check on the tag. The owner chose on 2026-12-02 to retrain on the corrected labels. That is outside this candidate and outside the change: backlog B31. It tags nothing.
  - Hand-off from `align-specs-with-code` (2026-12-02, its task 10.2). No change is **BREAKING**. Release-note lines:
    - `omnisnap version` prints two more lines after the unchanged first one: the schemas this binary writes (seven with `settle-public-surface-questions`: `capture/1 config/1 findings/1 host/1 job/1 progress/1 summary/1`) and the shipped model (its training date and a short hash).
    - **Brave and Edge warm automatically on first use.** A run that includes them, with no fresh template, builds one first, with a notice and a `warm` progress event. If the warm fails, the run goes on with a fresh profile and a warning. A run can therefore reach the network on its own: it visits `example.com` and `wikipedia.org` once per browser every 7 days, or after a major version change. A neutral job never warms, and `--no-warm` turns the warm off. The Action passes `--no-warm`.
    - `host.json` records the profile each engine really ran with, `warm` when a template was copied, and for a warmed Brave or Edge the blocking-list and component versions in the optional `engines[].components` (also in `summary.json`'s hosts).
    - The graphics check also covers elements with a CSS background image or gradient (the optional capture field `bg`). Findings can change on pages that have them.
    - `webkit` names this platform's WebKit in `--engines` and a job's `engines`: `webkitgtk` (else `wpe`) on Linux, `safari` on macOS. On Windows it is skipped with a reason. Bundles record the resolved id.
    - The knowledge base moved from Go code to data files (`assets/kb/`), with no behaviour change.
    - For contributors: `go run ./internal/schema/cmd/validate <file>...` validates any artifact against its schema.
    - Reconciliation of this change's task 5.3 bullets (design Open Questions 3 and 5, as recommended):
      - "Engine id `webkit`" is overtaken: the alias makes the examples right, and Decision 5 rewrote the `engineId` description.
      - "Network access" folds into Decision 10's wording, which `README.md` and the quickstart carry (the warm's visits, the notice, the opt-outs).
      - "`--neutral`" is done by `implement-neutral-profile`: README's `--neutral` row and branded paragraph and `SPEC-branded.md` describe the real launch.
    - It tags nothing.
  - Hand-off from `fix-selector-and-triage-noise` (2026-12-02, its task 3.2). Its design Decision 4 gives two release-note lines, not breaking. Both are now in the draft `docs/release-notes/v0.2.0.md` under "Fixes and improvements":
    - **Selectors with non-breaking spaces** (B12);
    - **Design intent with several browsers of one engine** (B13).

    For the tag, B12's and B13's Status lines in `tasks/backlog.md` become "done (<tag date>), OpenSpec change `fix-selector-and-triage-noise`; shipped in `v0.3.0-rc.1`". It tags nothing.
  - Hand-off from `fix-audit-code-bugs` (2026-12-02, written ahead of its task 7.2, which stays open for the tag's records). Release-note lines:
    - `--resume --retry-failed` retries the failed captures of a page and keeps the finished ones (B22).
    - `omnisnap <command> --help` (and `-h`) prints that command's usage and exits 0 (B24).
    - The npm wrapper's `run()` gains `maxBrowsers` and `neutral`, and PyPI's gains `max_browsers` and `neutral` (B26).
    - Releases: a candidate's release run leaves omnisnap.org alone once a stable release exists (B23), and `tools/release --stage` also checks the Action's three version pins (B25).

    Checks on the tag, to record in that change's task 7.2:
    - the release job's `site` step logs that the site follows `v0.3.0-rc.1` because no stable release exists, and the deploy job runs;
    - `tools/release --stage` passes with the three pins at `v0.3.0-rc.1`.
  - Hand-off from `harden-release-self-tests` (2026-12-02, written ahead of its task 3.2, which stays open for this tag's `e2e-report` run ID). Group 1 is done:
    - `e2e-report.yml` fails when Linux, Windows or macOS has no successful capture of `03-overflow` (backlog B8). This tag's release run is the first one gated by that step, so its `e2e-report` log must show the step passing for three hosts. Release-note line, under releases: "a release is published only when the report self-test captured the shared page on every OS".
    - **The owner's answer (2026-12-02):** that change's tasks 2.2 (the out-of-memory test on a 4 GB VM) and 2.3 (the planted gates with all eight engines live) **do not gate the stable `v0.3.0`**. They run on the rc.1 binary when a machine is available, before or after the stable tag. B6 stays open until they are recorded, or until the owner drops them (that change's task 2.4).

  Verify: `go run ./tools/release --version v0.3.0-rc.1 --dry-run --stage` passes; `git grep -n -e 'v0\.2\.0-rc\.5' -e '0\.2\.0rc5'` finds only history text; the bump pull request's CI is green.
  - Note 2026-12-02 (not ticked): hand-off from `update-wiki-from-code`, which is at 18/20.
    - The wiki pages are updated in the working tree.
    - Its 4.1 is re-run on the commit with this task's bump, and its 4.2 records here the commit that merges it into `dev`.
    - Its coverage checks found six code bugs, now backlog B32-B37: merge order, `--rename-hosts` collisions, `structural` on inline elements, K8's explicit size, the viewer's keys, and the viewer against SPEC-viewer. None is fixed in rc.1, and none needs a release-note line.
- [ ] 3.11 The owner merges the bump, pushes `v0.3.0-rc.1`, and dispatches "Install (network)" on the tag. Verify, and record each run ID here and in each change's CI or hand-off task:
  - the release run is green with every job (`release`, `deploy`, `e2e-action`, `e2e-report` with `harden-release-self-tests`' step, `packages`);
  - the GitHub release is a pre-release;
  - npm `latest` is `0.3.0-rc.1` on all six packages (there is still no stable on npm, so a candidate is `latest`), and PyPI lists `0.3.0rc1`;
  - "Install (network)" is green on `ubuntu-latest` and `windows-latest`;
  - `npx omnisnap@0.3.0-rc.1 version` and `omnisnap version` from `pip install --pre omnisnap==0.3.0rc1` print `v0.3.0-rc.1`;
  - omnisnap.org names `v0.3.0-rc.1`.

  If anything is red, fix it on `main` and add a task here for `v0.3.0-rc.2` with the same checks; the stable is cut from the candidate that passed.

## 4. The stable `v0.3.0`

Retargeted 2026-11-30 from `v0.2.0` (owner: the stable is `v0.3.0`, cut from the last `v0.3.0-rc.N`, which is rc.1 unless it needed a fix). Below, `rc.N` is that candidate.

- [ ] 4.1 Rename the unreleased draft `docs/release-notes/v0.2.0.md` to `docs/release-notes/v0.3.0.md` and write it for `v0.3.0` (design decision 3): the 0.x promise (`0.3.x` patches, `0.4.0`); the draft's lines: the selector change, with one before/after example from a planted page, the browser cap (its flag or field and default, as merged) and the Action running four live browsers, selectors of elements inside an open shadow root naming the host (release review, 2026-11-26), and the Windows install fix; the user-visible lines the twelve changes handed to task 3.10, with **BREAKING** where a change says so (`--neutral`'s launch, and an interrupt's exit code if B7 changes it); and the move from `0.1.0-rc.*` and `0.2.0-rc.*` (change the ref; anything else the merged changes say). Verify: every user-visible change listed in the proposals of the four `v0.2.0` changes and the twelve `v0.3.0` changes appears in the notes, and no line calls `0.2.0` a release, only candidates.
- [ ] 4.2 Bump to `v0.3.0` and reword (design decision 6):
  - the version files and every pinned tag
  - the README status block becomes the 0.x promise
  - `--pre` and its sentence go from `README.md` and `packages/pypi/README.md`
  - the roadmap's M2 row says "shipped as `0.3.0`", and the `v1` line says that its criteria are not decided yet
  - CONVENTIONS "Versioning": the spelling table's examples become `v0.3.0` and `v0.3.0-rc.1`, and the promise names `0.3.x` and `0.4.0`
  - the `SPEC-ci-action.md` decision log records "stable `0.3.0`, not `0.1.0` or `0.2.0`, not `v1`" with the reasons

  Verify: `go run ./tools/release --version v0.3.0 --dry-run --stage` passes; `git grep -n -e '0\.3\.0-rc\.N' -e '0\.3\.0rcN' -e '--pre'` (with N the candidate's number) finds only history text; `git diff v0.3.0-rc.N -- '*.go' '*.js' .github/workflows` shows only version-string lines.
- [ ] 4.3 The owner merges and pushes `v0.3.0`, cut from rc.N's code plus the bump. Verify: the release run is green with every job, and the GitHub release is "Latest" and not a pre-release (`gh release view v0.3.0 --json isPrerelease,isLatest`); `git diff v0.3.0-rc.N v0.3.0 -- '*.go' '*.js' .github/workflows` touches no Go, JavaScript or workflow logic, only version strings. Record the run ID here.
- [ ] 4.4 Check the spec's scenarios:
  - plain `pip install omnisnap` and `npm i omnisnap` install `0.3.0` on Linux, Windows and macOS (the walkthrough or a by-hand run on each);
  - `omnisnap version` prints `v0.3.0`;
  - `npm view omnisnap dist-tags` is `{ latest: '0.3.0' }`;
  - `omnisnap.org` names `v0.3.0`;
  - "Install (network)" is green on the tag.

  Verify: every outcome is recorded here with its run ID or command output.
- [ ] 4.5 Update `README.md`'s "Next, from the backlog" list and the backlog **Status** lines: B2-B6 and B3 done with the `v0.3.0` tag, each pointing at its change instead of repeating its record; the items of the twelve changes close through those changes' own tasks. `tasks/todo.md` gets no new entry: it is a closed record, and planned work lives in its OpenSpec change (owner's call, ZANZIBAR-88, 2026-11-28). Verify: `go test ./test/internals/` passes.

## 5. Found in the documentation audit (2026-11-29, History ZANZIBAR-93)

The read-only audit of every document at `44d8299` found these before the stable. The full list, with the evidence for each finding, was saved outside the repository. The code bugs it found are backlog items B21 to B27. The specs, the wiki, the records and the polish of the user docs go to their own changes. Task 5.1 comes before 4.3; 5.2 goes with 3.10 and 4.2, 5.4 with 4.1, and 5.3 and 5.5 any time before 3.10. (Retargeted 2026-11-30: the stable is now `v0.3.0`, cut from a `v0.3.0` candidate, so code edits after rc.5 are allowed; the freeze applies between that candidate and `v0.3.0`.)

- [ ] 5.1 Meet the stable gate and fix its record:
  - "Install (network)" on the candidate the stable is cut from: CONVENTIONS ("Versioning") and Release-Process step 1 require it. The last dispatch was on `v0.2.0-rc.2` (46019957093), and none ran on rc.3, rc.4 or rc.5. Since 2026-11-30 the stable is cut from a `v0.3.0` candidate, so this is task 3.11's dispatch, not one on rc.5.
  - In `docs/internals/Release-Process.md` step 6, add the step that was missing: for a candidate, dispatch "Install (network)" on the tag and record it before a stable is cut from it.
  - Make the freeze say what is meant, in `Release-Process.md:7` and in CONVENTIONS "Versioning": no Go, JavaScript or workflow logic changes between the candidate and its stable. Version strings, release notes, documentation, specs and templates may change, as they already have since rc.5 (44d8299).
  - `specs/release-versioning/spec.md:86`: rewrite the scenario "v0.2.0 follows v0.2.0-rc.1" around the candidate the stable is cut from. rc.1's install run failed, and 16 Go files changed after it. Done in the retarget, 2026-11-30: the scenario is "v0.3.0 follows the candidate it is cut from", and a new one says a red candidate is followed by the next.
  - The owner decides whether `v0.2.0-rc.3`, whose release run failed and which was never published to npm or PyPI, counts as a broken release to retract in `go.mod` (CONVENTIONS: "the broken tag is retracted"). Record the decision here. If it does count, the retract line goes in with the 4.2 bump.
  - Bookkeeping: tick 3.7 with its outcome (release run 46070636019 failed, superseded by 3.8). In 4.5, close B6 for what shipped and keep the two deferred checks open: they are `harden-release-self-tests` tasks 2.2 and 2.3 (were cap-live-browsers 2.5 and 3.7's second run), and that change's task 2.4 closes B6. In `design.md`, change decision 5's grep from rc.1 to rc.5, and point Risks at task 3.5's `--notes-start-tag` decision (both done in the retarget, 2026-11-30: decision 5 names the greps for `v0.3.0-rc.1` and `v0.3.0`).

  Verify: task 3.11's run ID is green on `ubuntu-latest` and `windows-latest` and recorded here, `openspec validate --all --strict` passes, and `go test ./test/internals/` passes.
- [ ] 5.2 With 3.10 (the candidate) and 4.2 (the stable), also reword the places that still call the release a candidate:
  - `docs/quickstart.md:3` ("From the release (a candidate for now)")
  - `README.md:508` ("The current release is the candidate …")
  - the `version` input's description in `action/action.yml:10` ("default the current release candidate"); a description, not logic
  - `docs/github-action-setup.md:16`: say that the tag must name a published release, without a version
  - the "Slow Linux setup: use `v0.1.0-rc.5` or later" callout at `README.md:306`, `action/README.md:7` and `docs/github-action-setup.md:332`: replace it with what the setup does now (packages cached per runner image, `setup-timeout` 300 s, a first run may lose WebKitGTK)
  - `specs/CAPABILITY-MAP.md`'s "Omnisnap v1" title and its "Not in v1" section, and "the v1 plan" in `AGENTS.md:30`
  - `specs/SPEC-ci-action.md:202`: the decision log describes rc.4's changes under rc.5; split the entry
  - `docs/release-notes/v0.2.0-rc.5.md:11` and the rc.5 GitHub release body ("There is no analytics"), together with the beacon rewording (ZANZIBAR-86)

  Verify: task 4.2's grep, with `-e 'candidate'` added, finds only history text.
- [x] 5.3 Correct what the user docs get wrong:
  - Note 2026-12-02: jobs and artifacts (four jobs, `<artifact-prefix>-<runner label>`, the fork run's skipped comment step) in both Action guides; `ubuntu-latest` is Ubuntu 26.04 (image 20261122.9, with its software table) and `macos-latest` macOS 26 arm64 (Node 24, Ruby 3.4, Python 3.15 only as `python3`/`pip3`, no PHP), so the `start` guidance tells Python and PHP stacks to use `macos: never` or a custom matrix; an inputs and outputs table in `action/README.md`; `name:` and `permissions:` in the `action/README.md` and quickstart examples, `name: Omnisnap report` on the site; the `binary` input works in any repository (the composite action; `report.yml` has none); the lookup order in both wrapper READMEs; the `/schema/` page names the files that carry `$schema` (`host.json`, `summary.json`, `findings.json`, the job file); the quickstart's browser line (a Blink baseline, exit 2 without one, plus another family) and a new "From a package manager" section (`npx omnisnap`, `pip install --pre omnisnap`; the stable drops `--pre` there too); `omnisnap warm`'s visits in the quickstart and README; the WebKitGTK packages in README; CONTRIBUTING's sandbox switch. Followed the evidence over the task text in three places: past `setup-timeout` the docs keep "Chrome and Firefox", and Linux captures Chrome, Firefox and WebKitGTK, because in the Action Chromium crashes and Edge's sandbox fails (self-test run 46197780696, backlog B1); and `webkit` does exist now, as the alias of align-specs-with-code Decision 5, which `SPEC-bundle-schema.md`, `SPEC-cli.md`, `SPEC-wrappers.md` and `job.schema.json` already describe (only the summary example's `keptBy`, which holds real ids, now says `webkitgtk`). `--neutral`: README and `SPEC-branded.md` describe the real launch; nothing written. `go test ./test/internals/`, `python3 -m unittest discover tools/site` and `go run ./tools/release --version v0.2.0-rc.5 --dry-run --stage` pass.
  - **Jobs and artifacts.** `docs/github-action-setup.md:281`, `:324` and `:327`, and `docs/github-action-fork-comments.md:22` and `:277` say there are three jobs, with artifacts `omnisnap-Linux` and `omnisnap-Windows`. There are four jobs (`macos` defaults to `every`), and the artifacts are named `<artifact-prefix>-<runner label>` (`report.yml:99`). Linux discovers Chrome, Chromium, Edge, Firefox and WebKitGTK, and macOS Chrome, Edge, Firefox and Safari.
  - **Setup timeout.** Past `setup-timeout` the job captures with Chrome, Chromium, Edge and Firefox, not only Chrome and Firefox (`README.md:314`, `action/README.md:15` and `:45`, `docs/github-action-setup.md:340`).
  - **Runner image.** `docs/github-action-setup.md:82`, `:29` and `:204` describe Ubuntu 24.04; `ubuntu-latest` is 26.04 (Node 24, Python 3.14, Ruby 3.3, PHP 8.5).
  - **Inputs.** `docs/github-action-setup.md:11` points at `action/README.md` for the inputs, which has no list. Add an inputs and outputs table for the composite action to `action/README.md`.
  - **Examples without `permissions:` and `name:`.** Add both to `action/README.md:22` and `docs/quickstart.md:91`, and `name: Omnisnap report` to `site/index.html:213`.
  - **Fork pull requests.** The comment step is skipped on a fork pull request, not failed (`docs/github-action-fork-comments.md:25`, `:51` and `:227`).
  - **The `binary` input.** The composite action's `binary` input works in any repository (`docs/github-action-setup.md:19`).
  - **`start` on macOS.** The `start` guidance also has to cover macOS (`docs/github-action-setup.md:91`, `:104` and `:209`).
  - **Binary lookup order.** It is `OMNISNAP_BINARY`, then the platform package or wheel, then `PATH` (`packages/npm/omnisnap/README.md:20`, `packages/pypi/README.md:16`).
  - **The `/schema/` page.** It says every file names its schema (`tools/site/build.py:452`); only `host.json`, `summary.json` and job files do.
  - **Browsers a run needs.** A run needs a Blink baseline plus a browser of another family (`docs/quickstart.md:21`).
  - **Network access.** `omnisnap warm` also reaches the network: it visits example.com and wikipedia.org (`docs/quickstart.md:115`, `README.md:243`).
  - **WebKitGTK packages.** Name them on Linux (`README.md:234`): `webkitgtk-webdriver weston fonts-liberation fonts-noto-mono`, or `webkit2gtk-driver` on older images.
  - **Quickstart summary.** `tools/site/build.py:58` promises a package-manager install that the quickstart doesn't have. Add one to the guide or drop it from the summary.
  - **Sandbox switch.** `OMNISNAP_NO_SANDBOX=1` adds `--no-sandbox` and `--disable-dev-shm-usage` (`CONTRIBUTING.md:176`).
  - **Engine id `webkit`.** It doesn't exist. Use `webkitgtk` or `safari` in `SPEC-bundle-schema.md:29`, `SPEC-cli.md:32` and `SPEC-wrappers.md:25`, and in the `engineId` description of `schema/job.schema.json:65` (a description edit, allowed within `1.json`).
  - **`--neutral`.** Owned by `implement-neutral-profile` since 2026-11-30: it ships in `v0.3.0-rc.1` and rewrites `README.md:173` and `:239` and `specs/SPEC-branded.md:30` for the real launch (its task 4.1 and 4.3). Check that it did; nothing to write here.

  Verify: `go test ./test/internals/` and `python3 -m unittest discover tools/site` pass.
  - Note 2026-12-02: reconciled by `align-specs-with-code` task 10.2 (its design Open Questions 3 and 5). The "Engine id `webkit`" bullet is overtaken by the alias and Decision 5's `engineId` description. "Network access" folds into Decision 10's wording, which README and the quickstart carry. "`--neutral`" was done by `implement-neutral-profile`. The details are in task 3.10's hand-off.
- [ ] 5.4 With 4.1, correct the draft notes (`docs/release-notes/v0.2.0.md`, which 4.1 renames to `v0.3.0.md`; the line numbers are the draft's):
  - `:40`, Upgrading: add `version: v0.3.0` for those who pass it, and the `report-comment.yml@v0.3.0` ref in a copied `fork-comment.yml`.
  - `:26`: add `report.yml`'s new `artifact-prefix` input.
  - `:14`: a file at an existing schema URL only ever gains optional fields. Mention the capture schema's new `nt` and `sr` fields.
  - `:28`: done by `harden-install` task 2.2 (2026-11-30): the line says the check also runs on a first install from `v0.3.0-rc.1`, so it is no longer "still skipped" (B10).
  - `:3`: rc.1 was retracted, so the candidates were `v0.1.0-rc.2` to `rc.7`.
  - `:34`: on macOS, Safari now captures in the same group as Chrome, Edge and Firefox.
  - `:22`: `omnisnap merge` does not detect a mix of bundles from the `0.1.0` and `0.2.0` candidates and `0.3.0`.
  - `--neutral` as `implement-neutral-profile` task 4.3 writes it (**BREAKING**, behaviour).
  - The beacon line (ZANZIBAR-86).

  Verify: every claim is traced to a commit in `git log v0.1.0-rc.7..v0.3.0-rc.N` or to the code.
- [ ] 5.5 Licenses of what ships. `THIRD-PARTY-NOTICES.md` lists only the agent skills, and says nothing it lists ships. Add the following, and reword its introduction:
  - the modules linked into every binary: `github.com/coder/websocket` (ISC), `golang.org/x/sys` (BSD-3-Clause, Windows builds) and the Go standard library (BSD-3-Clause); `go list -deps ./cmd/omnisnap`, with `GOOS=windows` too, is the check;
  - the IBM Plex fonts served by omnisnap.org: `site/fonts/`, SIL OFL 1.1, `site/fonts/OFL.txt`, from `@ibm/plex-sans` 2.0.0 and `@ibm/plex-mono` 2.5.0.

  The owner decides whether the release assets and the packages carry the notices too. That is a `tools/release` change, so it comes after the tag, as its own item.

  Verify: every non-standard-library module in `go list -deps ./cmd/omnisnap` (Linux and Windows) and every file in `site/fonts/` is named in the notices.

## Workflow follow-up

- `tasks/todo.md` Task 95 tracked this change until 2026-11-28; it now points here. Its open items are tasks 4.1 to 4.5 and 5.1 to 5.5 (and, since 2026-11-30, 3.10 and 3.11).
- Backlog B23 (a candidate's release run would redeploy omnisnap.org with the candidate's install commands after a stable exists) is fixed by `fix-audit-code-bugs` before `v0.3.0-rc.1`. With no stable yet, rc.1's run still deploys the site.
- The five Go comments that still cite the deleted `specs/SPEC-ground-truth-mutant-policy.md` are repointed by `fix-lab-labels` (in `v0.3.0-rc.1`; no freeze applies before it). Task 4.2's new README status note should send "what is still open" to `tasks/backlog.md` and `openspec/changes/`, not to `tasks/todo.md` (a closed record since ZANZIBAR-88).
- Archive this change after `v0.3.0` is out and task 4.4 is recorded, and the changes it depends on are archived.
- When "what earns `v1`" is decided, it becomes its own OpenSpec change, with the criteria as its tasks (design: Open Questions). It does not go into `tasks/todo.md` (ZANZIBAR-88).
