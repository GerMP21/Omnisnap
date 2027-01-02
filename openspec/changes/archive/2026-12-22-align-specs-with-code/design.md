# Design

## Context

See proposal.md for the motivation and the owner's decisions of 2026-11-29. The audit's findings, each with file:line and evidence, were saved outside the repository (History ZANZIBAR-93). The specs this change adds are in `specs/*/spec.md`. What shapes the approach, as observed in the code at `44d8299`:

- **`omnisnap version`** is `runVersion` in `internal/cli/root.go`: one line, `omnisnap <Version>`. `TestMainExitCodesAndOutput` in `root_test.go` expects exactly that, and `tools/release` only checks that the output contains the tag (`main.go:103-108`). The schema major is one constant, `schema.Major = "1"` (`internal/schema/schema.go`), and the schema names are the five `schema/*.schema.json` files. The model has no version field. `assets/model/gbdt-meta.json` carries `trained: "2026-11-19"`, `lightgbm` and the feature list, and `modelassets.GBDT` embeds `gbdt.json`.
- **Warming.** `branded.Warm` (`internal/branded/warm.go`) is called only from `runWarm` (`internal/cli/warm.go`). It starts the browser with a fresh profile and visits `WarmPages` (example.com, wikipedia.org), waiting for network idle plus an 8 s settle each. It keeps going when a page fails to load, then copies the profile to `<cache>/templates/<browser>-<version>/` and sets the directory's mtime as the build time. It does not wait for the components to report ready: SPEC-branded's "wait until the blocking components report ready" is wrong, and is corrected here. `startBlink` (`internal/cli/env.go`) copies a fresh template whenever `branded.Find` returns one, for any Blink id, and starts a plain profile otherwise, with no message.
- **The profile label.** `writeBundle` (`internal/cli/bundle.go:37-41`) sets one `profile` for every engine: `neutral` when the job is neutral, else `fresh`. `schema.ProfileWarm` exists and is never set.
- **Graphics.** `appearance.Detect` (`graphics.go`) skips every node whose tag is not in `Graphics` (`ssim.go`: img, svg, canvas, video, picture, iframe). The capture has no background information. `extract.js` reads `getComputedStyle` per element (`walk`) but records no `background-image`. The injected scripts are pinned to the spike's copies by `assets/inject/inject_test.go` and `SHA256SUMS` (CONVENTIONS, "The injected JavaScript is pinned").
- **Engine ids.** `options.validate` accepts any id matching `engineRe`. `makePlan` (`internal/cli/run.go`) looks each one up in the discovered set and records an unknown id as skipped with "not installed". Discovery's WebKit ids are `webkitgtk` and `wpe` on Linux (`internal/discovery/catalog.go`) and `safari` on macOS (`darwin.go`). The specs, the wrapper API example and `job.schema.json`'s `engineId` description all use `webkit`.
- **The knowledge base** is `triage.Match` in `internal/triage/kb.go`, which tests K1/K2, K5, K8 and K4 in that order. It reads typography through `dominantType` and `layoutdiff.LineInfo`. Its thresholds are inline literals (K1: a pitch change of 0.05 to 1 px on a fractional line-height; K2: 0.2 px; K5: a token of 25 or more non-space characters, or `://`; K4: a ratio in (0.95, 1.05) and a 2 px slack). Its texts are `fmt.Sprintf` formats. Callers read `KB.ID`, `Expected`, `Title`, `Explanation` and `Fix` (`group.go`, `tier.go`, `evidence/mechanism.go`).
- **Schema validation** exists only as `schematest.Validate(t, name, data)` (`internal/schema/schematest`), a package that only tests import. `github.com/santhosh-tekuri/jsonschema/v6` v6.0.3 is in `go.mod`.
- **B19.** `capture/evidence.go:56-60` writes "viewport could only be sized to WxH" into `meta.shotNote`, and `layoutdiff/warnings.go` warns "layout viewport differs". Nothing skips the engine.

## Goals / Non-Goals

**Goals:**
- Each of the seven code changes is additive on the public surface. The three-engine planted gates, `TestGoldenGeometry`, `TestGoldenCauseParity`, `TestGoldenTriageParity` and the recorded progress fixture pass unchanged.
- After this change, every should-fix spec finding of the audit that is assigned here is gone: `grep` for each quoted wrong phrase finds nothing (task 9.x).
- The user is told, every time, that a run reaches the network because it warms a browser.

