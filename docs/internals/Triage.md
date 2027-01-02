# Triage

**Role.** Turn layout-diff's causes into the findings a developer wants: explain the expected engine differences, name what each cause does to the page, put it in **Report** or **Info**, attach the evidence for why it happens and whether it shows, score it, group repeated instances and rank the result. Module `triage`, package [`internal/triage`](https://github.com/GerMP21/Omnisnap/tree/main/internal/triage), with the evidence in [`internal/triage/evidence`](https://github.com/GerMP21/Omnisnap/tree/main/internal/triage/evidence) and the model in [`assets/model`](https://github.com/GerMP21/Omnisnap/tree/main/assets/model).

## Inputs and outputs

- **In:** an [`Analysis`](https://github.com/GerMP21/Omnisnap/blob/main/internal/layoutdiff/analyze.go) and both trees, plus [`Options`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/types.go): the probe context, the third families' trees, the match, ink per cause, the page's calibration, the intent verdicts.
- **Out:** the summary's [`Cause`](https://github.com/GerMP21/Omnisnap/blob/main/internal/schema/summary.go)s, ranked, and per cause the model's feature vector and a reference for `findings.json` (side, node, fingerprint, and the perception events and ink the summary carries only as scores; [`BuildWithFeatures`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/group.go)).

## How it works

For every cause, in this order:

### 1. Knowledge base

[`Match`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/kb.go) tries the known engine differences, the entries of [`assets/kb/`](https://github.com/GerMP21/Omnisnap/tree/main/assets/kb) in their `order`; the first whose rule matches wins. Each entry is a JSON file: its id, title, `expected`, a `revision`, the name of one rule in [`kbrules.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/kbrules.go) with that rule's `params` (the thresholds), the `explanation` and `fix` templates (`{name}` or `{name:verb}` fills in a value the rule provides), and optionally the planted `fixture` it is checked on and the engines it was `validatedOn` (informational). `loadKB` reads them once, strictly: an unknown field, rule, param or placeholder is an error, and a bad embedded file panics on first use rather than explain nothing.

| Id | Rule | Signature | Expected | Fix |
|---|---|---|---|---|
| K1 | `pitch-fractional` | the line pitch differs by 0.05–1 px under the same fractional computed line-height, with the same font and line count | yes | whole-pixel line-height |
| K2 | `pitch-normal` | `line-height: normal`, pitch from font metrics | yes | an explicit line-height |
| K4 | `text-advance` | a `width` cause, same font and line count, own-text width ratio in (0.95, 1.05), and the text's change accounts for the box's (at most Δtext + 2 px); table cells exempt | yes | none, unless it wraps, clips or overflows |
| K5 | `long-token` | a wrap difference on an unbreakable token (a URL, or 25+ characters without a space) | no | `overflow-wrap: anywhere` or `<wbr>` |
| K8 | `form-control-size` | a native form control (`input`, `select`, `textarea`, `button`) whose width or height differs (engine defaults for padding, border and size; the capture does not record whether a size is explicit) | yes | an explicit control size and `box-sizing` |

An **expected** entry explains the difference away (Info, unless a hard consequence). K5 is not expected: it names the cause and its fix but does not demote it. K4's box-change bound was found by mutation testing: without it, a shrunken paragraph was explained away as text advance ([`TestK4Bound`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/kb_test.go)).

The entries were Go code until align-specs-with-code moved them to data. The matcher they replaced is kept in [`kb_legacy_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/kb_legacy_test.go), and [`TestKBDataParity`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/kb_data_test.go) requires the same `KB` (id, texts, `expected`) from both, on every cause of the golden planted pages and on a table of each rule's boundaries.

### 2. Consequences

[`consequences`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/consequences.go) names what a person can see change:

| Consequence | When |
|---|---|
| `presence` | `only-in-*` or `children-differ` |
| `visibility` | `hidden-in-*` |
| `clipped` | an overflow on an `overflow: hidden`/`clip` box, with the content less than one viewport beyond it (the wider engine's viewport width on x, 2000 px on y) |
| `scrollbar` | an overflow on an `auto`/`scroll` box |
| `overflow` | any other overflow: visible, soft |
| `protrusion` | the element's right edge passes the viewport width (+1 px) in one engine only |
| `truncation` | truncated (ellipsis, line clamp) in one engine only |
| `line-count` | the text wraps onto a different number of lines |
| `interactive-moved` | an interactive, non-inline element (or a child of a `children-moved` parent) moved by 4 px or more |
| `structural` | `columns`, or a baseline element whose size or position changes by at least `max(8 px, 10%)` of its width (x, width) or height (y, height), when it is not `display: inline` (backlog B34); for a `children-moved` parent, a non-inline child that moves that much |
| `intent-broken` | an `intent-*` kind |
| `content-moved` | `text-shifted` |
| `appearance` | an `appearance` kind |

**Hard** consequences are always Report: `presence`, `visibility`, `clipped`, `scrollbar`, `protrusion`, `truncation` ([`consequences.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/consequences.go)). Visible overflow is soft: in round 4, 45 of 103 corpus Report causes were visible overflow that ink, perception and novelty all called invisible.

### 3. Tier

[`tierOf`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/tier.go), checked in order:

1. a hard consequence → **Report** (never demoted);
2. an expected KB entry → **Info**;
3. **a media box drawn differently** → Info: the only kind and only consequence are `appearance`, the element is `img`, `svg`, `video`, `canvas`, `picture` or `iframe`, and the mechanism is `lh`, unless the pipeline marked it **recoloured** (`Options.Recolored`, from [`appearance.Recolored`](https://github.com/GerMP21/Omnisnap/blob/main/internal/appearance/ink.go): the same shape in another colour, backlog B28). An appearance cause has no geometry difference, so its mechanism is always `lh`; an element that a picture does not show whole gets no such cause ([Appearance diff](Appearance-Diff)); on live pages these causes are mostly a lazy image's placeholder, rotating content or an overlay, not the strut around an inline image the rule was first named for. On the 457-site crawl this class was 4,414 of 6,142 Report causes (72%), and demoting it took the rules from 13.4 to 3.8 Report causes per clean page; the recoloured clause moved 70 of the crawl's 4,413 such causes (24 of 457 clean pages; 3.48 to 3.64 Report causes per clean page), mostly icons under an overlay or a fade caught mid-way in one engine;
4. **deliberate hiding** → Info: the only consequence is `overflow`, and a `hidden`/`clip` box has content pushed a whole viewport beyond it (image replacement: `text-indent: 100%`, `-9999px`);
5. **vertical overflow alone** → Info: the only kind is `overflow-y`, the only consequence is `overflow`, and the element has the same size, place and line count in both engines. WebKitGTK does not count the glyphs that reach past a tight line height, so it measures no overflow where Chrome measures a few pixels, and nobody can see it;
6. **not a layout difference** ([`notLayout`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/content.go), backlog B57) → Info, with the reason in the title: the element is hidden in both engines; or each engine shows in it a text that the other one does not have at all; or the only kind is `appearance` and its picture had moved together with the text around it (`Options.Displaced`, from [`appearance.Displaced`](https://github.com/GerMP21/Omnisnap/blob/main/internal/appearance/displaced.go)). Such causes are grouped apart from the same difference elsewhere. An element outside the page's canvas is not covered: a carousel can bring it into view, and the rule would have cost 2.6 to 2.7 points of recall;
7. any other consequence → **Report**;
8. no consequence → **Info**.

The rule's weight (3 hard, 2 any consequence, 1 none; halved for an expected KB entry; 1 for the demotions of steps 3 to 6) and a visibility factor (1 above y = 800 px, 0.7 above 2400 px, 0.4 below) feed the ranking.

**The model does not set the tier.** [`ShippedTierTau`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/model.go) reads `tier_tau` from `gbdt-meta.json`; the shipped metadata has none, so the switch in [`group.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/group.go) stays off. Why: [Ground truth and the model](Ground-Truth-and-the-Model).

**Where the model and the novelty table come from.** Both were built from the 500 sites of the training crawl, listed in [`training-sites.txt`](https://github.com/GerMP21/Omnisnap/blob/main/assets/model/training-sites.txt). The list is kept current with the shipped model, and no benchmark uses a listed site or another site of its brand ([Ground truth and the model](Ground-Truth-and-the-Model)).

### 4. Evidence

| Evidence | From | Says |
|---|---|---|
| `mechanism` | [`mechanism.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/evidence/mechanism.go) | which probe removes the difference, tried in the order `lh`, `font`, `controls`, then `all`; `layout` if it survives them all; `author-font` when the font probe removes it but the page asks each engine for a different font; `unknown` when the probes cannot decide ([`ProbeMeaning`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/evidence/mechanism.go)). Why it happens, and it verifies the fix. |
| `perception` | [`perception.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/evidence/perception.go) | relation changes the eye notices, weighted ([`EventWeight`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/evidence/perception.go)): overlap created 3, alignment broken 2.5, order changed 2.5, protrudes parent 2, spacing changed 1, size noticeable 1 (Weber: at least 8% and 2 px) |
| `calibration` | [`calibration.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/evidence/calibration.go) | whether the page's own systematic engine model (text advance ratio, line pitch per typography, control sizes; median and MAD) predicts the change |
| `consensus` | [`consensus.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/evidence/consensus.go) | with a third family: `engine-odd`, `baseline-odd` or `all-differ`. The thirds are design intent's, one engine per other family ([Layout diff](Layout-Diff)), so several engines of one family vote once |
| `ink` | [Appearance diff](Appearance-Diff) | agreement of the drawn pixels, against the page's noise floor |
| `intent` | [Layout diff](Layout-Diff) | the relations the other families keep and this engine breaks |
| `novelty` | [`novelty.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/novelty.go) | how many crawled sites show the same fingerprint (engine families, mechanism, kind, role, perceptual events), from [`fingerprints.json`](https://github.com/GerMP21/Omnisnap/blob/main/assets/model/fingerprints.json): 300 fingerprints over 457 pages. Surprise = −log2(frequency). A fingerprint the table never saw is **absent**, not zero. |

The summary carries a compact form (the perception score, the ink agreement); `findings.json` carries the perception events and the ink comparison of each cause as well ([Data contracts](Data-Contracts)).

### 5. Score

[`Model`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/model.go) is a LightGBM binary model (82 features, defined to match the spike's `lib/features.mjs`), read from its JSON dump [`gbdt.json`](https://github.com/GerMP21/Omnisnap/blob/main/assets/model/gbdt.json) and evaluated in pure Go: the sigmoid of the summed leaf values. `score` = P(the cause looks like an injected bug rather than natural engine variation). If the dump cannot be read, or its feature list differs from this binary's, the score is `null`: hidden, never guessed ([`ShippedModel`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/model.go)).

### 6. Grouping and ranking

[`group.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/group.go): causes with the same KB entry, or the same **structural signature** (the element, its parent and grandparent by tag and first classes, split as the selector splits them, on ASCII whitespace only; no ids or positions; the kinds; the change rounded to px), merge into one cause. The headline is the most impactful instance, and the cause is reported if any instance is. Order: tier, then score, then `impact = max(weight × visibility) × (1 + log2(instances))`, then position on the page. The cause's `count` is the number of elements; its `instances` (`distinctSelectors`) lists their selectors in order, each once, at most 50, because elements inside one open shadow tree share their host's selector ([Selectors](Layout-Diff#9-selectors); backlog B15). Its `title` is the KB entry's title, or `titleOf` its kinds in plain words joined by " + ": "Width differs", "Overflows downwards" for `overflow-y`, and the kinds that end in an engine id name the browser ("Only in Chrome", "Hidden in Firefox", "Truncated in WebKitGTK", with `schema.EngineName`; backlog B38). A kind with no title keeps its id, with spaces for dashes.

Grouping is deterministic: the same captures give the same causes on every run. A group's head is the instance with the largest weight × visibility, then the smallest y; on a full tie the first instance, which is the first in document order because `layoutdiff` emits causes in that order. The dominant typography of an element ([`kb.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/kb.go) `dominantType`, [`calibration.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/evidence/calibration.go) `dominantLineHeightKey`) takes, among equal weights, the one met first. A `range` over a map in these packages iterates in a fixed order or is marked `// order-free: <reason>` ([SPEC-triage §7](https://github.com/GerMP21/Omnisnap/blob/main/specs/SPEC-triage.md#7-determinism), change `make-findings-deterministic`).

## What triage may learn from

Rules, thresholds and the model come from the planted suite, injected bugs and the crawl. The [labelled real-site causes](Benchmarks#labelling-real-site-causes) measure how precise the Report tier is, and nothing here may be trained on them, tuned on them or given a tier from them. Triage work may read the development half's labels to understand a false alarm; the held-out half's are not looked at, because the published precision comes from it.

## Tests

- [`TestGoldenTriageParity`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/golden_test.go): the spike's tiers and explanations on the golden captures.
- [`kb_data_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/kb_data_test.go): the shipped entries load in order (`TestKnowledgeBaseLoads`), each malformed entry is rejected (`TestKnowledgeBaseRejects`), and `TestKBDataParity` against the replaced matcher; [`kb_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/kb_test.go): `TestK4Bound`.
- [`title_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/title_test.go): every kind's title, the engine names and the fallback (`TestTitleOfNamesEveryKind`).
- [`group_sig_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/group_sig_test.go): two siblings whose class holds a non-breaking space get one signature that names one class. [`instances_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/instances_test.go): four elements, three sharing one selector, give `count` 4 and two instances; the cap of 50 counts distinct selectors.
- [`consequences_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/consequences_test.go): consequences, tiers, an inline element gets no `structural` (`TestStructuralSkipsInlineElement`), the image-replacement demotion, the media demotion and its recoloured exception, and the vertical-overflow demotion.
- [`content_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/content_test.go): each reason of step 6 on both sides, with every hard consequence, and in the title.
- [`model_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/model_test.go): `TestModelParity` (the same probabilities as LightGBM on [`testdata/model/parity.json`](https://github.com/GerMP21/Omnisnap/blob/main/testdata/model/parity.json)), the metadata's feature names, a model with different features refused.
- [`features_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/features_test.go): the feature vector matches the spike's. [`novelty_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/novelty_test.go): stable fingerprints, a bad table, the shipped table.
- Determinism: [`determinism_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/determinism_test.go) and its twin in [`evidence`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/evidence/determinism_test.go) (a typography tie goes to the first paragraph on 50 runs); `TestATiedCarouselGivesTheSameFindingsOnEveryRun` ([`internal/bench`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/determinism_test.go)): five carousel slides missing their second panel give one cause named after the first slide on 50 runs, through the lab's comparison; [`TestFindingsCodeDoesNotDependOnMapOrder`](https://github.com/GerMP21/Omnisnap/blob/main/test/internals/maporder_test.go).
- The planted gates on the golden captures: [Ground truth and the model](Ground-Truth-and-the-Model).

## Spec

[`specs/SPEC-triage.md`](https://github.com/GerMP21/Omnisnap/blob/main/specs/SPEC-triage.md).

## Source files

- [`internal/triage/types.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/types.go): the types: `Finding`, `Assessment`, `KB`
- [`internal/triage/group.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/group.go): `Build`: grouping causes into findings
- [`internal/triage/kb.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/kb.go): the knowledge base: `Match`, the loader `loadKB` and the template renderer
- [`internal/triage/kbrules.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/kbrules.go): the five matching rules, with their params and the values they provide
- [`assets/kb/embed.go`](https://github.com/GerMP21/Omnisnap/blob/main/assets/kb/embed.go): embeds the entries, `K1.json` … `K8.json`
- [`internal/triage/consequences.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/consequences.go): consequences
- [`internal/triage/tier.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/tier.go): `tierOf`
- [`internal/triage/content.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/content.go): the causes that are not layout differences
- [`internal/triage/novelty.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/novelty.go): the novelty table
- [`internal/triage/features.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/features.go): the model's 82 features
- [`internal/triage/model.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/model.go): the tree model evaluator, `Compatible`, and `ModelVersion` (the `model:` line of `omnisnap version`)
- [`internal/triage/evidence/mechanism.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/evidence/mechanism.go): the mechanism, from the probes
- [`internal/triage/evidence/perception.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/evidence/perception.go): perceptual events
- [`internal/triage/evidence/consensus.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/evidence/consensus.go): consensus across engines
- [`internal/triage/evidence/calibration.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/evidence/calibration.go): the perception model, calibrated from the baseline
- [`assets/model/embed.go`](https://github.com/GerMP21/Omnisnap/blob/main/assets/model/embed.go): the shipped model and its metadata
- [`assets/model/training-sites.txt`](https://github.com/GerMP21/Omnisnap/blob/main/assets/model/training-sites.txt): the sites the model and the novelty table were built from
