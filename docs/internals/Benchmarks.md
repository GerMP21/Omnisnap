# Benchmarks

**Role.** Measures Omnisnap's accuracy, stability and speed on sets of cases with known answers, the same way every time, and writes a versioned report that every published number can be traced to. Package [`internal/bench`](https://github.com/GerMP21/Omnisnap/tree/main/internal/bench), the `bench` command of the lab binary ([`cmd/omnisnap-lab/bench.go`](https://github.com/GerMP21/Omnisnap/blob/main/cmd/omnisnap-lab/bench.go)), and the sets and reports under [`bench/`](https://github.com/GerMP21/Omnisnap/tree/main/bench). Capability `benchmark-harness` (OpenSpec changes `add-benchmark-harness` and `reuse-benchmark-captures`).

Like the rest of the lab it is never released: [`tools/release`](https://github.com/GerMP21/Omnisnap/tree/main/tools/release) builds only `./cmd/omnisnap`.

```
omnisnap-lab bench planted-set [--out bench/sets/planted/set.json]
omnisnap-lab bench mutation-set --bundles <run-1 dir> [--out bench/sets/mutation/set.json]
omnisnap-lab bench score --set <dir> --bundles <dir> --out <dir> [--workers 1]
omnisnap-lab bench render --report <dir>
omnisnap-lab bench run   --set <dir> --out <dir> [--engines chrome,firefox,webkitgtk] [--runs 2] [--workers 1]
omnisnap-lab bench check --report <report.json> [--min-recall <rate>] [--max-false-alarms <per page>]
omnisnap-lab bench reuse-check --bundles <dir> [--paths bench/capture-paths.txt]
omnisnap-lab bench stamp --bundles <run dir> --binary <lab binary> [--sites <file>]
omnisnap-lab bench real-sites-set --bundles <run-1 dir> [--out bench/sets/real-sites/set.json]
omnisnap-lab label export --bundles <run dir> --out <packets dir> [--labels <labels.json>] [--new-round] [--workers 1]
omnisnap-lab label import --labels <model labels.jsonl> [--into <labels.json>]
omnisnap-lab label review --packets <packets dir> [--blind] [--port N]
```

## Sets

A set is a directory under `bench/sets/` with one manifest, `set.json` ([`manifest.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/manifest.go)): the set's name, version and source (`planted`, `mutation`, `labelled` or `reference`), the directory its local pages are served from, and every case.

| Case field | Meaning |
|---|---|
| `id` | unique in the set; also the bundle directory's name |
| `page` | a file in the pages directory, or an `http(s)` URL captured where it lives |
| `kind` | `bug`, `control` (no difference expected), `expected-difference` (a real but acceptable difference: native form controls, the knowledge-base fixtures) or `clean` (a real page with no injected bug, whose Report causes are counted but not judged) |
| `engine` | for a bug, the family it lives in (`blink`, `gecko`, `webkit`) |
| `expect` | for a bug, the expected elements; a cause hits when its selector or one of its instances contains one |
| `category`, `budget` | for a bug: the category recall is broken down by, and the most causes the page may have (not on mutants, which are scored by their label) |
| `split` | optional: `development` or `held-out`, the half of the set the case belongs to; the report then gives each half's recall and false alarms apart |
| `provenance` | where the answer comes from: source, `project` or `external` origin, a reference, and a licence for external pages |

Labelled sets also carry `labels`: one label (`bug`, `unclear`, or another value meaning not a bug) per Report cause, by case, engine and cause id. A manifest is rejected before any browser starts when a field is missing or unknown; the error names the case and the field. The report records the manifest's SHA-256.

The first set, [`bench/sets/planted`](https://github.com/GerMP21/Omnisnap/tree/main/bench/sets/planted), is generated from [`testdata/planted/expectations.json`](https://github.com/GerMP21/Omnisnap/blob/main/testdata/planted/expectations.json) by `bench planted-set` ([`planted.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/planted.go)): 24 bugs (Firefox, `#<id>` elements, the page's `maxFindings` as budget), 4 controls, and 3 expected differences (the two knowledge-base pages and the native forms page). `TestPlantedSetIsCurrent` regenerates it and fails when the committed file differs. [Ground truth and the model](Ground-Truth-and-the-Model#the-planted-suite) describes the pages.

The second, [`bench/sets/planted-engines`](https://github.com/GerMP21/Omnisnap/tree/main/bench/sets/planted-engines), is generated with its pages by `omnisnap-lab planted gen` from the templates in [`testdata/planted-engines`](https://github.com/GerMP21/Omnisnap/tree/main/testdata/planted-engines) ([`planted_engines.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/planted_engines.go); [Ground truth and the model](Ground-Truth-and-the-Model#the-planted-engines-suite) describes the pages). Each bug template gives three bug cases, one per engine family, and a control; with the expected differences and the hand-written controls, 46 templates give 138 bugs, 48 controls and 10 expected differences. Every case carries its template's `split`. `TestPlantedEnginesAreCurrent` regenerates the pages and the set and fails when a committed file differs or a page no template generates is left in the directory; `TestPlantedEnginesCoverage` holds the suite's minimums (40 bug templates, two per category, 30 controls, 10 expected differences).

The third, `bench/sets/mutation`, measures recall on real pages ([`mutation.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/mutation.go), OpenSpec change `benchmark-mutation-recall`). Its sites, [`bench/sets/mutation/sites.json`](https://github.com/GerMP21/Omnisnap/blob/main/bench/sets/mutation/sites.json), come from `omnisnap-lab sites --exclude assets/model/training-sites.txt`, so none shares a domain or a brand with the crawl the model was trained on ([Ground truth and the model](Ground-Truth-and-the-Model#mutation-testing)). `omnisnap-lab session` captures each site clean in Chrome, Firefox and WebKitGTK and mutates it in Firefox and WebKitGTK in the same session, and the whole list is run twice, into `run-1` and `run-2`. The manifest is written after the run by `bench mutation-set`, because a mutant's expected elements are known only once it is labelled: one `bug` case per effective mutant (its operator as category, its label's positive elements as `expect`, its page `<site>/<mutant>`), one `clean` case per site, and a `mutation` block with the site list's hash, generation date and rejections, the training list's and `mutate.js`'s hashes, the sites left out with their reason, the ineffective mutants per operator and engine, and the session dates. A mutant is scored by the scoring build from its captures ([`mutantscore.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/mutantscore.go)): its cross-engine diff against the baseline's clean run, the clean diff once per page and engine, and the causes the labelling rule (`groundtruth.PositiveCauses`) marks positive on the elements its `labels.json` says the mutation changed. It is found in the Report tier when one of those causes is a Report cause, in Report or Info when any exists. The answer key (`positives`, `positiveUids`, `effective`) is the one written at capture, as the manifest is; the `causes` and `findings.json` the session wrote are left for the training dataset and never read by the report, so a later build that scores kept captures reports its own triage. The lab's `mutate` writes those files through the same `MutantScorer`, so capture time and scoring time cannot drift apart. No captures are committed; the sessions stay on the maintainer's disk.

The fourth, `bench/sets/real-sites`, measures precision ([`realsites.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/realsites.go), OpenSpec change `measure-real-site-precision`). `bench real-sites-set` writes its manifest from a mutation run: one `clean` case per finished site, split in halves by a hash of the domain; a training site is refused. Its labels are not in the manifest but in `labels.json` next to it, described below.

## Labelling real-site causes

Nobody knows beforehand which differences on a real page are bugs, so a sample of them is labelled: by a model first, then by the owner, whose label is final. The labels measure precision and nothing else. They never train the model or tune a rule, and triage work may look only at the development half's ([Triage](Triage)).

```mermaid
flowchart LR
  B[captures] -->|label export| P[packets.jsonl and crops]
  B -->|label export| L[labels.json]
  P --> M[a multimodal model, outside the lab]
  M -->|label import| L
  P --> R[label review --blind, then label review]
  R <--> L
  L -->|bench score| S[report.json and report.md]
```

- **The sample** ([`labels.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/labels.go), `drawSample`). Causes are grouped by engine pair, half and tier. Each group is sorted by a hash of the seed and the cause's identity (page, pair, side, node and kinds), and the first ones are taken: 240 held-out and 60 development Report causes and 100 held-out Info causes per pair. The order of the findings does not matter, and a larger size keeps the smaller sample. Two causes with one identity are an error.
- **`label export`** ([`packets.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/packets.go)) compares every page with this build, draws the sample, updates `labels.json` and writes one packet per cause that still needs a label: the difference, the geometry and one crop per engine with the element outlined, cut from the runs that were compared (`runs`, also in `labels.json`). A packet has no tier, score, consequence or label. Its `id` is short and comes from the identity, because a finding id is a whole selector and changes with the scoring code. A crop is at most 3,000 px tall, scaled down above 1,500, and `notes` says what it cannot show.
- **The model** follows [`bench/labelling/prompt.md`](https://github.com/GerMP21/Omnisnap/blob/main/bench/labelling/prompt.md) and [`GUIDE.md`](https://github.com/GerMP21/Omnisnap/blob/main/bench/labelling/GUIDE.md). The lab never calls one. `label import` rejects, by line, an unknown cause or category, a missing reason or model id, a prompt hash (over both files) that is not the current one, and a cause the owner already finished; it merges the rest.
- **`label review`** ([`labelreview.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/labelreview.go)) serves a page on 127.0.0.1. Keys 1 to 4 choose `bug`, `acceptable`, `capture` or `unclear`, Enter accepts the model's label, and every decision is written at once, so it can stop and go on. The order is random with the file's seed, the development half first. `--blind` shows only the blind sample (10% of the causes, at least 60) and never sends the model's label. The normal review refuses to start before the blind sample is finished, unless `--without-blind` gives up the agreement figure.
- **A second look.** The labels of 2026-12-27 were checked once more outside the lab: a model judged every cause from its crops before seeing any label, and the owner decided again on the 131 of 800 where it differed, changing 128. A separate agent did the held-out half, so the triage work never saw it. The 649 labels made on 2027-01-01 were checked the same way, by one separate agent for both halves: 28 differed, and the owner changed all 28. The blind labels were not touched; the share of labels the owner changed no longer says how far the owner and the model agreed.
- **Carrying labels over.** When a later build scores the same captures, `label export --new-round` keeps the labels of every cause whose identity did not change, writes packets only for the others, and keeps, uncounted, the labels of causes that are gone or left the sample. The blind sample is chosen once and carried over too; a changed guide or prompt means a new labelling run.
- **Labels and runs.** A label stays only while the scoring compares the captures its crops came from; otherwise `label export` removes it and asks for the cause again, and `bench score` counts the cause as unlabelled. Labels made before runs were recorded have no `runs`: their crops always came from run a, so they stay only where run a is compared on both sides (OpenSpec change `use-compared-run-evidence`). Of the 800 labels of 2026-12-27, 251 do not stay.
- **The score** ([`precision.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/precision.go)). `bench score` draws the sample again from the causes it finds, so a sampled cause without a final label is named and the report gives no precision. Otherwise `sets[].precision` holds, per pair and half, the category counts, precision with its interval, the sample and population sizes, how many sites the sample covers and the estimated false alarms per page; and, for the set, Cohen's kappa on the blind sample, the share of labels the owner changed, the labels carried over and new, the model ids and the prompt hashes. Pairs and halves are never added together, because they are sampled at different rates. `labels.json` is copied next to the report.

Score one run (`--bundles <run dir>`): the labels are about its captures. The packets hold third-party pages and are never committed.

## Outside sources checked

A set whose answers come from outside the project needs three things: its pages or reports can be obtained, a licence allows the use, and each answer names an engine. These published sources were checked on 2026-12-24 (`add-reference-benchmarks` task 1.1).

| Source | What it holds and where | Licence | Renders today | Answer names | Verdict |
|---|---|---|---|---|---|
| X-PERT (ICSE 2013) | Tool and the reports of 13 of its 14 subject sites, in [`gatech/xpert`](https://github.com/gatech/xpert) (branch `gh-pages`): crawl overviews and screenshots. The project site is gone | MIT, for the software. None stated for the third-party pages shown | No: the reports are pictures, not pages | engine and element, for 2013 browsers | **Not used:** no page to render |
| XFix (ISSTA 2017) | Tool in [`sonalmahajan/xfix`](https://github.com/sonalmahajan/xfix). The 15 subject pages were on Google Drive | None | No: both Drive links checked (subjects, study screenshots) answer 404 | reference and test browser | **Not used:** pages gone, no licence |
| X-Diag (2018) | Known only through XBIDetective's citation (Xu et al.). Neither the paper's text nor any data was found in open sources | – | – | – | **Not used:** nothing to obtain |
| XBIDetective (ICSE 2026) | [Artefact](https://doi.org/10.6084/m9.figshare.30223654): 1,052 Mozilla reports, all about Firefox, with an impact each: 93 visual, 539 not broken, 270 with none | None stated | Live sites only | engine, no element | **Not used:** no licence. Its reports come from the next two sources |
| WebCompat reports | [`webcompat/web-bugs`](https://github.com/webcompat/web-bugs). 100 open, diagnosed layout reports for desktop Firefox | MPL-2.0 on the repository | Live sites, not tried | engine, no element | **Superseded:** few new layout reports since 2024; Mozilla tracks site reports in Bugzilla |
| Mozilla Bugzilla, "Web Compatibility: Site Reports" | 689 open reports confirmed as a Firefox platform bug, each with platforms, impact and the engine bug behind it. 52 are desktop, visual, and caused by a layout, CSS or painting bug (44 engine bugs, 51 sites) | None stated for the report text, so only facts would be kept: bug number, address, engine, impact | 41 of the 52 addresses answered 200 to a plain request; none was opened in a browser | engine, and the engine bug; no element | **Not used:** it could be, by reference and at page level, but the owner decided against it on 2026-12-24 |

So Web Platform Tests are the only outside source planned. What a Bugzilla set could and could not have said:

- It would have measured recall on bugs that Mozilla confirmed on real sites, in Firefox only. No equivalent public list was looked for in WebKit or Chromium.
- The sites are live, so a case expires when its site or Firefox changes. Each case needs its bug still open and the difference seen on the day.
- At most 52 cases give a wide interval (about ±13 points), and some reports need a login or a specific window size.

## Metrics

Scored per case, per engine pair and per run ([`score.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/score.go)), then aggregated per set ([`aggregate.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/aggregate.go)). A pair is *relevant* to a bug when it includes the bug's engine.

- **Recall**: the share of bugs with a Report cause on an expected element in a relevant pair. A bug in the baseline's family (Blink) shows in both pairs and counts as found only when both find it. Recall is also given for Report or Info, and broken down by engine pair, category, source, the family the bug lives in and, when the cases carry a `split`, half of the set, each with its counts and a 95% Wilson interval ([`wilson.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/wilson.go), the same bound `TestPlantedGates` prints).
- **False alarms per page**: Report causes on controls and expected differences; Report causes on a bug beyond its budget, in a relevant pair; Report causes on a bug in a pair it does not live in; on labelled sets, Report causes labelled not a bug. Divided by the cases scored, overall, per pair and, when the cases carry a `split`, per half.
- **Budget breaks**: relevant pairs with more causes, of any tier, than the budget (the gate's rule).
- **Intent**: the share of intent bugs with an intent violation on an expected element.
- **Precision**: only on labelled sets: bug labels over bug plus not-bug labels; `unclear` and unlabelled causes are counted apart. On `real-sites` it is given per pair and half, from a sample (see above). The planted set has none, and its report says "not measured: no labels".
- **Report causes per clean page (unlabelled)**: on `clean` cases, the Report causes per page, overall and per pair. Natural engine differences on real pages are not labelled, so the count is neither false alarms nor precision; a set with no controls reports false alarms as "not measured".
- **Recall by operator and engine**: on the mutation set, each operator's recall per engine family, marked "under quota" below 50 effective mutants; the report also lists the ineffective mutants, which recall leaves out. Reports scored before `count-container-causes-as-found` (December 2026) did not count a bug reported on its container, so their recall is lower, most of all for `order`; compare only reports scored by the same build.

A case without a bundle is listed as missing and left out of every denominator.

## Stability

`bench run` captures every case `--runs` times (2 by default; each run is itself two captures per engine, `a` and `b`, as the CLI takes them). A case is stable when its Report causes are the same in every run ([`stability.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/stability.go)): same kinds and side, on elements the two runs' trees match (`layoutdiff.MatchTrees` on the captures the pipeline paired). An element whose selector changed between runs, because a sibling came or went, is still the same element; a cause without a node falls back to kinds and selector. The report gives the share of stable cases, every unstable case with the causes that appeared or disappeared, and recall and false alarms both for the first run and as the worst value over the runs. With one run, stability is "not measured".

On a mutation set the pages are live sites, captured again for each run, so a page whose content changed counts as unstable whatever Omnisnap did. The report therefore also gives the detection agreement: the share of mutants with the same outcome, found or missed, in every run (`stability.detection`, and `detectionReportOrInfo` counting Info).

## Timing

Capture time is each capture's own `ms`. Diff-and-triage time is measured by the lab around the comparison of one engine pair, reading the screenshots and probes from disk included. The report gives the median and the 95th percentile per engine and over all engines, and records the machine: OS, architecture, CPU model, logical CPUs, memory, and whether it ran on CI.

## Scoring and the gate

`bench score` reads bundles already on disk, `<bundles>/run-N/<case id>/` or one run's `<case id>/` directories, and never launches a browser ([`scorebundles.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/scorebundles.go)). It always runs the pipeline itself and ignores any `findings.json`, which has neither intent violations nor a time; mutants included (see the mutation set above). `--workers <n>` scores `n` sites at once (`ScoreBundlesParallel`): the cases are grouped by site in manifest order, each group gets its own engine map and mutant scorers, outcomes keep the manifest's order and engine maps are merged in group order, so the report is the same for any `n` apart from the times. The default is 1, because parallel workers inflate the published diff-and-triage times; with more, `report.json` records `workers` and `report.md` says so in its timing section. Recomputing every mutant makes a mutation run's scoring long (about 5,200 mutants at roughly 13 seconds each under load), so it is scored with 4 workers on the maintainer's 8-CPU, 15 GB machine. The comparison is the lab's ([`bundle.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/bundle.go)), shared with `omnisnap-lab diff` and `mutate`: a lab bundle has no `host.json`, so engine families come from the ids (`discovery.FamilyOf`).

`bench run` serves the set's local pages on a free loopback port ([`serve.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/serve.go): only the pages the cases name are reachable), captures with the crawl's capturer ([`capture.go`](https://github.com/GerMP21/Omnisnap/blob/main/cmd/omnisnap-lab/capture.go)) into `<out>/bundles/run-N/`, and scores as `bench score` does. Its engines default to Chrome, Firefox and WebKitGTK: Chrome is the baseline every published number is measured against, and left to discovery the first Blink browser found (Brave, on the machine the first report came from) would be.

[`TestPlantedBenchParity`](https://github.com/GerMP21/Omnisnap/blob/main/test/e2e/bench_parity_test.go) (`e2e` tag) holds the two scorers together: on the golden planted captures, `bench score` must agree with `TestPlantedGates`'s own comparison case by case and pair by pair (found, budget break, Report causes where the gate allows none). It also changes one expected element in a copy of the manifest and fails if the parity still holds. The native page is left out, as the gate leaves it out.

## The report

Each run writes `report.json` and `report.md` ([`report.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/report.go), [`markdown.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/markdown.go)). `report.json` follows [`bench/report.schema.json`](https://github.com/GerMP21/Omnisnap/blob/main/bench/report.schema.json) (`bench-report/1`), which the tests validate with [`benchtest`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/benchtest/benchtest.go); the schema lives under `bench/`, not `schema/`, because it is a lab format the website does not publish.

The header records the Omnisnap version (`git describe` of the commit), the commit and whether the tree had uncommitted changes, the command line, the machine, the date, the engines with their versions (from the captures, or the bundle group's `meta.json`), and the runs. A build from a modified tree is flagged in `report.md`'s first lines. When some bundles were captured by another build than the scoring one, `report.json`'s optional `capture` list names each capture build (version, commit, modified tree, whether it was stamped) with the case runs it captured, and `report.md` gives a "Captured with" line under the version ([`capturebuild.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/capturebuild.go)); case runs whose bundles name no build count under an entry with an empty commit. The list is left out when the scoring build captured everything, so reports written before it still validate. Two scorings of the same bundles with the same binary give the same `report.json` apart from `date` and the `timing` sections.

A mutation set has thousands of cases, so [`compact.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/compact.go) shortens its report when it is written: `report.json` leaves out each case's `expect` (the set manifest has it, named by its hash) and keeps an unstable case's first 5 changes with their `total`, after counting them all in `changesByKind`; `report.md` gives counts and points at `report.json` where other sets list missing, unstable and missed cases. `bench render --report <dir>` writes both files again from `report.json`, without bundles and without scoring, so a change to `report.md` does not need hours of scoring. The report still names the build that scored it. It refuses a `report.json` with a field it does not know.

## Publishing numbers

A report the project publishes is committed under `bench/results/<YYYY-MM-DD>-<version>-<set>/`, one directory per set, with its `report.json` and `report.md` and without captures. The README's "Measured results" names the reports it cites, and each row whose value comes from one carries the metric's path in a code span (`sets.<name>` picks the report that measures that set; labelled precision is read as `precision.groups.<half>.<engine>.<tier>`), which a test in [`test/internals`](https://github.com/GerMP21/Omnisnap/tree/main/test/internals) compares with the report.

[The website](Website#benchmarks-page) reads the same files. For each set, `omnisnap.org/benchmarks/` shows the newest report whose version is a release tag, and skips the reports of development builds. So a release's results are measured with the release's own code, before it is published:

1. **Tag `dev` locally.** The owner puts the release's tag on the clean commit, and never pushes it: a pushed `v*` tag publishes a release. The version in a report is `git describe` when the report is *written*, so the tag must exist until the last set is scored.
2. **Measure each set**, with the lab built from that commit. Run `bench reuse-check` on its kept bundles ([Reusing captures](#reusing-captures)) and keep its output with the release's notes.
   - It passes: `bench score` the kept bundles. Labels carry over with them.
   - It fails: capture again (`bench run --set bench/sets/<set> --runs 2 --out <tmp>`, or the two mutation sessions), then score. Only new causes need labels.
3. **Check each `report.json`:** `omnisnap.version` is the tag, `omnisnap.dirty` is `false`, and no `capture` entry is `dirty`.
4. **Commit** each `report.json` and `report.md` under `bench/results/<date>-<version>-<set>/`, with the README's rows and the reports they cite.
5. **Delete the local tag**, and go on with the [release](Release-Process#2-measure-the-release).

A patch release may skip all of this. The site then shows the earlier release's results and names that release.

## Reusing captures

Capturing is the long part of a measurement: a mutation run of 300 sites takes about a day. A later build may score kept bundles again instead of capturing them, when nothing that decides a capture's content changed (OpenSpec change `reuse-benchmark-captures`).

- **The capture build is recorded.** A mutation session writes the lab's build into each site's `session.json` (`capture`), and `bench run` writes it to `<out>/bundles/capture.json`.
- **`bench reuse-check`** ([`reuse.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/reuse.go)) passes only when every site names a capture build, every build was clean and its commit is an ancestor of `HEAD`, `git diff --name-only <commit> HEAD` touches nothing [`bench/capture-paths.txt`](https://github.com/GerMP21/Omnisnap/blob/main/bench/capture-paths.txt) lists, and each engine's version in the captures equals discovery's on this machine. It prints one line per build, with the paths or engines that blocked it, and exits non-zero unless all pass. For a mutation measurement, `--bundles` is the directory holding `run-1` and `run-2`, or one run's directory.
- **The path list** names the capture pipeline and its scripts, the capture format, discovery, processes and drivers, all of `internal/groundtruth` (sessions, mutation, and `LabelMutant`, whose answer key is fixed at capture), the lab's capture, session, mutation and WebKit files, the page server and `bench/sets/`. `TestCapturePathsCoverTheCaptureCode` fails when a module package the capture packages import is covered by no directory entry; an entry starting with `!` leaves a package out, with its reason. When in doubt, a path is listed: reuse saves time, it never decides a figure.
- **`bench stamp`** ([`stamp.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/stamp.go)) records the capture build of sessions written before builds were recorded, read from the lab binary that captured them (`debug/buildinfo`: `vcs.revision`, `vcs.modified`; the version from `git describe`), marked `stamped`. It refuses a binary from a modified tree or without VCS information, a site that already names a build, and a site whose session started before the binary file was written, and then writes nothing. The mtime check catches a binary newer than the sites, not a binary replaced while an older process kept capturing, so a stamp is the maintainer's statement and the report says "stamped".
- **The first mutation measurement.** Run 2 was stamped whole on 2026-12-19 from the lab built from `e202b5f`, kept read-only as `omnisnap-lab-e202b5f`, and passes the check. Run 1's 55 sites redone on 2026-12-19 can be stamped from the same binary; its other 245 sites were captured by a binary overwritten on 2026-12-17, so run 1 as a whole cannot be reused.

## The scheduled run

[`bench.yml`](https://github.com/GerMP21/Omnisnap/blob/main/.github/workflows/bench.yml) runs the planted-engines set weekly and on demand, never on pull requests: on Linux with Chrome, Firefox and WebKitGTK under a private Weston display, and on macOS with Chrome, Firefox and Safari. Each job checks that the pages are current, runs `bench run --runs 2` and uploads `report.json` and `report.md`. There are no golden captures for this set: the 31-page gate stays the gate for the comparison.

GitHub offers a manual run only for a workflow that is on the default branch, so its first run waits until `bench.yml` is on `main`.

Its last step is `bench check` ([`check.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/check.go)), which prints the Report-tier recall of every engine pair and the false alarms per page on the controls and expected differences, and fails when one is past a threshold: `--min-recall` for each pair, `--max-false-alarms` for the controls. An empty threshold is not checked. Both stay empty until the owner picks them from measured reports; the values then go in the workflow's `THRESHOLD_*` lines, so the scheduled runs use them too, and `workflow_dispatch` inputs can override them for one run.

## Tests

- [`internal/bench`](https://github.com/GerMP21/Omnisnap/tree/main/internal/bench): the manifest's rejections, the planted and planted-engines sets being current, the planted-engines coverage, the thresholds, the Wilson bound against the gate's, case scoring (a hit, an Info-only hit, a budget overrun, a Blink bug found in one pair only, a control with a Report cause, labels), stability (a cause that appears; a selector that moves), aggregation (recall and false alarms per half and per family included), the report against its schema (and a report without `machine` rejected), and the page handler.
- [`internal/bench`](https://github.com/GerMP21/Omnisnap/tree/main/internal/bench), reuse: the capture list in a report and `report.md` (and its absence when the scoring build captured everything), every committed report against the schema, a mutant scored from real captures (a golden planted page with one element shrunk) whatever `causes` its `labels.json` stored, a cause looked up in the run that was compared ([`mutantruns_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/mutantruns_test.go), backlog B59), an ineffective answer key, the path list's coverage of the capture code, `bench reuse-check` on a temporary repository (a triage-only diff, a capture change, an updated engine, sites with no build, a modified tree, a commit outside history) and `bench stamp` with binaries built there (clean, modified, without VCS information, a site older than the binary, a site already stamped). `TestRecomputedMutantsMatchTheSession` scores every mutant of a real run when `OMNISNAP_MUTATION_RUN` names it (`OMNISNAP_WORKERS` sites at once, 4 by default), compares with the causes its session stored, and writes the recomputed causes to `OMNISNAP_RECOMPUTE_OUT` when set, so two recomputations can be compared. `TestScoringInParallelGivesTheSameResult` scores four sites with one worker and with four and compares.
- [`compact_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/compact_test.go): a mutation report is compact, gives the detection agreement, and renders again to the same bytes; an unknown field is refused; other sets are not shortened.
- [`labels_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/labels_test.go): the sample's draw, labels carried over, each import rejection and the prompt's own example line, the category counts and the estimated false alarms, no precision with a label missing, Cohen's kappa against hand-computed tables, a label whose crops came from other captures made again, packets without the tier, crops of elements outside the page, and the review (loopback only, written at once, no model label in blind mode).
- [`cmd/omnisnap-lab/label_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/cmd/omnisnap-lab/label_test.go): the training dataset is the same whatever the real-site labels say.
- [`TestPlantedBenchParity`](https://github.com/GerMP21/Omnisnap/blob/main/test/e2e/bench_parity_test.go) and [`TestPlantedGates`](https://github.com/GerMP21/Omnisnap/blob/main/test/e2e/planted_test.go), which now share the gate's comparison (`goldenPair`).

## Source files

- [`cmd/omnisnap-lab/bench.go`](https://github.com/GerMP21/Omnisnap/blob/main/cmd/omnisnap-lab/bench.go): the `bench` command
- [`internal/bench/manifest.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/manifest.go): the set manifest and its checks
- [`internal/bench/planted.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/planted.go): the planted set, from `expectations.json`
- [`internal/bench/wilson.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/wilson.go): the Wilson interval and proportions
- [`internal/bench/score.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/score.go): scoring one case in one run
- [`internal/bench/stability.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/stability.go): Report causes that change between runs
- [`internal/bench/aggregate.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/aggregate.go): metrics per set, worst run, stability and timing
- [`internal/bench/bundle.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/bundle.go): reading lab bundles and the lab's comparison
- [`internal/bench/scorebundles.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/scorebundles.go): scoring every case of a set from bundles on disk
- [`internal/bench/report.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/report.go): the report, the build and the machine
- [`internal/bench/markdown.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/markdown.go): `report.md`
- [`internal/bench/compact.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/compact.go): a mutation report's compact form, the detection agreement, and `bench render`
- [`internal/bench/serve.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/serve.go): serving a set's local pages
- [`internal/bench/benchtest/benchtest.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/benchtest/benchtest.go): validating reports in tests
- [`bench/report.schema.json`](https://github.com/GerMP21/Omnisnap/blob/main/bench/report.schema.json): the report format, `bench-report/1`
- [`internal/bench/planted_engines.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/planted_engines.go): the planted-engines set and every file `planted gen` writes
- [`internal/bench/check.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/check.go): the scheduled run's thresholds
- [`bench/sets/planted/set.json`](https://github.com/GerMP21/Omnisnap/blob/main/bench/sets/planted/set.json): the planted set
- [`bench/sets/planted-engines/set.json`](https://github.com/GerMP21/Omnisnap/blob/main/bench/sets/planted-engines/set.json): the planted-engines set (generated)
- [`internal/bench/mutation.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/mutation.go): the mutation set from a session run, and scoring a mutant against its answer key
- [`internal/bench/mutantscore.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/mutantscore.go): a mutant's diff and positive causes, computed from its captures by this build, for the lab and `bench score`
- [`internal/bench/capturebuild.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/capturebuild.go): `capture.json`, and the report's list of capture builds
- [`internal/bench/reuse.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/reuse.go): the capture path list and `bench reuse-check`
- [`internal/bench/stamp.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/stamp.go): `bench stamp`, the capture build read from a lab binary
- [`bench/capture-paths.txt`](https://github.com/GerMP21/Omnisnap/blob/main/bench/capture-paths.txt): what decides a capture's content
- [`bench/sets/mutation/sites.json`](https://github.com/GerMP21/Omnisnap/blob/main/bench/sets/mutation/sites.json): the mutation set's sites, none from training
- [`bench/sets/mutation/set.json`](https://github.com/GerMP21/Omnisnap/blob/main/bench/sets/mutation/set.json): the mutation set, written from run 1
- [`cmd/omnisnap-lab/label.go`](https://github.com/GerMP21/Omnisnap/blob/main/cmd/omnisnap-lab/label.go): the `label` command
- [`internal/bench/realsites.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/realsites.go): the real-site set from a mutation run
- [`internal/bench/labels.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/labels.go): `labels.json`, the sample, carrying labels over and importing a model's
- [`internal/bench/packets.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/packets.go): the packets and their crops
- [`internal/bench/labelreview.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/labelreview.go) and [`labelreview.html`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/labelreview.html): the owner's review page
- [`internal/bench/precision.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/precision.go): precision from labels, kappa and their part of `report.md`
- [`bench/labelling/GUIDE.md`](https://github.com/GerMP21/Omnisnap/blob/main/bench/labelling/GUIDE.md) and [`prompt.md`](https://github.com/GerMP21/Omnisnap/blob/main/bench/labelling/prompt.md): what a labeller follows
- [`bench/sets/real-sites/set.json`](https://github.com/GerMP21/Omnisnap/blob/main/bench/sets/real-sites/set.json): the labelled set's sites and halves
- [`.github/workflows/bench.yml`](https://github.com/GerMP21/Omnisnap/blob/main/.github/workflows/bench.yml): the scheduled run
- [`bench/results/`](https://github.com/GerMP21/Omnisnap/tree/main/bench/results): the published reports, one directory per set (`<date>-<version>-<set>/`)
