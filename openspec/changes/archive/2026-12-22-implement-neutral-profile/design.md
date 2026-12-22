# Design

## Context

See proposal.md for why, and `specs/neutral-profile/spec.md` for the required behaviour. What the code does today (`44d8299`), and what `align-specs-with-code` adds in v0.3.0-rc.1 before this change lands:

- **The flag reaches one line.** `--neutral` sets `job.Neutral` (`internal/cli/options.go:148`). The only reader is `writeBundle` (`internal/cli/bundle.go:39`), which labels every engine `profile: neutral`, whatever its family.
- **Blink launches go through `startBlink`** (`internal/cli/env.go:89`). It looks up a fresh template with `branded.Find` and, when one exists, calls `process.StartBlinkTemplate`; otherwise `process.StartBlink`. Neither takes options: the switches are fixed in `blinkArgsMode` (`internal/process/blink.go`). The template lookup runs for any Blink browser id, not only Brave and Edge.
- **Profiles are temporary directories.** Every launch gets its own temp dir from `spawnEnv` (`internal/process/launch.go`), and the setup hook can write into the profile before the browser starts. Gecko already uses this hook: `StartGecko` writes `user.js` into the new profile (`gecko.go:70`). Nothing writes a Blink profile's `Default/Preferences` today.
- **The launch does not know the job.** `env.launch` is `func(ctx, discovery.Browser) (engine, error)`, called from `runJob` (`run.go:126`) and from the crash relaunch (`restart.go:46`).
- **The branded browser tests exist.** `internal/branded/warm_browsers_test.go` (`browsers` tag) has `blockedCount`, which opens `testdata/branded/trackers.html` from a local server and counts `ERR_BLOCKED_BY_CLIENT` failures. `TestWarmTemplateBlocksTrackers` shows a fresh Brave blocks 0 and a warmed one at least 1. `TestEdgeTrackingPrevention` measured 0 for Edge headless and headed on Linux (SPEC-branded, 2026-11-18). CI runs the package with the `browsers` tag on `windows-latest` ("Branded blocking (Edge)") and keeps the log as the `branded-blocked` artifact.
- **From `align-specs-with-code` (v0.3.0-rc.1, planned):** a run that includes Brave or Edge without a fresh template warms one first, with a `warm` progress event. `host.json` records the profile each engine really ran with: `warm` when a template was copied, else `fresh`, with the template's component versions. This change builds on that per-engine record, whatever shape that change gives it.
- **Rules:** SPEC-process: "Ask first: changing any launch flag or pref", and "Never: touch the user's real profile or default data dirs". CONVENTIONS "Dependencies": standard library first. A preferences file is JSON, written with `encoding/json`.

## Goals / Non-Goals

**Goals:**
- `--neutral` does what its help line says for Brave and Edge, and the record says what each engine really ran with.
- Nothing changes for a run without `--neutral`.
- Every setting used is shown to work by the branded test page, on the browser versions at hand, not taken on trust.

**Non-Goals:**
- Turning off Firefox's Enhanced Tracking Protection or Safari's Intelligent Tracking Prevention (Open Questions).
- Machine-wide policies (Windows registry, `/etc/opt/edge/policies`, `/etc/brave/policies`, macOS managed plists), which need administrator rights and outlive the run. SPEC-process forbids writing outside the temp root.
- Opera and Vivaldi, which discovery does not find today.
- A neutral warm or a neutral template. A neutral profile is always new.

## Decisions

### 1. The neutral choice travels with the launch, not the bundle

`env.launch` gains a launch-options argument carrying `Neutral`. `runJob` passes the job's value, and `restartable` keeps it, so a crash relaunch is neutral too. The engine reports the profile it started with (`neutral`, `warm` or `fresh`) through the per-engine record `align-specs-with-code` introduces. `writeBundle` writes that record instead of deriving it from `job.Neutral`.

