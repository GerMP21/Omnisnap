# Design

## Context

- Titles come from `titleOf` in `internal/triage/group.go`, or from the KB entry when one explains the cause. Kinds are built in `internal/layoutdiff/analyze.go`; the ones ending in an engine id use the capture's engine name (`chrome`, `firefox`, or `a`/`b` in tests).
- The comment (`internal/cli/comment.go`, `gatherPages`) folds causes across results by page, title, selector and the cause's occurrence among the result's earlier causes with that title and selector (B15, `dedupe-shadow-tree-output`).
- Skip reasons are `launch failed: <error>`; a Blink browser that dies first gives `process: browser exited before DevTools was ready: <its last 5 lines, joined by " | ">` (`internal/process/blink.go`).
- The Action serves the consumer's site on `127.0.0.1` in most setups, so most comments are about local URLs.

## Decisions

1. **Titles in triage, not in the comment.** The report shows the same titles, so `titleOf` gains the missing ones. Engine kinds use `schema.EngineName`, which the comment already had as a private map; moving it to `schema` gives both one list. `overflow-y` is "Overflows downwards" and `overflow-x` "Overflows sideways": what a reader checks, not the CSS axis.
2. **Fold by selector.** The comment's key drops the title: page, selector, and the cause's occurrence among the result's earlier Report causes on that selector. The issue's title joins the distinct parts of every folded title (split on " + "), in order. Per-browser deltas already tell the browsers apart. Two causes of one result on one selector keep two rows, as B15 requires.
3. **"Missing in" only when every browser of the issue lacks the element**, that is, each folded cause has the kind `only-in-<baseline>`. An element only the compared browser has keeps "Seen in", which is true there.
4. **Shorten reasons in the comment only.** `summary.json` keeps the full reason for the report and for debugging. The comment recognises the launch failure and says it in words, adding the `OMNISNAP_NO_SANDBOX=1` hint only when the browser's own output names the sandbox (Edge's SUID message does; Chromium's register dump does not, and the hint would be a guess there). Any other reason is cut at its first ` | ` and at 160 characters.
5. **Local pages by path.** A host that is `localhost`, `*.localhost`, a loopback or an unspecified address names the page by its escaped path and query; the URL stays visible in code, unlinked. If two pages would share a name at one viewport (two ports with one path), both keep their slugs. Public URLs keep slug and link, since there the link works.
6. **Self-test.** `e2e-report.yml` greps the Not checked row of the bot-wall page. A tagged run tests its own binary and requires `/bot-wall.html`; an untagged run tests the newest published binary and accepts the slug too, the same rule that step already applies to the reason.

## Risks / Trade-offs

- [A consumer matched cause titles] → `kinds` carries the same information and is unchanged; the release notes name the new titles.
- [Folding by selector joins two unrelated differences of one element into one row] → they are differences of the same element, and the per-browser lines keep each delta.
- [Path names collide across hosts on different ports] → the clash rule falls back to slugs.

## Migration Plan

None: the comment is rendered fresh on every run, and earlier bundles render with the new wording except their stored titles.
