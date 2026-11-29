# Implementation Plan: Omnisnap v1

The v1 plan as written on 2026-11-08, with the one-pager it started from (last section), kept as a record. Current design decisions live in each OpenSpec change's `design.md` under [openspec/changes/](../openspec/changes/) and in History decisions (project ZANZIBAR).

## Overview

Build Omnisnap v1 as specified in [`specs/`](../specs/CAPABILITY-MAP.md): one Go binary that discovers the installed browsers, captures every engine, compares element geometry against the Blink baseline, triages the differences and writes a self-contained report; then a report-only GitHub Action across Linux, Windows and macOS, and thin npm/PyPI wrappers. Milestones: **M0** capture + viewer, **M1** layout diff, **M2** CI report (v1 = M2 released). Tasks: [`todo.md`](todo.md) (86 tasks, 12 phases, a checkpoint after each phase).

## Architecture decisions

- **Walking skeleton first.** Phase 2 delivers `omnisnap <url>` end-to-end with Chrome only (discovery → process → CDP → capture → viewer → cli) before any second engine. Every later task extends a working binary.
- **Highest risks first.** Safari on a macOS runner (Task 2) and the WebDriver Classic + scroll-and-stitch path (Phase 3) come before diff work: they decide whether WebKit is in v1 at all.
- **The spike is the oracle.** Injected scripts are embedded unchanged (Task 3); the planted suite and spike captures become fixtures (Tasks 4, 5); layout-diff, appearance and triage are ported against golden parity tests, not re-designed.
- **Contracts before consumers.** Schemas (Phase 1) precede every module that writes or reads artifacts; wrappers and the Action only consume `job.json`, NDJSON and `summary.json`.
- **Tier stays rule-based** (PRD 1.3.0 #4). The tree model is wired as a ranking score; switching the tier is a separate, gated decision (Task 76).
- **Ground-truth tooling is a separate, unshipped binary** (`cmd/omnisnap-lab`); `mutate.js` never ships to users.
- **Dependencies need approval** (CONVENTIONS "Ask first"): `github.com/coder/websocket` (Task 9), a JSON Schema validator for tests (Task 6), `github.com/dmitryikh/leaves` (Task 63), `go.uber.org/goleak` for tests (Task 22). Each task that adds one starts with that approval.

## Phases

| Phase | Tasks | Delivers | Milestone |
|---|---|---|---|
| 0 Foundation and risk | 1–5 | repo, CI, Safari smoke, fixtures from the spike | M0 |
| 1 Contracts | 6–8 | JSON Schemas + Go types | M0 |
| 2 Walking skeleton | 9–15 | `omnisnap <url>` with Chrome → bundle + viewer | M0 |
| 3 Engines | 16–24 | Firefox (BiDi), WebKitGTK and Safari (Classic), conformance | M0 |
| 4 Capture discipline | 25–33 | runs, lanes, failure policy, resume, probes, fonts, cleanup, all-OS discovery, golden geometry | M0 |
| 5 M0 completion | 34–38 | dom-audit, `install firefox`, viewer polish | **M0 release (v0.1)** |
| 6 Layout diff | 39–48 | matching, causes, tables, intent, parity | M1 |
| 7 Appearance | 49–51 | ink evidence, graphics SSIM | M1 |
| 8 Triage and M1 pipeline | 52–64 | KB, consequences, tiers, evidence, model score, diff in the CLI and viewer, planted gates | M1 |
| 9 Branded | 65–68 | warmed templates, blocked-request attribution, `--neutral` | M1 |
| 10 Ground truth | 69–76 | lab binary, mutation testing, crawl, dataset, training, model decision | **M1 release (v0.2)** |
| 11 CI and distribution | 77–86 | merge, Action, release tooling, npm, PyPI, names | **v1 (M2)** |

Parallel lanes once Phase 2 is done: Phase 3's three protocols are independent (one agent each); Phase 6 and Phase 5 can overlap; in Phase 11, merge/Action and the wrappers are independent after release tooling (Task 82).

## Risks and mitigations

| Risk | Impact | Mitigation |
|---|---|---|
| Safari doesn't run unattended on hosted macOS runners | High: no real Safari in v1 | Task 2 in week one; fallback: WebKitGTK as the WebKit result, Safari documented as local-only |
| Classic scroll-and-stitch too slow or inexact | High: WebKit captures dominate time (spike: 2.5× Chrome) | Go-native stitching (Task 19), lanes (Task 25), conformance thresholds (Task 22) |
| Port drifts from the spike's validated behaviour | High: precision work lost | golden parity gates (Tasks 33, 47, 59) before any change; changes need approval |
| Tree model doesn't beat the rules | Medium | tier stays rule-based; score hidden if it adds nothing (Task 76) |
| Memory / disk on developer machines (WSL: 8 GB VM, virtual disk on C:) | Medium | no disk caches, cleanup layers, one browser per engine, disk-space guards (Tasks 29, 73) |
| Edge tracking prevention inactive under automation | Medium: Edge differences unexplained | Task 68 investigates headed on Windows before claiming support |
| Name availability (npm, PyPI) | Medium: package names | Task 85 early (it is not code: can happen any time). `omnisnap.org` registered 2026-11-17 |
| Fork PRs can't comment with the default token | Low | `workflow_run` pattern (Task 80) |

## Open questions

None block a task. The non-blocking ones are listed in each spec.

Resolved (2026-11-17):

- Schema host: `omnisnap.org` is registered; schema `$id`s use `https://omnisnap.org/schema/` from Task 6 on and are published by the `omnisnap-schemas` Worker (`.github/workflows/deploy.yml`).
- Go module path: `github.com/GerMP21/Omnisnap` (the repository).
- `dom-audit` ships in v1, Info-only (Tasks 34–35).
- Tree model's role: left to Task 76, decided on the round-6 data.
- macOS runner policy: each project chooses through an input; the default is `labelled` (Safari only on PRs labelled `omnisnap:safari`; `every` opts back in, `never` drops the job) — Task 79.

## The one-pager (2026-11-08)

The idea one-pager the plan was written from, moved here from `docs/ideas/omnisnap.md` on 2026-11-28. It is kept as written; notes marked "Resolved since" give the later answer.

Status (2026-11-08): **v1 specified and planned**: 17 module specs in [specs/](../specs/CAPABILITY-MAP.md), 86 tasks in [tasks/](todo.md). The layout-diff spike (rounds 1–6) validated detection; precision on real sites is not measured yet. · License: AGPL-3.0-or-later · Related: PRD (amended by its changelog) · [Spike README](../spikes/layout-diff/README.md) · Scientific grounding (the PRD and scientific-grounding notes, removed 2026-11-20 in 286943a)

### Problem statement

How might we tell a frontend developer exactly which elements render differently across the engines their users actually run, in seconds, using only the browsers already installed and no test code?

### Recommended direction

**The Inspector, with a report-only CI Action.**

`omnisnap <url>` finds every browser on the machine and captures each engine after the page has settled. It then compares *element geometry* (sizes, positions, line wraps, overflow) against the Blink render, reporting each difference at the element where it starts. Each difference comes with what a developer needs to act on it:
- why it happens (causal probes, with the fix verified when the mechanism is known);
- whether anyone would see it;
- which engine is the odd one out;
- which design rule it breaks.

A side-by-side viewer outlines each finding on every engine's screenshot. Branded browsers run as shipped, from prepared ("warmed") template profiles, and their differences come with a cause: the requests their built-in blockers stopped.

The same job runs in a GitHub Action on Ubuntu and Windows runners (macOS is opt-in, through an input), giving Windows and Linux developers real Safari. The Action posts one merged report on the PR and never fails the build. Report mode measures real-world noise; the pass/fail gate ships only once those numbers say it's safe.

**Why this direction**
- Element-level layout comparison is a capability no tool ships. Pixel diffs break at the first reflow, and existing tools compare each browser only with its own past screenshots.
- A short demo of one command showing every engine is what wins OSS adoption.
- Report-only CI delivers Safari without the false failures that get visual gates switched off.

**Architecture:** a single Go binary (`job.json` in → artifact bundle out). The injected JS does the real work. npm and PyPI packages are thin wrappers around the binary. Nothing is downloaded by default; `omnisnap install firefox` is an explicit opt-in. The repository lives in the author's own GitHub organization. Licensed AGPL-3.0-or-later.

### Key assumptions to validate

- [ ] **Layout diff is mostly signal.** *Detection validated, precision open (2026-11-08):*
  - 24/24 planted bugs found at the right element, including 16 realistic cross-engine bug patterns added in round 5;
  - 0 Report causes on bug-free control pages in five engines;
  - design intent catches 6/6 planted intent bugs, with no false alarm;
  - elements matched: 100% on the owner's site, ≥ 99.9% on real sites.

  Precision on real sites is not measured: manual labels were withdrawn as unreliable. It will be measured with automated ground truth: realistic bugs injected into real pages, and a tree model compared with the rules at equal recall. The round-6 training run is paused until drive C: has free space (task 76).

  Resolved since (2026-11-19, Task 76): the crawl ran on 457 pages and the gate was run on it; the model reaches 15/24 on the planted suite where the rules reach 24/24, so the rules set the tier and the model only ranks (the gate is in `docs/status-2026-11-19.md`).
- [ ] **Branded quirks reproduce from warmed template profiles.** *Half validated:* Brave yes (fresh profile blocked 0, warmed 3). Edge no: its lists are a downloadable component, and it blocked nothing under headless automation even after downloading them. Next: test Edge headed on a Windows runner (task 68).

  Resolved since (2026-11-19, Task 68): Edge blocked 0 headless and 0 headed, on Linux and on the Windows runner, so Edge is not claimed for `blockedBy` (`specs/SPEC-branded.md`).
- [ ] **Safari runs unattended on GitHub macOS runners.** Not tested yet: a ten-line smoke workflow in week one (task 2). WebKitGTK on Linux works headless as a WebKit *layout* proxy (it renders with Skia, so not Safari *pixels*).

  Resolved since (2026-11-19, Tasks 2 and 23): yes. The smoke workflow is green on `macos-latest` with Safari 27.2 (run 44576789379), and driver conformance passes on it (run 44616414655).
- [ ] **Developers will actually run it.** The report-only Action stays installed on ≥ 5 outside repos for a month; the README demo turns into stars and installs.
- [ ] **Browser discovery stays under 300 ms** on Windows and Linux. The slow parts are Flatpak, Snap and reading version numbers (tasks 30–32).

  Resolved since (2026-11-20, Task 32): median of 10 on the runners, Linux 3.9 ms, Windows 50 ms, macOS 103 ms (run 44658320035).

### MVP scope

| Step | Scope |
|---|---|
| **Spike** (throwaway, done) | Rounds 1–6 in `spikes/layout-diff/`. What it hands over:<ul><li>the injected scripts: settling, extraction, causal probes, bug injection;</li><li>the matching, root-cause, triage and design-intent rules;</li><li>the planted suite (31 pages);</li><li>mutation testing and the tree-model training pipeline.</li></ul> |
| **M0**: capture + viewer | Go core:<ul><li>browser discovery (Windows registry; Linux .desktop files, PATH, Flatpak, Snap; macOS mdfind);</li><li>CDP / BiDi / WebDriver Classic drivers;</li><li>capture discipline: font parity, two runs, parallel engine lanes, failure policy, resume;</li><li>process and profile cleanup;</li><li>`job.json` → bundle;</li><li>side-by-side viewer and single-engine DOM audit;</li><li>Safari smoke test on a macOS runner;</li><li>opt-in `omnisnap install firefox`.</li></ul>Tasks 1–38. |
| **M1**: layout diff | Layout diff ported to Go (matching, root causes, design intent). On top of it:<ul><li>appearance checks on matched crops of graphics elements;</li><li>triage: the catalog of expected engine differences, visible consequences, Report/Info tiers, evidence;</li><li>the tree-model score, used for ranking;</li><li>branded-browser causes (template profiles + blocked-request list);</li><li>the planted suite as CI gates.</li></ul>Tasks 39–76. |
| **M2**: CI report | GitHub Action across 3 OS runners, `omnisnap merge`, PR comment, report-only. npm and PyPI packages ship here. **v1 = M2 released.** Tasks 77–86. |

### Not doing (and why)

- **Pass/fail gate:** one wrong failure gets the Action uninstalled. It waits for noise data from report mode.
- **Whole-page pixel/SSIM diff across engines:** breaks at the first reflow, and bug-free pages fail it from rasterization noise alone. Pixels are only compared on matched element crops.
- **Two native implementations:** one Go core; Node and Python are thin wrappers.
- **Neutralizing branded browsers by default:** that erases the quirks we're trying to catch. `--neutral` is opt-in.
- **Bundling or silently downloading browsers:** only the explicit `omnisnap install firefox`.
- **Per-browser quirk handlers up front:** one adapter per engine family. A branded browser gets its own handler only when a real bug demands it. Arc is dropped (maintenance mode); Tor Browser is out (it disables remote automation by design).
- **An LLM or vision model in the product:** the only learned part is a small local tree model (LightGBM), trained on automatically generated ground truth. The MCP layer (variation 6) comes after v1, built on the JSON output.
- **Manual labels as ground truth:** withdrawn as unreliable (PRD 1.4.0). Ground truth comes from planted pages, injected bugs and null pairs.
- **Clock control and A/B seeding in v1:** deferred until report mode shows how often engines render different page states.
- **Multi-machine capture network (variation 7):** after v1. M2's job spec, bundles and merge command lay its groundwork.
- **Mobile browsers:** they need simulators or devices; a different problem.
- **GitLab, Bitbucket, self-hosted runners:** GitHub first.

### Open questions (2026-11-08)

- **Go module path:** `github.com/<the author's org>/omnisnap`. The org name is to be filled in before task 1.
  Resolved since (2026-11-17, "Open questions" above): `github.com/GerMP21/Omnisnap`.
- **Register `omnisnap.org`, and claim `omnisnap` on npm and PyPI** (task 85). `omnisnap.org` was registered on 2026-11-17 and already serves the schema `$id`s from the `omnisnap-schemas` Worker; npm and PyPI remain. Registry lookups (RDAP) on 2026-11-06 had shown no registration for `.org`. `.com`, `.net` and `.app` are taken, and `.dev` is a parked Hostinger page. Publish placeholder releases before announcing; that also confirms npm accepts the name. Platform packages can use `omnisnap-<os>-<arch>` names, so no npm scope is needed.
  Resolved since (2026-11-18, Task 85): all four names are claimed: the domain, the GitHub repository, `omnisnap@0.0.0` on npm (deprecated) and `omnisnap 0.0.0` on PyPI (yanked). The platform packages use the `@omnisnap` scope after all, from `v0.1.0-rc.2` on (`specs/SPEC-wrappers.md`).
- **The tree model's role in v1:** ranking only, or also deciding the tier? Task 76 decides, once training has data.
  Resolved since (2026-11-19, Task 76): ranking only; the rules set the tier.
- **Safari on every PR, or only on labeled ones?** macOS runners cost more (task 79).
  Resolved since (2026-11-17, "Open questions" above; Task 79): each project chooses through an input; the default is `labelled`.
- **DOM audit in v1:** proposed as informational only, with checks promoted one by one.
  Resolved since (`specs/SPEC-dom-audit.md`): it ships in v1 (2026-11-17, Info-only at first) and is on by default since 2026-11-20 (286943a); `page-horizontal-scroll` and `clipped-text` are `report`, every other check `info`, and checks are promoted one by one.
