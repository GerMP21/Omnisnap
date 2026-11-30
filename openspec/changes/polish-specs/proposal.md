# Proposal

## Why

The documentation audit of 2026-11-29 (History ZANZIBAR-93, at `44d8299`) checked every spec against the code and rated 29 spec findings "nice-to-have". None of them changes what Omnisnap does, but together they make the specs hard to trust as a map of the code. Project-structure lists name files that were never written (`inject.go`, `display_linux.go`, `paths.go`, `gates.go`), counts and lists are out of date ("seven workflows", Edge missing from the browser lists), and constants, signatures and anchors don't match what they cite. The owner wants them fixed in `v0.3.0-rc.1`, the candidate that carries the audit's changes, so the stable `v0.3.0` is cut with specs that a contributor can follow.

## What Changes

Text edits only, in `specs/*.md`. No code, schema, workflow or test changes.

- **Project-structure lists match the tree** in `SPEC-capture`, `SPEC-process`, `SPEC-drivers`, `SPEC-merge`, `SPEC-viewer`, `SPEC-layout-diff`, `SPEC-appearance-diff`, `SPEC-dom-audit`, `SPEC-ground-truth` and `CONVENTIONS` (its project tree). The other specs' lists are checked the same way, and a stale entry found there is fixed too.
- **Names match the code:** the layout-diff tolerance constants (`TolAbs`, `TolRel`, `TolPos`, `TolOvf`, `TolOvfDelta`), discovery's `scan(ctx, e *env) []Browser` signature, the DOM-audit check type `func(*walker) []Finding`, and K8's shipped title "Form control default size differs".
- **Lists and counts are complete:** WPE in discovery's browser ids and Linux sources; the missing `merge`, `install` and `uninstall` flags in SPEC-cli's command table; the capture `meta` fields `dpr`, `title`, `ua`, `url` and `mutation`; Edge in SPEC-ci-action's Linux and macOS browser lists; the 11 workflows and every pinned action in SPEC-ci-action's Code style.
- **Statements match the code:** `OMNISNAP_COST=1` is a switch of the capture cost tests, not of the binary; the Blink row names `OMNISNAP_NO_SANDBOX=1`; the PowerShell VERSIONINFO sentence moves from SPEC-process to SPEC-discovery, where that code lives; the goroutine-leak check is the in-house one, not `goleak`; the merge job downloads `<artifact-prefix>-*-latest`; the crawl list comes only from `omnisnap-lab sites`; the fingerprint table ships 300 fingerprints; the viewer's keys are `j`/`k`, Home, End, Enter and Space, with a theme toggle.
- **Records:** SPEC-install's "Release or ESR by default?" becomes a decision (release, as `mozilla.go` does), its two network-test trigger lines agree with `install.yml`, and SPEC-ci-action cites the GitHub docs anchor (`#job-context`) that actually holds its quote, word for word.
- **Wiki pages that quote these spec lines** lose the bullets that only reported the drift: `Viewer.md` ("Keyboard keys") and `Ground-Truth-and-the-Model.md` (the `tools/sites.py` bullet and the "ships empty" half of the §4 bullet).

Left out, and why:

- Every spec finding rated "blocks-stable" or "should-fix" is owned by `align-specs-with-code` (the spec-vs-code mismatches, including the seven where the code changes), or by `release-v0-3-0` tasks 5.1 to 5.3 (`CAPABILITY-MAP.md`'s "v1", SPEC-ci-action's decision log, the freeze wording, the `webkit` engine id in examples, `--neutral`).
- `SPEC-cli.md:34` (`comment --limit` missing from the `--help` usage line) is a code fix: backlog B24, in `fix-audit-code-bugs`. The spec is already right.
- `SPEC-wrappers.md:67`: the spec is right; the wrong order is in the `_run.py` docstring, which `update-records-and-user-docs` fixes.
- `openspec/specs/website/spec.md`: the audit found nothing new there beyond the third-party wording that ZANZIBAR-86 covers.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. This change edits the project specs in `specs/` to describe the code as it is; no behaviour or requirement changes, so it has no OpenSpec delta (`skip_specs: true`). The only OpenSpec capability, `website`, is untouched.

## Impact

- **Code:** none.
- **Public surface:** none. No CLI, schema, progress event, Action input or wrapper API changes.
- **CI:** none. `go test ./test/internals/` must still pass, because two wiki pages change.
- **Docs:**
  - `specs/CONVENTIONS.md`, `specs/SPEC-discovery.md`, `specs/SPEC-cli.md`, `specs/SPEC-capture.md`, `specs/SPEC-process.md`, `specs/SPEC-drivers.md`, `specs/SPEC-install.md`, `specs/SPEC-merge.md`, `specs/SPEC-viewer.md`, `specs/SPEC-layout-diff.md`, `specs/SPEC-appearance-diff.md`, `specs/SPEC-dom-audit.md`, `specs/SPEC-triage.md`, `specs/SPEC-ground-truth.md`, `specs/SPEC-bundle-schema.md`, `specs/SPEC-ci-action.md`.
  - The wiki pages `docs/internals/Viewer.md` and `docs/internals/Ground-Truth-and-the-Model.md`.
  - No backlog item: the audit raised these as findings, not as backlog problems.
- **Release:** ships in `v0.3.0-rc.1` (`release-v0-3-0`). Specs are not in the binary or the packages, so the candidate's artifacts don't change because of it.
- **Order:** after `align-specs-with-code` and the other v0.3.0-rc.1 code changes, because several of them add or move files these lists name (`assets/kb/`, `internal/schema/cmd/validate`, the auto-warm code) and edit the same spec sections.
