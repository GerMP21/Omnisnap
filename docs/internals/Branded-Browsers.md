# Branded browsers

**Role.** Capture Blink browsers that ship their own blocking, Brave (Shields) and Edge (tracking prevention), **as users run them**, and explain their differences from Chrome by the requests they blocked. Module `branded`, package [`internal/branded`](https://github.com/GerMP21/Omnisnap/tree/main/internal/branded).

A fresh Brave profile has no filter lists yet and behaves like Chrome. To capture Brave as shipped, the profile must have downloaded its lists first: that is what a **warmed template** is.

## Inputs and outputs

- **In:** a discovered Blink browser and the Omnisnap cache; at analysis time, the failed requests each capture recorded.
- **Out:** a template profile in the cache; per result, the blocked hosts on each side; per cause, `blockedBy` (the blocked hosts its element's resources come from).

## How it works

### Warmed template profiles

A run warms Brave and Edge itself on first use, and `omnisnap warm <browser>` warms any branded Blink browser by hand ([`internal/cli/warm.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/warm.go)). Both call [`Warm`](https://github.com/GerMP21/Omnisnap/blob/main/internal/branded/warm.go):

1. Launch the browser headless with a fresh profile.
2. Visit the neutral [`WarmPages`](https://github.com/GerMP21/Omnisnap/blob/main/internal/branded/warm.go) (`example.com`, `wikipedia.org`), waiting for network idle and then a fixed settle ([`WarmSettle`](https://github.com/GerMP21/Omnisnap/blob/main/internal/branded/warm.go), 8 s per page) so the blocking components download their lists. No readiness signal is read.
3. If no page loaded, fail and save nothing: a template with no lists would count as fresh for 7 days. `omnisnap warm` then exits 4.
4. Copy the profile into `<cache>/templates/<browser>-<version>/` ([`TemplateDir`](https://github.com/GerMP21/Omnisnap/blob/main/internal/branded/templates.go)).
5. Scan the copy for its blocking components ([`scanComponents`](https://github.com/GerMP21/Omnisnap/blob/main/internal/branded/components.go)) and write `omnisnap-template.json` into it (`{browser, version, built, components}`), before setting the directory's time to the warm's time.

**Components.** [`componentDirs`](https://github.com/GerMP21/Omnisnap/blob/main/internal/branded/components.go) lists, per browser, the directories where the component updater keeps the blocking components, each with one `<version>/` subdirectory per download and a `manifest.json`. The scan takes each directory's highest version that has a manifest, and the manifest's `name`. A missing directory is left out. A browser with no entry records no components; one whose directories are still empty records an empty list. [`Find`](https://github.com/GerMP21/Omnisnap/blob/main/internal/branded/templates.go) reads the file back into `Template.Components`. A template warmed before the file existed has none. The table was measured on Linux (Brave 1.100.59, Edge 157): Brave's eight Shields components, named by extension id; Edge's `Trust Protection Lists`, which stays empty there, so Edge records `[]`. A profile that only started, with no page visited, already had the same component versions: the warm's pages are not what triggers the download.

A template is **fresh** while the browser's major version is the same and it is younger than 7 days ([`Fresh`](https://github.com/GerMP21/Omnisnap/blob/main/internal/branded/templates.go), [`TemplateMaxAge`](https://github.com/GerMP21/Omnisnap/blob/main/internal/branded/templates.go)). When the CLI launches a Blink browser and a fresh template exists for it, the browser starts from a **copy** of the template ([`startBlink`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/env.go), [`StartBlinkTemplate`](https://github.com/GerMP21/Omnisnap/blob/main/internal/process/template.go)); otherwise from a fresh profile. The copy ([`CopyProfile`](https://github.com/GerMP21/Omnisnap/blob/main/internal/process/template.go)) skips lock and socket files and `omnisnap-template.json`, and the template never accumulates state.

**The profile label.** `startBlink` returns the template it copied, and `blinkEngine` reports how it started through the optional `profiler` interface ([`env.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/env.go)): `neutral` after a neutral launch, `warm` with the template's components, else `fresh`. Gecko and WebKit engines have no `profiler` and are `fresh`, under `--neutral` too. [`newRestartable`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/restart.go) keeps the first launch's value across a crash relaunch, and the run stores it in `plan.profiles`. [`plan.profileOf`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/bundle.go) writes that launch record as each engine's label in `host.json`, `summary.json`'s hosts and each result's `engine.profile` (with `components` when `warm`); an engine with no record is `fresh`.

**On first use.** [`warmBranded`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/run.go) runs after the plan and before the first group launches, so no capture browser is live while the warming one is. For each planned engine that [`Warmable`](https://github.com/GerMP21/Omnisnap/blob/main/internal/branded/warm.go) names (`brave`, `edge`) and that has no fresh template ([`env.template`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/env.go)), it prints the notice (the browser, its version, the two pages, about 16 s; on stderr under `--quiet`) or emits the `warm` event with `--json` ([Data contracts](Data-Contracts)), then calls `env.warm`. A failed warm is reported (`warm` `failed`) and that engine runs from a fresh profile. An interrupt ends the run with exit 130 and no summary. Nothing warms under `--neutral`, a neutral job or `--no-warm`, which the Action passes ([GitHub Action](GitHub-Action)). Opera and Vivaldi are never warmed automatically: their blocking was not measured.

### Neutral launch

`--neutral` (the job's `neutral`) captures branded browsers with their blocking off, so their differences from Chrome are the engine's ([`SPEC-branded.md`](https://github.com/GerMP21/Omnisnap/blob/main/specs/SPEC-branded.md)). `runJob` passes `launchOptions{Neutral: true}` to every `env.launch`, and the `restartable` keeps it for a crash relaunch. For a Blink browser, [`startBlink`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/env.go) then looks up no template: it starts a new profile through [`process.StartBlinkWith`](https://github.com/GerMP21/Omnisnap/blob/main/internal/process/blink.go) with the switches and preferences of [`NeutralLaunch`](https://github.com/GerMP21/Omnisnap/blob/main/internal/branded/neutral.go), which are written into the profile's `Default/Preferences` before the first start. Nothing outside the profile changes: no machine-wide policy is written. Gecko and WebKit start as without the flag.

`NeutralLaunch` is a table, one entry per browser id, each entry commented with its source and the versions it was measured on (OpenSpec change `implement-neutral-profile`, task 1.1, Linux, 2026-11-30):

- **`brave`:** the preferences `brave://settings/shields` writes for "Trackers & ads blocking: Disabled", `profile.content_settings.exceptions.shieldsAds` and `.trackers`, each `{"*,*": {"setting": 1}}` (allow on every site). On Brave 158.1.100.59 they took the tracker page's blocked count from 1 to 0 on a warmed template; a plain fresh profile, by contrast, fetched its lists within 90 s and blocked 1. No switch: `--disable-component-update` also gave 0, but it stops every component.
- **`edge`:** empty. Edge 157 blocked nothing on Linux as shipped, so no setting could be shown to work there. The candidate, `enhanced_tracking_prevention.enabled` = `false`, is in the comment, waiting for CI's Windows `branded-blocked` artifact.
- **Every other id:** empty, a new profile with nothing turned on.

A neutral run does not warm (`warmBranded` returns at once), since it would not copy the template.

### Blocked-request attribution

Capture records every failed request; those failing with `ERR_BLOCKED_BY_CLIENT` are blocked by the browser itself ([Capture pipeline](Capture-Pipeline)). In the analysis ([`internal/pipeline/diff.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/pipeline/diff.go)):

1. [`BlockedHosts`](https://github.com/GerMP21/Omnisnap/blob/main/internal/branded/blocked.go) lists the distinct hosts the engine blocked.
2. For every cause, the resources (`src`/`href` keys) of its element and its descendants are matched against them with [`Matches`](https://github.com/GerMP21/Omnisnap/blob/main/internal/branded/blocked.go); a subdomain matches its parent's blocked host.
3. A match goes into `cause.blockedBy`, and the result lists the blocked hosts per side.

A branded browser's cause with no blocked request behind it is not expected: it is reported normally.

## Failure handling

A warm page that fails to load is logged and the warm goes on with the next page; a warm in which none loaded fails and saves nothing. During a run, a failed warm is a `warm` `failed` event or line, and the engine is captured from a fresh profile: the exit code does not change. A missing or stale template is not an error: the browser starts fresh.

**The screen.** On Linux every engine reports a 1920x1200 screen ([Process management](Process-Management)), and Brave would not: its protection against fingerprinting shows pages one near the window's size (1440x900 for a 1280x800 window, Brave 158). [`ScreenSwitches`](https://github.com/GerMP21/Omnisnap/blob/main/internal/branded/screen.go) turns off that one protection, in the product and in the lab, with a fresh profile, a warmed one or `--neutral`. `--brave-screen=false` leaves it on, and pages then see what Brave's users see. `TestScreenSwitches` ([`screen_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/branded/screen_test.go)) checks the table and `TestConformanceEnvironment` the screen in a real Brave.

## Tests

- [`blocked_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/branded/blocked_test.go): `TestBlockedHosts`, `TestHostOf`, `TestMatches`, `TestTemplateFreshness`.
- [`components_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/branded/components_test.go): `TestScanComponents` (highest version, manifest name, missing directories), `TestCompareVersions`, `TestWarmRecordsComponents` (the file, `Find`, and a capture copy without it), `TestFindWithoutTemplateMeta`.
- [`neutral_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/branded/neutral_test.go): `TestNeutralLaunchTable` (the entries for `brave`, `edge`, `chrome`), `TestNeutralLaunchStaysInTheProfile` (no switch or value names a path), `TestNeutralLaunchReturnsCopies`.
- [`internal/cli/profile_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/profile_test.go): `TestPerEngineProfile` (Brave from a template is `warm` with its components and Chrome `fresh`; under `--neutral`, with a template or not, Chrome and Brave are `neutral` and Firefox `fresh`), `TestRestartableKeepsTheProfile`, and `TestNeutralLaunchSkipsTheTemplate` (no template launch under `--neutral`, and the crash relaunch is neutral too; without it the template is used).
- [`warm_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/branded/warm_test.go), against a fake warm browser (`startWarm`): `TestWarmWithNoPageLoadedSavesNothing`, `TestWarmSavesTemplate`, `TestWarmInterrupted`, `TestWarmable`.
- [`internal/cli/warm_run_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/warm_run_test.go), on the fake machine: a run warms Brave once before the first launch; a fresh template, `--neutral`, `--no-warm` and non-branded engines never warm (`TestNeutralRunDoesNotWarm`: no warm call, no `warm` event, no template written); the `--json` events; a failed warm keeps going; `--quiet` puts the notice on stderr; an interrupt during the warm exits 130.
- [`internal/cli/warm_browsers_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/warm_browsers_test.go) (`browsers` tag, Linux): `TestRunAutoWarmsRealBrowsers`, a run with real Brave and Edge and an empty cache.
- [`warm_browsers_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/branded/warm_browsers_test.go) (`browsers` tag): `TestWarmTemplateBlocksTrackers` (a warmed Brave blocks the trackers on [`testdata/branded/trackers.html`](https://github.com/GerMP21/Omnisnap/blob/main/testdata/branded/trackers.html) where a fresh one does not), `TestEdgeTrackingPrevention`, and `TestNeutralLaunchLoadsTrackers` (Brave: the warmed template blocks, a neutral launch blocks nothing, the template's copy with the neutral preferences merged in blocks nothing, and the template still blocks afterwards; Edge headed, skipped when it blocks nothing as shipped).

## Where the code differs from the spec

- **Edge.** The spec's own open question: Edge's tracking prevention blocked nothing under headless automation or headed on Linux in the spike, so Edge is not claimed for `blockedBy` attribution.

## Spec

[`specs/SPEC-branded.md`](https://github.com/GerMP21/Omnisnap/blob/main/specs/SPEC-branded.md).

## Source files

- [`internal/cli/warm.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/warm.go): `omnisnap warm`
- [`internal/branded/components.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/branded/components.go): the component directories per browser, the scan, and `omnisnap-template.json`
- [`internal/branded/blocked.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/branded/blocked.go): the hosts a branded browser blocked
- [`internal/branded/neutral.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/branded/neutral.go): `NeutralLaunch`, the switches and preferences of a neutral launch per browser
- [`internal/branded/screen.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/branded/screen.go): `ScreenSwitches`
- [`internal/branded/templates.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/branded/templates.go): warmed templates and whether they are stale
- [`internal/branded/warm.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/branded/warm.go): `Warm`: build a template profile; `Warmable`, `WarmSettle`
- [`internal/cli/run.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/run.go): `warmBranded`, the warm on first use
- [`internal/process/template.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/process/template.go): launching from a template profile
