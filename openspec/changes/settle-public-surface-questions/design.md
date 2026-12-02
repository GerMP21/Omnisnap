# Design

## Context

See proposal.md for why each row needs an answer before `v0.3.0`. What shapes the answers:

- **What counts as public** (`specs/CONVENTIONS.md`, "Versioning"): the CLI's flags and exit codes, the bundle and job schemas, the `--json` progress events, the Action's and `report.yml`'s inputs, and the npm and PyPI APIs. A patch may add optional fields, flags or inputs, and the file at an existing schema URL only ever gains optional properties. The PR comment's markdown and the human output are not on the list.
- **The progress schema already allows new event types.** `schema/progress.schema.json` (`progress/1.json`) checks known types and says "unknown types are valid and must be ignored by consumers", and `SPEC-bundle-schema.md` success criterion 4 tests a consumer that ignores one. So a new event type is additive by the schema's own contract.
- **The owner decided every row on 2026-11-30** (task 1.1): rows 1, 2, 3, 5, 7, 9 and 11 "now", rows 4, 6, 8 and 10 as answered elsewhere, with the forms in Decisions below. **Every row decided "now" ships in `v0.3.0`.** The owner put this change into `v0.3.0-rc.1` (2026-11-29). A "now" answer is therefore part of the first stable release, before the `0.3.x` promise starts, and if it changes behaviour it is a change from `v0.2.0-rc.5` and from `0.1.x` that `docs/release-notes/v0.3.0.md` must name, with what a user has to do. Before the stable, a candidate may still change the surface; after it, only additive changes until `0.4.0`.
- **Two rows were answered elsewhere on 2026-11-29**, unless the owner reverses them: "only Blink: exit 2" by change `align-specs-with-code` (the code exits 0 with a hint, and the spec is corrected to match), and "WebKitGTK as a same-engine-only engine" by B19 (won't do: a WebKitGTK lane that cannot be sized keeps being compared, with its viewport note; `SPEC-capture.md` §1 and `SPEC-drivers.md` say so). This change records those answers in B7 and checks that the specs carry them; it does not write them again.
- **Where each question lives.** The dated status report `docs/status-2026-11-19.md` is a record and is not edited (the same call as `fix-windows-firefox-install` task 5.3). Its two rows about the bundle (warnings, `findings.json`) are recorded in `SPEC-bundle-schema.md`'s Open questions, which today say "None.". Its bot-wall row is recorded in `SPEC-capture.md`, which owns the rule.

What the code does today, per row (checked at `44d8299`):

| # | Row | Today |
|---|---|---|
| 1 | Warnings as a progress event | Four messages are human-only (`r.event(nil, ...)`): the font check's warnings (`internal/cli/fonts.go:109`), skipped engines (`run.go:60`), the single-family hint (`run.go:113`) and the `--resume` skips (`run.go:204`). With `--json` they are dropped. Per-result warnings are in `summary.json` (`results[].warnings`). |
| 2 | Full evidence in `findings.json` | `<slug>/findings.json` (`internal/pipeline/findings.go`) holds per engine pair the causes with `nodeId`, `side` and `fingerprint`, symptoms, warnings, dynamic and blocked regions, stats and the model's features. It has no JSON Schema file. Perception events and ink are not in it. |
| 3 | Host ids on merge | `omnisnap run` never sets `host.json`'s `machine.id` (`bundle.go:172`), so merge uses `<os>-<arch>` (`internal/merge/merge.go:271`, `hostID`), and two bundles from the same `<os>-<arch>` need `--rename-hosts` (which appends `-2`, `-3`). `report.yml` merges with `--rename-hosts`. |
| 4 | Merge deduplicates findings in the comment | `RenderComment` (`internal/cli/comment.go`, `gatherPages`) keys a Report cause by page, title and selector across every host and browser, and lists the browsers that show it under "Seen in". Since 1ea9ef4 (2026-11-24). |
| 5 | A config file | None is read. Settings come from flags, the job file of `omnisnap run`, and defaults (`internal/cli/options.go`). |
| 6 | Only Blink: exit 2 | Exit 0 with a hint (`run.go:105-114`, `TestSingleFamilyHint`); exit 2 only without a usable baseline. |
| 7 | Small pages as bot walls | A baseline run a under 50 elements marks the page unreachable (`internal/capture/policy.go`, `botWallNodes`), with `--allow-small-pages` to turn it off. `e2e-report.yml` relies on it: `01-card-width` (47 elements) is rejected on every host. |
| 8 | Discovery lists browsers it cannot drive | Listed, with a note where discovery can tell: "safaridriver not found", "WebKitWebDriver not found: cannot be driven" (`internal/discovery/darwin.go:147`, `linux.go:229`). A Safari whose driver is not enabled is listed without a note, since checking would mean running `safaridriver` (`platform_darwin.go`); its launch fails with an error naming `safaridriver --enable`, the run reports the engine as failed, and `summary.json`'s `skipped` records "launch failed: ...". |
| 9 | Viewports beyond 1280×800 | One viewport per job, from `--viewport` or the job's `viewport`: width 200 to 2560, height 200 to 16000, scale factor up to 4 (`options.go:211`, `job.schema.json`); default 1280×800. |
| 10 | WebKitGTK as "same-engine only" | Compared, with its viewport note (B19). |
| 11 | Interrupts exit 4 | Every interrupt path in `runJob` returns `ExitInternal` (4) after `r.fatal(ctx.Err())`, which prints "context canceled" (`run.go:118`, `:138`, `:150`, `:187`); `TestInterruptBetweenGroups` asserts 4. Other commands map any error, a cancelled context included, to 4. |

## Goals / Non-Goals

**Goals:**
- Each of the eleven rows has a recorded answer in its spec before `v0.3.0` is tagged, and B7 closes.
- Each "now" row is implemented, tested on the three OSes and named in the `v0.3.0` release notes, so the `0.3.x` promise covers it from the first stable.
- Everything a "now" row adds at an existing schema URL is an optional property, and every changed behaviour has a way back (a flag) or is named **BREAKING**.

**Non-Goals:**
- Re-deciding rows 4, 6, 8 and 10.
- Questions that change no public surface (B7, "Not in this item").
- Backlog B29 (a rejected page's results have status `failed`), though row 7 touches the same code: it stays its own item.

## Decisions

The owner's answers (2026-11-30) and the form each takes. Rows 4, 6, 8 and 10 are recorded as answered: row 4 by the code (1ea9ef4), row 6 by `align-specs-with-code` (exit 0 with the install hint), row 8 by the code (listed, with a note where discovery can tell, `safaridriver` never run to ask), row 10 by B19 (won't do).

### Row 1. Warnings as a progress event: now

- A known event type in `progress/1.json`: `{"ts", "type": "warning", "message", "engine"?, "page"?}`. `internal/schema/progress.go` gains `Warning` and a constructor.
- The four messages that `r.event(nil, ...)` prints today become `r.warn(...)`, which prints the same human line and, with `--json`, emits the event: the font check's warnings (`fonts.go:109`), skipped engines (`run.go:73`, with `engine`), the single-family hint (`run.go:130`) and the `--resume` skips (`run.go:229`, with `page`). The human output does not change.
- Additive by the schema's contract ("unknown types are valid and must be ignored"); the wrappers' `onProgress` / `on_progress` callbacks receive the new events and their types gain `WarningEvent`.

*Alternative:* additive, later (the recommendation). The owner chose to ship it in `v0.3.0`.

### Row 2. Full evidence in `findings.json`: now, with a schema

- Each cause in `<slug>/findings.json` gains two optional fields where the pipeline computes them: `perception` (`{"events": [{"type", "edge"?, "axis"?, "from"?, "to"?}], "score": number|null}`, `internal/triage/evidence/perception.go`) and `ink` (`{"agreement", "ink", "floor", "observable"}`, `internal/appearance/ink.go`). Today both are computed in `internal/pipeline/diff.go` and dropped.
- A published schema `schema/findings.schema.json` with `$id` `https://omnisnap.org/schema/findings/1.json`, written from `pipeline.FindingsFile`, with a round-trip test like the other schemas' and every existing field described. The site's schema list picks it up from `schema/` (`tools/site/build.py`), and `findings.json` gains a `$schema` field naming it.
- `findings.json` is under the `0.3.x` promise as part of the bundle: within `findings/1.json` it only gains optional fields. `SPEC-bundle-schema.md` lists it with the other files.
- Size: perception adds a few short events per cause and ink four numbers; task 6.1 measures the growth on a planted bundle and records it.

*Alternatives:* additive, later (the recommendation); evidence without a schema file (the owner asked for the schema so the promise can be checked).

### Row 3. Host ids: now

- `--host-id <label>` on `omnisnap <url>` and `omnisnap run`, and the job field `hostId`, set `host.json`'s `machine.id` and every result's `host.id`. The label follows the slug rule (lowercase letters, digits, `.`, `_`, `-`, up to 40 characters); anything else exits 1 (usage) before discovery.
- Merge already prefers `machine.id` to `<os>-<arch>` (`internal/merge/merge.go`, `hostID`), so merge does not change; two bundles with the same id still need `--rename-hosts`.
- The wrappers gain `hostId` / `host_id` (the job field). The Action and `report.yml` do not: their runners are told apart by `<os>-<arch>`.

### Row 5. A config file: now, `omnisnap.config.json`

- **Name and place:** `omnisnap.config.json` in the working directory; parent directories are not searched. `--config <path>` reads that file instead (an error if it is missing), `--no-config` reads none. The name is not `omnisnap.json`, which projects already use for job files (`omnisnap run omnisnap.json`).
- **Contents:** the job file's settings without `pages` and `output`: `engines`, `baseline`, `runs`, `viewport` or `viewports`, `timeouts`, `probes`, `fontParity`, `neutral`, `hostId`, plus `$schema`. A new schema `schema/config.schema.json` (`config/1.json`) reuses `job/1.json`'s definitions; an unknown field or a value outside the bounds exits 1 (usage), naming the file.
- **Precedence:** flags, then the job file (for `run`), then the config file, then the built-in defaults. The run says which config file it read: a line in the human output and the `job` event's new optional `config` field (the path).
- **Who reads it:** the CLI, so the wrappers and the Action read the file in the directory they start the binary in. The wrappers gain `config` (a path, or `false` for `--no-config`). The Action and `report.yml` read the repository's file from the workspace; their `README`s say so.
- **BREAKING** in the sense that a project with an `omnisnap.config.json` gets its settings applied; no released version wrote or read that name.

*Alternatives:* the file `omnisnap.json` (clashes with job files); searching parent directories (rejected by the owner); flags and job files only (the recommendation).

### Row 7. Small pages as bot walls: now, by title

- **The rule:** when the baseline's first run renders fewer than 50 elements **and** its title, trimmed, is empty or matches the challenge and error list, the page is unreachable as a bot wall. Otherwise a small page is compared, and its results carry the warning `small page: N elements on the baseline`. `--allow-small-pages` still turns the rule off.
- **The list** (case-insensitive substrings, in `internal/capture/policy.go`, each with a crawl example): `just a moment` (chatgpt.com), `attention required` (sourceforge.net), `access denied` (adobe.com), `forbidden` and `403` (launchpad.net), `429`, `too many requests` (torob.com), `503`, `service unavailable` (lookmovie2.to), `captcha` (2gis.com), `are you a robot` (redfin.com), `confirm you are human` (siemens.com), `client challenge` (slideshare.net), `request could not be satisfied` (checkpoint.com), `has been blocked` (uidai.gov.in), `temporarily unavailable` (sedo.com).
- **The data** (the 500-site crawl, `crawl/crawl-out`, captured with `--allow-small-pages`, measured 2026-11-30): 78 of 467 baselines had under 50 elements. Replayed with this list, the rule rejects 49 walls by title and 6 blank shells with no title (2 to 13 elements: goodreads.com, latimes.com, odoo.com, deepseek.com, the two Mercado Libre sites), and compares 23. Of those 23, 20 are real small pages (fast.com, fedex.com, canada.ca, pandora.com, Best Buy's country picker, five parked "Domain Information" pages, among others) and 3 look like walls the list misses: nytimes.com (3 elements, titled with its domain), state.gov ("Technical Difficulties") and gosuslugi.ru ("Ошибка", "Error"). Task 7.2 replays the implemented rule on the same captures and records the split again.
- **Why title and not `blocked`:** the capture's `blocked` count was 0 on all 78 (it counts requests the warmed profile blocks, not a wall), and the document's HTTP status is not recorded. The title is in every capture's `meta.title`.
- **What changes for users:** a real small page is compared where it was rejected. A wall whose title is not on the list and has 1 to 49 elements is now compared too and may report noise; the list grows in a patch (a fix, not a meaning change: the rule says "a challenge or error title").
- `e2e-report.yml` relied on `01-card-width` (47 elements, titled "01-card-width") being rejected to cover the comment's "Not checked" table. A planted `testdata/planted/bot-wall.html` (about 20 elements, titled "Just a moment...") takes that role; `01-card-width` is then compared on every host.

*Alternatives:* the title list only, comparing untitled pages (lets blank shells through); a lower threshold (still rejects real pages, still misses walls of 30 to 49 elements); keeping the rule (the recommendation).

### Row 9. Viewports: now, several per job

- **Input:** the job's `viewports` (a list of 1 to 8 viewports, each within today's bounds; mutually exclusive with `viewport`), the config file's, or `--viewport` repeated (`--viewport 1280x800 --viewport 390x844`). A flag replaces the job's list, as it replaces `viewport` today. Duplicates exit 1 (usage).
- **Slugs:** with one viewport, slugs are unchanged. With more than one, every page's slug gets `--<w>x<h>`, plus `-<dpr>x` when the scale factor is not 1 (`example.com--390x844`, `example.com--390x844-3x`), the base trimmed so the slug stays within 100 characters. The suffix uses only characters the published slug pattern allows (`^[a-z0-9][a-z0-9._-]{0,99}$`), so no schema pattern changes; `@` was the owner's example, and `--` keeps it inside the pattern. Two pages whose slugs collide after the suffix exit 1, as duplicate slugs do today.
- **Captures:** each engine group captures every page at every viewport: the page loop runs over (page, viewport), each with its own slug directory, reachability decision and `--resume` state. The browser is resized between viewports through the drivers' existing viewport setting, not relaunched.
- **Results:** each result gains an optional `viewport` (the viewport object), `summary.json`'s `job` gains `viewports` when there is more than one, and `job.viewport` stays the first, so a reader of `job.viewport` keeps working.
- **Downstream:** merge, the report and the comment key pages by slug, so each page and viewport is one row and nothing else changes. The comment and the report show the viewport next to the URL when a result has one.
- **Action and `report.yml`:** a `viewports` input, a newline-separated list of `WxH` (empty: the default viewport), written into the job file the action builds. The wrappers gain `viewports`.
- **Cost:** wall time grows with the number of viewports; the docs say so, and the Action's input description names the cost.

*Alternatives:* nesting `<slug>/<viewport>/` (every bundle reader changes); one viewport per job (the recommendation).

### Row 11. Interrupts: now, 130

- An interrupt exits 130, on every OS and for every signal Omnisnap stops on; 4 means only a bug. Changes: `internal/cli/exit.go` (`ExitInterrupted = 130`), the four interrupt returns in `runJob`, one helper that maps a cancelled context to 130 for the other commands, the tests that assert 4, and every document that lists the exit codes. The message changes from "context canceled" to "interrupted: run the same command with --resume to finish the job", on stderr and in the `--json` `error` event.
- One code for every stop signal, because `signal.NotifyContext` does not say which signal cancelled the context. *Alternatives:* 128 + the signal number (needs the signal itself; Windows has none); a new small code (5).

### Recording format

Each answer replaces its question in the spec's Open questions with the struck-through question and the answer: `- ~~<question>~~ Answered 2026-11-30 (backlog B7, change settle-public-surface-questions): <answer>.` A "now" answer also lands in the spec's body (the exit-code table, the flags paragraph, the failure policy, the bundle's file list), not only in Open questions.

### Order

The rows are independent; each is its own task group with its own tests. The order inside the change is by risk to the candidate: row 11 and row 1 (small, contained), row 3, row 2, row 7, row 5, row 9 (largest, touches the page loop). Each group ends green on `go test ./...` before the next starts, so the change can ship with a group dropped if the owner decides so.

## Risks / Trade-offs

- [Seven features in one candidate delay `v0.3.0-rc.1`] → each row is its own task group and can land alone; if the candidate has to go out first, the owner can move a group to a later candidate before the stable (a "now" row must land before `v0.3.0`, not necessarily in rc.1). The hand-off task names what landed.
- [Exit 130 breaks a caller that checks for 4 after Ctrl-C] → named **BREAKING** in the release notes; the wrappers pass the code through; the Action reports any non-zero exit as a warning.
- [The narrowed bot-wall rule compares a wall it does not recognise] → the warning names the element count, the list is a constant that a patch extends, and `--allow-small-pages` is unchanged. Rejecting real pages, today's failure, was the worse error on the crawl.
- [A project's `omnisnap.config.json` changes a run nobody expected] → the run names the file it read (human line and the `job` event); `--no-config` skips it.
- [Several viewports multiply run time and bundle size] → opt-in; one viewport is the default and unchanged.
- [The slug suffix collides with a page whose own slug ends `--390x844`] → the existing duplicate-slug check exits 1 with both URLs.
- [`findings.json` grows] → measured in task 6.1; both fields are omitted where the pipeline has nothing.
- [`align-specs-with-code` has not written rows 6 and 10] → tasks 2.6 and 2.10 check, and record the answer here if it is missing.

## Migration Plan

- Every group lands on `dev` and ships in `v0.3.0-rc.1`; the rc.1 and `v0.3.0` release notes name the three **BREAKING** changes with what a user does: check for 130 after an interrupt; rename or pass `--no-config` for an unrelated `omnisnap.config.json`; pass `--allow-small-pages`, or nothing, for small pages that are now compared.
- Bundles written by `v0.2.0-rc.5` stay readable: every new field is optional, and one viewport keeps the old slugs.
- Rollback: revert a group's commit; nothing else depends on it, except that row 7's revert also reverts the `e2e-report.yml` page.

## Open Questions

None left from B7. The owner's answers are recorded in task 1.1 and History.
