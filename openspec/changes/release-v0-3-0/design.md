# Design

## Context

See proposal.md for why, and `specs/release-versioning/spec.md` for the required behavior. What shapes the approach (checked 2026-11-25):

- **The tooling already understands a stable tag.**
  - `release.yml` passes `--prerelease` only for a tag with a dash.
  - `tools/release`'s `packageVersions` and `tools/site/build.py`'s `versions` turn `v0.2.0` into `0.2.0` for npm and PyPI, and `v0.2.0-rc.1` into `0.2.0-rc.1` and `0.2.0rc1`.
  - The `packages` job publishes with `--tag latest`. (Changed in review, 2026-11-26: a candidate goes to `next` once a stable version exists on npm, so the first candidate after `v0.2.0` cannot replace it; rc.1 is still `latest`. Corrected in the release review the same day: the first version checked the version list for any dash-free version, and `omnisnap@0.0.0`, the deprecated name reservation, is one, so rc.1 would have gone to `next` on the main package and `latest` on the five platform packages. It now reads the package's `latest` dist-tag.)
  - `deploy.yml` and `e2e-report.yml` pick the newest release that has `SHA256SUMS`, prerelease or not.
  - `tools/release --stage` refuses a tag that the package files were not bumped for (`checkPackageVersions`).
- **The release notes are generated only.** `gh release create … --generate-notes`. gh can put extra notes ahead of the generated ones with `--notes` (`gh release create --help`: "Additional release notes can be prepended to automatically generated notes by using the `--notes` flag").
- **Where the tag is pinned.** A grep for `v0.1.0-rc.7` finds it in `README.md` (install, Action, inputs table, roadmap), `action/README.md` (examples and inputs table; added in the release review, 2026-11-26), the three user guides, `specs/SPEC-ci-action.md` (and, until 2026-11-28, `SPEC-ci-action-fork-template.md`, since merged into it), `docs/internals/GitHub-Action.md`, `Release-Process.md` and `Website.md` (as an example), the version defaults in `action/action.yml` and `report.yml`, the fork template, and the package files.
- **The npm dist-tag.** A stale `next: 0.1.0-rc.6` sits on all six npm packages, left by the old manual flow, next to `latest: 0.1.0-rc.7`. The trusted publisher has no dist-tag permission, so the owner removes it with their own login. On a candidate, `npm i omnisnap` also saves the exact pre-release range.
- **Ready for a stable.** The reasons the first release was a candidate were the Safari lane, the crawl and the model's role (`specs/SPEC-ci-action.md` decision log, 2026-11-18); all three are settled (proposal). Every checkpoint in `tasks/todo.md` up to Checkpoint I is ticked, and `main`'s CI, Walkthrough and Release are green.
- **The twelve changes of `v0.3.0-rc.1`** (owner, 2026-11-30): decision 1 lists them. Before that, the first candidate waited for four.
- **The other four changes (the `v0.2.0-rc.1` gate).** This change depended on B2, B4, B5 and B6 being merged. Its own code is one workflow edit. The rest is the release, done twice (candidate, then stable), and its wording. Why each blocks:
  - B4 (`fix-windows-firefox-install`): a final release must not ship a documented command that does not work on one of its three systems.
  - B5 (`run-self-tests-on-release`): `v0.2.0` is the release most people will pin, and nothing tested `report.yml@<tag>` with the tag's own binary before consumers did.
  - B2 (`fix-selector-sibling-index`): it changes the selector text, so it goes in before the promise.
  - B6 (`cap-live-browsers`): it adds `--max-browsers`, a public flag.

## Goals / Non-Goals

**Goals:**
- Cut `v0.3.0` with the least new machinery: one workflow edit (release notes), then the existing Release-Process steps for each candidate and the stable.
- Make the two version bumps hard to get half right. Every file that names the tag moves together, and the existing `--stage` check plus one grep prove it.

**Non-Goals:**
- Deciding what earns `v1`, or adding a moving `@v0.3` tag. See Open Questions.
- Backlog B7's answers. They are change `settle-public-surface-questions`, which ships in `v0.3.0-rc.1`.
- Changing how candidates are published.

## Decisions

### 1. The path: one candidate, then the stable, from the same code

```
 main (B2, B4, B5, B6 + this change's release.yml edit merged)
   |
   | bump to 0.2.0-rc.1 (Release-Process step 1)   <- PR, owner merges
   v
 tag v0.2.0-rc.1 --> release.yml
                       release ----> deploy
                         |  \
                         |   e2e-action, e2e-report (B5)
                         |                \
                         v                 v
                      packages (npm 0.2.0-rc.1, PyPI 0.2.0rc1)
   |
   | owner dispatches "Install (network)" on the tag (B4)
   | all green?  no --> fix on main, cut v0.2.0-rc.2, repeat
   | yes
   v
 bump to 0.2.0 + README/PyPI wording + release notes   <- PR, owner merges
   |
   v
 tag v0.2.0 --> release.yml (no --prerelease: "Latest")
```

The second PR changes only version strings, wording and the notes file. That is the spec's "a stable release was first a candidate". A failing candidate is never fixed by moving its tag: the fix goes to `main` and becomes `-rc.2`.

*Alternative:* tag `v0.2.0` straight from `main`. Rejected by the owner: B4 and B5 can only be proven on the runners, on a real tag.

In practice it took five candidates, `v0.2.0-rc.1` to `v0.2.0-rc.5` (tasks 3.3 to 3.9): rc.2 for the Windows install test (B16), rc.3 and rc.4 for blank Safari captures and the viewer's `null` (B17, B18), and rc.5 for the omnisnap.org redesign. The stable was to be cut from rc.5's code.

**Retargeted 2026-11-30 (owner): no `v0.2.0`; `v0.3.0-rc.1`, then `v0.3.0`.** The audit's changes went into a new candidate, and they change behaviour the `0.2.0` candidates previewed (proposal), so the release that leaves the candidates is `v0.3.0`. The path is the same as above with new names:

```
 main (the twelve changes merged; update-wiki-from-code last)
   |
   | bump to 0.3.0-rc.1 (Release-Process step 1)   <- PR, owner merges
   v
 tag v0.3.0-rc.1 --> release.yml (release, deploy, e2e-action, e2e-report, packages)
   |
   | owner dispatches "Install (network)" on the tag
   | all green?  no --> fix on main, cut v0.3.0-rc.2, repeat
   | yes
   v
 bump to 0.3.0 + README/PyPI wording + release notes   <- PR, owner merges
   |
   v
 tag v0.3.0 --> release.yml (no --prerelease: "Latest")
```

The twelve changes, each merged on `main` with its own tasks ticked except those that wait for the tag:
- `harden-install` (B9, B10, B11, B14)
- `fix-selector-and-triage-noise` (B12, B13)
- `align-specs-with-code` (the spec mismatches whose code moves)
- `fix-audit-code-bugs` (B22 to B27)
- `redesign-website` (its task 2.1, `site/site.js`)
- `settle-public-surface-questions` (B7)
- `implement-neutral-profile` (B21)
- `fix-lab-labels` (B15's lab half, B20)
- `harden-release-self-tests` (B8, B6's deferred checks)
- `polish-specs`
- `update-records-and-user-docs`
- `update-wiki-from-code`, last, against the tree the others leave

The freeze between a candidate and its stable (CONVENTIONS "Versioning") now applies between `v0.3.0-rc.N` and `v0.3.0`. Go, JavaScript and workflow edits after rc.5 are allowed, since no stable is cut from rc.5.

### 2. No `v0.1.0` and no `v0.2.0` stable

The `v0.1.0-rc.*` line ends at rc.7, and the `v0.2.0-rc.*` line at rc.5. Nothing is published as `0.1.0` or `0.2.0`. A consumer on `0.1.0-rc.7` or `0.2.0-rc.5` moves to `0.3.0` directly. (Written for `0.2.0` on 2026-11-25; the reasoning below holds for `0.3.0`, with `^0.3.0` taking `0.3.x` and never `0.4.0`.)

Why a `0.x` version and not `v1`: a `0.x` version is a final release that still promises little. Under SemVer and Go's module rules a `v0` major makes no compatibility promise, and npm's caret treats the minor as the breaking digit below `1.0.0`: `^0.2.0` takes `0.2.x` patches and never `0.3.0`. So a user who installs `0.2.0` is protected from the next breaking change, and the project can still make one, in `0.3.0`.

For npm the jump is harmless: a caret range on a prerelease (`^0.1.0-rc.7`, `^0.2.0-rc.5`) never resolves to `0.3.0`, so nobody is moved without asking. For PyPI, `pip install omnisnap` picks the newest stable, which will be `0.3.0`. That is the point. The `go.mod` retractions (rc.1, rc.3) stay as they are.

### 3. Release notes: an optional hand-written file, prepended

In `release.yml`'s "Publish the release" step, if `docs/release-notes/$TAG.md` exists, pass its content with `--notes "$(cat …)"` next to `--generate-notes`. gh documents that pairing as prepending. Only the create path reads the file. A re-run of an existing release (the `gh release upload --clobber` path) keeps the notes the release already has, so the owner's later edits on GitHub are never overwritten.

`docs/release-notes/v0.3.0.md` (the `v0.2.0.md` draft, renamed when `v0.2.0` was skipped) covers:
- what `0.2.0` promises (the 0.x rule)
- the selector change from B2 (change `fix-selector-sibling-index`): selectors now follow the DOM (`:nth-of-type` counts `display: none` siblings, as CSS does) and are escaped CSS (`md\:flex`), and DOM audit findings use the same selector as causes. So a selector recorded from a `0.1.0` candidate may differ for the same element, and bundles from a candidate and from `0.2.0` should not be merged together. Before/after from `testdata/planted/selector-hidden-sibling.html`: the third card, behind a hidden first one, was `div#projects-list > div.project-card:nth-of-type(2)` (which selects the card before it) and is now `…:nth-of-type(3)`
- the browser cap from B6: its flag or field and its default
- the Windows install fix from B4
- nothing to change for `report.yml` consumers but the ref, unless one of the twelve changes says otherwise
- the user-visible lines each of the twelve changes hands over: `--neutral`'s real launch (**BREAKING**, behaviour), the B7 answers (an interrupt's exit code, if it changes), the NBSP selector and one-per-family triage fixes, `--retry-failed` and `<command> --help`, the install and UNC fixes

Candidates get no notes file unless there is something to say.

*Alternatives:* edit the notes by hand after the release (rejected: easy to forget, and the release is "Latest" with thin notes in the meantime); a `CHANGELOG.md` (rejected for now: one more file to keep in step for a project with one stable release; can come later without changing anything here).

### 4. The 0.x promise lives in two places

- `specs/CONVENTIONS.md` gets a "Versioning" section, which is normative and states the spec's requirements in the project's own words.
- The README status block carries the short user version:

  > Status: `v0.3.0`. Within `0.3.x`, patches fix bugs and never change the CLI, the schemas, the progress events, the Action's inputs or the npm and PyPI APIs; `0.4.0` may, and its notes say how to move.

The schema-major rule is already implicit in `SPEC-bundle-schema.md`'s URLs. CONVENTIONS states it outright.

### 5. The version bumps are checked mechanically

Each bump PR is checked with `go run ./tools/release --version <tag> --dry-run --stage`, the same check the release workflow runs. It is also checked with one grep for the old tag: `git grep -n 'v0\.1\.0-rc\.7' -- . ':!docs/status-2026-11-19.md'`. Every hit left must be history text, such as the decision log in `SPEC-ci-action.md`, `tools/release`'s comments about past tags, or `go.mod`'s retractions.

At `v0.2.0` the same check runs for `0.2.0-rc.1`, `0.2.0rc1` and `--pre`.

For `v0.3.0-rc.1` the grep is for the last candidate, `v0.2.0-rc.5` (and `0.2.0rc5`); for `v0.3.0` it is for the candidate the stable is cut from, its PyPI spelling, and `--pre`.

### 6. What gets reworded at the stable release, and what doesn't

| File | At `v0.3.0-rc.1` | At `v0.3.0` |
|---|---|---|
| version files, `report.yml`/`action.yml` defaults, fork template | `v0.3.0-rc.1` | `v0.3.0` |
| README status block | "candidate `v0.3.0-rc.1`", the candidate for `v0.3.0` | the 0.x promise |
| README / PyPI README `--pre` | kept: pip needs it for a candidate | removed with its sentence |
| README roadmap ("M2 = v1", "`v1` waits for…") | unchanged | M2 "shipped as `0.3.0`"; `v1` criteria "not decided" |
| CONVENTIONS "Versioning" examples and the `0.2.x` promise | unchanged | `v0.3.0` and `0.3.x` |
| `SPEC-ci-action.md` decision log | adds the rc.1 entry, with the skip of `v0.2.0` | records "stable `0.3.0`, not `0.1.0` or `0.2.0`, not `v1`", with the reasons |

(At `v0.2.0-rc.1` the table was the same with `0.2.0` names.)
| `docs/status-2026-11-19.md` | unchanged (a dated report) | unchanged |

### 7. Housekeeping is tracked here, done by the owner where it needs them

- **npm dist-tag.** The owner runs it by hand with their own login, any time before the stable (done 2026-11-26, task 2.1):
  `for p in omnisnap @omnisnap/linux-x64 @omnisnap/linux-arm64 @omnisnap/darwin-x64 @omnisnap/darwin-arm64 @omnisnap/win32-x64; do npm dist-tag rm "$p" next; done`
- **`add-developer-wiki`.** It is archived after the owner confirms task 7.6: the wiki workflow has published from `main` on every merge since #12.
- **`add-omnisnap-website`.**
  - Tasks 1.1 and 6.2 are the owner's.
  - 5.4 is checked against `ci.yml`.
  - 1.2 and 6.1 are checked against what rc.7 already did.
  - The change is archived once all five are ticked.

## Risks / Trade-offs

- [Twelve changes in one candidate make rc.1 likely to fail somewhere] → Expected and allowed: the fix becomes `v0.3.0-rc.2` (owner, 2026-11-30). Each change lands with its own pull request and CI first, so rc.1 adds only what runs on a real tag: the release run, the self-tests, the deploy and "Install (network)".
- [The candidate is red for a reason outside the changes, such as a runner image change] → Fix on `main`, cut `-rc.2`. The tag is never moved. The cost is one more tag.
- [A consumer reads "0.3.0" as "there was a 0.1.0 or 0.2.0 I missed"] → The release notes and the README say that `0.1.0` and `0.2.0` were only ever previewed as candidates.
- [The stable PR sneaks in a code change] → The spec scenario (`git diff <candidate> v0.3.0` touches no Go, JS or workflow logic, where `<candidate>` is the `v0.3.0-rc.N` the stable is cut from) is a task check before tagging (task 4.2) and after it (task 4.3).
- [The generated notes for the stable list only the bump commit, since the previous release is its candidate] → The hand-written notes carry the substance; `--notes-start-tag` is not used (task 3.5).
- [Users already pinned to `0.1.0-rc.7` or `0.2.0-rc.5` on npm stay there] → Intended. The notes say how to move.

## Migration Plan

Done for `v0.2.0-rc.1` to `rc.5` (section 3 of the tasks). From 2026-11-30:

1. Merge the twelve changes on `main`, `update-wiki-from-code` last.
2. Bump PR to `v0.3.0-rc.1`. The owner merges it and pushes the tag.
3. Watch the release run (release, deploy, both self-tests, packages). The owner dispatches "Install (network)" on the tag.
4. If anything is red, fix on `main` and go back to step 2 with `-rc.2`.
5. Stable PR (version, wording, notes). The owner merges it and pushes `v0.3.0`.
6. Check the spec's scenarios: plain `pip` and `npm` installs, "Latest", the dist-tags, `omnisnap.org`.

**Rollback:** there is no rollback of a tag. A broken `v0.3.0` is followed by `v0.3.1`. If the binary itself is unusable, `v0.3.0` is retracted in `go.mod` and yanked on PyPI and npm (npm `deprecate`, not `unpublish`).

## Boundaries

From backlog B3, where they were first written (2026-11-25):

- **Always:** cut the stable from code that already passed as a candidate; keep the `go.mod` retractions.
- **Ask first:** calling anything `v1`; changing a public surface in a `0.3.x` patch.
- **Never:** move or reuse a tag (the Go module proxy caches them); publish `0.3.0` to npm or PyPI by hand outside the release workflow.

## Open Questions

- What earns `v1`? Candidates, not decided: a run of `0.x` minors with no breaking change, real consumers beyond the owner's own sites, B7 answered, specific features (iframes, more than one viewport, a resizable WebKitGTK, backlog B19). When decided, it becomes its own OpenSpec change with the criteria as its tasks, so `v1` is not decided by feel (planned work lives in OpenSpec changes, ZANZIBAR-88; `tasks/todo.md` is a closed record). It does not change this release.
- Should consumers be told to pin a moving `@v0.3`? It would be a new tag kind, added later without changing anything here. A moving tag means moving tags, which this project has avoided so far.
