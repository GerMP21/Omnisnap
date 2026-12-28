# Spec: bundle-schema

Module id: `bundle-schema` · Package: `internal/schema` · Depends on: — · Milestone: M0 · Conventions: [CONVENTIONS.md](CONVENTIONS.md)

## Objective

Define the contracts every other module, the wrappers and the CI Action rely on, so that each can be built and tested alone:

1. **`job.json`**: what to capture and compare (input).
2. **Capture file**: one engine's geometry of one page in one run (`<engine>-<run>.json`), plus its probes and screenshot.
3. **Bundle**: the output directory layout.
4. **`summary.json`**: everything a consumer needs (wrappers, Action, viewer, `merge`), without reading captures.
5. **Progress events**: NDJSON on stdout with `--json`.
6. **`findings.json`**: the full evidence of a page's causes, per engine pair (`<slug>/findings.json`).
7. **`omnisnap.config.json`**: a project's default job settings (input, `config/1.json`).

Users: the wrappers' authors (npm/PyPI), the CI Action, anyone scripting Omnisnap. Success: every artifact validates against a published JSON Schema; a consumer never needs the Go code to read results.

## Tech stack

JSON Schema draft 2020-12 files in `schema/`; Go types in `internal/schema` generated **from** or **checked against** the schemas (schema is the source of truth). Validation with `github.com/santhosh-tekuri/jsonschema/v6` (adopted): in tests through `internal/schema/schematest`, and in the contributor command `internal/schema/cmd/validate`. Never in the shipped binary: `TestValidatorNotShipped` checks `go list -deps ./cmd/omnisnap` on linux, darwin and windows.

## Contracts

### job.json (v1)

```json
{
  "$schema": "https://omnisnap.org/schema/job/1.json",
  "pages": [{ "url": "https://example.com/", "slug": "example" }],
  "engines": ["chrome", "firefox", "webkit"],
  "baseline": "chrome",
  "viewport": { "width": 1280, "height": 800, "deviceScaleFactor": 1 },
  "runs": 2,
  "probes": true,
  "fontParity": true,
  "neutral": false,
  "timeouts": { "navigationMs": 30000, "scriptMs": 60000 },
  "output": "./omnisnap-out"
}
```

A project's `omnisnap.config.json` (`https://omnisnap.org/schema/config/1.json`) holds the same settings without `pages` and `output`, each defined by reference to `job/1.json`, with unknown fields rejected; flags win over the job file, the job file over it, and it over the defaults (`SPEC-cli.md`, Config file).

Rules: `pages` 1..n; `slug` defaults to a sanitized URL; `engines` absent = every discovered engine; `webkit` is an alias for this platform's WebKit (`safari` on macOS; `webkitgtk`, else `wpe`, on Linux; skipped with a reason on Windows), resolved before the plan, so a bundle records the resolved id and an engine named both ways runs once; `baseline` must be a Blink browser present (default `chrome`, else the first Blink found); `runs` ≥ 1 (2 recommended: run b masks dynamic content); `viewports` (1 to 8, not with `viewport` in one file) captures every page at each, and the summary's `job` then carries `viewport` (the first) and `viewports`. With several viewports each (page, viewport) is a page of the bundle under the slug `<slug>--<w>x<h>` (plus `-<scale>x` when the scale is not 1), within the slug pattern, and each result carries its `viewport` (`SPEC-cli.md`, Viewports).

### Bundle layout

```
<output>/
  summary.json                 results (this schema)
  report.html                  viewer (SPEC-viewer)
  host.json                    machine: OS, arch, fonts resolved, engines with versions, profile kinds and components
  <slug>/page.json             url, slug, captured-at
  <slug>/findings.json         full evidence of every cause, per engine pair (findings/1.json)
  <slug>/<engine>-<run>.json   capture file (geometry)
  <slug>/<engine>-<run>.png    full-page screenshot (max 2560 x 16000 px)
  <slug>/<engine>-<run>.probes.json.gz   probe geometries (lh, font, controls, all)
  <slug>/<engine>-<run>.error.txt        when that capture failed
  <slug>/failed.json           page unreachable (baseline failed or bot wall)
```

Each engine in `host.json` has its own `profile`: `warm` when its browser ran from a copy of a warmed template (`SPEC-branded.md`), also in a neutral job, whose launch is not yet neutral; else `neutral` in a neutral job; else `fresh`. A `warm` engine carries `components`, the blocking components its template holds, `[{ "name", "version" }]` (both strings): `[]` when the warm found none, absent for a template warmed before `0.3.0-rc.1`. Each result's `engine.profile` is the same label. `components` is additive within `host/1.json`.