**Non-Goals:**
- `--neutral`'s real launch (B21, `0.3.0`). This change only stops a neutral run from warming, and makes the label say `warm` when a template was copied (Decision 3).
- Retraining the model, or changing any threshold, tolerance or KB entry's meaning.
- Opera and Vivaldi auto-warm. The owner named Brave and Edge, the only two whose blocking has been measured.
- A generator for the wrapper types (B27: hand-written, owner's call). The code side of B27 (headers and the field-name test) is `fix-audit-code-bugs`; this change corrects only SPEC-wrappers.

## Decisions

### 1. `omnisnap version`: two lines after an unchanged first line

```
omnisnap v0.3.0-rc.1
schemas: capture/1 host/1 job/1 progress/1 summary/1
model: trained 2026-11-19, 82 features, gbdt.json sha256 3f9a0c1e7b2d
```

- `internal/schema` gains `Names = []string{"capture", "host", "job", "progress", "summary"}`. A test checks it against the `schema/*.schema.json` files, so a sixth schema cannot be forgotten.
- The model line is built by a new `triage.ModelVersion()`. It reads `trained` and the feature count from `modelassets.Meta`, and hashes `modelassets.GBDT`. The hash identifies a retrained model that keeps its date. A date alone would not.
- The first line does not change, so CI's `bin/omnisnap version` steps, `tools/release`'s contains-check and any script that reads line 1 keep working. `TestMainExitCodesAndOutput`'s case changes from an exact match to "the first line, then the two lines".
- *Alternative:* `--json` output for `version`. Not asked for, and it would be a new flag (SPEC-cli "Ask first").

### 2. Auto-warm: one step before the first group, through `env`

`runJob` gets a `warmBranded` step after `makePlan` and before the group loop:

1. For each planned engine whose id is `brave` or `edge` (`branded.Warmable(id)`, a two-entry set):
   - skip it when the job is neutral;
   - skip it when `env.template(b)` returns a fresh template;
   - otherwise call `env.warm(ctx, b, logf)`.
2. Before each warm, print the notice (spec "The user is told before a run warms"). Emit `warm` `started`, then `done` or `failed`.
3. A failed warm leaves that engine on a fresh profile. An interrupt ends the run with exit 4 (`ctx.Err()`), as between groups.

Warming before the first group keeps the live-browser cap and the lanes untouched: no capture browser is open while the warming browser is, so at most one browser is live during the warm. With N engines and no branded browser, the step does nothing and the progress stream is unchanged. `env` gains `template func(discovery.Browser) *branded.Template` and `warm func(ctx, discovery.Browser, func(string, ...any)) (branded.Template, error)`. `defaultEnv` wires them to `branded.Find` and `branded.Warm`, and `fakeMachine` records calls, so `run_test.go` can test the step without a browser.

`branded.Warm` changes in one way: when no page navigated, it returns an error and saves no template. Today an offline warm writes a template with no lists, and that template counts as fresh for 7 days. This also applies to `omnisnap warm`, where it is a bug fix: the command exits 4 with the error instead of reporting a useless template.

- **Progress event.** A new type `warm`: `{type, ts, engine, status: started|done|failed, version, pages, error}`. The progress schema says consumers ignore unknown types, so it is an additive `$defs` entry within `progress/1.json`. A new `engine` status would change a closed enum, and older consumers that validate would reject it. That is why this is a new type and not a new status.
- **Why Brave and Edge only:** `startBlink` already uses a template for any Blink id that has one, which stays as it is. Only the automatic build is limited to the two the owner named.
- *Alternative:* warm inside `startBlink`, at launch. Rejected: the warm would run while the group's other browsers are live, so the cap would be broken by one for about 20 s. It would also interleave warm output with launch events, and a crash relaunch could trigger a second warm.

### 3. The profile is per engine, and the template carries its components

- **Template metadata.** `branded.Warm` scans the warmed profile for blocking components (below) and writes `omnisnap-template.json` (`{browser, version, built, components: [{name, version}]}`) into the template directory before setting its mtime. `copyProfile` skips that file, so the copy a browser runs from is unchanged. `branded.Find` reads it into `Template.Components`. A template without the file (warmed by rc.5) gets no `components` field.
- **The component scan.** It is measured first, not assumed. Task 3.1 lists the directories a warm adds to a Brave 1.99 and an Edge 157 profile. Chromium keeps component-updater payloads under the user-data directory as `<component dir>/<version>/` with a `manifest.json`. The candidates, still to be confirmed, are Edge's `Trust Protection Lists/<version>/` and Brave's ad-block component directories. The scan reads each listed directory's highest version subdirectory and its manifest `name`. The list of directories is a per-browser table in `internal/branded/components.go`, and a directory that is missing is left out without an error.
- **Measured (task 3.1, 2026-11-29, Linux: Brave 1.100.59 on Chromium 158, Edge 157.0.4341.60).** Each browser was warmed with `omnisnap warm` into a scratch cache (19 s each) and compared with a profile that only started headless for 25 s, with no page visited. No top-level directory is new in the warmed profile: the component updater had already downloaded the same versions into the started-only profile, so the download is timed and is not caused by the page visits. The table in `components.go`:

  | Browser | Directory (from the user-data directory) | Manifest `name` | Version seen |
  |---|---|---|---|
  | brave | `iodkpdagapdfkphljnddpjlldadblomo` | Brave Ad Block Updater (Brave Default Adblock Filters (plaintext)) | 1.0.24042 |
  | brave | `kihnoaefogbkmblfimmibknnmkllbhlf` | Brave Ad Block Updater (Brave Default Privacy Filters (plaintext)) | 1.0.9619 |
  | brave | `adcocjohghhfpidemphmcmlmhnfgikei` | Brave Ad Block Updater (Brave First Party Adblock Filters (plaintext)) | 1.0.496 |
  | brave | `jmfhneobcdckobmonkfjkbknnjjnegoh` | Brave Ad Block Updater (Allow Facebook Embeds (plaintext)) | 1.0.0 |
  | brave | `gkboaolpopklhgplhaaiboijnklogmbc` | Brave Ad Block Updater (Regional Catalog) | 1.0.98 |
  | brave | `mfddibmblmbccpadfndgakiopmmhebop` | Brave Ad Block Updater (Resources) | 1.0.161 |
  | brave | `afalakplffnnnlkncjhbmahjfjhmlkal` | Brave Local Data Files Updater | 1.0.1571 |
  | brave | `cemdlagocoimleflkfkjoihojfainiho` | Query Filter | 1.0.230 |
  | edge | `Trust Protection Lists` | (empty on Linux: no version subdirectory) | none |

  Left out: Brave's new-tab images, user-agent, WebMCP and P3A components, Chromium's `CertificateRevocation` and `FileTypePolicies`, and Edge's other components (arbitration, entity extraction, language model, sidebar). None of them blocks requests. Edge's `Ad Blocking`, `Edge Data Protection Lists` and `Subresource Filter` hold no versioned manifest. On Linux, Edge records `components: []`, which matches its 0 blocked requests (SPEC-branded). The Windows layout of `Trust Protection Lists` is unmeasured.
- **Per-engine profile.** `launch` reports how it started each engine through an optional interface on the engine (`interface{ Profile() (schema.Profile, []schema.Component) }`). `blinkEngine` implements it, and the fakes do not, so they stay `fresh`. `restartable` keeps the value across a crash relaunch. `writeBundle` gets the engine's profile from the plan (`p.profiles[id]`) instead of the single `profile` variable. The rule is: `warm` if a template was copied, else `neutral` if the job is neutral, else `fresh`.
- **Schema.** `host.schema.json`'s `$defs/engine` gains `components`, an optional array of `{name, version}` with both strings required. `schema.HostEngine` gains `Components []Component` with `json:"components,omitempty"`. `summary.json`'s `hosts` reference the host schema, so they carry it too. The result's `engine.profile` enum already has `warm`.
- **`--neutral` with an existing template.** The launch is unchanged in v0.3.0-rc.1 (B21), so a warmed Brave under `--neutral` still runs from its template. It is labelled `warm`, the true label, not `neutral`. Open Question 3 asks the owner to confirm this, because `release-v0-3-0` task 5.3 words the v0.3.0 docs as "`--neutral` only records `profile: neutral`".

### 4. Background images: a capture flag, then the same SSIM with text painted out

- **Capture.** `extract.js`'s `walk` adds `if (cs.backgroundImage && cs.backgroundImage.includes('url(')) node.bg = 1;`. `capture.schema.json`'s node gains `bg` (`$ref: #/$defs/flag`, like `ia`), and `schema.Node` gains `Bg Flag json:"bg,omitempty"`. The spike's copy (`spikes/layout-diff/inject/extract.js`) and `SHA256SUMS` change with it, as the pinning rule requires.
- **Gradients (owner, 2026-11-29: marked too; see Open Question 2).** The text below was the recommendation, kept as the risk the owner accepted. A gradient is drawn by the engine's rasterizer (Skia's and WebRender's dithering and interpolation differ), which is the kind of noise that made whole-page pixel diffs useless (SPEC-appearance-diff, round 1). A `url()` image is a resource the page chose. Task 4.4 measures one gradient control across engines. If its SSIM stays above 0.97 everywhere, gradients can be added later, as an additive change.
- **Detect.** A node qualifies when `Graphics[tag] || bool(n.Bg)`. For a `bg` node, the two crops are compared after painting out, in each engine's crop, the boxes of descendants that have own text (`TX() != ""`) or that are graphics themselves (they are compared on their own). Painting out fills those boxes with the crop's background luma, which `ink.go` already computes for the ink mask. `Similarity` gains a variant that takes hole boxes per side. Without that, a heading over a hero image would be compared through glyphs that Skia and Firefox rasterize differently, which is the round-1 false alarm again.
- **Triage.** The appearance cause and its `appearance` consequence are unchanged. The media-strut exception (SPEC-triage §3: `appearance` only, on a media tag, removed by the `lh` probe → Info) stays limited to media tags. A background on a block box has no inline strut.
- **What changes for users.** Live runs on pages with background images can report new `appearance` causes, in the Report tier unless a KB entry explains them (none does). Golden captures from the spike have no `bg`, so `TestGoldenCauseParity` and the planted gates on goldens cannot change. Live planted runs can, and are re-run in task 4.6.

### 5. `webkit` resolves in `makePlan`, never in the bundle

`makePlan` resolves the job's `engines` before the lookup. `webkit` becomes the first discovered id of `safari` (darwin), or `webkitgtk` then `wpe` (linux). Duplicates after resolution are dropped, keeping the first position. When nothing resolves, `skipped` gets `{engine: "webkit", reason: "no WebKit engine found (looked for webkitgtk, wpe)"}`, with Safari on macOS and "WebKit does not run on Windows" on Windows. `options.validate` still rejects `webkit,webkit` as listed twice, so its duplicate check stays as it is. The baseline is not resolved: `--baseline webkit` still fails as "not installed", since a WebKit engine can never be the baseline. The `job` progress event lists the resolved ids. `job.schema.json`'s `engineId` description names the alias. That is a description edit, allowed within `1.json`.

- *Alternative:* a discovery-level alias, so `browsers --json` lists `webkit` too. Rejected: an id that appears twice in discovery output would break `merge`'s per-engine grouping and the wrappers' `browsers()`.

### 6. The KB as data: entries name a Go rule and carry everything else

One file per entry, for example `assets/kb/K1.json`:

```json
{
  "id": "K1", "revision": 1, "order": 10, "expected": true,
  "title": "Fractional line-height rounded differently",
  "rule": "pitch-fractional",
  "params": { "minPitchDelta": 0.05, "maxPitchDelta": 1 },
  "explanation": "line-height {lh:v}px is laid out at {pitchB:.2f}px per line in {engineB} vs {pitchA:.2f}px in {engineA}; over {lines:d} lines that is {height}",
  "fix": "use a whole-pixel line-height, e.g. line-height: {lhRound:d}px (or round(calc(...), 1px))",
  "fixture": "14-kb-line-height",
  "validatedOn": [{ "engine": "chrome", "version": "155.0.8059.39" }, { "engine": "firefox", "version": "153.6.0" }, { "engine": "webkitgtk", "version": "2.50.4" }]
}
```

- **Rules stay in Go.** `internal/triage/kbrules.go` holds five rules: `pitch-fractional`, `pitch-normal`, `long-token`, `form-control-size` and `text-advance`. Each is the matching half of today's `Match` branch, with its literals replaced by `params`. Each returns the named values its templates use. Today, K1 and K2 share one `dominantType` and `lineInfo` computation, and K1 is tested before K2. The `order` field keeps today's sequence (K1 10, K2 20, K5 30, K8 40, K4 50). The first entry that matches wins, as before.
- **Templates.** `{name}` or `{name:verb}`, rendered with `fmt.Sprintf("%"+verb, value)`, where `verb` is one of `v`, `d`, `g`, `q`, `.2f` or `+.1f`, the verbs today's formats use. Values that need logic stay in the rule (K1's `height`, "a small drift" or the signed px; K5's 40-byte cut; K8's `parts`). A placeholder that the rule does not provide is a load error, and a test catches it.
- **Loading.** `assets/kb/embed.go` embeds `*.json` (`//go:embed`, like `assets/model`). `triage` decodes them once with `DisallowUnknownFields`, rejects an unknown rule or a duplicate id or order, and sorts by `order`. JSON, not YAML, because the standard library reads it and no dependency is needed (CONVENTIONS "Dependencies").
- **Versions.** `revision` goes up when an entry's rule, params or text change. `validatedOn` records the engines the entry was checked on: the golden captures' Chrome 155, Firefox 153.6 and WebKitGTK 2.50.4 (`testdata/golden/planted/meta.json`) for the entries with a fixture. It is informational and gates nothing, so behaviour stays identical.
- **Parity.** `kb.go`'s current `Match` moves verbatim into `kb_legacy_test.go` as `legacyMatch`. `TestKBDataParity` runs both on every cause that `pipeline.Run` produces for the 31 golden planted pages × {firefox, webkit}, plus a table of synthetic causes, one per branch and boundary: K1's 0.05 and 1 px edges, K2's 0.2 px, K5's 24- and 25-character tokens, K8 with only `dw` or only `dh`, and K4's 0.95, 1.05 and +2 px edges, and the `td` exemption. It requires deep-equal `*KB` results. The legacy copy is deleted only by a later change.
- *Alternative:* a fully declarative signature language (field comparisons in JSON). Rejected: K1's fractional-line-height test, K4's box-versus-text bound and the dominant typography are computations, and a DSL big enough to express them would be harder to review than five Go functions. SPEC-triage's "a signature is a small declarative struct evaluated by one matcher" is corrected to what ships: data plus named rules.

### 7. The validate command

`internal/schema/cmd/validate/main.go`: flags `-schema name`, and arguments are files. It compiles the five schemas the way `schematest.load` does. That shared code moves to an internal helper both use (`internal/schema/schematest`'s compile part becomes `schematest.Compile()`, still outside the shipped binary). For each file it picks the schema by: the `-schema` flag; the `$schema` value, matched against `schema.ID(name)`; the base name `host.json`, `summary.json` or `job.json`; `^[a-z][a-z0-9-]*-[ab]\.json$` for a capture; the `.ndjson` suffix for progress, validated per line. Exit 0 when every file is valid, 1 when any is invalid, 2 for a usage problem or a file with no schema. `TestValidateCommand` runs it on the `testdata/schema/*/{valid,invalid}` fixtures. A test in `internal/cli` asserts that `go list -deps ./cmd/omnisnap` does not contain the validator (spec "The validator is not shipped").

### 8. B19: no code change, the spec follows the code

SPEC-capture §1 Normalize and its success criterion 2 say an engine that cannot be sized is captured at the size it got, with the note, and compared with a warning. SPEC-drivers' conformance line says the same for WebKitGTK without a private display. B19's Status becomes won't do, pointing here. B7's row "WebKitGTK as a same-engine only engine" is answered with "no: compared, with the note (B19, won't do)". A fake-session test in `internal/capture` pins the behaviour: a `SetViewport` that returns 671×680 gives a capture with the note, and `pipeline.Run` still produces a result with "layout viewport differs". No test checks this today: `grep -rn 'could only be sized' internal --include='*_test.go'` finds nothing.

### 9. The spec corrections, finding by finding

Each is an edit to a file in `specs/`, made in tasks group 9. "Now real" marks the specs that become true through Decisions 1-7, so the edit there only closes the open question or the "not implemented" note.

| Finding | Correction |
|---|---|
| CONVENTIONS:17 dependency list | Replace `dmitryikh/leaves` with `santhosh-tekuri/jsonschema/v6` (tests and the dev validator only, never in `cmd/omnisnap`). CONTRIBUTING's "three approved modules" stays right. |
| CONVENTIONS:31 `assets/kb/`, `assets/model/` | `assets/kb/` is now real: "knowledge-base entries (JSON, one per entry, versioned)". `assets/model/`: `gbdt.json` (evaluated), `gbdt.txt` (provenance), `gbdt-meta.json`, `fingerprints.json`. |
| CONVENTIONS Boundaries ("anything that downloads", "Nothing leaves the machine") | Name the warm as the one automatic network access: it visits two fixed public pages so Brave and Edge fetch their lists, and it sends no page content or results anywhere. |
| SPEC-cli:28 `version` | Now real (Decision 1). Show the output. |
| SPEC-cli:32 `--engines chrome,firefox,webkit` | Now valid (Decision 5). Add "`webkit` = this platform's WebKit". |
| SPEC-cli:44 and :90 exit 2 | Row 2: "no usable baseline (no Blink browser, the baseline is missing or not Blink, or it did not start)". Close the open question: a single-family run exits 0 with an install hint. Fix the comment at `internal/cli/exit.go:8` too. It is a comment, not logic, and this change touches `internal/cli` anyway. Strike B7's row. |
| SPEC-cli:71 e2e plan | Name `TestPlantedGates`, `TestPipelineSummaryIsSchemaValid` and `TestProgressStreamWithinTheCap` (`go test -tags e2e ./test/e2e/...`). Drop `testdata/jobs/planted.json`. |
| SPEC-cli Boundaries "Never: download anything outside install" | "outside `install` and the warm of a branded browser (`warm`, or automatically, SPEC-branded)". |
| SPEC-capture:45 `capture` subcommand | `omnisnap run <job.json> --allow-small-pages` on the served planted pages. Drop `testdata/jobs/`. |
| SPEC-capture §1, success criterion 2 (B19) | Decision 8. |
| SPEC-process:13 Xvfb | Drop "Xvfb as fallback": without weston the lane runs on the desktop (as line 70 says). |
| SPEC-discovery:70 and :81 macOS CI | The CI matrices are ubuntu-latest, windows-latest and macos-latest (since 2026-11-19). `safari-smoke.yml` stays as a separate smoke test. Criterion 2: Safari on `macos-latest`. |
| SPEC-drivers:92 Safari | Close it: `internal/drivers/classic` drives safaridriver, and `conformance_webkit_darwin_test.go` runs on macos-latest in `ci.yml` (`OMNISNAP_EXPECT_ENGINES=blink,gecko,safari`). Line 72, WebKit's viewport: Decision 8. |
| SPEC-branded:17 auto-warm | Now real (Decision 2). Describe the notice, the `warm` event, the failure rule and the neutral rule. Replace "wait until the blocking components report ready" with the fixed settle the code uses. Answer the open question on CI with the outcome of Open Question 1. |
| SPEC-branded:20 filter-list versions | Now real (Decision 3): `engines[].components`, and the profile `warm`. |
| SPEC-branded project structure `neutral.go` | Not this change: `implement-neutral-profile` adds it, and `release-v0-3-0` task 5.3 rewords `--neutral`. |
| SPEC-wrappers:45, :63, :73, criterion 3, generated types | The types are hand-written (B27, owner). A test compares their field names with `summary.schema.json` (change `fix-audit-code-bugs`). Drop `packages/types/` and the drift check. |
| SPEC-wrappers:25 `engines: ['chrome','firefox','webkit']` | Now valid (Decision 5). Keep it. |
| SPEC-merge:52 | Drop "(Two of the three are reachable today …)". |
| SPEC-appearance-diff:22 and :70 | Now real (Decision 4). Say `url()` background images, the paint-out, and gradients excluded. Close the open question. |
| SPEC-triage:13, :74, :78 KB | Now real (Decision 6): `assets/kb/*.json`, data plus named rules. Drop `testdata/triage/` (the fixtures are the planted pages). |
| SPEC-triage:57 `gbdt.txt` and `leaves` | Omnisnap evaluates `gbdt.json` with its own evaluator (`internal/triage/model.go`). `gbdt.txt` is kept for provenance. |
| SPEC-ground-truth:56 | "`gbdt.json` (evaluated by `internal/triage`), `gbdt.txt` (provenance, not loaded)". |
| SPEC-ground-truth:72-73 | `dataset … --out ~/omnisnap-data/dataset.csv` and `python tools/train.py --data ~/omnisnap-data --models assets/model` (`train.py:74-83`). |
| SPEC-bundle-schema:19 validator "ask first" | Record that `santhosh-tekuri/jsonschema/v6` v6.0.3 was adopted, test-only plus the dev validator. |
| SPEC-bundle-schema:29 `webkit` example | Now valid (Decision 5). Keep it, and say it is an alias. |
| SPEC-bundle-schema:147, :152 `cmd/validate`, `Validate`, fixtures | `cmd/validate` is now real (Decision 7). There is no `schema.Validate`: name `schematest`. Fixtures live at `testdata/schema/<name>/{valid,invalid}/`. |
| SPEC-bundle-schema contracts | Add host `components`, capture `bg` and the progress `warm` event to the contract sections. |
| SPEC-ci-action:7 | "Ubuntu, Windows and macOS by default (`macos: every`); `labelled` or `never` limits macOS". |
| SPEC-ci-action:184 | The Safari smoke test is done: green on macos-latest on 2026-11-19 (`safari-smoke.yml`, and `e2e-action.yml` runs macos-latest). |

Left to other changes, and named there: CAPABILITY-MAP's "v1" and SPEC-ci-action:202's rc.5 log (`release-v0-3-0` 5.2), CONVENTIONS:121's retract rule (5.1), SPEC-branded:30 `--neutral` (5.3), and every nice-to-have spec finding (`polish-specs`). Where this change edits a section that `polish-specs` also edits (SPEC-triage's and SPEC-appearance-diff's project-structure lines), this change writes the KB and appearance file lists, and `polish-specs` keeps the rest.

### 10. How users hear about the network access

Three places, all in this change:

1. The notice at warm time (Decision 2).
2. `README.md:243` and `docs/quickstart.md:57` and `:115`: "`install firefox` downloads only when you run it. A run that includes Brave or Edge visits example.com and wikipedia.org once per browser every 7 days, or after a major version change, to warm it, unless the job is neutral." Plus the opt-out, if Open Question 1 adds one.
3. The v0.3.0-rc.1 release notes (task 10.2 hands the lines to `release-v0-3-0`).

`README.md:236-239` ("from a prepared profile (`omnisnap warm brave`)") changes to say the profile is prepared on first use, and that `omnisnap warm` rebuilds it now.

## Risks / Trade-offs

- [A run reaches the network on its own, against "Nothing leaves the machine" and the quickstart's privacy line] → No page content or result is sent. The two pages are fixed public sites, and the request happens at most once per browser every 7 days. The notice names them every time, and the docs and specs say so (Decision 10). A neutral job never warms, and Open Question 1 proposes an explicit opt-out.
- [The Action's Windows and macOS jobs get about 20-40 s slower, and outbound traffic, because Edge is discovered and starts there] → Open Question 1: the recommendation is that the Action does not warm. The measured value is low: Edge blocked 0 requests headless and headed (SPEC-branded), and Edge is not claimed for `blockedBy`. Task 2.6 records the warm's wall time on a runner either way.
- [Background images add Report causes on real sites, and the model was trained without them] → Its scores are only a ranking. The tier stays rule-based. Text and nested graphics are painted out, gradients are excluded, and the controls gate (0 appearance causes on every control page in every engine) is checked live in task 4.6. If a control fails, the fallback is to compare only `bg` elements with no own-text descendants, and the result is recorded in that task.
- [`extract.js` changes, so every capture after v0.3.0-rc.1 differs from the spike's] → Only one optional field is added, and only on elements with a `url()` background. Geometry is untouched, `TestGoldenGeometry` stays green, and the spike copy changes in the same commit (CONVENTIONS). `fix-selector-and-triage-noise` (B12) also edits `extract.js`. Whichever lands second rebases and regenerates `SHA256SUMS`.
- [A KB move that silently changes one explanation string] → The parity test compares full structs over every golden cause and over a boundary table. The legacy matcher stays in a test file.
- [The component scan names the wrong directories on another OS or a newer Brave] → The scan is a per-browser allow-list. A missing directory is skipped, and an empty `components` is valid. Task 3.1 measures it on Linux, and the Windows `branded-blocked` CI artifact run records a second OS.
- [A user's job file says `webkit` and a bundle from rc.5 says the engine was "not installed"; mixing them in `merge`] → `merge` groups by the resolved ids, and the rc.5 bundle has no WebKit results, so nothing collides.
- [Several changes edit the same spec and wiki pages for v0.3.0-rc.1 (`fix-audit-code-bugs`, `polish-specs`, `update-wiki-from-code`, `release-v0-3-0` 5.3)] → Each task names its lines. The wiki pages this change touches are updated here (rule 7). `update-wiki-from-code` then checks them against the v0.3.0-rc.1 tag.

## Migration Plan

- Lands on `dev` as its own pull request. It ships in `v0.3.0-rc.1` with the other v0.3.0-rc.1 changes, and `release-v0-3-0` tags it. The stable is then cut from v0.3.0-rc.1.
- Nothing to migrate. Old bundles validate against the edited `1.json` schemas, and old templates (no `omnisnap-template.json`) keep working with no `components`. Old captures have no `bg`, so their comparisons do not change.
- Rollback: a revert of the change's commits. A template written with the metadata file still works with an older binary, which sees one extra file in the template and copies it into the profile, and the browser ignores it.

## Open Questions

**Owner's answers, 2026-11-29:** 1, yes: add `--no-warm`, and the Action passes it when `--help` lists it. 2, approved, **gradients included**: `bg` marks a computed `background-image` that holds `url(` or a gradient function (`linear-gradient(`, `radial-gradient(`, `conic-gradient(` and their `repeating-` forms). This overrides the "Gradients are not marked" bullet of Decision 4, and task 4.4 now checks that the gradient control stays clean instead of deciding whether gradients come in. 3, confirmed: a copied template is labelled `warm`, also under `--neutral`. 4, yes: `santhosh-tekuri/jsonschema/v6` may be imported by `internal/schema/cmd/validate` only, guarded by the `go list -deps` test. 5 and 6 stay as recommended until task 10.2.

These are owner decisions. The tasks follow the recommendation, and the task named under each one changes if the owner decides otherwise.

1. **Does CI or the Action warm, and can a user opt out?** Recommendation:
   - Add `--no-warm` to `<url>` and `run`. It is an additive flag (SPEC-cli: new flags are "ask first").
   - The Action passes it when the binary's `--help` lists it, the same pattern as `--max-browsers 4` in `action/action.yml`.
   - No new Action input.

   Why: hosted runners start Edge, whose blocking was never measured above 0. Warming would cost every pull request run 20-40 s on two OSes and send requests to two third-party sites from the consumer's CI, for no measured effect. Tasks 2.5 and 2.6.
2. **Does the owner's decision on background images also approve the `extract.js` change it needs?** CONVENTIONS: changing an injected script is "ask first", and the spike's copy has to change too. Recommendation: yes, with `url()` images only and gradients excluded until task 4.4 measures them. Task 4.1.
3. **Under `--neutral`, a branded browser with an existing template is labelled `warm`.** Until `implement-neutral-profile` lands (B21, in the same candidate `v0.3.0-rc.1` since 2026-11-30), the launch still uses the template, so `warm` is the true label. That reverses `release-v0-3-0` task 5.3's wording ("`--neutral` only records `profile: neutral`"). Recommendation: confirm, and reword 5.3 as "`--neutral` records `profile: neutral` for engines started without a template, and stops a run from warming". The alternative is to skip the template under `--neutral` in v0.3.0-rc.1, which is half of B21. Tasks 3.4 and 10.2.
4. **May the dev validator import `santhosh-tekuri/jsonschema/v6` outside tests?** It is already in `go.mod`, but CONVENTIONS and SPEC-bundle-schema approve it as test-only. Recommendation: yes, for `internal/schema/cmd/validate` only, with the `go list -deps ./cmd/omnisnap` test as the guard. No new module is needed. Task 7.1.
5. **`release-v0-3-0` task 5.3's "Engine id `webkit`" and "Network access" bullets are overtaken.** Recommendation: drop the `webkit` bullet, since the alias makes the examples right and Decision 5 edits the `engineId` description. Fold the network bullet into Decision 10's wording, because this change edits the same README and quickstart lines. That edit belongs to `release-v0-3-0`, so the owner makes it or approves it. Task 10.2.
6. **Deferrable:** should `omnisnap version` also print the KB's revisions (a fourth line, additive), and should Opera and Vivaldi auto-warm? Neither affects this change's specs. Recommendation: neither for now.
