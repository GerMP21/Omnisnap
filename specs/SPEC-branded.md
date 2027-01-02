# Spec: branded

Module id: `branded` · Package: `internal/branded` · Depends on: `capture`, `triage` · Milestone: M1 · Conventions: [CONVENTIONS.md](CONVENTIONS.md)

## Objective

Run branded Blink browsers (Brave, Edge, Opera, Vivaldi) **as shipped**, because their built-in features (Brave Shields, Edge tracking prevention) are exactly what makes them differ from Chrome, and explain each difference by its cause: the requests the browser blocked. `--neutral` turns that off on request (PRD 1.1.0).

Spike evidence: the Blink family is pixel-identical to Chrome on every test page; branded browsers differ only where their features act. Brave blocks nothing from a fresh profile and blocks from a **warmed** one (0 vs 3 on the test page). Edge downloads its tracking-prevention lists as a component and blocked nothing under headless automation even after a forced update.

Measured again on 2026-11-18 with the browser tests in `internal/branded` (Brave 1.99.57, Edge 157.0.4341.60, both with `testdata/branded/trackers.html`): fresh Brave blocked 0, warmed Brave blocked 1 (`connect.facebook.net`); Edge blocked 0 headless **and 0 with a window** on a private Weston display. The Windows numbers are the CI artifact `branded-blocked` (`.github/workflows/ci.yml`).

## Behaviour

### Warmed template profiles

- **A warm** launches the browser with a fresh profile, visits two neutral pages (`https://example.com/`, `https://www.wikipedia.org/`), waits for network idle and then a fixed 8 s settle on each (`branded.WarmSettle`; no readiness signal is read), closes it, and copies the profile into the cache. A warm in which no page loaded fails and saves nothing: a template without lists would count as fresh for 7 days.
- **On first use.** A run that includes Brave or Edge (`branded.Warmable`), with no fresh template for that browser's major version, warms it before the first capture browser launches, so the live-browser cap holds. It prints a line naming the browser, its version, the two pages and about how long it takes (on stderr under `--quiet`); with `--json` it emits the `warm` progress event, `started` then `done` or `failed`. A failed warm leaves that engine on a fresh profile and does not change the exit code. An interrupt during a warm ends the run with exit 130, no summary and no template. A neutral job (`--neutral`, `neutral: true`) never warms, and `--no-warm` turns it off. Opera and Vivaldi are not warmed automatically: their blocking was never measured.
- **`omnisnap warm <browser>`** builds or rebuilds a template by hand, for any branded Blink browser. It exits 4 when the warm fails.
- Templates live in the user cache (`<cache>/omnisnap/templates/<browser>-<version>/`); every capture uses a **copy** (`SPEC-process.md`).
- A template is rebuilt when the browser's major version changes or it is older than 7 days.
- Filter-list and component versions are recorded in `host.json` and `summary.json`'s `hosts`: a warm scans the profile's component directories (a per-browser table in `internal/branded/components.go`) for each one's highest version and its manifest name, and writes them into the template as `omnisnap-template.json`, which the copy a browser runs from leaves out. An engine that ran from a template has `profile: warm` and `components: [{name, version}]` (`SPEC-bundle-schema.md`); a template warmed before `0.3.0-rc.1` has no `components`.

### Blocked-request attribution

