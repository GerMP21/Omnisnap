# Ground truth and the model

**Role.** The known answers behind every precision and recall claim: the planted suite, mutation testing on real pages, the crawl, the dataset, the tree model and the CI gates. Module `ground-truth`, package [`internal/groundtruth`](https://github.com/GerMP21/Omnisnap/tree/main/internal/groundtruth), the lab binary [`cmd/omnisnap-lab`](https://github.com/GerMP21/Omnisnap/tree/main/cmd/omnisnap-lab), the trainer [`tools/train.py`](https://github.com/GerMP21/Omnisnap/blob/main/tools/train.py), and the shipped model in [`assets/model`](https://github.com/GerMP21/Omnisnap/tree/main/assets/model).

`omnisnap-lab` is never released: [`tools/release`](https://github.com/GerMP21/Omnisnap/tree/main/tools/release) builds only `./cmd/omnisnap`. Its commands ([`main.go`](https://github.com/GerMP21/Omnisnap/blob/main/cmd/omnisnap-lab/main.go)):

```
omnisnap-lab serve  --dir testdata/planted [--engines testdata/planted-engines] --addr 127.0.0.1:8099
omnisnap-lab planted gen [--root .]
omnisnap-lab sites  --n 500 --out crawl-sites.json [--exclude assets/model/training-sites.txt]
omnisnap-lab session --out <run dir> [--list bench/sets/mutation/sites.json] [--mutate firefox,webkitgtk] [--per-engine 12]
omnisnap-lab crawl  --list crawl-sites.json --out crawl-out [--shards N --shard I]
omnisnap-lab diff   --bundles <dirs>
omnisnap-lab mutate --bundles <dirs> [--per-engine 4] [--require-effective]
omnisnap-lab dataset --bundles <dirs> --group planted|crawl|mut --label -1|0|1 --out dataset.csv
omnisnap-lab fingerprints --bundles crawl-out --out assets/model/fingerprints.json
omnisnap-lab bench planted-set | score | run | check      (see Benchmarks)
```

The published accuracy, stability and speed numbers come from the `bench` command and its versioned reports, not from these gates: [Benchmarks](Benchmarks).

## The planted suite

[`testdata/planted`](https://github.com/GerMP21/Omnisnap/tree/main/testdata/planted): 31 small synthetic pages served by [`omnisnap-lab serve`](https://github.com/GerMP21/Omnisnap/blob/main/internal/groundtruth/server.go). A blocking script adds `ff` to `<html>` in Firefox, and each planted page's `.ff` rule plants exactly one divergence, so every other engine sees a control. [`expectations.json`](https://github.com/GerMP21/Omnisnap/blob/main/testdata/planted/expectations.json) holds each page's answer ([`LoadPlanted`](https://github.com/GerMP21/Omnisnap/blob/main/internal/groundtruth/planted.go)):

- **planted** (24): card width, heading wrap, overflow, missing element, padding, order, font, clip, gap, image, card CTA alignment, grid column, toolbar alignment, list rhythm, equal-height tiles, badge overlap, ellipsis, line-clamp, aspect ratio, nav wrap, code scroll, hidden notice, table layout, flex min-width. Six are design-intent bugs. Each has `expect` ids and a `maxFindings` budget;
- **control** (4): no bug;
- **kb** (2): the K1 and K2 fixtures, which must be explained;
- **native** (1): genuine form-control differences, not scored.

The Go port adds pages of its own, not in `expectations.json`: `audit-*` ([DOM audit](DOM-Audit)), `appearance-*`, [`content-other-text.html`](https://github.com/GerMP21/Omnisnap/blob/main/testdata/planted/content-other-text.html) (Firefox gets another headline, which must be Info; `TestPlantedOtherText`), [`appearance-beyond-the-screen.html`](https://github.com/GerMP21/Omnisnap/blob/main/testdata/planted/appearance-beyond-the-screen.html) (wider than the window, so WebKitGTK has no picture of its right side; `TestPlantedBeyondTheScreen`), and [`selector-hidden-sibling.html`](https://github.com/GerMP21/Omnisnap/blob/main/testdata/planted/selector-hidden-sibling.html), whose planted differences follow `display: none` siblings of the same tag, so a selector must count them as CSS does, and [`selector-nbsp-class.html`](https://github.com/GerMP21/Omnisnap/blob/main/testdata/planted/selector-nbsp-class.html), whose planted button has a class with a non-breaking space next to a sibling whose class is the same two words, so a selector must keep it as one class ([`TestPlantedSelectors`](https://github.com/GerMP21/Omnisnap/blob/main/test/e2e/selector_test.go)).

## The planted-engines suite

The planted suite plants every bug in Firefox, so it measures one engine pair. [`testdata/planted-engines`](https://github.com/GerMP21/Omnisnap/tree/main/testdata/planted-engines) plants the same kind of bug in each family in turn (OpenSpec change `expand-planted-suite`, capability `planted-suite`). It is measured live by the benchmark and has no golden captures; the old suite, its path on the server and everything that reads it are unchanged.

- **Templates** ([`templates/`](https://github.com/GerMP21/Omnisnap/tree/main/testdata/planted-engines/templates), loaded by [`engines.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/groundtruth/engines.go)): one HTML file each, a header comment with `id` (`pe-…`, never one of the old slugs), `kind` (`bug`, `control` or `expected-difference`), `category`, `source` (a link to where the cross-engine difference is documented: MDN's compatibility tables, flexbugs, CSS 2.1, Compat 2021, Interop), `models` (that difference in one sentence), `expect` (element ids, any one of which is a hit), `budget`, `intent` and optionally `dir: rtl`; then a `<style>` and the page's main content. A bug's planted rule sits between `/* planted */` and `/* /planted */` and selects `html.planted`. The loader rejects a template without a source link, expected ids, a budget or a planted rule, an expected id the body lacks, or an unknown category or header key, and names the template.
- **Pages** ([`pages/`](https://github.com/GerMP21/Omnisnap/tree/main/testdata/planted-engines/pages)), written by `omnisnap-lab planted gen` ([`planted.go`](https://github.com/GerMP21/Omnisnap/blob/main/cmd/omnisnap-lab/planted.go)): for a bug template `<id>-gk`, `<id>-wk` and `<id>-bl`, with the planted rule rewritten for `html.gk`, `html.wk` or `html.bl`, and `<id>-control` without it; one page for any other template. Every page shares the old pages' header, navigation and footer, and one inline blocking script that adds exactly one class to `<html>` from the user agent: `gk` for `Firefox/`, `bl` for `Chrome/` or `Chromium/` (Edge and Brave included), `wk` for any other `AppleWebKit/` (Safari, WebKitGTK, WPE). Feature queries were rejected: they follow engine versions and would break silently. The command also writes the benchmark set and prints the counts per category and per half; the output has no timestamps and a fixed order, so regenerating gives the same bytes.
- **Coverage**: 46 bug templates over 15 categories (flex, grid, table, positioning, sizing, overflow, typography, forms, images, transforms, sticky, multi-column, writing modes and right-to-left, design intent, appearance), at least two each; 10 expected differences (native select, date, range, check, file and colour, number and search inputs, unstyled buttons, scrollbars, system fonts, details and list markers), whose answer is no Report cause; 2 hand-written controls besides the 46 generated ones.
- **The held-out half**: a template is held out when the first byte of SHA-256 of its id is odd. The rule needs no list and adding a template never moves another; with the first 58 templates the halves came out 23 and 35. Triage work may be tuned on the development half only, and the benchmark reports each half apart ([Benchmarks](Benchmarks)).

`omnisnap-lab serve` serves these pages under `/planted-engines/` next to the old ones (`--engines ""` turns it off); `bench run` serves them itself.

## The gates

[`TestPlantedGates`](https://github.com/GerMP21/Omnisnap/blob/main/test/e2e/planted_test.go) (`e2e` tag) runs on every PR, on the **golden** captures in [`testdata/golden/planted`](https://github.com/GerMP21/Omnisnap/tree/main/testdata/golden/planted), so it gates the comparison, not the capture (geometry parity checks the capture separately). From [`SPEC-ground-truth.md`](https://github.com/GerMP21/Omnisnap/blob/main/specs/SPEC-ground-truth.md), success criteria:

1. planted recall in the Report tier ≥ 90% (the rules reach 24/24), and every planted page within its budget;
2. 0 Report causes on control pages and on planted pages in non-Firefox engines; KB fixtures 0 Report, 0 unexplained;
3. intent: at least 5 of the 6 planted intent bugs, 0 violations on controls;
4. model parity ≤ 1e-9, feature parity exact.

[`TestPlantedBenchParity`](https://github.com/GerMP21/Omnisnap/blob/main/test/e2e/bench_parity_test.go) checks that the benchmark scorer agrees with this gate on the same captures ([Benchmarks](Benchmarks#scoring-and-the-gate)).

The same planted gates run on what the npm and PyPI packages return in a fresh install ([`check_summary.py`](https://github.com/GerMP21/Omnisnap/blob/main/test/wrappers/check_summary.py)); there, a planted page without a Report cause is named but does not fail on its own, because those are live captures on the runner's fonts.

## Mutation testing

[`omnisnap-lab mutate`](https://github.com/GerMP21/Omnisnap/blob/main/internal/groundtruth/mutate.go) injects **one** realistic cross-engine bug into a settled real page, in one engine only, measures, and reverts. The 19 operators ([`MutateOps`](https://github.com/GerMP21/Omnisnap/blob/main/internal/groundtruth/mutate.go)): width shrink, padding, padding-left, margin-top, nudge, hide, invisible, gap, wrap-narrow, font-up, nowrap, align-self, overlap, clip, order, letter-spacing, line-height, border, ellipsis-clip. The operator is fixed by the seed, so the same page and seed always inject the same bug; when the target's class is shared by 30 elements or fewer, the whole class gets it, as a stylesheet bug would. Mutants are injected in Firefox and compared with the clean Blink captures, the same pair as the natural corpus. The page is loaded with [`capture.Load`](https://github.com/GerMP21/Omnisnap/blob/main/internal/capture/page.go), the clean capture's own steps, which the lab hands over in `MutateOptions.Load` (`groundtruth` cannot import `capture`, whose tests import it); without it the capture is an error. Until 2026-12-28 there was a second, shorter copy of those steps, which skipped waits that WebKitGTK needs and the reload after a network change, so the two pages could be in different states. The bug is a constructed style sheet, which a strict Content Security Policy does not block. A mutant gets the same screenshot and probes as a clean capture ([`capture.Evidence`](https://github.com/GerMP21/Omnisnap/blob/main/internal/capture/evidence.go)), so its causes carry the same evidence.

**Labels** ([`label.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/groundtruth/label.go)): a same-engine diff (clean versus mutated) shows what the bug changed; a cross-engine cause is **positive** when it sits on a changed element in the target's neighbourhood and was not already a cause in the clean diff. A `children-moved` or `children-differ` cause counts when a direct child of its element changed: a container whose items were reordered keeps its own box, and Omnisnap reports the bug on the container (backlog B48). Both checks compare elements, not selectors: `findings.json` causes carry `side` and `nodeId`, a side-B cause maps to the clean capture through the same-engine match, and a side-A cause keeps its baseline node, which both diffs share. The answer key is numbered by each engine's run a, and a comparison can use run b, so [`inRunA`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/mutantscore.go) first gives every cause its element's number in run a; an element that is not there is on no labelled element (backlog B59). Kinds plus selector (`CauseKey`) are compared only for causes without `nodeId`, from bundles written before it existed. That matters inside web components: every element of a shadow tree is named by its host, so a selector key let a clean cause anywhere in a component hide the mutation's cause elsewhere in it (backlog B15, fixed 2026-11-30). A mutant that moves nothing is kept as ineffective.

**`labels.json`** ([`labels.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/groundtruth/labels.go)) records the target, `effective`, the positive elements as selectors and as clean-capture uids, and `causes`, the finding ids the mutant marks positive. `causes` is present, sorted and possibly empty, when the lab diffed the mutant, and absent when it could not (no baseline capture, and then no `findings.json` either). The lab computes `findings.json` and `causes` with [`bench.MutantScorer`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/mutantscore.go), the same code the benchmark scores mutants with; the benchmark recomputes them from the captures and reads only the answer key (target, `effective`, the positive elements), so `causes` is the capture build's view, kept for the dataset ([Benchmarks](Benchmarks#sets)). The dataset exporter counts every mutant with `labels.json` next to its `findings.json` and gives it rows only for the causes it lists; a missing `causes` key there reads as empty, which is what the writer before 2026-11-30 left for a mutant with no positive cause (backlog B20). A mutant without `labels.json` keeps the uniform `--label`. The policy is in [`SPEC-ground-truth.md` §2](https://github.com/GerMP21/Omnisnap/blob/main/specs/SPEC-ground-truth.md#2-mutation-testing-omnisnap-lab-mutate), and what it replaced under its [Decisions](https://github.com/GerMP21/Omnisnap/blob/main/specs/SPEC-ground-truth.md#decisions).

**Benchmark sessions** ([`session.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/groundtruth/session.go), `omnisnap-lab session`): for the mutation benchmark, each site is captured clean in every engine and then mutated in Firefox and WebKitGTK, with the same 19 operators and seeds, before the next site starts. A site whose engines' node counts differ by more than 20%, or that cannot be captured, is left out with the reason. A finished site gets `session.json` (status, reason, date, node counts, mutants per engine, and `capture`, the lab build that captured it, so a later build can score it again: [Benchmarks](Benchmarks#reusing-captures)); a site directory without one is an interrupted session, deleted and started again whole, so a site's clean captures and mutants always share a session. The mutant browsers live for the whole run, so a page that hangs one must not cost the pages after it: a browser that refuses a new session is closed and launched again before the page's mutants, and one whose session does not close is relaunched before the next page ([`engineSlot.session`](https://github.com/GerMP21/Omnisnap/blob/main/cmd/omnisnap-lab/capture.go)). WebKitWebDriver allows one session at a time, so a hung WebKitGTK page otherwise fails every later site with "Maximum number of active sessions". Benchmark mutants are never trained on ([Benchmarks](Benchmarks#sets)).

## The crawl, the dataset, the model

1. **Sites** ([`sites.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/groundtruth/sites.go), [`tranco.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/groundtruth/tranco.go)): from the Tranco list, excluding infrastructure, adult content and gambling; one site per brand; a homepage of at least 5 KB of HTML with a title, no bot challenge. `--exclude <file>` rejects every listed domain, and every other domain of a listed brand, with the reason `training`.
2. **Crawl and diff** ([`crawl.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/groundtruth/crawl.go)): the product's capture pipeline, sharded; `omnisnap-lab diff` runs the CLI's analysis over each bundle and writes `findings.json` with `side` and `nodeId` on every cause, the join key for labels.
3. **Dataset** ([`dataset.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/groundtruth/dataset.go)): one row per cause with triage's 82 features. Label 1 = mutation positives; label 0 = the causes of clean pages, which are natural engine differences but **unlabeled** (positive-unlabeled), so precision is never reported from it: precision comes from the [labelled real-site corpus](Benchmarks#labelling-real-site-causes), whose labels are never training data. `dataset` does not read them, and `TestDatasetIgnoresRealSiteLabels` checks it. Planted pages are never trained on.
4. **Training** ([`tools/train.py`](https://github.com/GerMP21/Omnisnap/blob/main/tools/train.py)): LightGBM binary objective, 300 rounds, 15 leaves, `scale_pos_weight` = negatives / positives, GroupKFold by **site**, deterministic. It exports `gbdt.txt`, `gbdt.json`, `gbdt-meta.json` and the parity fixture [`testdata/model/parity.json`](https://github.com/GerMP21/Omnisnap/blob/main/testdata/model/parity.json).
5. **Fingerprints** (`omnisnap-lab fingerprints`): the novelty table, [`fingerprints.json`](https://github.com/GerMP21/Omnisnap/blob/main/assets/model/fingerprints.json), 300 fingerprints over 457 pages.

The sites behind the model and the novelty table are listed in [`training-sites.txt`](https://github.com/GerMP21/Omnisnap/blob/main/assets/model/training-sites.txt): the 500 domains of the training crawl, one per line. It is kept current with the shipped model (a retraining updates it in the same change), and no benchmark may use a listed site or another site of its brand: a recall measured there would measure the training data.

## Why the model only ranks

The model shipped since 2026-12-03 (backlog B31) was trained on 1,273 positives and 4,643 negatives from 320 sites: fresh Firefox mutants of the crawl's clean pages, labelled with the corrected exporter, with findings from the `v0.3.0-rc.2` triage ([`gbdt-meta.json`](https://github.com/GerMP21/Omnisnap/blob/main/assets/model/gbdt-meta.json)). On the same rows, cross-validated by site, it was compared with the model it replaced (trained 2026-11-19 on 4,693 positives, 4,461 of them from mutants the old exporter labelled uniformly; `SPEC-ground-truth.md` Decisions, 2026-11-30 and 2026-12-03):

| Tier | ROC AUC | Natural causes reported at the rules' recall (68.0%) | Per clean page | Per clean page at 90% recall | Planted at the rules' recall / at 90% |
|---|---|---|---|---|---|
| rules | | 922/4643 = 19.9% | 2.02 | | **24/24** |
| model of 2026-11-19 | 0.870 | 534/4643 = 11.5% | 1.17 | 4.11 | 15/24 / 22/24 |
| model of 2026-12-03 (shipped) | 0.966 | 130/4643 = 2.8% | 0.28 | 0.78 | 21/24 / 23/24 |

These use one global threshold per model; the 2026-11-19 model's own gate re-measured it per slice of pages ([`docs/status-2026-11-19.md`](https://github.com/GerMP21/Omnisnap/blob/main/docs/status-2026-11-19.md)), where it was no quieter than the rules (1.05× overall, 1.36× on the pages the corpus covers). The 2026-11-19 model saw these clean pages in training, so its row flatters it.

The gate that would let the model set the tier (success criterion 5) asks for fewer natural causes at the rules' recall **and** planted recall ≥ 90% there. The new model passes the first by far and misses the second: 21/24 (it misses `04-missing`, `22-ellipsis`, `28-table-layout`). Its positives are layout mutations of real pages, while some planted bugs are semantic (an element missing, an order changed). So the score ranks findings and the rules keep the tier; the switch is the `tier_tau` key, which the shipped metadata does not carry ([Triage](Triage)). An earlier headline number in the first model's favour came from one global threshold and a novelty feature with two meanings (a class never seen scored as "occurs on no other page"; absent now means absent).

The crawl's biggest result was a rule instead: 72% of the Report causes on real sites were appearance causes on media elements, and demoting that class took the rules from 13.4 to 3.8 Report causes per clean page. They were first read as line-box metrics around inline images; a second look on 2026-12-02 (backlog B28) found them to be mostly lazy-image placeholders, rotating content and overlays, and the rule now keeps a media element drawn as the same shape in another colour in Report ([Triage](Triage)).

## Tests

- The planted-engines templates: [`engines_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/groundtruth/engines_test.go) (a valid template and its four pages; a template without a source link, without expected ids, with an expected id its body lacks, without a planted rule, with an unknown category or key, each rejected by name; the split) and, with the `browsers` tag, [`engines_browsers_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/groundtruth/engines_browsers_test.go): in each installed family the user-agent script sets that family's class, so the planted rule applies on that family's page only.
- [`TestPlantedGates`](https://github.com/GerMP21/Omnisnap/blob/main/test/e2e/planted_test.go); [`TestGoldenPlantedCoversTheSuite`](https://github.com/GerMP21/Omnisnap/blob/main/internal/groundtruth/golden_test.go); [`planted_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/groundtruth/planted_test.go) (the expectations match the pages, strict fields, the server).
- With the `browsers` tag, `TestMutateStrictAndLatePages` ([`mutate_browsers_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/groundtruth/mutate_browsers_test.go)): bugs injected under a strict Content Security Policy and in a page whose content arrives late, in every engine family.
- [`mutate_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/groundtruth/mutate_test.go), [`label_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/groundtruth/label_test.go), [`labels_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/groundtruth/labels_test.go), [`dataset_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/groundtruth/dataset_test.go), [`sites_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/groundtruth/sites_test.go), [`session_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/groundtruth/session_test.go), [`crawl_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/groundtruth/crawl_test.go).
- The lab's browser relaunch ([`cmd/omnisnap-lab/capture_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/cmd/omnisnap-lab/capture_test.go)): `TestSlotRelaunchesABrowserThatRefusesASession` (the hung browser is closed and the session comes from a new one), `TestSlotMarkedDeadIsRelaunchedFirst`, `TestSlotStaysDeadWhenTheRelaunchDoesNotHelp` (the page fails, the next page gets another browser; a browser that does not start leaves the slot dead).
- The mutant labels: `TestPositiveCausesInOneShadowTree`, `TestPositiveCausesExcludesTheSameElement` and `TestCleanSetUnmatchedNode` (the clean-diff exclusion by element, [`label_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/groundtruth/label_test.go)); `TestWriteLabelsIneffective` (`"causes": []` when diffed, no key when not); `TestDatasetIneffectiveMutantFromWriter` and `TestDatasetMutantWithOldLabels` (such a mutant is counted and gives no rows, [`dataset_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/groundtruth/dataset_test.go)).
- Model and feature parity in [`internal/triage`](https://github.com/GerMP21/Omnisnap/tree/main/internal/triage) ([Triage](Triage), tests).

## Where the code differs from the spec

Nothing found: the commands, the crawl list's source and the shipped frequency table match `SPEC-ground-truth.md`.

## Spec

[`specs/SPEC-ground-truth.md`](https://github.com/GerMP21/Omnisnap/blob/main/specs/SPEC-ground-truth.md) (the mutant policy, once its own delta spec, is in §2 and Decisions).

## Source files

- [`cmd/omnisnap-lab/main.go`](https://github.com/GerMP21/Omnisnap/blob/main/cmd/omnisnap-lab/main.go): the lab binary's commands
- [`cmd/omnisnap-lab/capture.go`](https://github.com/GerMP21/Omnisnap/blob/main/cmd/omnisnap-lab/capture.go): the lab's capturer, shared by the crawl and `bench run`, and `engineSlot`, a browser relaunched when it crashes or hangs
- [`cmd/omnisnap-lab/diff.go`](https://github.com/GerMP21/Omnisnap/blob/main/cmd/omnisnap-lab/diff.go): re-diffing bundles, with the lab's comparison in [`internal/bench/bundle.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/bundle.go) (a lab bundle has no `host.json`, so the thirds' families come from their ids, `discovery.FamilyOf`)
- [`cmd/omnisnap-lab/planted.go`](https://github.com/GerMP21/Omnisnap/blob/main/cmd/omnisnap-lab/planted.go): `planted gen`, the planted-engines pages and set
- [`internal/groundtruth/engines.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/groundtruth/engines.go): planted-engines templates, the user-agent script, the split, the pages and their handler
- [`testdata/planted-engines`](https://github.com/GerMP21/Omnisnap/tree/main/testdata/planted-engines): the templates and the generated pages
- [`cmd/omnisnap-lab/fingerprints.go`](https://github.com/GerMP21/Omnisnap/blob/main/cmd/omnisnap-lab/fingerprints.go): building the novelty table
- [`cmd/omnisnap-lab/mutate.go`](https://github.com/GerMP21/Omnisnap/blob/main/cmd/omnisnap-lab/mutate.go): mutation testing
- [`cmd/omnisnap-lab/webkit_linux.go`](https://github.com/GerMP21/Omnisnap/blob/main/cmd/omnisnap-lab/webkit_linux.go): the lab's WebKit on Linux
- [`cmd/omnisnap-lab/webkit_darwin.go`](https://github.com/GerMP21/Omnisnap/blob/main/cmd/omnisnap-lab/webkit_darwin.go): the lab's WebKit on macOS
- [`cmd/omnisnap-lab/webkit_other.go`](https://github.com/GerMP21/Omnisnap/blob/main/cmd/omnisnap-lab/webkit_other.go): the lab's WebKit elsewhere
- [`internal/groundtruth/planted.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/groundtruth/planted.go): the planted suite
- [`internal/groundtruth/server.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/groundtruth/server.go): the planted server
- [`internal/groundtruth/mutate.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/groundtruth/mutate.go): mutant scheduling
- [`internal/groundtruth/inject/embed.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/groundtruth/inject/embed.go): mutate.js, lab only
- [`internal/groundtruth/label.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/groundtruth/label.go): labelling mutants' causes
- [`internal/groundtruth/labels.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/groundtruth/labels.go): the labels file
- [`internal/groundtruth/crawl.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/groundtruth/crawl.go): the crawl
- [`internal/groundtruth/sites.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/groundtruth/sites.go): the site list and filter
- [`assets/model/training-sites.txt`](https://github.com/GerMP21/Omnisnap/blob/main/assets/model/training-sites.txt): the training crawl's domains, which benchmarks exclude
- [`internal/groundtruth/session.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/groundtruth/session.go): benchmark sessions, their record and resume
- [`cmd/omnisnap-lab/session.go`](https://github.com/GerMP21/Omnisnap/blob/main/cmd/omnisnap-lab/session.go): the `session` command
- [`internal/groundtruth/tranco.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/groundtruth/tranco.go): the Tranco list
- [`internal/groundtruth/probe.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/groundtruth/probe.go): probing sites before a crawl
- [`internal/groundtruth/dataset.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/groundtruth/dataset.go): the training dataset
- [`internal/groundtruth/disk.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/groundtruth/disk.go): the disk guard
- [`internal/groundtruth/disk_unix.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/groundtruth/disk_unix.go): free disk space, on Unix
- [`internal/groundtruth/disk_windows.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/groundtruth/disk_windows.go): free disk space, on Windows
- [`tools/train.py`](https://github.com/GerMP21/Omnisnap/blob/main/tools/train.py): trains the model
- [`tools/requirements.txt`](https://github.com/GerMP21/Omnisnap/blob/main/tools/requirements.txt): the training script's Python dependencies
