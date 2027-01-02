# Proposal

## Why

The documentation audit of 2026-11-29 (History ZANZIBAR-93, at `44d8299`) found 28 places where the developer wiki (`docs/internals/`) no longer says what the code does. Examples: a "no cap on live browsers" bullet next to the cap, tests credited to the wrong file, a CI table that hides which step runs on which OS, a missing `--max-browsers` flag, and two undocumented WPE overrides. The audit also lists seven areas it did not check line by line (its "Not covered" section). The wiki is what contributors read before touching a module, and `wiki.yml` publishes it to the GitHub Wiki on every change to `main`. The owner wants it to match the code at the `v0.3.0-rc.1` tag, the candidate the stable `v0.3.0` is cut from.

## What Changes

Text edits only, in `docs/internals/*.md`. No code, workflow or test changes.

- **Fix today's drift** on the pages the audit flagged:
  - **CLI-and-Orchestration:** `--max-browsers` in the flag list, `comment --limit` in the command table, "With `--max-browsers` engines or fewer", the Windows signal set, the verb in step 5's `Outcome` sentence, and `groups_test.go` in Tests.
  - **Process-Management:** drop "No cap on live browsers", and add the WPE overrides.
  - **Capture-Pipeline:** the unit tests are in `capture_test.go`, both cost tests need `OMNISNAP_COST=1`, and the file is `failed.json`.
  - **Testing-and-CI:**
    - the website build tests in the test job;
    - which conformance step runs on which OS;
    - the two self-tests that gate npm and PyPI;
    - every environment switch the tests read;
    - the `testdata/progress` fixture.
  - **Repository-Layout:** `gbdt.json` is the model the binary evaluates, `docs/release-notes/` is listed, and the `tasks/` row is worded as the original plan.
  - **Discovery:** the `OMNISNAP_WPE_BROWSER` and `OMNISNAP_WPE_DRIVER` overrides.
  - **GitHub-Action:** the composite action's `allow-small-pages` input and `bundle` output.
  - **Architecture:** the doubled "each", and `restartable` lives in `restart.go`.
  - **Home:** the sidebar and the footer are exceptions too.
  - **Ground-Truth-and-the-Model:** `gbdt-meta.json`'s `cv.trees_at_rules_recall` is the old global-threshold number, not the table's per-slice re-measure.
- **Fix drift found while planning,** the same kind the audit reported elsewhere. The exit-code-2 rows in CLI-and-Orchestration and Architecture say "fewer than two engine families", but a single-family run exits 0 with a hint (`TestSingleFamilyHint`). GitHub-Action's Linux step says only Chrome and Firefox ship with the image; it also ships Chromium and Edge.
- **Check the areas the audit did not cover**, one task each, and fix what does not match:
  - Process-Management's per-family details against `prefs.go`, `webkit.go` and `wpe.go`;
  - Drivers' capability table against each session's `Capabilities()`;
  - Install's measured sizes and Windows extractor chain against `sfx.go` and the latest "Install (network)" log;
  - Merge-and-PR-Comment's determinism and copy layout against `merge.go`;
  - Viewer's behaviours against `app.js`;
  - Website's hero numbers against the release artifact they cite;
  - the Glossary's probes and Triage's consequence thresholds against `probes.js` and `consequences.go`.
- **A final pass against the v0.3.0-rc.1 code,** after every v0.3.0-rc.1 code change has merged and updated its own pages (rule 7): re-run the page-by-page check on what changed since `44d8299`, then hand off to `release-v0-3-0`.

Left out, and why:

- `Capture-Pipeline.md:75` (`--retry-failed`) is a code bug, B22. `Release-Process.md:16` (what `--stage` checks) is B25. `Release-Process.md:51` (the deploy after a stable release) is B23. All three are in `fix-audit-code-bugs`, which updates those pages with its code (rule 7). This change only checks the result in its final pass.
- `Release-Process.md:7` and `:80` (the stable gate and the Install (network) step) are `release-v0-3-0` task 5.1.
- The `omnisnap --help` half of `CLI-and-Orchestration.md:15` (`root.go`'s usage line) is code, B24. The wiki row is fixed here.
- The "Where the code differs from the spec" bullets that v0.3.0-rc.1 turns into code are updated by `align-specs-with-code` with that code: background images (Appearance-Diff), automatic warm, filter-list versions and the `warm` profile label (Branded-Browsers), and the knowledge base as data (Triage). The `--neutral` bullet stays until `implement-neutral-profile` (0.3.0). Spec-only fixes in `polish-specs` remove the bullets that reported them (Viewer, Ground-Truth-and-the-Model).
- `packages/pypi/omnisnap/_run.py:39`, a docstring the audit filed under the wiki, is in `update-records-and-user-docs`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The wiki describes the code and changes no requirement, so the change has no OpenSpec delta (`skip_specs: true`).

## Impact

- **Code:** none.
- **Public surface:** none. No CLI, schema, progress event, Action input or wrapper API changes.
- **CI:** `go test ./test/internals/` (part of `go test ./...` on all three OSes) must pass after every task. Every new repository link must point at `blob/main` or `tree/main`, without a line anchor, and name a path that exists. `wiki.yml` republishes the pages when the change reaches `main`.
- **Docs:** `docs/internals/` pages:
  - CLI-and-Orchestration, Process-Management, Capture-Pipeline, Testing-and-CI, Repository-Layout, Discovery, GitHub-Action, Architecture, Home and Ground-Truth-and-the-Model;
  - after the checks, possibly Drivers, Install, Merge-and-PR-Comment, Viewer, Website, Glossary and Triage.

  No spec in `specs/` changes, and no backlog item: the audit raised these as findings, not as backlog problems.
- **Release:** ships in `v0.3.0-rc.1` (`release-v0-3-0`) and runs last among the v0.3.0-rc.1 changes, just before the tag. The wiki is not in the binary or the packages.
