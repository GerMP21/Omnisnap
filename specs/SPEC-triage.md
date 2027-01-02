# Spec: triage

Module id: `triage` · Package: `internal/triage` · Depends on: `layout-diff`, `appearance-diff` · Milestone: M1 · Conventions: [CONVENTIONS.md](CONVENTIONS.md)

## Objective

Turn "every genuine difference" into "the differences a developer wants": explain expected engine differences, name each cause's visible consequence, split causes into **Report** and **Info**, attach the evidence a developer needs to trust or dismiss each one, group repeated instances, and rank. Port of the spike's `lib/triage.mjs`, the evidence modules of round 4, and the tree model of round 6.

## Behaviour

### 1. Knowledge base (expected engine differences)

One JSON file per entry in `assets/kb/<id>.json`, embedded in the binary. An entry is data plus the name of one matching rule; the rules are Go functions in `internal/triage/kbrules.go`, so a threshold or a text changes without touching code, and a new kind of signature adds a rule. Fields:

- `id`, `title`, `expected` (an expected entry demotes the cause to Info unless a consequence is hard).
- `revision`: a whole number from 1, raised whenever the rule, a param or a text changes.
- `order`: the evaluation order; the first entry whose rule matches wins.
- `rule` and `params`: the rule's name and exactly the numbers it takes (for example `pitch-fractional` with `minPitchDelta` and `maxPitchDelta`).
- `explanation` and `fix`: templates. `{name}` or `{name:verb}` inserts a value the rule provides, formatted with Go's `%verb` (`v`, `d`, `g`, `q`, `.2f`, `+.1f`).
- `fixture` (optional): the planted page the entry is checked on.
- `validatedOn` (optional): the engines and versions it was checked against. Informational: it gates nothing.

The loader rejects an unknown field, an unknown rule, a missing or extra param, a placeholder the rule does not provide, and a duplicate `id` or `order`.

| Id | Title | Signature (summary) | Fix |
|---|---|---|---|
| K1 | Fractional line-height rounded differently | line pitch differs by the rounding of a fractional computed line-height (e.g. 22.75 px laid out as 22 px) | whole-pixel line-height |
| K2 | `line-height: normal` resolves differently | `lh = normal`, pitch from font metrics | explicit line-height |
| K4 | Text advance differs | `width` cause, same font, same line count, own-text width ratio in (0.95, 1.05), **and the text's change accounts for the box's change** (≤ Δtext + 2 px); table cells exempt (auto columns follow their widest text) | none, unless it wraps, clips or overflows |
| K5 | Long token (URL) breaks differently | wrap difference on an unbreakable token | `overflow-wrap: anywhere` or `<wbr>` |
| K8 | Form control default size differs | native form control whose width or height differs (engine defaults for padding, border and size) | explicit control size and `box-sizing` |

K4's box-change bound was found by mutation testing (round 6): without it, a shrunken paragraph was explained away as text advance.

### 2. Consequences

