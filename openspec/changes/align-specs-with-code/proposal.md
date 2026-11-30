# Proposal

## Why

The documentation audit of 2026-11-29 (History ZANZIBAR-93, at `44d8299`) found that about thirty statements in `specs/` describe code that does not exist or no longer works that way. The owner decided the same day which side moves for each one. For seven of them the code changes to meet the spec, in `v0.3.0-rc.1`. Every other mismatch is fixed by correcting the spec. B19 closes as won't do. The stable `v0.3.0` is cut from v0.3.0-rc.1, so its specs have to describe the code that ships.

## What Changes

The seven code changes (all for v0.3.0-rc.1, all backward compatible):

- **`omnisnap version` prints the schema versions and the model version.** The first line stays `omnisnap <tag>`. Two lines follow: the schemas this binary writes (`capture/1 host/1 job/1 progress/1 summary/1`), and the shipped model (its training date and a short hash of `gbdt.json`).
- **Brave and Edge warm automatically on first use.** When a run includes Brave or Edge and no fresh template exists, it builds one first (today only `omnisnap warm` does), with a progress message and a new `warm` progress event. If the warm fails, the run goes on with a fresh profile and a warning. A run can now reach the network on its own: it visits `example.com` and `wikipedia.org` once per browser every 7 days, or after a major version change. The privacy lines in `README.md` and `docs/quickstart.md` change to say so. Whether CI and the Action warm, and whether a run can opt out, is design Open Question 1.
- **`host.json` records the profile each engine really ran with**, `warm` when a template was copied. That fixes the `fresh` label a warmed browser gets today. For a warmed Brave or Edge it also lists the blocking-list and component versions found in the template: a new optional field, `engines[].components`. `summary.json`'s hosts carry the same entries.
- **The graphics SSIM check also covers elements with a CSS background image.** `extract.js` records a new optional capture field, `bg`, on an element whose computed `background-image` holds a `url()` image or a gradient (owner, 2026-11-29: gradients included). Those elements go through the same SSIM check as `img`, `svg`, `canvas`, `video`, `picture` and `iframe`, with the boxes of their text and graphics descendants painted out. Findings can change on pages with background images.
- **`webkit` names this platform's WebKit** in `--engines` and in a job file's `engines`: `webkitgtk` (else `wpe`) on Linux, `safari` on macOS. Bundles record the resolved id, never `webkit`. On Windows it is skipped with a reason that says no WebKit engine exists there.
- **The knowledge base moves from Go code to data files.** The five entries (K1, K2, K4, K5, K8) move from `internal/triage/kb.go` to versioned JSON files in `assets/kb/`. Each file holds the text, the thresholds, the engine versions the entry was validated on, and its fixture page. The detection rules stay in Go, and each entry names one. A parity test proves that every match, title, explanation and fix is the same as today's.
- **A dev command validates any artifact:** `go run ./internal/schema/cmd/validate <file>...`. It finds the schema from the file's `$schema` or its bundle name, or from `-schema <name>`, and validates NDJSON line by line. It is not linked into `omnisnap`.

Corrections and closures:

- **B19 closes as won't do.** A WebKitGTK lane that cannot be sized keeps being compared, with its viewport note. `SPEC-capture.md` §1 and its success criterion 2, and `SPEC-drivers.md`, now say so.
- **Every other spec finding of the audit is corrected in the spec** (the should-fix findings in `specs/*.md` of category wrong-fact, contradiction or stale-rc): CONVENTIONS' dependency list and `assets/` tree, SPEC-cli's exit code 2, e2e plan and download rule, the `capture` subcommand in SPEC-capture, Xvfb in SPEC-process, macOS CI in SPEC-discovery, SPEC-merge and SPEC-ci-action, Safari conformance in SPEC-drivers, the warm wait in SPEC-branded, hand-written wrapper types in SPEC-wrappers, `gbdt.json` and `train.py --models` in SPEC-triage and SPEC-ground-truth, and the fixture paths and the santhosh-tekuri validator in SPEC-bundle-schema. The full list, finding by finding, is in design.md (Decision 9).
- No change is **BREAKING**. Every schema change is an optional field or event added within `1.json`. Every CLI change adds output after the unchanged first line, or accepts an id that used to be rejected as "not installed".

## Capabilities

### New Capabilities

