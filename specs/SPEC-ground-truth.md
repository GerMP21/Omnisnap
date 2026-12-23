# Spec: ground-truth

Module id: `ground-truth` · Packages: `cmd/omnisnap-lab`, `internal/groundtruth`, `internal/bench`, `tools/` (Python), `testdata/planted/`, `testdata/planted-engines/` · Depends on: `capture`, `triage` · Milestone: M1 · Conventions: [CONVENTIONS.md](CONVENTIONS.md)

## Objective

Give every recall claim and every gate a **known answer, produced without humans**, and keep it as a regression gate:

1. **Planted suite**: pages with known bugs, controls and expected-difference fixtures (the regression suite and the threshold calibration set).
2. **Mutation testing on real pages**: realistic cross-engine bugs injected into real sites in one engine, labeled automatically.
3. **Training and evaluation of the tree model** that `triage` ships.

One figure needs a person's judgement: precision on real sites, where nobody knows the answer beforehand. It comes from labelled real-site causes (§ 4c), which **measure precision only**: they never train the model, tune a threshold, set a tier or decide a gate. Ships nothing to users except the trained model file and the regression gates in CI.

## Behaviour

### 1. Planted suite (`testdata/planted/`, from `spikes/layout-diff/planted/pages.mjs`)

31 pages served from a local server. A blocking script adds `ff` to `<html>` in Firefox; each planted page's `.ff` rule plants exactly one divergence, so every other engine sees a control. Kinds:

- **planted** (24): card width, heading wrap, overflow, missing element, padding, order, font, clip, gap, image, card CTA alignment, grid column, toolbar alignment, list rhythm, equal-height tiles, badge overlap, ellipsis, line-clamp, aspect-ratio, nav wrap, code scroll, hidden notice, table layout, flex min-width. `intent: true` on six.
- **control** (4), **native** (1, genuine form-control differences, findings only on the controls), **kb** (2: K1, K2 fixtures).
- Each page carries its expected answer (`expect` ids, `maxFindings`).

**Planted-engines suite** (`testdata/planted-engines/`, capability `planted-suite`): the same idea in every engine family. Templates in `templates/` carry their answer in a header comment (id `pe-…`, kind, category, the source link where the difference is documented, the difference modelled, expected ids, budget, intent, optional `dir`) and a planted rule against `html.planted`. `omnisnap-lab planted gen` writes, per bug template, a Gecko, a WebKit and a Blink page (the rule rewritten for `html.gk`, `html.wk`, `html.bl`) and a control without it, one page per control or expected-difference template, and `bench/sets/planted-engines/set.json`; regenerating gives the same bytes, and a test keeps the committed files current. Each page's inline blocking script adds one class from the user agent: `gk` for `Firefox/`, `bl` for `Chrome/` or `Chromium/`, `wk` for any other `AppleWebKit/`. At least 40 bug templates, two per category (flex, grid, table, positioning, sizing, overflow, typography, forms, images, transforms, sticky, multi-column, writing modes and right-to-left, design intent, appearance), 30 controls and 10 expected differences. A template is held out when the first byte of SHA-256 of its id is odd; triage may be tuned on the development half only, and reports give each half apart. The suite is measured live by `.github/workflows/bench.yml` (weekly and on demand; Linux with Chrome, Firefox, WebKitGTK; macOS with Chrome, Firefox, Safari), with no golden captures; `omnisnap-lab serve` serves it under `/planted-engines/`. The old 31 pages, their path and their gate are unchanged.

### 2. Mutation testing (`omnisnap-lab mutate`)

Engines: any installed family; on Linux the WPE port (`OMNISNAP_WEBKIT=wpe`, headless, exact viewport) is the cheapest WebKit lane, WebKitGTK under a private Weston display the default.

