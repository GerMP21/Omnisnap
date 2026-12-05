# Proposal

## Why

The first PR comment Omnisnap posted on a consumer's real site (Corrosion-VST, run 47356638015, `v0.3.0-rc.1`, five Starlight and canvas pages on Linux, Windows and macOS) worked end to end, but read badly in seven places, all still in `v0.3.0-rc.2`:

- titles made of raw kind ids: "only in chrome", "hidden in firefox", "Width differs + overflow y" (backlog B38);
- one sidebar listed as three issues, because each browser's cause had another title (B39);
- "Seen in: Firefox on Linux" under an element that is missing in Firefox (B40);
- the Not checked table printing Chromium's register dump and Edge's crashpad noise (B41);
- the overview naming a page's browsers in another order on each row (B42);
- "…and 7 issues more" and "about 0 px from the top of the page" (B43);
- every page called by a slug like `127.0.0.1-8787-wiki-es` and linked to a `127.0.0.1` URL nobody reading the pull request can open (B44).

The owner asked for all of them to be fixed before the `v0.3.0` tag (2026-12-04).

## What Changes

- Cause titles name every kind in plain words: "Only in Chrome", "Hidden in Firefox", "Truncated in WebKitGTK", "Overflows sideways", "Overflows downwards". This changes `title` in `summary.json` and `findings.json` and in the report for those kinds; the other titles are unchanged.
- The PR comment folds one element on one page into one issue whatever title each browser gives it, and titles it with their parts joined; two causes of one result on one selector stay two rows (B15).
- "Missing in" replaces "Seen in" when the element is only in the baseline.
- A skipped engine's reason is one line in the comment; `summary.json` and the report keep it whole.
- The overview names browsers host first, then engine, on every row.
- "…and N more issues on this page"; "at the top of the page" for an element at y 0.
- A page on `127.0.0.1`, `localhost` or `::1` is named by its path, with its URL in code and no link.
- `e2e-report.yml` accepts the bot-wall page under its path (a tagged run requires it).
- Engine display names move from `internal/cli/comment.go` to `schema.EngineName`, used by both triage and the comment.

No change is **BREAKING**: no flag, exit code, event, schema structure, input or wrapper API changes. A tool that matched a cause `title` for these kinds sees the new wording; `kinds` is unchanged and is the field to match.

## Capabilities

### New Capabilities

- `pr-comment`: how `omnisnap comment` words the issues, browsers, pages and skip reasons of a merged bundle, beyond the layout `specs/SPEC-ci-action.md` describes.

### Modified Capabilities

None.

## Impact

- Code: `internal/triage/group.go` (`titleOf`), `internal/cli/comment.go`, new `internal/schema/engines.go`.
- Tests: `internal/triage/title_test.go`, `internal/cli/comment_test.go` (`TestRenderCommentReadsAsWritten`, `TestNamePagesKeepsSlugsThatWouldClash`).
- Workflows: `.github/workflows/e2e-report.yml` (the bot-wall grep).
- Docs: `specs/SPEC-ci-action.md`, `specs/SPEC-triage.md`, `specs/SPEC-merge.md`; wiki `Merge-and-PR-Comment.md`, `Triage.md`, `Data-Contracts.md`, `GitHub-Action.md`.
- Release: Go, workflow and output changes after `v0.3.0-rc.2`, which the release freeze does not allow between a candidate and its stable; how they ship is the owner's call (release-v0-3-0).
