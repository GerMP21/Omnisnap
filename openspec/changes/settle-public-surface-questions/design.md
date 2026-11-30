# Design

## Context

See proposal.md for why each row needs an answer before `v0.3.0`. What shapes the answers:

- **What counts as public** (`specs/CONVENTIONS.md`, "Versioning"): the CLI's flags and exit codes, the bundle and job schemas, the `--json` progress events, the Action's and `report.yml`'s inputs, and the npm and PyPI APIs. A patch may add optional fields, flags or inputs, and the file at an existing schema URL only ever gains optional properties. The PR comment's markdown and the human output are not on the list.
- **The progress schema already allows new event types.** `schema/progress.schema.json` (`progress/1.json`) checks known types and says "unknown types are valid and must be ignored by consumers", and `SPEC-bundle-schema.md` success criterion 4 tests a consumer that ignores one. So a new event type is additive by the schema's own contract.
- **Every row decided "now" ships in `v0.3.0`.** The owner put this change into `v0.3.0-rc.1` (2026-11-29). A "now" answer is therefore part of the first stable release, before the `0.3.x` promise starts, and if it changes behaviour it is a change from `v0.2.0-rc.5` and from `0.1.x` that `docs/release-notes/v0.3.0.md` must name, with what a user has to do. Before the stable, a candidate may still change the surface; after it, only additive changes until `0.4.0`.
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
- Each of the eleven rows has a recorded answer in its spec before `v0.3.0` is tagged, and B7 can close.
- An answer "additive, later" names the additive form, so the patch that adds it needs no new decision about compatibility.
- An answer "now" that changes behaviour is implemented, tested and named in the `v0.3.0` release notes.

**Non-Goals:**
- Implementing the "additive, later" rows.
- Re-deciding rows 6 and 10, which other decisions answered.
- Questions that change no public surface (B7, "Not in this item").

## Decisions

Each row's options, what each answer changes, and the recommendation. The owner decides every row in task 1.1; the specs and tasks of this change follow the recommendations, and a different answer revises them first.

### Row 1. Warnings as a progress event

- **Now:** add a `warning` event type to `progress/1.json` (`{"type": "warning", "message": ..., "engine"?: ..., "page"?: ...}`) and emit the four human-only messages as events in v0.3.0-rc.1. Changes: the progress schema gains a known type, `internal/schema/progress.go` a constructor, `--json` streams gain lines. Consumers that follow the schema ignore it.
- **Additive, later:** the same event in a `0.3.x` patch. Changes nothing now.
- **Recommendation: additive, later.** The schema already makes a new type additive, so there is no deadline, and v0.3.0-rc.1 carries enough already. Recorded form: "a new `warning` event type; consumers already ignore unknown types".

### Row 2. Full evidence in `findings.json`

- **Now:** add perception events and ink per cause in v0.3.0-rc.1. Changes: the file's size and the pipeline's writer; no published schema.
- **Additive, later:** new optional fields in a patch.
- **Recommendation: additive, later.** The compact shape still has no consumer outside the viewer and the lab (status report). Recorded form: "`findings.json` only gains fields within a schema major; full evidence would be new optional fields per cause". The owner may also want to say whether `findings.json`, which has no schema file, is under the `0.3.x` promise; the recommendation is yes, as part of the bundle, with "only gains fields" as the rule.

### Row 3. Host ids on merge

- **Now:** a `--host-id <label>` flag on `<url>` and `run` that sets `machine.id` in `host.json` and every result's `host.id`, which merge already prefers over `<os>-<arch>`.
- **Additive, later:** the same flag in a patch. The field exists in `host.schema.json` (`machine.id`, optional), so only a flag is added.
- **Recommendation: answer the question by the code, and the flag additive, later.** Host ids are `<os>-<arch>` unless the bundle names its machine; `--rename-hosts` covers two machines of one kind. The local multi-machine case has not turned up.

### Row 4. Merge deduplicates findings in the comment

- **Recommendation: answered by the code.** The comment lists each Report cause once per page, with the browsers and hosts that show it (1ea9ef4, 2026-11-24). The comment format is not on the public-surface list, so later changes to it need no minor either.

### Row 5. A config file

- **Now, flags and job files only:** record that `0.3.x` reads no config file. Changes nothing in code.
- **Now, add `omnisnap.json`:** a project file read by `omnisnap <url>`, below flags and above defaults. Changes: a new input to every run, its schema, precedence rules, wrappers and the Action.
- **Additive, later:** a config file in a patch.
- **Recommendation: now, flags and job files only for `0.3.x`.** A config file read automatically is not purely additive: a project that already has an `omnisnap.json` (for example its job file, which `omnisnap run omnisnap.json` reads today) would see `omnisnap <url>` change behaviour in that directory. If one is ever wanted, it is a `0.4.0` question with its own name and precedence.

### Row 6. Only Blink: exit 2

- **Recommendation: answered by `align-specs-with-code`** (exit 0 with the install hint; the spec is corrected). Reversing it now would make a working single-family run fail, a **BREAKING** exit-code change, and the owner chose the spec correction.

### Row 7. Small pages as bot walls

- **Now, keep the 50-element rule:** record it as the `0.3.x` rule. Changes nothing in code.
- **Now, narrow it:** count a small page as a bot wall only with blocked requests or a challenge title. Changes which pages are compared and the comment's Not checked table in v0.3.0-rc.1, needs a title and blocked-request signal at the baseline's run a in `internal/capture/policy.go`, and `e2e-report.yml` would need another rejected page.
- **Later:** narrowing in a patch changes which pages are compared, which is a meaning change, so it is `0.4.0`, not `0.3.x`.
- **Recommendation: now, keep the rule for `0.3.x`.** It is crude but predictable, `--allow-small-pages` is the documented way out, and narrowing it well needs data from real bot walls that no change has collected. Narrowing goes to `0.4.0` as a backlog item if the owner wants it.

