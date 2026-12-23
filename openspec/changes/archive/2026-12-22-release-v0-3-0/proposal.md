# Proposal

## Why

Backlog B3. Every Omnisnap release so far is a candidate (`v0.1.0-rc.1` to `v0.1.0-rc.7`, then `v0.2.0-rc.1` to `v0.2.0-rc.5`), and each channel makes users pay for that. `pip install omnisnap` skips pre-releases, so every guide says `--pre`. Consumers pin `report.yml@<candidate>`, a tag the project has said it will replace. (npm's stale `next` dist-tag, `0.1.0-rc.6`, was removed on 2026-11-26, task 2.1.)

The reasons the first release was a candidate are settled:
- Safari runs unattended and passes driver conformance (Tasks 2 and 23).
- The crawl ran on 457 pages.
- The model ranks causes and the rules set the tier (Task 76).

The owner's call (2026-11-25): the release that leaves the candidates was to be `v0.2.0`, cut through `v0.2.0-rc.1` once B4 (the Windows install), B5 (release self-tests), B2 (selectors) and B6 (live browsers) were merged. It took five candidates, `v0.2.0-rc.1` to `v0.2.0-rc.5` (design decision 1, tasks 3.3 to 3.9). The documentation audit of 2026-11-29 (History ZANZIBAR-93) then found code bugs, specs and docs that no longer match the code, and public-surface questions with no recorded answer. The owner planned them as eleven OpenSpec changes for a sixth candidate, `v0.2.0-rc.6`, together with the last task of `redesign-website`.

**The owner's call (2026-11-30): skip the `v0.2.0` stable.** Those twelve changes go into **`v0.3.0-rc.1`**, and the release that leaves the candidates is **`v0.3.0`**, cut from that candidate. If rc.1 needs a fix, the fix becomes `v0.3.0-rc.2` and the stable is cut from it.

## What Changes

- **The release path.**
  - `v0.3.0-rc.1` is cut once all twelve changes are merged on `main` (design decision 1 lists them; `update-wiki-from-code` goes last).
  - When its release run, its release self-tests and the Windows network install are green, `v0.3.0` is tagged from the same code plus the version bump.
  - A red candidate is never fixed by moving its tag: the fix goes to `main` and becomes `v0.3.0-rc.2`, and the stable is cut from the candidate that passed.
- **Why 0.3.0 and not 0.2.0.** The twelve changes include behaviour that differs from what the `0.2.0` candidates previewed: `--neutral` launches Brave and Edge with their blocking off (B21, **BREAKING** in behaviour), the public-surface rows decided "now" (B7, an interrupt possibly exiting 130 instead of 4), and the selector and triage fixes. Shipping that as `0.2.0` would make `0.2.0` differ from its own five candidates, the same reason `0.1.0` was skipped. There is no `v0.1.0` and no `v0.2.0` stable. The `v0.1.0-rc.*` and `v0.2.0-rc.*` tags stay as they are, and the `go.mod` retractions stay.
- **A written 0.x compatibility promise**, in the README status block and `specs/CONVENTIONS.md`:
  - `0.3.x` patches never change the public surface. That surface is the CLI's flags and exit codes, the bundle schemas, the `--json` progress events, the Action and `report.yml` inputs, and the npm and PyPI APIs.
  - The next minor (`0.4.0`) may change any of them, and its release notes say what changed and how to move.
  - A breaking schema change gets a new `/schema/<name>/<major>.json`. The existing file is never edited.
- **Release notes that say how to move.** `release.yml` puts a hand-written notes file for the tag (`docs/release-notes/<tag>.md`) ahead of GitHub's generated notes when one exists (done, task 1.1). `v0.3.0` ships one covering the move from the `0.1.0-rc.*` and `0.2.0-rc.*` candidates: the selector change, the browser cap and the Windows install from the `0.2.0` draft, and the user-visible changes the twelve changes name. The unreleased draft `docs/release-notes/v0.2.0.md` becomes `docs/release-notes/v0.3.0.md`.
- **Wording at the release.**
  - The README status block becomes the 0.x promise.
  - `--pre` and its "pip skips release candidates" sentence go from the README and the PyPI README.
  - The milestone table's "**M2 = v1**" row and the line "`v1` waits for…" are rewritten: M2 shipped as `0.3.0`.
  - The decision log in `specs/SPEC-ci-action.md` records the decision.
  - Every pinned candidate tag in the docs, specs and templates moves to the new tag (Release-Process step 1).
- **Housekeeping (done).** The stale npm `next` dist-tag removed, `add-developer-wiki` and `add-omnisnap-website` archived, backlog B1 set to done, B7 retargeted (tasks 1.4, 2.1 to 2.3).

## Capabilities

### New Capabilities

- `release-versioning`: how Omnisnap versions and publishes its releases. This covers the candidate and stable tags and how each channel spells them, the 0.x compatibility promise, where a release is published and how a stable release is marked, and the rules for tags and schema majors.

### Modified Capabilities

None. `openspec/specs/` holds no release capability. The normative text lives in `specs/CONVENTIONS.md` and `specs/SPEC-ci-action.md`, which this change updates.

## Impact

- **Workflows:** `.github/workflows/release.yml` (the release-notes file, done). Its prerelease logic, and the `latest` and `next` tags on npm, already handle a tag without a dash (checked 2026-11-25 and 2026-11-26).
- **Version files** (Release-Process step 1), bumped twice, to `v0.3.0-rc.1` and to `v0.3.0`:
  - the six npm `package.json` files
  - `packages/pypi/pyproject.toml`, `__init__.py` and `test_api.py`
  - the `version` defaults in `action/action.yml` and `report.yml`
  - the fork workflow template
  - every doc and spec that pins the tag
- **Docs:**
  - `README.md` and `packages/pypi/README.md`
  - `docs/quickstart.md`, `docs/github-action-setup.md` and `docs/github-action-fork-comments.md`
  - `specs/CONVENTIONS.md` (its "Versioning" examples and the `0.2.x` promise move to `0.3.0` and `0.3.x`) and `specs/SPEC-ci-action.md`
  - `docs/internals/Release-Process.md` and `GitHub-Action.md`
  - `docs/release-notes/v0.3.0.md` (renamed from the `v0.2.0.md` draft)
  - `tasks/backlog.md`
  - `docs/status-2026-11-19.md` is a dated report and is left unchanged.
- **External:**
  - The GitHub release becomes "Latest".
  - npm `latest` and plain `pip install` move to `0.3.0`.
  - `omnisnap.org` names `v0.3.0` (deployed by the release).
- **Depends on:** the twelve changes listed in design decision 1. This change's own work is the two releases and their wording.
- **Out of scope:** what earns `v1`, a moving `@v0.3` tag.
