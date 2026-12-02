# Proposal

## Why

`--neutral` is documented as "a fresh profile with Brave's Shields and Edge's tracking prevention turned off" (`SPEC-branded.md`, "`--neutral`"; `omnisnap --help`), but the code only changes a label. The only reader of the job's `neutral` field is `writeBundle` (`internal/cli/bundle.go:39`), which writes `profile: neutral` for every engine in `host.json`. The launch ignores it: `startBlink` (`internal/cli/env.go:89`) still copies a warmed template for a branded browser when one exists, and nothing changes a Brave or Edge setting. So a warmed Brave, with its blocking on, is labelled `neutral` (backlog B21, documentation audit 2026-11-29, History ZANZIBAR-93). A user who asks for neutral mode wants to see which differences are the engine's and which are the browser's blocking. Today they get the blocking and a label that says otherwise. The owner decided on 2026-11-29 that the real neutral launch ships in `0.3.0`, with the `0.2.0` candidates' docs calling the flag label-only until then. Since the 2026-11-30 replan there is no `0.2.0` stable: this change ships in `v0.3.0-rc.1`, and `release-v0-3-0` task 5.3 leaves the `--neutral` wording to it.

## What Changes

- **A neutral run never starts a Blink browser from a warmed template.** With `--neutral` (or `"neutral": true` in the job file), every Blink browser starts from a fresh temporary profile, even when a fresh template exists. The automatic first-use warm that `align-specs-with-code` adds in `v0.3.0-rc.1` is skipped too, because a neutral run would not use the template.
- **Brave's Shields and Edge's tracking prevention are turned off for the run.** Each is turned off with a per-profile setting or a launch switch that the browser is shown to honour, never with a machine-wide policy, and never in the user's own profile. Which settings these are is not known yet. Task 1.1 finds out, with the branded test page as the judge (design, Open Questions).
- **`host.json` records `neutral` only for an engine that actually ran neutral.** Under `--neutral`, a Blink browser started this way records `profile: neutral`. The label is set at launch, not copied from the job flag.
- **A browsers-tagged test proves it.** On `testdata/branded/trackers.html`, a warmed Brave refuses at least one tracker request (`ERR_BLOCKED_BY_CLIENT`) as shipped, and refuses none under the neutral launch. Edge is measured the same way and claimed only if it blocks as shipped.
- **BREAKING (behaviour, `0.3.0`):** in the `0.2.0` candidates, `--neutral` only labels results. From `0.3.0` it changes how branded browsers launch, so results of a neutral run can lose differences caused by blocked requests, and the `blockedBy` links that went with them. The `0.3.0` release notes say so and how to get the old behaviour: drop `--neutral`.
- **Not in this change:** recording profile `warm` when a template is copied. That moved to `align-specs-with-code` (owner, 2026-11-29), because its automatic warm makes the label matter in v0.3.0-rc.1. This change builds on that record and only adds the neutral case to it.

## Capabilities

### New Capabilities

- `neutral-profile`: what `--neutral` does to how each browser is launched (no template, no automatic warm, the branded blocking off), what it records in `host.json`, and how it is shown to work.

### Modified Capabilities

None. The only OpenSpec capability today is `website`. The profile record in `host.json` is the capability `host-engine-record`, which `align-specs-with-code` adds. If that change has been archived before this one is applied, the `host.json` requirement here becomes a MODIFIED delta of `host-engine-record` (design, Migration Plan). `specs/SPEC-branded.md` is updated in this change.

## Impact

- **Code:**
  - `internal/branded`: a new `neutral.go`, the per-browser settings, as `SPEC-branded.md`'s project structure already lists it.
  - `internal/process`: a way to start a fresh Blink profile with extra switches and seeded preferences.
  - `internal/cli`: `env.go` (`startBlink` and the launch take the neutral choice), `run.go` (no automatic warm under `--neutral`), `bundle.go` (the per-engine profile comes from the launch).
- **Public surface:**
  - The meaning of the existing `--neutral` flag and job field, from label-only to a real launch change (**BREAKING**, behaviour, `0.3.0`).
  - No new flag, schema field or progress event: `profile: neutral` is already in `host.schema.json`'s enum.
- **CI and the Action:** the Action does not pass `--neutral`, so its runs are unchanged. The browsers-tagged test runs where Brave or Edge is installed: the owner's machine, and the `windows-latest` branded job if it gains the test (task 4.2).
- **Docs:**
  - `specs/SPEC-branded.md` (the `--neutral` section, the testing strategy, a success criterion, the decision log).
  - `README.md` (the `--neutral` row and the branded paragraph), and the `0.3.0` release notes.
  - The developer wiki: `Branded-Browsers` (its "Where the code differs from the spec" entry goes, `neutral.go` joins `## Source files`), `Process-Management`, `CLI-and-Orchestration`, and every other page `grep -rl` finds.
  - `tasks/backlog.md` B21 points its Status line at this change.
- **Out of scope:** Firefox's own Enhanced Tracking Protection (design, Open Questions), Opera and Vivaldi (not discovered today), and machine-wide browser policies.