### Row 8. Discovery lists browsers it cannot drive

- **Recommendation: answered by the code.** Such browsers are listed, with a note when discovery can tell without running anything; the run's launch then fails and reports the engine as failed and skipped. Discovery never runs `safaridriver` to ask (`SPEC-discovery.md`, the 2026-11-19 hang).

### Row 9. Viewports beyond 1280×800

- **Now, one viewport per job:** record that `0.3.x` captures one configurable viewport per job, and several viewports take several jobs (and several bundles). Changes nothing in code.
- **Now, several viewports per job:** a `viewports` job field and a viewport per result in `summary.json`. Not additive in practice: consumers that read one result per page, engine and host would see several.
- **Recommendation: now, one viewport per job.** Several viewports per job is a `0.4.0` question.

### Row 10. WebKitGTK as "same-engine only"

- **Recommendation: answered by B19 (won't do).** Compared, with its viewport note; recorded by `align-specs-with-code` in `SPEC-capture.md` §1 and `SPEC-drivers.md`.

### Row 11. Interrupts exit 4

- **Now, 130:** an interrupt exits 130, on every OS and for every signal Omnisnap stops on. 4 means only a bug. Changes: `internal/cli/exit.go`, the four interrupt returns in `runJob`, the error mapping of the other commands that take the context (`browsers`, `install`, `uninstall`, `check-fonts`, `report`, `merge`, `warm`), the tests that assert 4, and every document that lists the exit codes. **BREAKING** against `v0.2.0-rc.5` and `0.1.x`: a caller that reads 4 as "interrupted" must read 130.
- **Keep 4:** record that interrupts share 4 with internal errors through `0.3.x`. Changes nothing in code; a `0.4.0` could still split them.
- **Later (0.4.0):** splitting the codes after `v0.3.0` is a meaning change, so not in a patch.
- **Recommendation: now, 130.** 4 tells the user "a bug, please report it", which is wrong for a Ctrl-C, and it is the last chance before the promise. 130 (128 + SIGINT) is what shells report for a Ctrl-C, so CI logs and scripts already read it as "interrupted". One code for every stop signal, because `signal.NotifyContext` does not say which signal cancelled the context, and a SIGTERM or SIGHUP is as much an interrupt to the caller as a Ctrl-C. The message changes from "context canceled" to "interrupted: run the same command with --resume to finish the job", on stderr and in the `--json` `error` event.

  *Alternative:* 128 + the signal number (130, 143, 129). Rejected: it needs the signal itself, not a cancelled context, and Windows has no signal numbers. *Alternative:* a new small code (5). Rejected: 130 is the convention callers already know.

### Recording format

Each answer replaces its question in the spec's Open questions with the struck-through question and the answer, as `SPEC-ground-truth.md` and `SPEC-triage.md` do today: `- ~~<question>~~ Answered 2026-MM-DD (backlog B7, change settle-public-surface-questions): <answer>. <"Additive, later: <form>." or "Decided for 0.3.x.">`. A "now" answer that pins behaviour also lands in the spec's body (the exit-code table, the flags paragraph, the failure policy), not only in Open questions.

## Risks / Trade-offs

- [Exit 130 breaks a caller that checks for 4 after Ctrl-C] → the change ships in a candidate, before the stable; the `v0.3.0` release notes name it under Upgrading; the wrappers pass the code through unchanged, and the Action reports any non-zero exit as a warning.
- [The owner answers a row differently from the recommendation] → task 1.1 comes first, and the change's specs and tasks are revised before any implementation task of that row starts.
- [`align-specs-with-code` has not written rows 6 and 10 when this change records B7] → tasks 2.6 and 2.10 check its edits and, if they are missing, record the answer here with a pointer to that change, so B7 never closes without them.
- [Recording "now: keep" for rows 5, 7 and 9 closes a door] → each says the later option is a `0.4.0` question, so the door stays open for a minor.

## Migration Plan

- Rows without code: spec and record edits only; nothing to migrate.
- Row 11, if decided "now": lands on `dev`, ships in `v0.3.0-rc.1`. The v0.3.0-rc.1 and `v0.3.0` release notes name it. Rollback: revert the exit-code commit; the specs' table goes back to 4 with it.

## Open Questions

Every row above is an owner decision, taken in task 1.1. The recommendations, in short:

- Rows 1 (warnings event), 2 (`findings.json` evidence) and 3 (`--host-id`): additive, later.
- Rows 5 (no config file), 7 (the 50-element rule) and 9 (one viewport per job): decide now, keeping today's behaviour for `0.3.x`.
- Row 11 (interrupts): decide now, exit 130, **BREAKING** in `v0.3.0`.
- Rows 4 and 8: answered by the code; rows 6 and 10: answered by `align-specs-with-code` and B19, unless the owner reverses them.
- For row 2, also: is `findings.json`, which has no schema file, under the `0.3.x` promise? Recommendation: yes, "only gains fields".

Observed while checking row 7, not part of B7: a page the bot-wall rule rejects gets results with status `failed` and the warning "capture missing: not captured" in `summary.json` (the `v0.2.0-rc.5` release run's merged report, run 46197887129, `01-card-width.html` on all three hosts), while `summary.schema.json` describes `unreachable` as "the baseline failed or a bot wall". This is a spec-versus-code mismatch, now backlog B29, not for this change.