`presence`, `visibility`, `clipped` (overflow `hidden/clip`, content < one viewport beyond the box), `scrollbar` (overflow `auto/scroll`), `overflow` (visible overflow: soft), `protrusion` (beyond the viewport in one engine), `truncation`, `line-count`, `interactive-moved` (non-inline), `structural` (a width, height or position change of at least max(8 px, 10% of the element's own size on that axis: its width for a width or horizontal move, its height for a height or vertical move), for a non-inline element itself and for a `children-moved` parent's non-inline children), `intent-broken`, `content-moved` (text shifted inside its box), `appearance` (a graphic drawn differently, from `appearance-diff`).

**Deliberate hiding:** a `hidden`/`clip` box whose content is pushed a whole viewport beyond it is the image-replacement pattern (the text that is moved out of sight on purpose, `text-indent: 100%`, `-9999px`), not a cut-off. It is the soft `overflow` consequence, never `clipped`, and the threshold is the same one the `clipped` rule uses: the viewport width on the x axis, 2000 px on the y axis (the spike's approximation of "much more than a viewport"; the capture carries no viewport height).

**Hard** (always Report): presence, visibility, clipped, scrollbar, protrusion, truncation. Visible overflow is soft: in round 4, 45 of 103 corpus Report causes were visible overflow that ink, perception and novelty all called invisible.

### 3. Tier (rule-based, PRD 1.3.0 #4)

Report = a hard consequence, or a consequence not explained by an expected KB entry. Info = the rest. The tree model's score does **not** set the tier unless `SPEC-ground-truth.md`'s gate shows the model tier matches the rules' recall with fewer false alarms, and that switch is approved.

**The gate was run (2026-11-19, and again for the retrained model on 2026-12-03) and the switch stays off.** On the 457-site crawl the 2026-11-19 model at the rules' recall reported 1022 natural causes against the rules' 971 (1.05x, and 1.36x on the pages the corpus covers when the threshold is matched per slice), and it reached 15/24 on the planted suite where the rules reach 24/24 — the spec's condition is >= 90%. The model shipped since 2026-12-03 (backlog B31, retrained on the corrected lab labels) is much quieter at the rules' recall (130 natural causes against the rules' 922, one global threshold, cross-validated by site), but reaches 21/24 on the planted suite there (23/24 at 90% recall), so it still fails the condition. The score ranks the findings inside the tier. The switch is one metadata key: the shipped `gbdt-meta.json` carries `tier_tau` when a gate has approved it, and does not today.

One rule-based exception to the tier (2026-11-19): a cause whose **only** consequence is deliberate hiding is Info — nothing was cut off, the content was moved out of sight on purpose, so there is nothing a person can see change. Any other consequence alongside it, and any hard consequence, keeps the cause in Report.

Second rule-based exception (2026-11-19, from the 457-site crawl; narrowed 2026-12-02, backlog B28): a cause whose **only** kind and **only** consequence are `appearance`, on a media element (`img`, `svg`, `video`, `canvas`, `picture`, `iframe`), with mechanism `lh`, is Info, unless its two crops are **recoloured**. An appearance cause has no geometry difference (`SPEC-appearance-diff.md`), so the probes compare nothing and its mechanism is always `lh`: the exception covers every appearance cause on a media element. On a live page those are mostly what was loaded and when, not how the engine draws: a lazy image's grey placeholder in one engine against the picture in the other, rotating or personalised pictures, a page overlay; most of these elements are `display: block`, so the first explanation (the strut around an inline image) was wrong. On the crawl this class was 4414 of 6142 Report causes — 72%, 17.7 per page on the 249 pages that show it — and demoting it took the rules from 13.4 to 3.8 Report causes per clean page. The crops are recoloured when their mean luminance differs by at least 64 of 255 levels and they draw the same shape (ink agreement ≥ 0.9, or neither crop has ink against its own background): a fill or a filter one engine does not apply, an image swapped for one of another colour. A recoloured cause follows the other rules, so the planted swaps (`appearance-image-swap`, `-svg-fill`, `-canvas`, `-filter`) are Report. On the 500-page crawl (2026-12-02) the recoloured clause moved 70 of its 4,413 media appearance causes (457 clean pages) to Report, on 24 pages: 3.48 to 3.64 Report causes per clean page. Looked at, most of the 70 are a semi-transparent overlay or a fade caught mid-way in one engine, which darkens or lightens an icon without changing its shape. A second kind (e.g. `width` alongside `appearance`), a second consequence, or any mechanism other than `lh` keeps the cause in Report.

Third rule-based exception (2026-12-22, approved by the owner): a cause whose **only** kind is `overflow-y` and **only** consequence is `overflow`, on an element with the same size, place and line count in both engines, is Info. With a tight line height the glyphs reach past the line box; Chrome, and usually Firefox, count that in `scrollHeight` and WebKitGTK does not, so nothing a person can see differs. It was 62 of the 130 Report causes left in WebKitGTK on the sites captured to compare the B49 fixes. On the kept mutation runs (development half) it takes natural Report causes per page from 13.55 to 12.07 in WebKitGTK and from 8.42 to 8.12 in Firefox, and costs 0.3 and 0.2 points of the mutants found. A box that clips or scrolls has a hard consequence and stays in Report.

Fourth rule-based exception (2026-12-28, approved by the owner; backlog B57): a cause without a hard consequence is Info, and its title says why, when it is not a layout difference: (a) the element is hidden in both engines; (b) each engine shows, inside the element, a text the other one does not have at all, shown or hidden (compared by hash, without order; a text on one side only can be lost content, so it does not count); (c) its only kind is `appearance` and its picture had moved together with the text around it (`SPEC-appearance-diff.md`). On the mutation benchmark's development half this costs 0.62 points of recall in Firefox and 0.64 in WebKitGTK; the owner's limit is 0.7. An element outside the page's canvas in both engines stays in Report: that rule cost 2.6 and 2.7 points.

### 4. Evidence per cause

| Evidence | Source | Meaning |
|---|---|---|
| `mechanism` | probes (`capture`) | which neutralizing probe removes the difference: `lh`, `font`, `controls`, `all`; `layout` if it survives all; `author-font` when the font probe removes it but the page asks for different fonts per engine. Says **why**, and verifies the fix |
| `perception` | geometry | relation changes the eye notices (alignment broken, overlap created, order flipped, spacing changed) and Weber's law for sizes (≥ 8% and ≥ 2 px) |
| `calibration` | geometry | the page's own systematic engine model (text advance ratio, line pitch per typography, control sizes; median/MAD) predicts the change |
| `consensus` | third family | which engine is the odd one (engine, baseline, or all differ); the third opinions are the ones design intent uses, one engine per other family (`SPEC-layout-diff.md` §6), so several engines of one family vote once |
| `ink` | `appearance-diff` | visible in the registered crops vs the page's noise floor |
| `intent` | `layout-diff` | relations kept by the other families, broken here |
| `novelty` | shipped corpus table (`assets/model/fingerprints.json`, built by `omnisnap-lab fingerprints` over a crawl) | on how many other crawled sites the same cause fingerprint occurs (baseline engine behaviour if ≥ 3). The shipped table holds 300 fingerprints from the 457-site crawl; an empty table (none shipped) means the feature is absent, not that every cause is surprising |

### 5. Score (tree model)

`score` = P(the cause looks like an injected bug rather than natural engine variation) from the LightGBM model's JSON dump `assets/model/gbdt.json`, evaluated by Omnisnap's own evaluator (`internal/triage/model.go`, no dependency; `gbdt.txt` is kept for provenance and not loaded) on the 82-feature vector defined by the spike's `lib/features.mjs` (identical names, order and encoding). Used for **ranking** and shown in the report. The fingerprint frequency table (`assets/model/fingerprints.json`) ships with the model.

The round-4 weak-supervision judge (label model) is **not ported**: as a tier it cost recall, and the trees supersede it as a score. The one thing it was needed for — the Mozilla social icons, 9 999 px of deliberately hidden text — is covered by the deliberate-hiding rule above, which is a rule and not a score.

### 6. Grouping and ranking

Findings with the same KB entry or the same structural signature (element, parent and grandparent tag + first classes, kinds, rounded deltas) merge into one cause; the headline is the most impactful instance. Rank: tier, then score, then `impact = max(weight × visibility) × (1 + log2 instances)`, where instances is the number of elements. The cause's `count` is that number; its `instances` lists their distinct selectors, at most 50, since elements inside one shadow tree share their host's selector (change `dedupe-shadow-tree-output`). A cause's title is its KB entry's title, or its kinds in plain words joined by " + ": a kind that ends in an engine id names the browser as people write it ("Only in Chrome", "Hidden in Firefox", "Truncated in WebKitGTK"), and `overflow-x` and `overflow-y` read "Overflows sideways" and "Overflows downwards" (backlog B38).

## Commands

```
go test ./internal/triage/...                              # unit, KB fixtures, feature + model parity
go test -tags e2e ./test/e2e/... -run Planted              # planted suite gates
```

## Project structure

`internal/triage/{types.go, kb.go, kbrules.go, consequences.go, tier.go, content.go, evidence/*.go, features.go, model.go, novelty.go, group.go}`; `assets/kb/*.json`; `assets/model/{gbdt.json, gbdt.txt, gbdt-meta.json, fingerprints.json}`. The KB's fixtures are planted pages (`testdata/planted/`), named by each entry's `fixture`.

## Code style

Per conventions. KB entries are data, not code: each names one rule in `kbrules.go` and carries its params and texts; a rule is the only Go a new kind of entry needs. Feature extraction is one function with a test that compares its names to the model metadata (training/serving skew is a build failure).

## Testing strategy

- **KB fixtures:** `14-kb-line-height` and `15-kb-line-height-normal` in every engine: 0 Report causes, 0 unexplained Info causes.
- **KB data:** the shipped entries load strictly; the loader rejects each malformed entry; `TestKBDataParity` keeps the entries' results equal to the matcher they replaced (`kb_legacy_test.go`) on every golden cause and on each rule's boundaries.
- **Feature parity:** Go features equal the spike's `featuresOf` exactly on the golden findings.
- **Model parity:** Go scores equal LightGBM's predictions within 1e-9 on `parity.csv` (the spike's JS evaluator achieves 3.5e-18).
- **Planted gates** (`SPEC-ground-truth.md`): recall in the Report tier, 0 Report on controls.
- **Unit:** each consequence and each hard/soft decision, including the overflow modes and the image-replacement exception.

### 7. Determinism

The same captures give the same causes on every run: the same ids, order, tiers, kinds, selectors and instances. Ties, between instances to name a group after (equal impact and height) or between candidates for an element's dominant typography, go to the first in document order. No result may depend on Go's map order: a `range` over a map in `internal/layoutdiff`, `internal/triage`, `internal/triage/evidence` or `internal/pipeline` iterates in a fixed order or carries `// order-free: <reason>`, which `TestFindingsCodeDoesNotDependOnMapOrder` checks (change `make-findings-deterministic`, backlog B47).

## Boundaries

- **Always:** explain every Info cause that has a KB match; keep tiers rule-based until the gate passes and the switch is approved; give the same captures the same causes on every run.
- **Ask first:** adding or changing a KB entry; changing the hard set; switching the tier to the model; retraining the shipped model.
- **Never:** hide a hard consequence; let a score demote a hard consequence; train or tune on labelled real-site causes (`SPEC-ground-truth.md` § 4c).

## Success criteria

1. Planted suite: 24/24 planted bugs in the Report tier at the right element (Wilson 95% lower bound ≥ 86%); 0 Report causes on controls in all engines; KB fixtures 0 / 0.
2. Feature parity exact; model parity ≤ 1e-9.
3. Median Report causes per real page ≤ 10 (round 5: median 0, max 21).
4. Every Report cause carries at least: consequences, mechanism (when probes ran), consensus (when a third family exists), ink (when on screen).
5. ≤ 300 ms per page pair for triage including the model.

## Open questions

- ~~The tree model's value is pending~~ Answered 2026-11-19 (§3): the trees did not beat the rules at equal recall, so the rules set the tier and the score only ranks causes inside it.
- KB entries need engine-version ranges (`validatedOn` records the versions but gates nothing); Safari 27 may lay out fractional line-heights with subpixel precision (unverified): verify on a macOS runner before K1's text ships.
