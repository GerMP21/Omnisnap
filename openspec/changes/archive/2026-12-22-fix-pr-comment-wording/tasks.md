# Tasks

## 1. Records

- [x] 1.1 Backlog B38 to B44 in `tasks/backlog.md`, each with its Status pointing at this change (owner, 2026-12-04: fix every problem of the Corrosion-VST comment before the stable). Verify: `grep -c 'fix-pr-comment-wording' tasks/backlog.md` is 7.
  - Note 2026-12-04: seven entries, B38 (titles), B39 (one element, one issue), B40 (Missing in), B41 (skip reasons), B42 (browser order), B43 ("more issues", top of page), B44 (local pages).

## 2. Titles

- [x] 2.1 `internal/schema/engines.go`: `EngineName`, the display names that were private to `comment.go`; the comment uses it (design decision 1). Verify: `go build ./...`.
  - Note 2026-12-04: the map moved unchanged; `engineName` in comment.go calls it.
- [x] 2.2 `internal/triage/group.go`, `titleOf`: titles for `overflow-x` and `overflow-y`, and for `only-in-`, `hidden-in-` and `truncated-in-` with the engine's display name. Verify: `TestTitleOfNamesEveryKind` in `internal/triage/title_test.go`.
  - Note 2026-12-04: passes; `go test ./internal/triage/` passes, golden parity unchanged (the goldens do not compare titles).

## 3. The PR comment

- [x] 3.1 `gatherPages`: fold by page, selector and occurrence; join the title parts; count browsers missing the element (decisions 2 and 3). Verify: `TestRenderCommentReadsAsWritten` (one sidebar issue across Safari and Firefox, "Missing in"), and `TestRenderCommentTwoCausesInOneComponent` unchanged.
  - Note 2026-12-04: both pass. On the Corrosion-VST bundle the sidebar of `/wiki/` is one issue with two delta lines, where rc.1 showed three; the comment's total goes from 137 (the rc.2 grouping on that bundle) to 131.
- [x] 3.2 `writeSeenIn`: "Missing in" when every browser of the issue lacks the element. Verify: in 3.1's test.
  - Note 2026-12-04: also seen on real browsers, planted `04-missing.html`: "Only in Chrome" and "Missing in: Firefox on Linux".
- [x] 3.3 `shortReason` for the Not checked table (decision 4). Verify: Edge's sandbox reason, Chromium's register dump and a ` | `-separated reason in 3.1's test.
  - Note 2026-12-04: passes; the Corrosion-VST bundle renders both Linux rows in one line.
- [x] 3.4 `pageResult`: browsers in the page's order. Verify: 3.1's test row "Safari on macOS, Firefox on Linux".
- [x] 3.5 `writePage`: "…and N more issues on this page"; "at the top of the page" below 0.5 px. Verify: 3.1's test.
- [x] 3.6 `namePages` and `isLocalHost`: local pages by path, clashes by slug, also in Not checked (decision 5). Verify: `TestNamePagesKeepsSlugsThatWouldClash`, and 3.1's test (overview, section, Not checked row `| /wiki/ |`).
- [x] 3.7 `.github/workflows/e2e-report.yml`: the bot-wall grep requires `/bot-wall.html` on a tagged run and accepts the slug too on an untagged one (decision 6). Verify: both patterns match a rendered row `| Firefox on Linux | /bot-wall.html | page could not be loaded … |`.
  - Note 2026-12-04: checked with grep -E on that row, tagged and untagged: one match each.

## 4. Specs and wiki

- [x] 4.1 `specs/SPEC-ci-action.md` (page names, browser order, grouping, Missing in, the overflow line, skip reasons, the bot-wall self-test), `specs/SPEC-triage.md` (titles), `specs/SPEC-merge.md` (the answered question now says keyed by selector). Verify: `grep -n 'B39\|B44' specs/SPEC-ci-action.md`.
- [x] 4.2 Wiki (rule 7): `Merge-and-PR-Comment.md`, `Triage.md`, `Data-Contracts.md` (`engines.go` in Source files), `GitHub-Action.md` (the self-test). Verify: `go test ./test/internals/` passes.
  - Note 2026-12-04: passes.

## 5. Verification and hand-off

- [x] 5.1 gofmt, `go vet ./...` (and with the `e2e browsers` tags), `go test ./...`, `openspec validate --all --strict`, and a real capture rendered with the new comment. Verify: each passes; record the counts here.
  - Note 2026-12-04: gofmt clean; vet clean with and without tags; `go test ./...` passes; a capture of planted `04-missing`, `03-overflow` and `27-hidden-notice` on 127.0.0.1 with Chrome and Firefox renders "Only in Chrome" / "Missing in", "Hidden in Firefox" and the pages as `/04-missing.html`; the Corrosion-VST bundle re-rendered (its stored titles are rc.1's). The planted e2e gates were not run: they compare tiers and kinds, not titles or the comment.
- [x] 5.2 Hand off to `release-v0-3-0`: how this ships is the owner's call, since it changes Go, a workflow and output after `v0.3.0-rc.2`. Verify: a task there names this change and the release-note lines (readable titles; one issue per element; Missing in; one-line skip reasons; one browser order; local pages by path).
  - Note 2026-12-04: the owner chose a third candidate, `v0.3.0-rc.3` (release-v0-3-0 task 3.13, which names this change); the lines are in `docs/release-notes/v0.3.0-rc.3.md` and `v0.3.0.md`.
- [x] 5.3 After the release that carries it: B38 to B44 done in `tasks/backlog.md`, and this change archived. Verify: `grep -n '~~B4[0-4]\|~~B3[89]' tasks/backlog.md` finds seven headings.
  - Note 2026-12-04 (not ticked): `v0.3.0-rc.3` carries it (release run 47459298295); B38 to B44 are done and struck through (the grep finds seven). Open: the archive, which goes with the other finished changes after `v0.3.0` (release-v0-3-0).
  - Done 2026-12-22: `v0.3.0` is out and the change is archived.