- **Operators** (`mutate.js`, 19): width shrink, padding, padding-left, margin-top, nudge, hide, invisible, gap, wrap-narrow, font-up, nowrap, align-self, overlap, clip, order, letter-spacing, line-height, border, ellipsis-clip. A seeded random candidate; when its class is shared by ≤ 30 elements, the whole class gets the bug (as a stylesheet bug would).
- Injected **after** the page settled, in the compared engine only; several mutants share one page load (inject, measure, revert). Same probes and screenshot as clean captures, so mutated causes carry the same evidence.
- **The compared engine is the corpus pair's engine.** The crawl's natural corpus is one Blink → Firefox pair per page, so mutants are injected in Firefox and compared against the clean Blink captures. A mutant pair with the other engine on the B side carries a different `side` encoding, and a tree can then tell positives from negatives by the engine alone (measured: `engine_firefox` was the top feature by gain, with 900 of 3112 positive rows at 0). `omnisnap-lab dataset --pair firefox` keeps the mutant rows that match the corpus.
- **Resumable and forgiving:** a page that times out or refuses the mutation is reported and skipped instead of ending the batch, and a page/engine whose mutants are already on disk is skipped without touching the network, so an interrupted crawl of mutations resumes with the same command.
- **Every scheduled mutant is recorded**: each mutant is applied once and the operator is fixed by the seed (`ops[seed % 19]`), so the same page and seed always inject the same bug and a dataset can be regenerated from a capture set. A mutant that moves nothing is still captured and kept, with no fallback operator and no error: its `labels.json` has `effective: false`, `changed: 0`, empty `positives` and `positiveUids`, and no `attempts`. The dataset gives it no rows and counts it (`mutants` minus `effective`, § 4). A mutant the lab diffed always carries `causes` in its `labels.json`, sorted and empty when nothing is positive (an ineffective mutant, or an effective one whose diff marks nothing); a mutant the lab could not diff (no baseline capture, or the diff failed) has no `causes` key and no `findings.json`. The exporter counts every mutant that has `labels.json` next to its `findings.json` and exports only the causes it lists; a missing `causes` key there reads as an empty list, because only the lab's diff writes a mutant's `findings.json` and it writes `labels.json` right after, so bundles labelled before the empty list was written export the same way. A mutant without `labels.json` keeps the uniform `--label` and is not counted. `MutantLabel` (the API) exposes the clean tree's positive uids as `PositiveUIDs`. `--require-effective` (lab) or `MutateOptions.RequireEffective` (API) turns the rotation back on: the next operator is tried until the label sees a change, `attempts` records how many, and a mutant that no operator moves is an error. It is documented as training-only, because it biases the set toward bugs the labeler can see. The policy and what it replaced are in Decisions (2026-11-18).
- Only pages where the engines rendered the same state (node counts within 20%, baseline ≥ 50 elements) are mutated.
- **Labels:** a same-engine diff (clean vs mutated) shows what the bug changed. A cross-engine cause is **positive** when it sits on a changed element in the target's neighbourhood (target, 3 levels up and down, siblings and their children) and was not already a cause in the clean diff. A `children-moved` or `children-differ` cause names a container for what happened to its children, so it is positive when a direct child of its element is one of those changed elements, even when the container kept its own box (`count-container-causes-as-found`, backlog B48). "Already a cause" means the same kinds, on the same side, on the same element of the clean capture: a side-B cause maps to the clean tree through the same-engine match, a side-A cause keeps its baseline node (the same capture in both diffs), and a side-B element with no clean match cannot have been in the clean diff. Kinds plus selector are compared only for a cause without `nodeId`, so two elements of one shadow tree, which share their host's selector, stay apart. The positive join is by node identity too: `findings.json` causes carry `side` (`A` baseline, `B` compared engine) and `nodeId` (the uid in that side's capture), and a side-A cause crosses through the baseline-vs-clean match. A side-B cause maps to the clean tree through the same-engine match (`MatchTrees(clean, mutant).RevPair[nodeId]`), a side-A cause through the cross-engine match the spike uses (`MatchTrees(baselineClean, cleanMutatedEngine).PairOf[nodeId]`). `side` and `nodeId` are findings-only: they are not in `schema.Cause` or `summary.json`, so the published surfaces do not carry them. Selector matching remains only as the fallback for bundles written before those fields existed. Each mutant's `labels.json` records the positives twice: selectors for people and `positiveUids` (sorted) in the clean capture, the exact form the dataset joins on. The uids refer to the on-disk clean run of the same engine, the file the dataset loads too. `labels.json` always carries `op`, `target`, `scope`, `effective`, `changed`, `positives` and `positiveUids`, and `attempts` only when retries happened; two runs of the same label write identical bytes.
- **Benchmark mutants** (`benchmark-mutation-recall`): `omnisnap-lab session` captures each site of `bench/sets/mutation/sites.json` clean in Chrome, Firefox and WebKitGTK and mutates it in Firefox and WebKitGTK (`--per-engine 12`, the same operators, seeds and `mutate.js`) in one session, before the next site; a site whose engines' node counts differ by more than 20%, or that cannot be captured, is left out with the reason in its `session.json`, and an interrupted site is started again whole. The list is run twice. `omnisnap-lab bench mutation-set` writes the set from run 1: one `bug` case per effective mutant, scored by the scoring build from its captures against the answer key its `labels.json` fixed at capture (the positive elements and `effective`; the stored `causes` are not read); one `clean` case per site, whose Report causes are counted per page, unlabelled; the ineffective mutants counted per operator and engine. Benchmark mutants are never used for training.

### 3. Crawl list (`omnisnap-lab sites`)

`omnisnap-lab sites` (`internal/groundtruth/sites.go`) builds it from the Tranco top list: exclude infrastructure, adult content (multilingual terms in domain, title and page text) and gambling; one site per brand; homepage 200 HTML ≥ 5 KB with a title; no bot challenge or sign-in redirect. Versioned output with the rejection reasons.

`assets/model/training-sites.txt` lists the domain of every site the training crawl touched (500, from `crawl/crawl-sites.json`, generated 2026-12-16): the shipped model's mutants and the novelty table both came from those sites. `sites --exclude <file>` seeds the brand rule with a file of domains, so a listed domain, or another domain of a listed brand, is rejected with the reason `training`; benchmark site lists are built with it (`benchmark-mutation-recall`).

### 3b. Diffing lab bundles (`omnisnap-lab diff`)

The crawler writes captures, not findings: `omnisnap-lab diff` runs the same
pipeline as the CLI over every page in a bundle (baseline = a Blink engine,
or `--baseline`), reads the screenshots and probes from disk, and writes
`findings.json` with `side`/`nodeId` on every cause. `mutate` does the same for
each mutant against the clean baseline, so a mutant's findings and its
`labels.json` (`causes`, `positiveUids`) describe the same elements.

### 4. Dataset, training, evaluation

- **Dataset** (`omnisnap-lab dataset`): one row per cause with the 82 features of `triage`. Label 1 = mutation positives; label 0 = causes of clean pages (natural engine differences: unlabeled, mostly expected, so positive-unlabeled). Planted pages are never trained on. Like the spike: a page whose engines rendered different states is skipped, a mutant contributes only the positive causes from its `labels.json`, and the metadata carries `cleanPairs`, `pos`, `neg`, `mutants`, `effective`, `skippedDiverged`.
- **The novelty column is recomputed at export** from the shipped frequency table. The table only exists after a crawl, so a `findings.json` written before it stores a zero in `novelty_other_pages`; the exporter fills the column from the same table and the same fingerprint that inference uses, which keeps the training row and the served row identical whatever order the pipeline ran in.
- **Training** (`tools/train.py`, Python + LightGBM): binary objective, 300 rounds, 15 leaves, `scale_pos_weight` = negatives / positives; GroupKFold by **site** (no site in both train and test).
- **Metrics** (precision on this table depends on how many bugs were injected, so it is not reported): recall on injected bugs (Wilson 95%), false alarms on natural causes (share reported, Report causes per clean page), compared with the rules tier **at equal recall**; planted recall and control reports for the model tier. The threshold is matched **per slice of pages**, not once globally: a single global threshold makes the comparison look better than it is (the model tier's headline number came from a threshold that was too low for the pages the corpus covers). `--scores` writes the out-of-fold score of every row and `--holdout` names the pages whose classes the corpus table never saw, so the two are measured apart.
- **Exports:** `gbdt.json` (evaluated by `internal/triage`), `gbdt.txt` (provenance, not loaded), `gbdt-meta.json` (features, τ, metrics), `fingerprints.json`; `parity.csv` for the serving parity test and `testdata/model/parity.json`, the 30-row fixture the Go evaluator is checked against (it must be regenerated with the model, or the parity test grades a stale model). Rows with a negative label are dropped and counted, not read as negatives: planted rows are a held-out check.
- **Deterministic:** the same dataset produces byte-identical `gbdt.txt`, `gbdt.json`, `gbdt-meta.json` and parity fixture (fixed seeds, `deterministic=True`); verified 2026-11-19 on 7755 rows.
- **The frequency table** (`omnisnap-lab fingerprints --bundles <crawl-out>`) counts, per cause class, the occurrences and the pages that show it, and ships as `assets/model/fingerprints.json`. It ships with 300 fingerprints over the 457 pages of the crawl (`SPEC-triage.md`); an empty table would mean novelty is absent, never that every cause is unsurprising.

### 4b. Benchmarks (`omnisnap-lab bench`, `internal/bench`)

The published accuracy, stability and speed numbers come from benchmark sets, not from the gates (capability `benchmark-harness`):

- **Sets:** a directory under `bench/sets/` with one manifest, `set.json`: every case with its page, kind (`bug`, `control`, `expected-difference`), provenance and, for a bug, engine family, expected elements, category and budget. An incomplete manifest is rejected before any browser starts. `bench planted-set` generates `bench/sets/planted` from `testdata/planted/expectations.json`; a test keeps it current.
- **Metrics:** recall in the Report tier and in Report or Info (a bug in the baseline's family counts only when every pair finds it), by pair, category, source, the bug's family and half of the set, with Wilson 95% intervals; false alarms per page (Report causes on controls and expected differences, beyond a bug's budget, in a pair a bug does not live in, and, on labelled sets, labelled not a bug); the gate's budget breaks; intent; precision only on sets with per-cause labels.
- **Runs:** `bench run` captures every case `--runs` times (2 by default) with the crawl's capturer and scores the captures; `bench score` scores bundles already on disk. A case is stable when its Report causes, matched by element across runs, are the same in every run; the report gives the first run and the worst run.
- **Report:** `report.json` (`bench/report.schema.json`, `bench-report/1`) and `report.md`, with the version, commit and modified-tree flag, the engines, the machine, the command, the manifest hashes, and median and p95 capture and diff-and-triage times. Two scorings of the same bundles differ only in the date and the times. A mutation set's report also gives the detection agreement between runs, and is written in a compact form; `bench render` writes a report again from its `report.json` without scoring. A published report is committed under `bench/results/<date>-<version>-<set>/`, one directory per set, and the README cites it.
- **Reusing captures** (`reuse-benchmark-captures`): every capture records the lab build that made it (`session.json` `capture`, or `bundles/capture.json`), and a report whose bundles another build captured lists those builds (`capture`, with "stamped" for builds recorded afterwards by `bench stamp` from the binary). `bench reuse-check` allows a later build to score kept bundles only when every capture build was clean and is an ancestor of `HEAD`, the diff since touches nothing in `bench/capture-paths.txt`, and the engine versions are unchanged; a test keeps the list covering the capture packages. Scoring always re-runs Omnisnap on the captures, mutants included.
- **Parity:** `TestPlantedBenchParity` checks that the scorer agrees with `TestPlantedGates` case by case on the golden captures.

### 4c. Labelled real-site precision (`omnisnap-lab label`, `internal/bench`)

How many of the Report causes on real pages are real bugs (capability `real-site-precision`):

- **Corpus:** `bench/sets/real-sites`, the clean pages of the mutation benchmark's held-out sites, none in `assets/model/training-sites.txt`. Sites are split into a development and a held-out half by a hash of the domain. Triage work may look only at the development half's labels, and the headline is the held-out half's precision.
- **Sample:** per engine pair, 240 Report causes from the held-out half, 60 from the development half and 100 Info causes from the held-out half, drawn by the hash of a recorded seed and each cause's page, pair, element and kinds. A group with fewer causes is labelled whole. Pairs and halves are sampled at different rates, so they are reported apart and never added into one precision.
- **Labels:** `bug`, `acceptable`, `capture` or `unclear`, defined in `bench/labelling/GUIDE.md`. Precision is `bug` over `bug` + `acceptable` + `capture`; `unclear` is counted apart.
- **Process:** `label export` writes a packet per sampled cause (the difference and two crops, never the tier, the score or another label). A multimodal model labels the packets outside the lab, following `bench/labelling/prompt.md`, and `label import` checks and merges its lines. In `label review`, a page on 127.0.0.1, the owner first labels a blind sample (10% of the causes, at least 60) and then confirms or changes every label. The owner's label is final, and a set with a sampled cause without one has no precision.
- **Trust:** the report gives Cohen's kappa between the model and the owner on the blind sample, over the four categories and over `bug` against the rest, and the share of labels the owner changed after seeing them, which is not an agreement figure.
- **Rescoring:** a cause on the same page, pair and element with the same kinds keeps its labels when a later build scores the same captures; the others in the sample are labelled again. The report counts both.
- `labels.json` is committed with the set and with each report. Crops and captures never are.

### 5. Operating limits (lessons from round 6)

No browser disk caches; one capture process by default (`--shards` to parallelize when memory allows: two processes of three engines exhausted an 8 GB WSL VM); resumable (`--resume`), unreachable pages marked and skipped; data directory configurable; on WSL, the Linux disk lives in a virtual disk on C: that never shrinks: warn when the host drive has < 20 GB free and stop below 5 GB.

## Commands

```
go test -tags e2e ./test/e2e/... -run Planted            # planted gates (CI, every PR touching capture/layout-diff/triage)
go run ./cmd/omnisnap-lab sites --n 500 --out crawl-sites.json
go run ./cmd/omnisnap-lab sites --n 300 --exclude assets/model/training-sites.txt --out bench/sets/mutation/sites.json   # benchmark sites, none from training
go run ./cmd/omnisnap-lab session --out ~/omnisnap-data/mutation/run-1 --limit 150   # then run-2: clean captures and mutants per site
go run ./cmd/omnisnap-lab bench mutation-set --bundles ~/omnisnap-data/mutation/run-1
go run ./cmd/omnisnap-lab bench score --set bench/sets/mutation --bundles ~/omnisnap-data/mutation --out <dir> --workers 4   # every mutant is diffed again: hours
go run ./cmd/omnisnap-lab crawl --list crawl-sites.json --out ~/omnisnap-data/bundles --limit 120
go run ./cmd/omnisnap-lab diff --bundles ~/omnisnap-data/bundles          # findings.json for clean pages
go run ./cmd/omnisnap-lab mutate --bundles ~/omnisnap-data/bundles [--require-effective]
go run ./cmd/omnisnap-lab dataset --bundles ~/omnisnap-data/bundles --group crawl --label 0 --out ~/omnisnap-data/dataset.csv
go run ./cmd/omnisnap-lab bench run --set bench/sets/planted --runs 2 --out <dir>   # benchmark report
go run ./cmd/omnisnap-lab bench score --set bench/sets/planted --bundles testdata/golden/planted --out <dir>
go run ./cmd/omnisnap-lab planted gen                                    # planted-engines pages and bench/sets/planted-engines
go run ./cmd/omnisnap-lab bench run --set bench/sets/planted-engines --runs 2 --out <dir>
go run ./cmd/omnisnap-lab bench render --report <dir>   # report.md again, no scoring
go run ./cmd/omnisnap-lab bench real-sites-set --bundles ~/omnisnap-data/mutation/run-1   # the labelled set's manifest
go run ./cmd/omnisnap-lab label export --bundles ~/omnisnap-data/mutation/run-1 --out <packets> --workers 4
go run ./cmd/omnisnap-lab label import --labels <model labels.jsonl>
go run ./cmd/omnisnap-lab label review --packets <packets> --blind   # then without --blind
go run ./cmd/omnisnap-lab bench check --report <dir>/report.json [--min-recall <rate>] [--max-false-alarms <per page>]
go run ./cmd/omnisnap-lab bench reuse-check --bundles ~/omnisnap-data/mutation   # may this build score the kept captures again?
go run ./cmd/omnisnap-lab bench stamp --bundles ~/omnisnap-data/mutation/run-2 --binary <lab binary that captured it>
python tools/train.py --data ~/omnisnap-data --models assets/model
go test ./internal/triage/... -run ModelParity
```

## Project structure

`cmd/omnisnap-lab/` with its commands `version`, `serve`, `sites`, `crawl`, `session`, `fingerprints`, `mutate`, `diff`, `dataset`, `planted`, `bench` and `label`; `internal/bench/` (sets, scoring, stability, labels, the report) with `bench/` holding the sets, the labelling guide and prompt, the report schema and the published results; `internal/groundtruth/{crawl.go, dataset.go, disk.go, disk_unix.go, disk_windows.go, engines.go, label.go, labels.go, mutate.go, planted.go, probe.go, server.go, session.go, sites.go, tranco.go}`; the planted gates are `TestPlantedGates` in `test/e2e/planted_test.go`, and `TestPlantedBenchParity` in `test/e2e/bench_parity_test.go`; `internal/groundtruth/inject/mutate.js` (lab only: `go:embed` reaches only its own package directory, and a test keeps it out of `cmd/omnisnap`); `testdata/planted/`; `testdata/planted-engines/{templates,pages}/` with `bench/sets/planted-engines/set.json` generated from it; `.github/workflows/bench.yml`; `assets/model/training-sites.txt`; `tools/{train.py, requirements.txt}`.

## Code style

Per conventions; Python follows PEP 8 with type hints, one script per step, no notebooks in the repo.

## Testing strategy

- **Gates** (CI, e2e): the success criteria below, on Chrome + Firefox + WebKitGTK.
- **Labeling unit tests:** synthetic clean/mutated tree pairs: changed set, neighbourhood, pre-existing causes excluded by element (two elements of one shadow tree stay apart; the same element on either side is excluded; a cause without `nodeId` falls back to kinds plus selector), class-wide targets, hidden targets (the parent's vanished child). `labels.json` written through `WriteLabels` carries `"causes": []` for a diffed mutant with no positive and no key for one never diffed, and the exporter counts such a mutant with no rows, also for an old `labels.json` with no `causes` key.
- **Mutation smoke** (`go test -tags browsers ./internal/groundtruth/... -run Mutate`, both policies): by default, 4 mutants per page and engine are recorded with no retries and no error, even when an operator moves nothing; with `RequireEffective: true`, 16 mutants on two pages and two engines, all effective, ≥ 80% with a labeled positive (round 6: 14 of 16).
- **Label join unit test:** a side-A cause and a side-B cause map to the clean tree by node id, and a hidden target still yields exactly one positive.
- **Determinism:** two runs of `omnisnap-lab mutate` on the same bundle set choose the same operator for every seed; `schema/summary.schema.json` stays unchanged and `go test ./internal/schema/` passes with the findings fixtures.
- **Training reproducibility:** fixed seeds; the same dataset gives the same model bytes.

## Boundaries

- **Always:** split by site; keep planted pages out of training; report recall with Wilson intervals; record dataset and model versions together; keep `mutate.js` byte-identical (pinned by `internal/groundtruth/inject/SHA256SUMS`; changing an injected script needs approval); keep `assets/model/training-sites.txt` current with the shipped model, updated in the change that ships a retrained model.
- **Ask first:** changing operators, the labeling neighbourhood, gate thresholds, or shipping a retrained model; adding `side`/`nodeId` to any shared schema; changing the dataset's label rule for ineffective mutants.
- **Never:** train on, tune on or set tiers from labelled real-site causes (they measure precision only); look at the held-out half's labels for triage work; commit a crop or a capture of a third-party page; ship `mutate.js` in the user binary; crawl sites the filters reject; silently substitute an operator in the default mode; drop an ineffective mutant without a counter; benchmark on a site listed in `assets/model/training-sites.txt`, or on another site of its brand.

## Success criteria (CI gates)

1. Planted recall in the Report tier ≥ 90% (round 5: 24/24); every planted page within its Report budget.
2. 0 Report causes on control pages and planted pages in non-Firefox engines; KB fixtures 0 Report / 0 unexplained.
3. Intent: ≥ 5/6 planted intent bugs; 0 violations on controls.
4. Model parity ≤ 1e-9; feature parity exact.
5. Before the model may set the tier: at the rules' recall, the model reports fewer natural causes (cross-validated by site, ≥ 100 sites, ≥ 300 positives), and keeps planted recall ≥ 90% with 0 control reports.

## Decisions

- **Labelled real-site causes measure precision** (owner, 2026-12-15; sample of about 600 Report causes, 2026-12-22). A multimodal model labels, and the owner checks every label. This spec used to rule out human labels altogether, because PRD 1.4.0 withdrew the layout-diff spike's as unreliable: one person labelled, with no written guide and no measure of agreement, and the same labels tuned the rules they scored. None of that applies here: there is a guide, agreement is measured on a blind sample, and the labels may not train or tune anything.

- **Mutant policy and mutant labels** (2026-11-18, implemented the same day; it was the delta spec `SPEC-ground-truth-mutant-policy.md`, now folded into § 2 and the sections above). The 2026-11-18 review of Tasks 70–71 settled two questions: what the lab does with a mutant that moves nothing, and how a finding in `findings.json` is joined to a mutant's positive label. The first implementation made the dataset depend on a retry rule, which silently changes which bug a seed produces, and on selector strings, which drift when a hidden or reordered sibling changes `:nth-of-type`. Determinism is the point of the new rule: the same page and seed produce the same operator on every run.
  - Before it, `omnisnap-lab mutate` applied one mutant, extracted, reverted and, when the label found no change in the target's neighbourhood, rotated to the next operator and retried, up to the 19 operators; `meta.mutation.attempts` recorded the rotations and a mutant that never moved anything was written as an error. On the planted suite this replaced 3 of 16 mutants. `MutantLabel.Positives` were the clean tree's selectors and `PositiveCauses` joined a cause to a positive by comparing `schema.Cause.Selector` and `Instances` with them; `findings.json` causes carried no element identity.
  - Chosen: record every mutant with the seed's operator (option B, the default), keep the rotation (option A) behind `--require-effective` as training-only, and join labels by node identity (option B).
  - Superseded: the delta also had an ineffective mutant contribute label-0 rows for the causes the diff reports on it, counted in the dataset metadata as `mutantsIneffective`, because dropping by effectiveness is the same circularity the retry rule had, one step later. The exporter (`internal/groundtruth/dataset.go`) is meant to give it no rows and count it through `mutants` minus `effective`; there is no `mutantsIneffective` field. Until 2026-11-30 it did that only for a `labels.json` with a `causes` key, which the lab omitted when it was empty (fixed, see the entry below). The delta also had the lab log when it falls back to the selector join; nothing logs that today.
  - Left out of that change: re-capturing the existing mutant bundles under the new default; training and the model decision (Task 76); extending `nodeId` to `summary.json` or the viewer.
- **Mutant labels: the clean-diff exclusion by element, and empty `causes`** (2026-11-30, OpenSpec change `fix-lab-labels`, backlog B15 and B20, for `v0.3.0-rc.1`).
  - B15: the exclusion keyed a cause by kinds plus selector (`CauseKey`). Since shadow-tree elements are named by their outermost host, a clean cause anywhere in a component dropped the mutation's cause of the same kinds elsewhere in it. Chosen: compare the element (kinds, side, node uid in the clean capture), with the selector only for causes without `nodeId`. Rejected: a selector path through the shadow root (the selector is a shipped string `document.querySelector` must resolve), and `nodeId` inside `CauseKey` (side-B uids only compare after the clean-vs-mutant match).
  - B20: `WriteLabels` never wrote an empty `causes` (`omitempty` on a nil slice), and the exporter read a missing key as "not labelled", so every mutant with no positive cause was left out of the counts and all its causes were exported with the uniform `--label 1`. Chosen: write `"causes": []` whenever the lab diffed the mutant, and have the exporter treat `labels.json` next to a mutant's `findings.json` as labelled, so the bundles on disk export correctly without a re-label pass. Rejected: reading only `effective: false` as "no rows" (an effective mutant whose diff marks nothing would still be labelled uniformly), and a command that rewrites old `labels.json` files.
  - Measured on the 500 site directories of `crawl/crawl-out` (the bundles the 2026-11-19 model's `mut.csv` came from; the before export reproduces it row for row), `--group mut --label 1 --pair firefox`: before `mutants` 109, `effective` 109, `pos` 4693; after `mutants` 199, `effective` 164, `pos` 232. 73 mutants lost all their rows and no other mutant's rows changed. 113 of the 267 labelled mutants had no `causes` key (68 effective, 45 ineffective). The labels on disk still carry the old selector exclusion; B15's fix applies to mutants labelled from now on. Retraining is the owner's call ("Ask first").
- **The model retrained on the corrected labels ships** (2026-12-03, OpenSpec change `retrain-model-on-fixed-labels`, backlog B31, for `v0.3.0-rc.2`; the owner: "The new model is better, switch it").
  - Data: fresh Firefox mutants over a copy of the crawl's 457 clean pages, labelled with `fix-lab-labels`' exporter, findings regenerated with the rc.2 triage (B28, B34). 1,273 positives from 847 mutants (criterion 5's 300 is met), 4,643 natural causes, 320 base sites; 673 mutants skipped because their sites changed since the November baselines.
  - Measured on the same rows, folds by base site (the new model out of fold, the 2026-11-19 model as shipped, which saw these clean pages in training), one global threshold each: ROC AUC 0.966 against 0.870; at the rules' recall (68.0%) 130 natural causes reported (0.28 per clean page) against 534 (1.17) and the rules' 922 (2.02); at 90% recall 0.78 per clean page against 4.11. Planted: 21/24 at the rules' recall and 23/24 at 90%, against 15/24 and 22/24; no control reports.
  - Chosen: replace `gbdt.json`, `gbdt.txt`, `gbdt-meta.json` and the parity fixture; keep `fingerprints.json` (the dataset's novelty column came from it). Not chosen: setting `tier_tau`, since criterion 5's planted condition fails at the rules' recall (21/24 < 90%); the model still only ranks causes within a tier.

## Open questions

- ~~Align § 2's mutate command block with the implemented flags, or keep both forms?~~ Answered: the Commands block shows the implemented form (`mutate --bundles … [--require-effective]`); the older `--per-engine 3 --resume --data` form is gone (`--per-engine` still exists, default 4). Asked 2026-11-18.
- ~~Should `labels.json` also carry the *cause ids*, not only element uids?~~ Answered in code: since `omnisnap-lab` diffs mutants (§ 3b), `labels.json` carries `causes`, the finding ids the mutant marks positive (an empty list when none is), when the lab could diff the mutant (`internal/groundtruth/labels.go`). Asked 2026-11-18, when a cause id (`slugBase|kinds|selector`) only existed after a diff of the mutant and nothing produced one; the uids answered the identity need until then. B7's row in `tasks/backlog.md` is marked answered too.
- ~~Round 6 results are pending~~ Answered 2026-11-19: the gate (§ success criterion 5) was run on the 457-site crawl and the model does not set the tier (`SPEC-triage.md` §3); it ranks causes.
- ~~Planted pages fire in Firefox only; add WebKit-only planted variants so the suite tests both pairs symmetrically?~~ Answered 2026-12-15 (change `expand-planted-suite`): not as variants of the old pages, which stay as they are, but as the planted-engines suite (§ 1), where every bug template is planted in Gecko, WebKit and Blink in turn.
- Keep training tooling in Python, or port the trainer to Go once the model choice is settled? Proposed: Python (LightGBM is the reference implementation).