- `drivers` reports failed requests; requests failing with `ERR_BLOCKED_BY_CLIENT` (or the browser's equivalent) are blocked requests.
- Per result: blocked hosts for baseline and engine. When the engine blocked requests the baseline loaded, the result gets a warning naming them, and every cause in an element whose resources (src/href, or children's) come from a blocked host is linked to that block (`cause.blockedBy`).
- A branded browser's causes without blocked requests and with Blink-identical geometry are not expected: they are reported normally.

### `--neutral`

Not the default. With `--neutral` (or a job file's `"neutral": true`; the flag wins over the file), a run captures the engines without the blocking branded browsers ship with:

- **Every Blink browser starts from a new temporary profile**, never from a warmed template, even when a fresh one exists. A crash relaunch is neutral too.
- **No warm.** A neutral run never builds a template and never visits the warm pages.
- **The settings of `internal/branded/neutral.go`** (`NeutralLaunch`, one entry per browser id) are applied to that new profile: its switches go after the fixed Blink switches (`SPEC-process.md`), and its preferences are written into the profile's `Default/Preferences` before the first start. An entry is there only when the tracker page showed it turning the blocking off while the same browser blocked without it.
  - **Brave:** `profile.content_settings.exceptions.shieldsAds` and `.trackers`, each `{"*,*": {"setting": 1}}`, what `brave://settings/shields`' "Trackers & ads blocking: Disabled" writes. No switch.
  - **Edge:** none yet. Edge blocked nothing as shipped on Linux and on the Windows runner, so no setting can be shown to work. The candidate is `enhanced_tracking_prevention.enabled` = `false` (`edge://settings/privacy`).
  - **Chrome, Chromium and every other id:** none; the new profile is the neutral state.
- **Never a machine-wide policy** (Windows registry, `/etc/opt/edge/policies`, `/etc/brave/policies`, macOS managed plists) and never the user's own profile: the settings live only in the run's temporary profile.
- **The record.** Each engine's `profile` in `host.json` and `summary.json` is how it was launched: `neutral` for a Blink browser, `fresh` for Gecko and WebKit, whose launch neutral mode does not change.

### User agent

A branded Blink browser identifies itself as it does with a window: its own user agent without the word `Headless`, and its own client hints (`SPEC-drivers.md`, backlog B56).

It also gets the mouse, the language and the screen of every other engine on Linux (`SPEC-process.md`). Brave would not show pages that screen: its protection against fingerprinting reports one near the window's size (1440x900 for a 1280x800 window, Brave 158). So on Linux Brave starts with `--disable-features=BraveBlockScreenFingerprinting`, the one exception to running it as shipped (the owner's decision, 2026-12-28); `--brave-screen=false` leaves the protection on. Its other protections stay.

## Commands

```
go test ./internal/branded/...                          # unit: attribution, template freshness logic
go test -tags browsers ./internal/branded/...           # Brave warm vs fresh blocking on a local test page with tracker hosts
go run ./cmd/omnisnap warm brave
```

## Project structure

`internal/branded/{warm.go, templates.go, components.go, blocked.go, neutral.go}`; `testdata/branded/` local test page that requests known-blocked hosts (served from a local server with host mapping).

## Code style

Per conventions. Attribution is a pure function over a result and its failed-request lists.

## Testing strategy

- **Unit:** attribution links a cause to a blocked host through `src`, `href` and descendants; warning text.
- **Integration (Linux, Windows):** Brave fresh vs warmed on the local tracker page: blocked count 0 vs ≥ 1; Edge measured and reported (the spike's open question).
- **Neutral (`TestNeutralLaunchLoadsTrackers`, `browsers` tag):** Brave's warmed template blocks ≥ 1 on the tracker page, a neutral launch blocks 0, the template's copy with `NeutralLaunch`'s preferences blocks 0 (the entry works on the lists themselves), and the template still blocks afterwards. Edge headed: as shipped, then neutral; skipped with the number when it blocks nothing as shipped.
- **Regression:** Chromium, Brave, Edge on the planted suite: 0 causes (they are Blink).

## Boundaries

- **Always:** run as shipped by default; record list versions.
- **Ask first:** adding a browser-specific handler (one adapter per family is the rule; a branded handler only when a real bug demands it).
- **Never:** use the user's real profile or its lists; neutralize by default.

## Success criteria

1. Brave from a warmed template blocks requests on the tracker test page; from a fresh profile it does not (reproduces the spike).
2. A blocked-resource difference on a test page (an ad slot that collapses) is reported with `blockedBy` naming the host.
3. Chromium, Brave and Edge produce 0 causes on the planted suite.
4. Templates refresh on a browser major-version change; a warm completes in < 60 s.
5. Brave under `--neutral` blocks nothing on the tracker page; from a warmed template it does.

## Decisions

- `--neutral` launches neutral instead of only labelling the result (2026-11-30, change `implement-neutral-profile`, backlog B21). The table in `neutral.go` is what the tracker page showed (the change's task 1.1, Brave 158.1.100.59 and Edge 157.0.4341.60 on Linux): Brave blocked 1 from a warmed template and 0 with the `shieldsAds` and `trackers` exceptions on the same template; a fresh Brave fetched its lists within 90 s and blocked 1, so a new profile alone is not neutral. `--disable-component-update` also gave 0 but stops every component, so it is not used. Brave's `cosmeticFilteringV2` exception is not used either: a new profile drops it on first start, and its effect could not be observed. Edge blocked 0 in every variant, so its entry is empty until the Windows artifact shows it blocking as shipped. Gecko and WebKit now record `fresh` under `--neutral`; the `0.2.0` candidates labelled every engine `neutral`.

## Open questions

- Edge tracking prevention blocked nothing under headless automation (spike), and nothing headed on Linux either (2026-11-18). **My call: Edge is not claimed for `blockedBy` attribution** until the Windows artifact shows a non-zero count; Edge still runs as shipped and its layout differences are reported like any Blink browser. I would rather under-claim than report a cause I cannot reproduce, but this is the weakest of the branded decisions — reopen when `branded-blocked` reports blocked requests on `windows-latest`.
- ~~Should `warm` run automatically in CI (first run per runner) or require the cache to be restored from a previous run?~~ Answered (owner, 2026-11-29): the Action passes `--no-warm`. Hosted runners start Edge, whose blocking was never measured above 0, so a warm would cost 20-40 s per run and visit two outside sites from the consumer's CI for no measured effect (`SPEC-ci-action.md`).
