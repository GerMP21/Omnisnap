# Merge and PR comment

**Role.** `omnisnap merge` combines bundles captured on several machines into one bundle and one report; `omnisnap comment` renders that merged summary as the one Markdown comment the [GitHub Action](GitHub-Action) posts on a pull request. Module `merge`, package [`internal/merge`](https://github.com/GerMP21/Omnisnap/tree/main/internal/merge), and [`internal/cli/comment.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/comment.go).

## Merge

```
omnisnap merge <bundle-dir>... -o <merged-dir> [--rename-hosts]
```

[`Merge`](https://github.com/GerMP21/Omnisnap/blob/main/internal/merge/merge.go) is a pure function over the input summaries that returns the merged summary and a copy plan (it leaves its inputs unchanged: each result's `shots` is copied before its paths are rewritten); [`Apply`](https://github.com/GerMP21/Omnisnap/blob/main/internal/merge/merge.go) writes them, and refuses, before writing anything, a plan with two copies to one destination (backlog B33). `Merge` first sorts its inputs by host id and then directory, so every later step sees one order whatever order the command line gave (backlog B32).

1. **Same job.** Every input must have run the same job (engines may differ by host); otherwise an error names both bundles and says their jobs differ, without naming the field. Different schema major versions are an error.
2. **Host ids.** Each input is one machine, identified by its host id (`machine.id`, which `--host-id` or the job's `hostId` sets), or `<os>-<arch>` when there is none ([`hostID`](https://github.com/GerMP21/Omnisnap/blob/main/internal/merge/merge.go)). Two inputs from the same host id are an error unless `--rename-hosts`: the first keeps the id, and each repeat gets the smallest `<id>-N` (N ≥ 2) that is neither an input's own id nor one already given, so `a`, `a`, `a-2` become `a`, `a-3`, `a-2` (backlog B33). `canonicalJob` leaves the engines, the output and `hostId` out of the job comparison, and the merged job has no `hostId`.
3. **Results are concatenated, never cross-host diffed.** Each host keeps its own baseline: a Chrome-on-Linux versus Safari-on-macOS comparison would mostly report OS font differences.
4. **Files.** The page directories the results reference are copied whole (captures, screenshots, probes and findings stay together), hard-linked when on the same file system, under `<merged>/<host-id>/<slug>/`; the paths in the merged summary are rewritten.
5. **Deterministic.** Results sorted by page, host and engine; hosts by id; the newest input timestamp as `generated`. The same inputs, in any order, give a byte-identical `summary.json`. The merged job is the inputs' common job with the union of their engines, in the order first seen over the sorted inputs, and the merge's `-o` as its `output`; the `tool` is the input tool with the highest version (`compareVersions`: numeric parts, then a release after its prereleases, then the prerelease parts, then the whole string) and `schema` the highest schema id (owner, 2026-12-02; backlog B32).

The output is a valid bundle, so the [Viewer](Viewer) shows it with a host selector.

## The PR comment

```
omnisnap comment <merged-bundle> [--report-url U] [--run-url U] [--limit N]
```

[`RenderComment`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/comment.go) writes for a pull-request reviewer, not for someone who knows the summary's vocabulary: tiers, statuses and kinds become sentences, and browsers and hosts are named as "Safari on macOS" (`engineNames`, `osNames`, and `hostLabels`, which adds the host id only when two hosts share an OS). In order:

- the heading `## Omnisnap: cross-browser layout check` and a **verdict** as a GitHub alert (`writeVerdict`): `[!WARNING]` with the number of issues and of pages with issues, `[!TIP]` "No layout issues found", or `[!CAUTION]` "Nothing was compared";
- a **table with one row per page** (`pageResult`), in the summary's page order (by slug and URL in a merged bundle, the job's order in a single one): issues and the browsers that show them (in the page's browser order, host then engine, the same on every row; backlog B42), no issues, or not checked. A page on this machine (`127.0.0.1`, `localhost`, `::1`), which is how the Action serves a site, is named by its path ("/wiki/") with its URL in code and no link, since whoever reads the pull request cannot open it; two such pages that would share a name and viewport keep their slugs (`namePages`, backlog B44). With several viewports each (page, viewport) is a page with its own slug, and `pageLink` and `writePage` add the viewport after the URL ("at 390×844", `viewportLabel`);
- per page with issues (`writePage`), **each Report cause once**: `gatherPages` folds the same selector seen in several browsers and hosts into one `issue`, whatever title each browser's cause has, and the issue's title joins their title parts in order ("Height differs + Width differs + Overflows downwards"; backlog B39); two Report causes of one result on the same selector (two elements inside one shadow tree, or two elements a selector cut at 5 segments does not tell apart) stay two issues, each folded with the cause in the same position among another result's causes on that selector (backlog B15); ranked by the best position any result gave it, at most 5 per page, then "…and N more issues on this page". Each issue lists where it is (the baseline box's distance from the top of the page, or "at the top of the page"), every browser with how the element differs, under "Missing in" instead of "Seen in" when the element is only in the baseline (its kind is `only-in-<baseline>`; backlog B40) (`describeDelta`: "12 px wider", "2 more lines", "moved 4 px right"; `writeSeenIn` puts browsers that differ by the same amount on one line and names the baseline once), what a visitor sees (`consequenceText`), the knowledge-base explanation and fix when there is one, and up to 3 other instances. A `diverged` result gets a note that its differences may not be real; Info causes are counted in one line;
- **Not checked**: a table of skipped engines, failed captures and unreachable pages, with the reason. `shortReason` keeps a skip reason to one line: a browser that died on launch becomes "the browser exited before it was ready", with a hint about `OMNISNAP_NO_SANDBOX=1` when its output mentions the sandbox, and any other reason is cut at its first ` | ` and at 160 characters; summary.json and the report keep the whole reason (backlog B41);
- links to the full report and the workflow run, and the footer "Report only: Omnisnap never fails a build", with the version.

The comment starts with the marker `<!-- omnisnap-report -->` ([`comment.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/comment.go)), which is how the Action finds its own comment and updates it in place on every push. GitHub caps comments at 65,536 characters; the body is cut at a line boundary under the limit (default 65,000) with a pointer to the report, and the links and footer are always kept.

## Tests

- [`merge_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/merge/merge_test.go): three hosts, order independence over inputs with different engines, outputs and tool versions in four orders (`TestMergeOrderIndependent`), the version order (`TestCompareVersions`), the conflicts, renamed ids that skip the inputs' own (`TestRenameHostsReservesInputIDs`), `Apply` refusing a duplicate destination (`TestApplyRefusesADuplicateDestination`), two Linux machines told apart by their host ids (`TestMergeTwoLinuxMachinesByHostID`), bundles at two viewports giving one page per viewport with each result's viewport kept, and a one-viewport bundle conflicting with them (`TestMergeTwoViewports`), `Apply` writing files and the summary. The bundles are built in the test.
- [`comment_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/comment_test.go): the rendering (one issue across two browsers, listed once; two causes inside one component, two rows, `TestRenderCommentTwoCausesInOneComponent`), the clean, not-checked, diverged and empty cases, two viewports (`TestRenderCommentTwoViewports`), the wording found on a consumer's pull request (`TestRenderCommentReadsAsWritten`, `TestNamePagesKeepsSlugsThatWouldClash`), `describeDelta`, truncation, flags before or after the bundle.

## Spec

[`specs/SPEC-merge.md`](https://github.com/GerMP21/Omnisnap/blob/main/specs/SPEC-merge.md) and the comment section of [`specs/SPEC-ci-action.md`](https://github.com/GerMP21/Omnisnap/blob/main/specs/SPEC-ci-action.md).

## Source files

- [`internal/merge/merge.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/merge/merge.go): `Merge` and `Apply`
- [`internal/cli/merge.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/merge.go): `omnisnap merge`
- [`internal/cli/comment.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/comment.go): `omnisnap comment` and `RenderComment`