Under `--neutral`:
- **Blink** starts with `process.StartBlink` plus the neutral settings, never `StartBlinkTemplate`, and records `neutral`. Chrome and Chromium are included: they also start from a new profile with nothing turned on.
- **Gecko and WebKit** are launched as today and record `fresh` (Open Questions).

*Alternatives:*
- Keep labelling every engine `neutral` from the job flag, as today. Rejected: the label is the bug, and it would again say something no launch did.
- Read a global or an environment variable in `startBlink`. Rejected: the launch must stay a function of its inputs so the fake-environment tests can check it.

### 2. No automatic warm under --neutral

`runJob`'s first-use warm, from `align-specs-with-code`, is skipped when the job is neutral. A neutral run would not copy the template, so a warm would only cost time and network for nothing. Without `--neutral`, the warm is unchanged.

### 3. Settings come from one table in `internal/branded/neutral.go`

`neutral.go` holds `NeutralLaunch(browserID string) (switches []string, prefs map[string]any)`, one entry per browser id: `brave`, `edge`, and an empty entry for the rest. Each entry carries a comment with its source and the date and versions task 1.1 checked it on.

`internal/process` gains `StartBlinkWith(ctx, exe, root, BlinkOptions{Switches, Prefs})`. Its setup hook writes `Prefs` as `<profile>/Default/Preferences` before the browser starts, the way `StartGecko` writes `user.js`, and appends `Switches` after the fixed ones. `StartBlink` becomes `StartBlinkWith` with empty options, so the switches of a non-neutral launch are unchanged by construction.

Which switches or prefs go in the table is decided by task 1.1's measurements, not here (Open Questions). Task 1.1 tries these candidates, none of them assumed to work:

- **Both:** Chromium's `--disable-component-update` switch. Brave's ad-block lists and Edge's Trust Protection Lists arrive as components, so a fresh profile that cannot fetch them may block nothing. That is the spike's "fresh Brave blocks 0", made deliberate. Whether Brave ships a built-in default list that this misses is part of what task 1.1 measures.
- **Brave:** a profile preference that sets Shields' default to off for every site, if Brave reads one from a seeded `Preferences` file. Its name has to be found in Brave's source or a profile changed by hand in `brave://settings/shields`, not guessed.
- **Edge:** the profile preference behind `edge://settings/privacy`'s "Tracking prevention: Off". It is found the same way: change the setting in a scratch profile and diff its `Preferences` file. Edge's `TrackingPrevention` policy is not a candidate; it is machine-wide (Non-Goals).

A candidate goes in the table only if the browsers test (task 3.1) shows it turns the blocking off and the same browser blocks with the candidate removed.

**Measured (task 1.1, 2026-11-30, Brave 158.1.100.59 and Edge 157.0.4341.60 on Linux):**

| Id | Switches | Prefs | Why |
|---|---|---|---|
| `brave` | none | `profile.content_settings.exceptions.shieldsAds` and `.trackers`, each `{"*,*": {"setting": 1}}` | What "Trackers & ads blocking: Disabled" writes. From a warmed template they take the blocked count from 1 to 0; a fresh profile with them still blocks 0 after 90 s, when a plain fresh profile has fetched its lists and blocks 1. |
| `edge` | none | none | Edge as shipped blocked 0 on Linux, headed or not, so nothing can be shown to work. The candidate key is `enhanced_tracking_prevention.enabled` = `false` (from `edge://settings/privacy`); it is added once the Windows artifact shows Edge blocking as shipped and not with the key. |
| any other id | none | none | |

`--disable-component-update` also gave 0 for Brave, but it is left out: it stops every component, not only the blocking lists, and the prefs alone already give 0 with the lists present. The guessed `braveShields` exception did not work (1 blocked). Brave's `cosmeticFilteringV2` exception is left out because a new profile drops it on first start and its effect could not be observed (task 1.1).

*Alternatives:*
- Turning Shields off through DevTools at run time. Rejected: no CDP domain for Shields or tracking prevention is known, and a per-page call would race the page's first requests.
- `--disable-extensions` or a blanket `--disable-features=...`. Rejected unless task 1.1 shows it is the only working option: it changes more than the blocking, and SPEC-process asks for each launch flag to be justified.