- `cli-version`: what `omnisnap version` prints.
- `branded-warm-profiles`: when a branded browser gets a warmed template, how the user is told, and what happens when warming fails.
- `host-engine-record`: what `host.json` (and `summary.json`'s hosts) record about each engine's profile and blocking components.
- `graphics-appearance-check`: which elements the appearance-only SSIM check compares.
- `engine-selection`: how engine ids in `--engines`, `--baseline` and job files resolve to discovered browsers, including the `webkit` alias.
- `knowledge-base`: the expected-difference entries as versioned data, and their matching behaviour.
- `schema-validation-tool`: the dev command that validates an artifact against the published schemas.
- `capture-viewport`: what a capture records when an engine cannot be sized to the job's viewport, and that it is still compared (B19).

### Modified Capabilities

None. The only OpenSpec capability today is `website`, and this change does not touch it. The project specs in `specs/` are corrected in the same change (tasks group 9).

## Impact

- **Code:**
  - `internal/cli`: `root.go` (`runVersion`), `env.go` (`startBlink`, the warm and template hooks in `env`), `run.go` (the warm step before the first group, `makePlan`'s alias), `bundle.go` (profile and components per engine), `options.go` (the alias in `validate`).
  - `internal/branded`: `warm.go` (a warm that loads no page saves no template, plus the component scan) and `templates.go` (the template's metadata file).
  - `internal/schema`: `host.go`, `capture.go` (`bg`), `progress.go` (the `warm` event), and a new `cmd/validate/`.
  - `internal/appearance`: `graphics.go` and `ssim.go` (background-image elements, the paint-out).
  - `internal/triage`: `kb.go` (the rules, read from data), and a new `assets/kb/` with `embed.go` and one JSON file per entry.
  - `assets/inject/extract.js`, its spike copy `spikes/layout-diff/inject/extract.js` and `SHA256SUMS`: an injected-script change (CONVENTIONS "Ask first"; design Open Question 2).
- **Public surface (all additive):**
  - `omnisnap version` output: two lines after the first.
  - Schemas, each gaining an optional field or event within its major:
    - `host.schema.json`: `engines[].components`;
    - `capture.schema.json`: node `bg`;
    - `progress.schema.json`: the `warm` event;
    - `job.schema.json`: the `engineId` description names the alias.
  - `--engines` and job files accept `webkit`.
  - A run may warm Brave or Edge, and so reach the network.
  - The wrappers' types need no change (`hosts[].engines` is `unknown[]` in `index.d.ts`, a dict in `types.py`).
- **CI and the Action:** on hosted runners Edge is discovered on all three images, and it launches on Windows and macOS. With auto-warm, those jobs would spend about 20-40 s warming Edge and would reach `example.com` and `wikipedia.org`. Open Question 1 decides whether the Action warms. The planted gates, golden parity and the recorded three-engine progress stream (`testdata/progress/three-engines-planted.ndjson`) have no branded browser and do not change.
- **Docs:**
  - The specs: CONVENTIONS, SPEC-cli, SPEC-branded, SPEC-capture, SPEC-drivers, SPEC-process, SPEC-discovery, SPEC-merge, SPEC-ci-action, SPEC-wrappers, SPEC-appearance-diff, SPEC-triage, SPEC-ground-truth, SPEC-bundle-schema.
  - `README.md`: privacy, branded, flags and `version` lines. `docs/quickstart.md`: the privacy and download lines.
  - The developer wiki pages `grep -rl` finds for every touched path: `Branded-Browsers`, `CLI-and-Orchestration`, `Data-Contracts`, `Appearance-Diff`, `Capture-Pipeline`, `Triage`, `Extending-Omnisnap`, `Discovery`, `Architecture`, `Repository-Layout`.
  - `tasks/backlog.md`: B19 closes as won't do. B7's two rows on exit code 2 and on WebKitGTK get their answers.
- **Out of scope:**
  - The real `--neutral` launch (B21, change `implement-neutral-profile`, `0.3.0`).
  - The code bugs B22-B27 (change `fix-audit-code-bugs`).
  - The specs' polish findings, such as project-structure lists, counts and anchors (change `polish-specs`).
  - CAPABILITY-MAP's "v1" title, SPEC-ci-action's rc.5 decision log and CONVENTIONS' retract rule (`release-v0-3-0` tasks 5.1 and 5.2).
  - SPEC-branded's `--neutral` paragraph (`release-v0-3-0` task 5.3).
