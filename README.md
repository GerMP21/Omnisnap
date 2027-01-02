<p align="center">
  <img src="docs/banner.webp" alt="Omnisnap: see what renders differently in every browser engine" width="100%">
</p>

# Omnisnap

**See exactly which elements render differently in every browser engine your users run, with one command, using the browsers already installed.**

```sh
omnisnap http://localhost:3000
```

Omnisnap finds the browsers on your machine, captures the page in each engine
(Blink, Gecko, WebKit), compares the **geometry of every element** against a
Chrome baseline, and writes a self-contained report: the engines side by
side, every difference outlined on both, with the reason and the fix when it
is known.

See a live report, the guides and the install options at **[omnisnap.org](https://omnisnap.org)**.

> **Status: `v0.3.1`, a stable release.** Capture, drivers, discovery,
> the layout diff, appearance checks, triage, the viewer, `install`, `merge`,
> the npm and PyPI wrappers and the GitHub Action are implemented. The driver
> conformance suite passes on Linux, Windows and macOS (Chrome, Edge, Firefox,
> WebKitGTK, Safari), and the planted gates find 24 of 24 planted bugs with no
> false report on the control pages. Within `0.3.x`, a patch fixes bugs and
> never renames, removes or changes the meaning of the CLI's flags and exit
> codes, the schemas, the `--json` events, the Action's inputs or the npm and
> PyPI APIs; `0.4.0` may, and its release notes will say how to move
> ([`specs/CONVENTIONS.md`](specs/CONVENTIONS.md), "Versioning"). There was no
> `0.1.0` or `0.2.0`: their candidates were previews. What is still open is in
> the [backlog](tasks/backlog.md) and [`openspec/changes/`](openspec/changes).

## Contents

- [Install](#install)
- [Quick start](#quick-start)
- [The report and the bundle](#the-report-and-the-bundle)
- [Commands](#commands)
- [Job files](#job-files)
- [Config file](#config-file)
- [Browsers and platforms](#browsers-and-platforms)
- [From a test suite (npm, PyPI)](#from-a-test-suite-npm-pypi)
- [In CI (GitHub Action)](#in-ci-github-action)
- [Why geometry, not pixels](#why-geometry-not-pixels)
- [What it detects](#what-it-detects)
- [How it works](#how-it-works)
- [Principles](#principles)
- [Measured results](#measured-results)
- [Roadmap](#roadmap)
- [Repository](#repository)
- [Contributing](#contributing) · [License](#license)

## Install

Omnisnap is one Go binary with no runtime dependencies. Pick a channel:

**The release binary** (Linux, macOS, Windows):

```sh
# Linux x64; the other assets are listed below
curl -fsSLO https://github.com/GerMP21/Omnisnap/releases/download/v0.3.1/omnisnap_v0.3.1_linux_amd64
curl -fsSLO https://github.com/GerMP21/Omnisnap/releases/download/v0.3.1/SHA256SUMS
sha256sum -c --ignore-missing SHA256SUMS
chmod +x omnisnap_v0.3.1_linux_amd64 && sudo mv omnisnap_v0.3.1_linux_amd64 /usr/local/bin/omnisnap
omnisnap version                       # the tag, the schema versions and the model
```

`omnisnap <command> --help` prints one command's usage.

| Platform | Asset |
|---|---|
| Linux x64 / arm64 | `omnisnap_v0.3.1_linux_amd64` / `_linux_arm64` |
| macOS Apple silicon / Intel (macOS 13+) | `omnisnap_v0.3.1_darwin_arm64` / `_darwin_amd64` |
| Windows x64 (Windows 10+) | `omnisnap_v0.3.1_windows_amd64.exe` |

Every asset is listed with its SHA-256 in `SHA256SUMS` on the
[release page](https://github.com/GerMP21/Omnisnap/releases/tag/v0.3.1).

**npm** (Node 20+) and **PyPI** (Python 3.10+): the binary for your platform
comes with the package, no download at install time:

```sh
npm install -g omnisnap                 # the omnisnap command, on your PATH
npm install --save-dev omnisnap         # the JavaScript API for a project's tests (npx omnisnap for the command)
pip install omnisnap                    # the Python API and the omnisnap command, in the active environment
```

**From source** (Go 1.27.4+):

```sh
git clone https://github.com/GerMP21/Omnisnap && cd Omnisnap
go build -o bin/ ./cmd/omnisnap
bin/omnisnap version
```

## Quick start

Serve your site, then point Omnisnap at it:

```sh
omnisnap browsers                       # what was found, its version and where
omnisnap http://localhost:3000 http://localhost:3000/pricing
open omnisnap-out/report.html           # xdg-open on Linux, start on Windows
```

It captures each page twice in every engine it found, compares them, and
prints where the report is. To choose engines:

```sh
omnisnap http://localhost:3000 --engines chrome,firefox,safari
```

No second engine family? `omnisnap install firefox` adds Gecko (see
[Browsers and platforms](#browsers-and-platforms)).

## The report and the bundle

`report.html` is self-contained (no server, no network): a summary table of
every page and engine, then per page the baseline and the engine side by side
with synced scrolling, each difference outlined on both. Differences are
triaged into **Report** (worth your time, listed first) and **Info** (expected
engine behaviour, explained). A single-engine **layout audit** also lists
problems that exist in one engine alone (clipped text, overlapping or
off-screen controls, horizontal scroll), unless `--no-audit`.

Everything behind the report stays in the output directory (the *bundle*):

```
omnisnap-out/
  report.html                  the viewer
  summary.json                 every result: status, causes, tiers, warnings
  host.json                    the machine: OS, fonts resolved, engines and versions, a warmed profile's blocking-list versions
  <page>/page.json             url, slug, captured-at
  <page>/findings.json         the full evidence of every cause
  <page>/<engine>-<run>.json   geometry of every rendered element
  <page>/<engine>-<run>.png    full-page screenshot
  <page>/<engine>-<run>.probes.json.gz   the re-measurements with each probe (mechanism evidence)
  <page>/<engine>-<run>.error.txt   why a capture failed
  <page>/failed.json           the page was unreachable (baseline failed or a bot wall)
```

The npm and PyPI wrappers also write the job they ran there, as
`omnisnap-job.json`.

`summary.json`, the capture files and the progress stream follow published
JSON Schemas ([`schema/`](schema/README.md)), so other tools can read a
bundle.

## Commands

```
omnisnap <url> [<url>...] [flags]      capture and compare these pages
omnisnap run <job.json> [flags]        the same, from a job file
omnisnap browsers [--json]             list the browsers found
omnisnap check-fonts                   font-parity pre-flight across engines
omnisnap report <bundle-dir>           re-render a bundle's report.html
omnisnap merge <bundle-dir>... -o <dir> [--rename-hosts]   one report from several machines
omnisnap comment <merged-bundle> [--report-url U] [--run-url U] [--limit N]   the PR comment as Markdown
omnisnap warm <browser>                prepare Brave's or Edge's blocking profile
omnisnap install firefox [--channel release|esr] [--version v]
omnisnap uninstall firefox [--channel release|esr]
omnisnap version                       the tag, the schema versions and the model's training date and hash
```

Flags for `<url>` and `run` (they override the job file, which overrides the
[config file](#config-file)):

| Flag | Default | Meaning |
|---|---|---|
| `--engines a,b,c` | every discovered engine | engines to capture; `webkit` names this platform's WebKit (Safari, WebKitGTK or WPE) |
| `--baseline id` | `chrome`, else the first Blink browser found | the engine every other one is compared with (a Blink browser) |
| `--out dir` | `./omnisnap-out` | output directory |
| `--runs n` | `2` | captures per engine and page; the second run reveals dynamic content |
| `--viewport WxH` | `1280x800` | viewport; repeat it to capture every page at each viewport (`--viewport 1280x800 --viewport 390x844`), each under its own slug |
| `--timeout d` | `30s` | navigation timeout |
| `--resume` | | skip pages already captured to the end |
| `--retry-failed` | | with `--resume`, retry failed captures and unreachable pages; finished captures are kept |
| `--allow-small-pages` | | do not treat a small page as a bot wall, and drop the small-page warning (test and fixture pages) |
| `--max-browsers N` | 3 | browsers alive at once; more engines are captured in groups of N |
| `--host-id label` | `<os>-<arch>` | names this machine in the bundle, so `omnisnap merge` tells two machines of the same OS apart (lowercase letters, digits, `.`, `_`, `-`; up to 40) |
| `--config path` | `./omnisnap.config.json` | the [config file](#config-file) to read; an error if it does not exist |
| `--no-config` | | read no config file |
| `--no-audit` | | skip the single-engine layout audit |
| `--no-warm` | | do not warm Brave or Edge before the captures, so the run visits no page outside the job |
| `--neutral` | | new profiles, never a warmed one, with Brave's ad and tracker blocking off |
| `--brave-screen` | true | on Linux, Brave reports a 1920x1200 screen like the other engines; `--brave-screen=false` keeps the made-up one that its protection against fingerprinting shows |
| `--json` | | NDJSON progress on stdout, nothing else |
| `--quiet` / `--verbose` | | only the report path and errors / more detail on errors |

**Exit codes.** Findings never fail a run: Omnisnap reports, it does not gate.

| Code | Meaning |
|---|---|
| `0` | completed, with or without findings |
| `1` | usage: bad flag, unknown command, invalid job file |
| `2` | no usable baseline: no Blink browser installed, or it did not start |
| `3` | every capture of every page failed |
| `4` | an internal error: a bug, and the message asks for a report |
| `130` | interrupted (Ctrl-C, SIGTERM, SIGHUP): no `summary.json`, every browser closed; the same command with `--resume` finishes the job |

**Failures.** If the baseline cannot load a page (a timeout, a network error,
or a bot wall: under 50 elements with an empty title or a challenge or error
title such as "Just a moment..." or "403 Forbidden"), the page is marked
unreachable and the other engines skip it. A small page with any other title
is compared, and its results carry the warning `small page: N elements on the
baseline`. If a browser crashes, Omnisnap
starts it again and retries that capture once. If it crashes again, that
engine sits out the rest of the job with one message, and the others go on.

## Job files

A job file covers many pages and pins the settings:

```json
{
  "$schema": "https://omnisnap.org/schema/job/1.json",
  "pages": [
    { "url": "http://localhost:3000/" },
    { "url": "http://localhost:3000/pricing", "slug": "pricing" }
  ],
  "engines": ["chrome", "firefox", "safari"],
  "baseline": "chrome",
  "runs": 2,
  "viewport": { "width": 1280, "height": 800 },
  "timeouts": { "navigationMs": 30000 },
  "output": "./omnisnap-out"
}
```

```sh
omnisnap run job.json
omnisnap run job.json --resume          # after an interruption
```

Only `pages` is required. The `$schema` URL gives editors validation and
completion; the schema itself is [`schema/job.schema.json`](schema/job.schema.json).

To check a page at several sizes, give `viewports` (1 to 8) instead of
`viewport`, or repeat `--viewport`:

```json
"viewports": [{ "width": 1280, "height": 800 }, { "width": 390, "height": 844, "deviceScaleFactor": 3 }]
```

Every page is then captured at each viewport, in the same browsers, as its own
page of the bundle: its slug gets the viewport (`pricing--1280x800`,
`pricing--390x844-3x`), and each result in `summary.json` names its
`viewport`. The report and the PR comment show it next to the URL. With one
viewport the slugs stay as they are. Each viewport adds a full pass over the
pages, so two take about twice as long. A job file with both `viewport` and
`viewports`, the same viewport twice or more than 8 is a usage error (exit 1).

## Config file

A project can keep its settings in `omnisnap.config.json` at the directory
`omnisnap` runs in, so every run there uses them without flags:

```json
{
  "$schema": "https://omnisnap.org/schema/config/1.json",
  "engines": ["chrome", "firefox", "webkit"],
  "runs": 3,
  "viewport": { "width": 390, "height": 844 }
}
```

It takes the job file's settings except `pages` and `output`: `engines`,
`baseline`, `runs`, `viewport` or `viewports`, `timeouts`, `probes`,
`fontParity`, `neutral` and `hostId` ([`schema/config.schema.json`](schema/config.schema.json)). A
flag wins over the job file, the job file over the config file, and the config
file over the defaults. The run names the file it read (a `config:` line, and
the `config` field of the `--json` `job` event).

Only the working directory is read, not its parents. `--config path` reads
another file instead, and `--no-config` reads none; a file named
`omnisnap.json` is never read as one. An unknown field, `pages`, `output` or a
value out of range exits 1 before anything launches, naming the file. The
wrappers and the GitHub Action read the file in the directory they start the
binary in, so a repository's `omnisnap.config.json` applies in CI too.

## Browsers and platforms

Discovery reads the registry (Windows), `.desktop` files, `PATH`, Flatpak and
Snap (Linux), and app bundles (macOS). It never launches a browser to find
it.

| Engine | Browsers | Protocol |
|---|---|---|
| Blink | Chrome, Chromium, Edge, Brave, Opera, Vivaldi | Chrome DevTools Protocol |
| Gecko | Firefox, Firefox ESR | WebDriver BiDi |
| WebKit | Safari (macOS), WebKitGTK and WPE MiniBrowser (Linux) | WebDriver Classic |

- **Safari** needs its driver enabled once: `sudo safaridriver --enable`.
- **WebKitGTK** runs on a private, headless Weston display. On Ubuntu or
  Debian: `sudo apt-get install webkitgtk-webdriver weston fonts-liberation
  fonts-noto-mono` (the package is `webkit2gtk-driver` before Ubuntu 26.04);
  the two font packages are the parity fonts. WPE needs no display. With a
  Weston older than 15, WebKitGTK tells pages that it has a touch screen, and
  the run warns about it.
- **On Linux every browser asks for pages in English** (`en-US`) and reports a
  mouse and a 1920x1200 screen, whatever the machine has, so that a page has
  no reason to change between them. WPE has no mouse. Brave normally shows pages
  a made-up screen, against fingerprinting; Omnisnap turns that one protection
  off, and `--brave-screen=false` leaves it on.
- **Chrome, Chromium, Edge and Brave send their regular user agent**, not
  `HeadlessChrome`, because some sites answer that with another page. Nothing
  else about the automation is hidden: `navigator.webdriver` is `true`.
- **Branded browsers run as shipped**: Brave's Shields and Edge's tracking
  prevention act as they do for your users, from a profile prepared on first
  use. Differences they cause are explained by the requests they blocked.
  `--neutral` captures them without it: each browser starts from a new
  profile, Brave with its ad and tracker blocking off (Edge's tracking
  prevention has blocked nothing in our tests, so it has nothing to turn off
  yet), and `host.json` records `neutral` for each Blink browser. For a
  warmed profile it also lists the blocking lists and other components the
  profile held, with their versions (`components`).
  `omnisnap warm brave` rebuilds the prepared profile now.
- **No Firefox?** `omnisnap install firefox` downloads Mozilla's official
  build, verifies its SHA-512 and Mozilla's OpenPGP signature on
  `SHA512SUMS`, and keeps it in the Omnisnap cache; `uninstall firefox`
  removes it, and downloads only when you run it. A run that includes Brave
  or Edge visits example.com and wikipedia.org once per browser every 7 days,
  or after a major version change, to prepare its profile, unless the job is
  neutral or you pass `--no-warm`; `omnisnap warm <browser>` visits the same
  two pages when you run it.
- **Memory.** By default Omnisnap uses every browser it finds, but keeps at
  most three open at once: with more, it captures every page with the first
  three (the baseline among them), closes them, and goes on with the next
  group. Pages are then captured minutes apart between groups, so a page that
  changes over time can differ between them. `--max-browsers N` changes the
  limit (with enough memory, set it to the number of engines to capture them
  all together), and `--engines` runs fewer browsers, for example
  `--engines chrome,firefox,webkitgtk` (one per engine family). On Linux, if
  memory still runs out, the system closes one of Omnisnap's browsers before
  your own programs; Omnisnap retries that capture or reports the engine.

Supported OSes: Linux (x64, arm64), macOS 13 or newer (Apple silicon, Intel),
Windows 10 or newer (x64).

**Environment.**

- `OMNISNAP_WEBKIT=wpe` or `gtk` picks the Linux WebKit when both WPE and
  WebKitGTK are installed (unset, both are listed).
- `OMNISNAP_NO_SANDBOX=1` passes Blink browsers `--no-sandbox
  --disable-dev-shm-usage` and turns off WebKit's sandbox, for containers and
  Ubuntu 24.04 or newer, which deny unprivileged user namespaces. It weakens
  isolation, so keep it to CI; Omnisnap never sets it itself.
- `WEBKIT_HEADLESS=0` shows the WebKitGTK windows instead of the private
  headless display, for debugging.
- `OMNISNAP_BINARY`, for the npm and PyPI wrappers, names the binary to run.

## From a test suite (npm, PyPI)

Both wrappers are thin: they write a job file, run the binary, stream its
progress events and return the parsed `summary.json`. No logic is
reimplemented, so both behave like the CLI.

```js
import { run } from 'omnisnap';

const summary = await run({
  pages: ['http://localhost:3000/', 'http://localhost:3000/pricing'],
  engines: ['chrome', 'firefox'],
  out: './omnisnap-out',
  onProgress: (event) => console.log(event.type),
});
for (const r of summary.results) {
  console.log(`${r.page.slug} ${r.engine.engine}: ${r.stats.report} to report`);
}
```

```python
from omnisnap import run

summary = run(
    pages=["http://localhost:3000/", "http://localhost:3000/pricing"],
    engines=["chrome", "firefox"],
    out="./omnisnap-out",
    on_progress=lambda event: print(event["type"]),
)
for r in summary["results"]:
    print(r["page"]["slug"], r["engine"]["engine"], r["stats"]["report"], "to report")
```

Also `browsers()`, `merge(bundles, out)` and `report(bundle)`. Options
(snake_case in Python): `engines`, `baseline`, `runs`, `out`, `viewport`,
`viewports`, `timeouts`, `probes`, `fontParity`, `neutral`, `hostId`;
`allowSmallPages` to turn the bot-wall rule off for small test pages;
`maxBrowsers` for `--max-browsers`; `config` to name the config file, or
`false` for none; and, in npm only, `cwd`, the directory the binary starts in. A non-zero exit raises a typed error carrying the exit code and
stderr; findings do not. Set `OMNISNAP_BINARY` to use a binary of your own.
The TypeScript declarations ship with the npm package.

## In CI (GitHub Action)

The reusable workflow runs the job on Ubuntu, Windows and macOS runners. That
gives Linux and Windows developers real Safari. It merges the three bundles
into one report and posts one comment on the pull request, updated in place
on every push. It is **report-only: every job succeeds, whatever it finds.**
The Action runs `--max-browsers 4`, so `macos-latest` captures Chrome, Edge,
Firefox and Safari in one group.

> **Slow Linux setup.** The Ubuntu job installs WebKitGTK, Weston and the
> parity fonts from the Ubuntu package mirror, which can be slow depending on
> demand (on 2026-11-20 it served about 50 KB/s). The Action caches the
> packages per runner image, so a later run on the same image downloads
> nothing, and it stops downloading after `setup-timeout` (300 s by default):
> past it the job warns and captures with Chrome and Firefox. A pull request's
> first run still pays for the download, so on a slow day that run can lose
> WebKitGTK.

Create `.github/workflows/omnisnap.yml`:

```yaml
name: Omnisnap report          # the fork follow-up matches this name

on: pull_request

permissions:
  contents: read
  pull-requests: write         # to post the comment

jobs:
  omnisnap:
    uses: GerMP21/Omnisnap/.github/workflows/report.yml@v0.3.1
    with:
      start: npm ci && npm run build && npx serve -l 3000 dist
      wait-on: http://localhost:3000
      pages: |
        http://localhost:3000/
        http://localhost:3000/pricing
```

| Input | Default | What it does |
|---|---|---|
| `pages` | (required) | one URL per line, as the runner sees them |
| `start` | | the command that builds and serves your site; the Action backgrounds it, so do not end it with `&` |
| `wait-on` | | a URL polled until the server answers |
| `engines` | every installed | comma-separated engine ids |
| `baseline` | `chrome` | the engine the others are compared with; the Action passes `chrome` unless set, so a self-hosted runner without Chrome sets a Blink browser it has |
| `runs` | `2` | captures per engine and page |
| `viewports` | `1280x800` | one viewport per line as `WIDTHxHEIGHT` (`390x844`); with more than one, every page is captured at each, under its own slug, and the job takes about that many times as long |
| `macos` | `every` | `labelled` runs the macOS job only on PRs labelled `omnisnap:safari`; `never` drops it |
| `version` | `v0.3.1` | the release the binary is downloaded from |
| `setup-timeout` | `300` | Linux: seconds the engine package downloads may take |
| `artifact-prefix` | `omnisnap` | artifact names `<prefix>-<runner label>` (`omnisnap-ubuntu-latest`) and `<prefix>-merged`; only for a run that calls `report.yml` more than once. With a custom prefix, pass `artifact: <prefix>-merged` to `report-comment.yml` in the fork follow-up |
| `artifact-retention-days` | `7` | printed in the log only; retention is a repository setting |

Pull requests from forks get their comment from a follow-up workflow that
never runs fork code. The setup, a `start` command for each common stack and
the troubleshooting table are in
[`docs/github-action-setup.md`](docs/github-action-setup.md) and
[`docs/github-action-fork-comments.md`](docs/github-action-fork-comments.md).
The composite action alone (`GerMP21/Omnisnap/action`) is described in
[`action/README.md`](action/README.md).

## Why geometry, not pixels

Cross-browser visual testing today means one of two things:

- **pixel diffs**, which flag everything after the first line that wraps differently;
- tools that compare each browser **with its own past screenshots**, so they never notice that Safari and Chrome disagree right now.

Omnisnap compares **element geometry** across engines instead: sizes,
positions, line wraps, overflow, truncation. Each difference is reported at
the element where it starts, not at every element it pushes down the page. On
top of that, Omnisnap tells you:

- **why it happens:** the page is measured again with suspected causes neutralized (fractional line-heights, fonts, form-control defaults); when the difference disappears, the cause is confirmed;
- **whether anyone would see it:** visible consequences (clipped content, a new scrollbar, a broken alignment) are separated from engine differences nobody notices;
- **which engine is wrong:** a third engine family decides which one is the odd one out, and Chrome can be the one at fault;
- **which design rule it breaks:** alignments, equal heights and even spacing that the other engines keep.

## What it detects

Every element is compared with the Chrome baseline. The full rules and
thresholds are in the specs linked under each list.

**Layout differences** (cause kinds):

| Kind | Meaning |
|---|---|
| `only-in-<engine>` | the element exists in one engine only |
| `hidden-in-<engine>` | visible in one engine, hidden in the other |
| `truncated-in-<engine>` | text cut by an ellipsis or line clamp in one engine only |
| `width`, `height` | the box changed size (≥ 2 px and ≥ 1%) |
| `position` | the box moved relative to its parent (≥ 2 px) |
| `wrap` | the text takes a different number of lines |
| `overflow-x`, `overflow-y` | overflow appears or disappears and changes by more than 4 px |
| `text-shifted` | the text moved inside a box that did not change |
| `children-differ` | the element's children do not match across engines |
| `children-moved` | all the children moved: the parent is the cause |
| `columns` | a table split its columns differently at the same total width |
| `intent-*` | a design relation the other engines keep is broken: shared edges, equal sizes, equal gaps, grid columns, no overlap (needs a third engine family) |

Source: [SPEC-layout-diff.md](specs/SPEC-layout-diff.md).

**Appearance:** `appearance`, for images, SVG, canvas, video, iframes and
background images. It is used when the geometry matches but the pixels
differ (SSIM below 0.90).
Source: [SPEC-appearance-diff.md](specs/SPEC-appearance-diff.md).

**DOM audit** (problems in a single engine; no comparison needed):

| Check | Meaning |
|---|---|
| `page-horizontal-scroll` | the document is wider than the viewport |
| `clipped-text` | text cut off by `overflow: hidden` or `clip` |
| `truncated-text` | text with an ellipsis or a line clamp (info) |
| `overlap-interactive` | two interactive elements overlap by ≥ 4 px |
| `offscreen-interactive` | a visible interactive element lies outside the page |
| `zero-size-interactive` | an interactive element with text but no width or height |
| `protrudes-parent` | an element sticks out of its parent and covers a sibling |

Source: [SPEC-dom-audit.md](specs/SPEC-dom-audit.md).

**Page warnings:**
- the viewports differ;
- the node cap was hit;
- the page changed during capture;
- the engines rendered different page states;
- web fonts failed differently;
- requests were blocked, for example by a branded browser's blocker (Brave, Edge).

### What it takes into account

**Avoiding false alarms:**
- **Two runs per engine.** What changes between them is dynamic (carousels, clocks, ads) and is masked.
- **Tolerances:**
  - 2 px for sizes and positions;
  - 1% for reported sizes;
  - 20% of the height for inline tops.

  Inline box heights are ignored, because each engine measures the same font's content area differently.
- **Cause, not effect.** When a parent narrows, its children reflow, and only the parent is reported. The same applies to boxes that grow because a child grew and to siblings pushed along. In inline text flow, only the first changed box counts.
- **A knowledge base of normal engine differences:**
  - K1: fractional line-height rounded differently;
  - K2: `line-height: normal` resolved differently;
  - K4: text advance differs;
  - K5: a long token (URL) breaks differently;
  - K8: form-control default sizes.
- **Deliberate hiding:** text moved a viewport out of sight on purpose (`text-indent: 100%`, `-9999px`) is not reported as clipped.
- **Inline images:** line-box metrics around an inline image differ between Blink and Firefox, without anything visible changing. These causes go to Info.
- **Vertical overflow alone:** engines count the overflow of text with a tight line height differently. When nothing else changes and nothing is clipped, the cause goes to Info.
- **Content that is not layout:** when an element shows different text in each browser, is hidden in both, or its picture had only moved with the rest of the page, the cause goes to Info and its title says so. Missing, clipped or truncated content always stays in Report.
- **Branded browsers:** a difference caused by a blocked request is linked to the block (`blockedBy`).

**Consequences:**
- **Hard** (always Report): presence, visibility, clipped, scrollbar, protrusion beyond the viewport, truncation.
- **Soft:** visible overflow, line count, an interactive element moved, a structural change (≥ 8 px and ≥ 10%), broken intent, content moved inside its box.

**Evidence on each cause:**

| Evidence | Meaning |
|---|---|
| `mechanism` | which neutralizing probe removes the difference: `lh`, `font`, `controls`, `all`; `layout` if none does; `author-font` when the page asks each engine for a different font |
| `perception` | whether the eye notices it: alignment broken, overlap created, order flipped, spacing changed; sizes ≥ 8% and ≥ 2 px |
| `calibration` | whether the page's own systematic engine differences predict the change |
| `consensus` | which engine is the odd one out (needs a third engine family) |
| `ink` | whether the change is visible in the pixels, against the page's own noise floor |
| `intent` | the relations kept by the other engines and broken here |
| `novelty` | on how many other crawled sites the same pattern occurs (the shipped table holds 300 patterns from a 457-site crawl) |

**Tier and ranking:**
- **Report** holds a hard consequence, or a consequence the knowledge base does not explain. Everything else is **Info**.
- A tree model (LightGBM) gives each cause a `score` that ranks causes within a tier; it does not set the tier.
- Repeated findings merge into one cause. Causes are ranked by tier, then score, then impact.

Source: [SPEC-triage.md](specs/SPEC-triage.md).

## How it works

1. **Discovery** finds every browser on the machine, with its version, without launching it.
2. **Capture**: each engine loads the page at the same viewport, waits until it has settled (fonts, lazy content, animations), and records the geometry of every element and a full-page screenshot. Two runs per engine let dynamic content (carousels, ads) be recognized and masked.
3. **Layout diff**: elements are matched across engines, and each difference is traced to the element where it starts, with the rule that explains it.
4. **Appearance**: images, SVG and canvas are compared in pixels where geometry cannot see a difference.
5. **Triage** sorts causes into Report and Info with the evidence: probes, the third engine, visible consequences, a knowledge base of known engine differences.
6. **The report** is written into the bundle, readable offline.

## Principles

- **Your browsers, as installed.** No bundled engines, no silent downloads.
- **Nothing leaves your machine.** Captures and reports stay in a local folder; there is no service.
- **No test code.** A URL is enough; a job file covers many pages.
- **Report, don't block.** A wrong failure gets a visual gate switched off; a pass/fail mode waits until report mode has shown how noisy real projects are.
- **Every claim has a known answer.** Precision and recall are measured against planted bugs, realistic bugs injected into real pages, and bug-free control pages, not opinions.

## Measured results

Rows that name a metric come from four committed reports of `v0.3.1`. Two are
synthetic suites, [`planted`](bench/results/2027-01-01-v0.3.1-planted/report.md) and
[`planted-engines`](bench/results/2027-01-01-v0.3.1-planted-engines/report.md), and two use real sites,
[`mutation`](bench/results/2027-01-01-v0.3.1-mutation/report.md) and
[`real-sites`](bench/results/2027-01-01-v0.3.1-real-sites/report.md). All were measured on one
Linux machine with Chrome 158 as the baseline against Firefox 162 and WebKitGTK
2.54, with two runs per page, except `real-sites`, which uses one. A test fails
if this table and the reports disagree.

In the synthetic suites, each bug page plants a CSS rule that only one
engine applies, modelled on a documented cross-engine difference, so they
measure whether Omnisnap finds bugs of known shape, not its precision on real
sites. The original suite has 31 pages: 24 bugs plus control, knowledge-base
and native form-control pages, and CI runs it on every pull request. The
planted-engines suite has 196 pages: 46 bugs, each planted in Gecko, WebKit and
Blink, plus a control page for each and 10 pages with acceptable engine
differences. Its held-out half is a set of templates that were never used to
fix the suite.

The mutation set takes real sites that the triage model was never trained on
and injects one CSS change at a time in Firefox or WebKitGTK. It measures how
many of those changes Omnisnap finds, by the change's own effect on the page.
The sites are live and their natural engine differences are not labelled, so
the causes on their clean pages are neither false alarms nor a precision.

The real-sites set measures that precision: how many of the causes reported on
real sites are bugs a visitor could notice. **Most are not.** The others are
differences that harm neither page, or content that changed between the two
captures. A model proposed a label for each of 800 sampled causes, and the
maintainer confirmed or changed every one, then decided again where a second
look by a model differed. On the 80 causes the
maintainer labelled without seeing the model's answer, the two agreed little
(kappa 0.30, where 1 is full agreement), so read these figures with care.

These are live sites, whose developers have probably already fixed most visible
bugs, so few are left to find. Omnisnap is meant for use during development,
where pages usually have more bugs, and a larger share of its reports may be
real. We have not measured that.

| Check | Result |
|---|---|
| Original suite: planted bugs found at the right element, Report tier `sets.planted.metrics.recall.report` | **24/24** |
| Original suite: Report causes that are not a planted bug `sets.planted.metrics.falseAlarms.count` | **1** over 31 pages (WebKitGTK, native form controls) |
| Original suite: design-intent violations caught `sets.planted.metrics.intent` | **6/6** |
| Planted-engines: bugs found at the right element, Report tier `sets.planted-engines.metrics.recall.report` | **88/138** (64%) |
| Planted-engines: bugs found at the right element, Report or Info `sets.planted-engines.metrics.recall.reportOrInfo` | **118/138** (86%) |
| Planted-engines, held-out half: bugs found, Report tier `sets.planted-engines.metrics.recall.bySplit.held-out.report` | **46/87** (53%) |
| Planted-engines: Report causes that are not a planted bug `sets.planted-engines.metrics.falseAlarms.count` | **23** over 196 pages |
| Planted-engines: pages with the same result in both runs `sets.planted-engines.stability.stable` | **196/196** |
| Real sites, changes injected in Firefox: found, Report tier `sets.mutation.metrics.recall.byPair.firefox.report` | **1849/2486** (74%) |
| Real sites, changes injected in WebKitGTK: found, Report tier `sets.mutation.metrics.recall.byPair.webkitgtk.report` | **1650/2247** (73%) |
| Real sites: Report causes per clean page (unlabelled) `sets.mutation.metrics.cleanReport.perPage` | **8.54** over 267 pages |
| Original suite through the npm and PyPI packages, installed as published | Linux 24/24, Windows and macOS 23/24 (live captures on each runner's fonts); 0 on controls |
| Driver conformance: Chrome, Edge, Firefox, WebKitGTK, Safari | passes on all three OSes |
| Diff + triage, largest golden page / 10,000 elements | 72 ms / 62 ms |
| Elements matched between engines, real sites (prototype) | **≥ 99.9%** |
| Real sites, Firefox, held-out half: sampled Report causes that are bugs `sets.real-sites.precision.groups.held-out.firefox.report.precision` | **16/215** (7%) |
| Real sites, WebKitGTK, held-out half: sampled Report causes that are bugs `sets.real-sites.precision.groups.held-out.webkitgtk.report.precision` | **4/198** (2%) |
| Real sites: agreement between the model and the maintainer on the blind sample, Cohen's kappa `sets.real-sites.precision.agreement.kappa` | **0.30** over 80 causes |

## Roadmap

The current release is `v0.3.1`. The first stable release was `v0.3.0`.

| Milestone | Delivers | State |
|---|---|---|
| **M0**: capture + viewer | Browser discovery on three OSes; CDP, WebDriver BiDi and WebDriver Classic drivers; capture; viewer; single-engine audit; `install firefox` | done; the network job that installs Firefox, discovers, launches and uninstalls it is green on Linux and Windows (2026-11-26, run 45860965902) |
| **M1**: layout diff | Cross-engine comparison, design intent, appearance, triage with explanations, branded-browser causes | done; the rules set the Report/Info tier and the tree model ranks causes within it |
| **M2**: CI report | GitHub Action on Linux, Windows and macOS, merged PR comment, npm and PyPI packages | done; shipped as `0.3.0` |

`v1` is not planned yet: the criteria that earn it are not decided.

Next, from the [backlog](tasks/backlog.md):

- Two spec items not implemented yet:
  - the `--no-probes` and `--open` flags;
  - knowledge-base entries as versioned data with the engine versions they were validated on.

The task list with every check and what backs it is [`tasks/todo.md`](tasks/todo.md).

## Repository

| Path | Contents |
|---|---|
| [`cmd/omnisnap/`](cmd/omnisnap) | the CLI entry point; the code is under [`internal/`](internal) |
| [`action/`](action/README.md), [`.github/workflows/report.yml`](.github/workflows/report.yml) | the composite action and the reusable report workflow |
| [`packages/`](packages) | the npm wrapper and its platform packages, the PyPI wrapper |
| [`schema/`](schema/README.md) | the five JSON Schemas of the bundle contracts, published at `https://omnisnap.org/schema/` |
| [`docs/`](docs/) | [quickstart](docs/quickstart.md), [Action setup](docs/github-action-setup.md); the [one-pager](tasks/plan.md#the-one-pager-2026-11-08) is in the plan |
| [`docs/internals/`](docs/internals/Home.md) | the developer wiki: how every module works inside, published to the [GitHub Wiki](https://github.com/GerMP21/Omnisnap/wiki) |
| [`specs/`](specs/CAPABILITY-MAP.md) | the module specs and their shared [conventions](specs/CONVENTIONS.md) |
| [`tasks/`](tasks/plan.md) | the original plan (written as v1; its M2 ships as 0.3.0), its closed task list, and the [backlog](tasks/backlog.md) of problems not planned yet; planned work is in [`openspec/changes/`](openspec/changes) |
| [`testdata/planted/`](testdata/planted) | the planted pages and their expectations |
| [`tools/release/`](tools/release) | release builds, staging for the packages, the platform wheels |
| [`spikes/layout-diff/`](spikes/layout-diff/README.md) | the throwaway Node.js prototype: results, lessons, and the pieces the Go core keeps |
| [`THIRD-PARTY-NOTICES.md`](THIRD-PARTY-NOTICES.md) | licenses of what ships from others (the Go modules in the binary, the website's fonts) and of the vendored development tooling |

Build and test from a checkout:

```sh
go build ./... && go test ./...                              # unit tests
go test -tags browsers ./internal/drivers/... -run Conformance   # against your browsers
go test -tags e2e ./test/e2e/... -run Planted                # the planted gates
```

[CONTRIBUTING.md](CONTRIBUTING.md) has the full list of checks.

## Contributing

Contributions are welcome, and [CONTRIBUTING.md](CONTRIBUTING.md) covers the
workflow: where to post, the checks to run, the rules the codebase lives by,
and how a significant change is planned before it is coded. Every commit is
signed off under the [Developer Certificate of Origin](DCO.txt), and every
contributor signs the [Contributor License Agreement](CLA.md) once, on their
first pull request. Participation is governed by the
[Code of Conduct](CODE_OF_CONDUCT.md).

Reports of real cross-browser layout bugs you have hit are especially useful:
they become planted test pages. Questions and ideas go to
[Discussions](https://github.com/GerMP21/Omnisnap/discussions).

## License

[GNU Affero General Public License v3](LICENSE.txt), or (at your option) any
later version. The Go modules linked into the binary, the website's fonts and
the vendored agent skills keep their own licenses; see
[THIRD-PARTY-NOTICES.md](THIRD-PARTY-NOTICES.md).