### 4. Proof on the branded test page, both directions

The `browsers`-tagged tests in `internal/branded` grow one helper call: `blockedCount` gains a mode that starts the browser through `NeutralLaunch`. For Brave, warm a template, then assert three things on `trackers.html`: the template blocks at least 1, a neutral launch blocks 0, and the template still blocks after the neutral run (nothing was written back). For Edge, the same comparison, headed where the platform allows (Edge's tracking prevention is off under `--headless`). When Edge as shipped blocks 0, the test skips with that number, as `TestEdgeTrackingPrevention` does, rather than claiming a pass.

The page's trackers are real hosts. Offline they fail with network errors, not `ERR_BLOCKED_BY_CLIENT`, so the assertion counts only that error, as `blockedCount` already does.

## Risks / Trade-offs

- [No per-profile setting turns Shields or tracking prevention off, and `--disable-component-update` alone leaves a built-in list] → Task 1.1 records the outcome. The change then stops and goes back to the owner, before tasks 2.x, with the measured options. It does not ship a neutral mode that does not work.
- [A preference name changes in a later browser version] → The browsers test fails on the new version and names the browser. The table's comments record the versions each entry was checked on.
- [Seeding `Default/Preferences` overwrites a file the browser expects to create itself] → It is written only in a new profile, before first launch, and holds only the keys from the table. A partial file is expected to be accepted, with the browser filling in its defaults, but that is checked rather than assumed: task 2.1's test starts Chrome with a seeded file and reads the key back.
- [Results of a neutral run lose differences that the `0.2.0` candidates reported under the same flag] → It is the documented meaning, and **BREAKING** in the `0.3.0` notes, with "drop `--neutral`" as the way back.
- [Edge cannot be judged on CI's Linux or headless runs] → The test skips with the measured number. Edge's neutral entry ships only once the Windows `branded-blocked` artifact shows Edge blocking as shipped and not under neutral. Until then the table's Edge entry stays empty, and the spec scenario "Edge that blocks nothing as shipped" applies.

## Migration Plan

- Targets `0.3.0`. It is applied after `align-specs-with-code` (v0.3.0-rc.1), which adds the per-engine profile record and the automatic warm this change builds on.
- If `align-specs-with-code` has been archived first, so `openspec/specs/host-engine-record/` exists, rewrite this change's `host.json` requirement as a MODIFIED delta of `host-engine-record` before applying, and keep the rest as ADDED. `openspec validate --strict` confirms it.
- No schema change: `neutral` is already in `host.schema.json`'s `profile` enum. Bundles from the `0.2.0` candidates that say `neutral` stay valid; merging them with `0.3.0` bundles mixes two meanings of the label, which the `0.3.0` notes mention.
- Rollback: revert the change. `--neutral` goes back to label-only, and no cache or template format changes.

## Open Questions

- **Which settings Brave and Edge actually honour.** This is unknown, and answered by task 1.1 before any code. If no per-profile setting or switch works for a browser, the owner decides between two options: ship neutral as "fresh profile, components off" with that browser's limit stated, or hold that browser's entry. Recommendation: ship only what the test page shows working, and state the rest in SPEC-branded.
- **Labels for Gecko and WebKit under `--neutral`.** This design records `fresh` for them, because neutral mode changes nothing in their launch, while the `0.2.0` candidates label them `neutral`. Recommendation: `fresh`, the truthful record. The alternative is to keep `neutral` for every engine to match the `0.2.0` candidates bundles.
- **Firefox's Enhanced Tracking Protection.** Firefox blocks some social trackers as shipped (standard mode), and `--neutral` could turn that off with `user.js` prefs, which `StartGecko` already writes. The backlog item and SPEC-branded cover only branded Blink browsers. Recommendation: a separate backlog item after this change, measured on the same test page. It is a launch-pref change (SPEC-process "Ask first").