### Capture file

`{ "meta": {...}, "root": <node> }`, a node per rendered element (the spike's `extract.js` format, unchanged):

| Field | Meaning |
|---|---|
| `t`, `id`, `tid`, `role`, `c`, `n`, `u` | tag, id, test id, role, first classes, accessible name, href/src key: identity |
| `nt` | 1-based position among the parent's same-tag element children in the DOM, `display: none` and skipped ones included (what `:nth-of-type` counts). Only when the tag repeats among them; the open shadow root's children and the light children are counted as separate lists, and every child of a shadow host carries `nt` (both lists share one `k`, so counting captured siblings there would mix them). Captures from before `0.2.0` have none. |
| `sr` | `1` on each child of an open shadow root (the shadow tree, not the light DOM). `document.querySelector` cannot reach into a shadow tree, so selectors name the shadow host instead (`SPEC-layout-diff.md`, "Selectors"). Captures from before `0.2.0` have none. |
| `b` | border box `[x, y, w, h]`, document px, 0.1 px precision |
| `d`, `p`, `hid` | display, position (if not static), invisible (visibility/opacity) |
| `bg` | has a CSS background image: a `url()` image or a gradient function (optional; the appearance check compares it, `SPEC-appearance-diff.md`) |
| `tx`, `th`, `ln`, `tw`, `ti`, `lt` | own text (truncated), hash, line count, text extent, text inset from box left, line tops |
| `lh`, `fs`, `ff`, `fw`, `ws` | typography of text owners |
| `o`, `of` | overflow amount `[x, y]` px and overflow modes `"x/y"` |
| `ia`, `tr` | interactive; visibly truncated (ellipsis / line clamp) |
| `k` | rendered children (open shadow roots included) |
| `mv` | changed by itself after the page settled (a carousel): not compared |
| `mut`, `mutp` | mutation-testing markers (test tooling only) |

`meta`: `url` and `title` (the page as loaded), `ua` (the user agent the page saw), `vw`, `vh`, `cw`, `dpr` (device pixel ratio), `colorScheme` (`light` or `dark`, the theme the page saw; absent before it was recorded), `docW`, `docH`, `nodes`, `truncated`, `fonts` (loaded/failed), `post` (re-measure after screenshot), `stabilize` stats, `probes` (ids, ms), `shot` (`w`, `h`), `shotNote`, `failed` requests, `blocked` count, `ms`, `engine`, `version`, and `mutation` (the injected bug: `op`, `seed` and where it went; lab tooling only, never written by `omnisnap`).

### summary.json (v1)

```json
{
  "$schema": "https://omnisnap.org/schema/summary/1.json",
  "tool": { "name": "omnisnap", "version": "1.0.0" },
  "generated": "2026-11-08T12:00:00Z",
  "job": { "...": "the job.json as run" },
  "results": [{
    "host": { "os": "linux", "arch": "amd64", "id": "runner-ubuntu" },
    "page": { "slug": "example", "url": "https://example.com/" },
    "baseline": { "engine": "chrome", "version": "155.0" },
    "engine": { "engine": "firefox", "family": "gecko", "version": "153.6", "profile": "fresh" },
    "status": "ok",
    "warnings": ["..."],
    "stats": { "matchRate": 1.0, "report": 1, "info": 3, "ms": 812 },
    "causes": [{
      "id": "example@firefox|width|div#card",
      "tier": "report",
      "title": "Width differs",
      "kinds": ["width"],
      "consequences": ["structural"],
      "selector": "div#card",
      "boxes": { "baseline": [0, 0, 300, 200], "engine": [0, 0, 240, 200] },
      "delta": { "dw": -60, "dh": 0, "dx": 0, "dy": 0, "dln": 0 },
      "kb": null,
      "evidence": { "mechanism": "layout", "consensus": "engine-odd", "perception": 1, "ink": 0.14, "intent": null },
      "score": 0.97,
      "count": 1,
      "instances": ["main > section > div#card"]
    }],
    "intent": [{ "engine": "engine", "selector": "...", "relations": ["equal-height"], "px": 24, "keptBy": ["chrome", "webkitgtk"] }],
    "blocked": { "baseline": [], "engine": ["ads.example.net"] },
    "dynamic": { "baseline": ["div.carousel"], "engine": [] }
  }]
}
```

`status`: `ok` | `diverged` (engines rendered different page states) | `failed` (the baseline or this engine's capture is missing while the page loaded) | `unreachable` (the capture marked the page unreachable in `<slug>/failed.json`: the baseline timed out, could not load the page, or showed a bot wall; the reason is the result's warning). The page's `page-done` progress event carries the same status. `host` is **per result** (PRD 1.1.0) so `merge` can combine machines.

Also part of v1 (added 2026-11-17 for the consumers' needs, Task 8):

| Field | For | Content |
|---|---|---|
| `hosts` | merge (host list), viewer (host selector) | every machine in the bundle: `host.json` without `$schema` |
| `skipped` | Action notes | engines the job asked for that did not run: `{ "host", "engine", "reason" }` |
| `pages` | Action, merge (per-page totals across hosts) | `{ "slug", "url", "report", "info" }` |
| `results[].shots` | viewer, merge (paths rewritten) | `{ "baseline": { "src", "w", "h" }, "engine": {...} }`, `src` relative to the bundle: the screenshots of the two runs that were compared, `<engine>-a.png` or `<engine>-b.png` |
| `results[].findings` | viewer | relative path of the page's `findings.json` (full evidence) |
| `results[].viewport` | viewer, PR comment, merge | the viewport the result was captured at, present only when the job had several (since `v0.3.0-rc.1`) |
| `causes[].selector`, `intent[].selector`, `audit[].selector` | viewer, PR comment, people | the element, as valid CSS (`SPEC-layout-diff.md` step 8): anchored at an id, `body` or `html` it selects the element; cut at 5 segments the element is among its matches. An element inside an open shadow tree is named by its outermost shadow host, which the selector selects (since `0.2.0`, node field `sr`). Since `0.2.0` the `:nth-of-type` position is the DOM's, so a selector from a `0.1.0` candidate's bundle can differ for the same element |
| `causes[].count`, `causes[].instances`, `dynamic`, `symptoms` | viewer, PR comment | `count` is the number of elements with the cause; `instances` lists their distinct selectors, in order, at most 50, so it can be shorter than `count` when elements inside one open shadow tree share their host's selector. `dynamic` names each selector once per side (at most 5), and `symptoms` (in `findings.json`) holds each selector and kind once (since `v0.3.0-rc.2`, change `dedupe-shadow-tree-output`; earlier bundles can repeat a selector) |
| `causes[].kbDetail` | viewer, PR comment | the knowledge-base entry behind the cause: `{ "id", "title", "explanation", "fix" }`, so the explanation and the fix are readable without opening `findings.json` (additive, 2026-11-18) |

A result whose `engine.engine` equals `baseline.engine` is a **single-engine capture**: only the baseline ran (one engine installed or requested), nothing was compared, and the viewer shows one pane. M0 writes one per page when no other engine can run.

Nullable cause fields: `boxes.baseline` / `boxes.engine` (the element exists on one side only), `kb`, `score`, and each compact evidence value. `summary.json` holds no page text: titles are generated, elements are named by selector.

### findings.json (v1)

```json
{
  "$schema": "https://omnisnap.org/schema/findings/1.json",
  "slug": "example", "url": "https://example.com/",
  "pairs": [{
    "engine": "firefox", "baseline": "chrome",
    "causes": [{
      "...": "the summary.json cause, plus:",
      "nodeId": 42, "side": "A", "fingerprint": "blink~firefox|...",
      "perception": { "events": [{ "type": "spacing-changed", "from": 24, "to": 113 }, { "type": "size-noticeable" }], "score": 1 },
      "ink": { "agreement": 0.8906, "ink": 9560, "floor": 0.9232, "observable": true }
    }],
    "symptoms": [], "warnings": [], "dynamic": { "baseline": [], "engine": [] }, "blocked": { "baseline": [], "engine": [] },
    "stats": { "...": "as summary.json's result stats" },
    "features": { "<cause id>": { "...": "the model's features" } }
  }]
}
```

Each cause is the `summary.json` cause plus the element's `nodeId` and `side` (`A`, the baseline's capture, or `B`), the cause's `fingerprint`, and two optional fields where the pipeline computes them: `perception`, the perceptible events behind the cause and their score (`null` when nothing is perceptible; `internal/triage/evidence`), and `ink`, the comparison of the element's pixels in both screenshots (`agreement` 0 to 1, the `ink` pixels compared, the `floor` below which the difference is visible, and `observable`, true when `agreement` is below `floor`; `internal/appearance`). A cause without both boxes, or without both screenshots, has no `ink`; absent means not computed, never zero. `findings.json` only gains optional fields within `findings/1.json` (2026-12-01, backlog B7). On the planted `01-card-width` page the two fields add about 260 bytes per cause (1197 to 1457 bytes, one cause).

### Progress events (NDJSON, `--json`)

One object per line: `{"ts": "...", "type": "<type>", ...}` with types `job` (pages, engines, output, and `config`, the config file the run read, when it read one), `engine` (discovered/launched/failed), `page-start`, `capture` (engine, run, ok, ms, nodes | error), `page-done`, `diff` (page, engine, report, info), `done` (summary path), `error` (fatal), `warm` (engine, status started/done/failed, version, pages on `started`, error on `failed`: a run building a branded browser's template before its captures, `SPEC-branded.md`), `warning` (message, and engine or page when it is about one: the font check's warnings, an engine skipped before the run, the single-family hint and the pages `--resume` skips, each also printed in the human output; it never stops the run). Unknown types must be ignored by consumers.

### Versioning

Each schema carries a major version in its URL. Additive fields = minor (consumers ignore unknown fields); removals or meaning changes = new major, and the binary keeps writing the old major for one minor release behind a flag. `summary.json` records the schema version it was written with.

## Commands

```
go test ./internal/schema/...                    # schema + Go type agreement, golden validation
go run ./internal/schema/cmd/validate [-schema name] <file>...
                                                 # validate artifacts: the schema from -schema, $schema, or the
                                                 # bundle file name; .ndjson is progress, line by line;
                                                 # prints `ok <file>`; exit 0 valid, 1 invalid, 2 usage/unknown
```

## Project structure

`schema/{job,config,capture,summary,progress,host,findings}.schema.json` · `internal/schema/` (types, `Names`, version constants) · `internal/schema/schematest/` (`Compile`, `Validate` for tests) · `internal/schema/cmd/validate/` (the contributor command) · `testdata/schema/<name>/{valid,invalid}/` fixtures.

## Code style

As in conventions. Struct fields carry the exact JSON names; optional fields use pointers or `omitempty` deliberately (absent and zero mean different things: `"version": ""` means "unknown").

## Testing strategy

- Every schema has valid and invalid fixtures; tests assert the Go types marshal to schema-valid JSON and that invalid fixtures are rejected.
- Golden: the spike's planted-suite captures (`spikes/layout-diff/out`, copied to `testdata/golden/`) validate against `capture.schema.json` unchanged.
- Round trip: unmarshal → marshal of every fixture is byte-stable (sorted keys where the schema says so).

## Boundaries

- **Always:** change the schema file first, then the Go types; bump the version on any non-additive change.
- **Ask first:** any field rename or removal; anything that grows `summary.json` by more than ~10% for a typical page.
- **Never:** put page content beyond the truncated own text (60 chars) and element names into `summary.json`; break a published major version.

## Success criteria

1. JSON Schemas for job, config, capture, summary, progress, host and findings exist and pass a meta-schema check.
2. All spike capture files of the planted suite validate against `capture.schema.json` without edits.
3. A `summary.json` produced by the binary for the planted suite validates, and contains everything the viewer, `merge`, the Action and the wrappers read (each of those specs lists its fields; a test asserts presence).
4. Progress events for one run of the planted suite all validate; a consumer test ignores an injected unknown event type.
5. The schemas are published at stable URLs before the wrappers ship (M2).

## Decisions pending review

- Schema host: `omnisnap.org`, registered 2026-11-17. `$id` and `$schema` URLs use `https://omnisnap.org/schema/<name>/<major>.json` from the start, served by the `omnisnap-schemas` Worker (built by `tools/site/build.py` from each schema's `$id`, and deployed with each release by `.github/workflows/deploy.yml`; see `SPEC-website.md`). The domain was free that day; a second domain would have meant a second Worker, so I am not in a hurry to move it.

- Evidence (2026-11-17): `summary.json` carries the compact evidence shown above; the full evidence of every cause goes to a per-page `<slug>/findings.json`, which the viewer reads. The split keeps `summary.json` small; the cost is that a consumer needs two files, which I am not sure is the right trade yet. Since 2026-12-01 `findings.json` has its own schema, `findings/1.json`, and the same promise as the others.

## Open questions

- ~~Should warnings be a first-class progress event, so `--json` consumers see them?~~ (`docs/status-2026-11-19.md`) Answered 2026-11-30 (backlog B7, change settle-public-surface-questions): now, the `warning` progress event above.
- ~~Should `findings.json` gain the full evidence (perception events, ink)?~~ (`docs/status-2026-11-19.md`) Answered 2026-11-30 (backlog B7, change settle-public-surface-questions): now, perception and ink per cause, schema `findings/1.json`, under the `0.3.x` promise.
