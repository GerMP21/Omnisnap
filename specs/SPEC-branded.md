# Spec: branded

Module id: `branded` · Package: `internal/branded` · Depends on: `capture`, `triage` · Milestone: M1 · Conventions: [CONVENTIONS.md](CONVENTIONS.md)

## Objective

Run branded Blink browsers (Brave, Edge, Opera, Vivaldi) **as shipped**, because their built-in features (Brave Shields, Edge tracking prevention) are exactly what makes them differ from Chrome, and explain each difference by its cause: the requests the browser blocked. `--neutral` turns that off on request (PRD 1.1.0).

Spike evidence: the Blink family is pixel-identical to Chrome on every test page; branded browsers differ only where their features act. Brave blocks nothing from a fresh profile and blocks from a **warmed** one (0 vs 3 on the test page). Edge downloads its tracking-prevention lists as a component and blocked nothing under headless automation even after a forced update.

Measured again on 2026-11-18 with the browser tests in `internal/branded` (Brave 1.99.57, Edge 157.0.4341.60, both with `testdata/branded/trackers.html`): fresh Brave blocked 0, warmed Brave blocked 1 (`connect.facebook.net`); Edge blocked 0 headless **and 0 with a window** on a private Weston display. The Windows numbers are the CI artifact `branded-blocked` (`.github/workflows/ci.yml`).

## Behaviour

### Warmed template profiles

- **A warm** launches the browser with a fresh profile, visits two neutral pages (`https://example.com/`, `https://www.wikipedia.org/`), waits for network idle and then a fixed 8 s settle on each (`branded.WarmSettle`; no readiness signal is read), closes it, and copies the profile into the cache. A warm in which no page loaded fails and saves nothing: a template without lists would count as fresh for 7 days.
- **On first use.** A run that includes Brave or Edge (`branded.Warmable`), with no fresh template for that browser's major version, warms it before the first capture browser launches, so the live-browser cap holds. It prints a line naming the browser, its version, the two pages and about how long it takes (on stderr under `--quiet`); with `--json` it emits the `warm` progress event, `started` then `done` or `failed`. A failed warm leaves that engine on a fresh profile and does not change the exit code. An interrupt during a warm ends the run with exit 4, no summary and no template. A neutral job (`--neutral`, `neutral: true`) never warms, and `--no-warm` turns it off. Opera and Vivaldi are not warmed automatically: their blocking was never measured.
- **`omnisnap warm <browser>`** builds or rebuilds a template by hand, for any branded Blink browser. It exits 4 when the warm fails.
- Templates live in the user cache (`<cache>/omnisnap/templates/<browser>-<version>/`); every capture uses a **copy** (`SPEC-process.md`).
- A template is rebuilt when the browser's major version changes or it is older than 7 days.
- Filter-list and component versions are recorded in `host.json` and `summary.json`'s `hosts`: a warm scans the profile's component directories (a per-browser table in `internal/branded/components.go`) for each one's highest version and its manifest name, and writes them into the template as `omnisnap-template.json`, which the copy a browser runs from leaves out. An engine that ran from a template has `profile: warm` and `components: [{name, version}]` (`SPEC-bundle-schema.md`); a template warmed before `0.2.0-rc.6` has no `components`.

### Blocked-request attribution

- `drivers` reports failed requests; requests failing with `ERR_BLOCKED_BY_CLIENT` (or the browser's equivalent) are blocked requests.
- Per result: blocked hosts for baseline and engine. When the engine blocked requests the baseline loaded, the result gets a warning naming them, and every cause in an element whose resources (src/href, or children's) come from a blocked host is linked to that block (`cause.blockedBy`).
- A branded browser's causes without blocked requests and with Blink-identical geometry are not expected: they are reported normally.

### `--neutral`

Fresh profile, Brave with Shields disabled through its launch switches or prefs where possible, Edge with tracking prevention set to off by prefs. The result records `profile: neutral`. Not the default. Until that launch exists (backlog B21), a branded browser that has a fresh template still runs from it under `--neutral` and records `profile: warm`, the true label (owner, 2026-11-29).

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

## Open questions

- Edge tracking prevention blocked nothing under headless automation (spike), and nothing headed on Linux either (2026-11-18). **My call: Edge is not claimed for `blockedBy` attribution** until the Windows artifact shows a non-zero count; Edge still runs as shipped and its layout differences are reported like any Blink browser. I would rather under-claim than report a cause I cannot reproduce, but this is the weakest of the branded decisions — reopen when `branded-blocked` reports blocked requests on `windows-latest`.
- ~~Should `warm` run automatically in CI (first run per runner) or require the cache to be restored from a previous run?~~ Answered (owner, 2026-11-29): the Action passes `--no-warm`. Hosted runners start Edge, whose blocking was never measured above 0, so a warm would cost 20-40 s per run and visit two outside sites from the consumer's CI for no measured effect (`SPEC-ci-action.md`).
