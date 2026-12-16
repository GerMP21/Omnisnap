# Benchmarks

**Role.** Measures Omnisnap's accuracy, stability and speed on sets of cases with known answers, the same way every time, and writes a versioned report that every published number can be traced to. Package [`internal/bench`](https://github.com/GerMP21/Omnisnap/tree/main/internal/bench), the `bench` command of the lab binary ([`cmd/omnisnap-lab/bench.go`](https://github.com/GerMP21/Omnisnap/blob/main/cmd/omnisnap-lab/bench.go)), and the sets and reports under [`bench/`](https://github.com/GerMP21/Omnisnap/tree/main/bench). Capability `benchmark-harness` (OpenSpec change `add-benchmark-harness`).

Like the rest of the lab it is never released: [`tools/release`](https://github.com/GerMP21/Omnisnap/tree/main/tools/release) builds only `./cmd/omnisnap`.

```
omnisnap-lab bench planted-set [--out bench/sets/planted/set.json]
omnisnap-lab bench mutation-set --bundles <run-1 dir> [--out bench/sets/mutation/set.json]
omnisnap-lab bench score --set <dir> --bundles <dir> --out <dir>
omnisnap-lab bench run   --set <dir> --out <dir> [--engines chrome,firefox,webkitgtk] [--runs 2]
omnisnap-lab bench check --report <report.json> [--min-recall <rate>] [--max-false-alarms <per page>]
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

The third, `bench/sets/mutation`, measures recall on real pages ([`mutation.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/mutation.go), OpenSpec change `benchmark-mutation-recall`). Its sites, [`bench/sets/mutation/sites.json`](https://github.com/GerMP21/Omnisnap/blob/main/bench/sets/mutation/sites.json), come from `omnisnap-lab sites --exclude assets/model/training-sites.txt`, so none shares a domain or a brand with the crawl the model was trained on ([Ground truth and the model](Ground-Truth-and-the-Model#mutation-testing)). `omnisnap-lab session` captures each site clean in Chrome, Firefox and WebKitGTK and mutates it in Firefox and WebKitGTK in the same session, and the whole list is run twice, into `run-1` and `run-2`. The manifest is written after the run by `bench mutation-set`, because a mutant's expected elements are known only once it is labelled: one `bug` case per effective mutant (its operator as category, its label's positive elements as `expect`, its page `<site>/<mutant>`), one `clean` case per site, and a `mutation` block with the site list's hash, generation date and rejections, the training list's and `mutate.js`'s hashes, the sites left out with their reason, the ineffective mutants per operator and engine, and the session dates. A mutant is scored from the `labels.json` and `findings.json` its session wrote: found in the Report tier when a cause its label marks positive is a Report cause, in Report or Info when any positive cause exists. No captures are committed; the sessions stay on the maintainer's disk.

## Metrics

Scored per case, per engine pair and per run ([`score.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/score.go)), then aggregated per set ([`aggregate.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/aggregate.go)). A pair is *relevant* to a bug when it includes the bug's engine.

- **Recall**: the share of bugs with a Report cause on an expected element in a relevant pair. A bug in the baseline's family (Blink) shows in both pairs and counts as found only when both find it. Recall is also given for Report or Info, and broken down by engine pair, category, source, the family the bug lives in and, when the cases carry a `split`, half of the set, each with its counts and a 95% Wilson interval ([`wilson.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/wilson.go), the same bound `TestPlantedGates` prints).
- **False alarms per page**: Report causes on controls and expected differences; Report causes on a bug beyond its budget, in a relevant pair; Report causes on a bug in a pair it does not live in; on labelled sets, Report causes labelled not a bug. Divided by the cases scored, overall, per pair and, when the cases carry a `split`, per half.
- **Budget breaks**: relevant pairs with more causes, of any tier, than the budget (the gate's rule).
- **Intent**: the share of intent bugs with an intent violation on an expected element.
- **Precision**: only on labelled sets: bug labels over bug plus not-bug labels; `unclear` and unlabelled causes are counted apart. The planted set has none, and its report says "not measured: no labels".
- **Report causes per clean page (unlabelled)**: on `clean` cases, the Report causes per page, overall and per pair. Natural engine differences on real pages are not labelled, so the count is neither false alarms nor precision; a set with no controls reports false alarms as "not measured".
- **Recall by operator and engine**: on the mutation set, each operator's recall per engine family, marked "under quota" below 50 effective mutants; the report also lists the ineffective mutants, which recall leaves out.

A case without a bundle is listed as missing and left out of every denominator.

## Stability

`bench run` captures every case `--runs` times (2 by default; each run is itself two captures per engine, `a` and `b`, as the CLI takes them). A case is stable when its Report causes are the same in every run ([`stability.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/stability.go)): same kinds and side, on elements the two runs' trees match (`layoutdiff.MatchTrees` on the captures the pipeline paired). An element whose selector changed between runs, because a sibling came or went, is still the same element; a cause without a node falls back to kinds and selector. The report gives the share of stable cases, every unstable case with the causes that appeared or disappeared, and recall and false alarms both for the first run and as the worst value over the runs. With one run, stability is "not measured".

## Timing

Capture time is each capture's own `ms`. Diff-and-triage time is measured by the lab around the comparison of one engine pair, reading the screenshots and probes from disk included. The report gives the median and the 95th percentile per engine and over all engines, and records the machine: OS, architecture, CPU model, logical CPUs, memory, and whether it ran on CI.

## Scoring and the gate

`bench score` reads bundles already on disk, `<bundles>/run-N/<case id>/` or one run's `<case id>/` directories, and never launches a browser ([`scorebundles.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/scorebundles.go)). It always runs the pipeline itself and ignores any `findings.json`, which has neither intent violations nor a time. The comparison is the lab's ([`bundle.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/bundle.go)), shared with `omnisnap-lab diff` and `mutate`: a lab bundle has no `host.json`, so engine families come from the ids (`discovery.FamilyOf`).

`bench run` serves the set's local pages on a free loopback port ([`serve.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/serve.go): only the pages the cases name are reachable), captures with the crawl's capturer ([`capture.go`](https://github.com/GerMP21/Omnisnap/blob/main/cmd/omnisnap-lab/capture.go)) into `<out>/bundles/run-N/`, and scores as `bench score` does. Its engines default to Chrome, Firefox and WebKitGTK: Chrome is the baseline every published number is measured against, and left to discovery the first Blink browser found (Brave, on the machine the first report came from) would be.

[`TestPlantedBenchParity`](https://github.com/GerMP21/Omnisnap/blob/main/test/e2e/bench_parity_test.go) (`e2e` tag) holds the two scorers together: on the golden planted captures, `bench score` must agree with `TestPlantedGates`'s own comparison case by case and pair by pair (found, budget break, Report causes where the gate allows none). It also changes one expected element in a copy of the manifest and fails if the parity still holds. The native page is left out, as the gate leaves it out.

## The report

Each run writes `report.json` and `report.md` ([`report.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/report.go), [`markdown.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/markdown.go)). `report.json` follows [`bench/report.schema.json`](https://github.com/GerMP21/Omnisnap/blob/main/bench/report.schema.json) (`bench-report/1`), which the tests validate with [`benchtest`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/benchtest/benchtest.go); the schema lives under `bench/`, not `schema/`, because it is a lab format the website does not publish.

The header records the Omnisnap version (`git describe` of the commit), the commit and whether the tree had uncommitted changes, the command line, the machine, the date, the engines with their versions (from the captures, or the bundle group's `meta.json`), and the runs. A build from a modified tree is flagged in `report.md`'s first lines. Two scorings of the same bundles with the same binary give the same `report.json` apart from `date` and the `timing` sections.

## Publishing numbers

A report the project publishes is committed under `bench/results/<YYYY-MM-DD>-<version>-<set>/`, one directory per set, with its `report.json` and `report.md` and without captures. The README's "Measured results" names the reports it cites, and each row whose value comes from one carries the metric's path in a code span (`sets.<name>` picks the report that measures that set), which a test in [`test/internals`](https://github.com/GerMP21/Omnisnap/tree/main/test/internals) compares with the report.

To publish: build the lab from a clean tree, run `omnisnap-lab bench run --set bench/sets/<set> --runs 2 --out <tmp>` for each set, copy each run's `report.json` and `report.md` into `bench/results/<date>-<version>-<set>/`, and update the README's rows and the report they cite.

## The scheduled run

[`bench.yml`](https://github.com/GerMP21/Omnisnap/blob/main/.github/workflows/bench.yml) runs the planted-engines set weekly and on demand, never on pull requests: on Linux with Chrome, Firefox and WebKitGTK under a private Weston display, and on macOS with Chrome, Firefox and Safari. Each job checks that the pages are current, runs `bench run --runs 2` and uploads `report.json` and `report.md`. There are no golden captures for this set: the 31-page gate stays the gate for the comparison.

Its last step is `bench check` ([`check.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/check.go)), which prints the Report-tier recall of every engine pair and the false alarms per page on the controls and expected differences, and fails when one is past a threshold: `--min-recall` for each pair, `--max-false-alarms` for the controls. An empty threshold is not checked. Both stay empty until the owner picks them from measured reports; the values then go in the workflow's `THRESHOLD_*` lines, so the scheduled runs use them too, and `workflow_dispatch` inputs can override them for one run.

## Tests

- [`internal/bench`](https://github.com/GerMP21/Omnisnap/tree/main/internal/bench): the manifest's rejections, the planted and planted-engines sets being current, the planted-engines coverage, the thresholds, the Wilson bound against the gate's, case scoring (a hit, an Info-only hit, a budget overrun, a Blink bug found in one pair only, a control with a Report cause, labels), stability (a cause that appears; a selector that moves), aggregation (recall and false alarms per half and per family included), the report against its schema (and a report without `machine` rejected), and the page handler.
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
- [`internal/bench/serve.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/serve.go): serving a set's local pages
- [`internal/bench/benchtest/benchtest.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/benchtest/benchtest.go): validating reports in tests
- [`bench/report.schema.json`](https://github.com/GerMP21/Omnisnap/blob/main/bench/report.schema.json): the report format, `bench-report/1`
- [`internal/bench/planted_engines.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/planted_engines.go): the planted-engines set and every file `planted gen` writes
- [`internal/bench/check.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/check.go): the scheduled run's thresholds
- [`bench/sets/planted/set.json`](https://github.com/GerMP21/Omnisnap/blob/main/bench/sets/planted/set.json): the planted set
- [`bench/sets/planted-engines/set.json`](https://github.com/GerMP21/Omnisnap/blob/main/bench/sets/planted-engines/set.json): the planted-engines set (generated)
- [`internal/bench/mutation.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/bench/mutation.go): the mutation set from a session run, and scoring a mutant by its label
- [`bench/sets/mutation/sites.json`](https://github.com/GerMP21/Omnisnap/blob/main/bench/sets/mutation/sites.json): the mutation set's sites, none from training
- [`.github/workflows/bench.yml`](https://github.com/GerMP21/Omnisnap/blob/main/.github/workflows/bench.yml): the scheduled run
- [`bench/results/`](https://github.com/GerMP21/Omnisnap/tree/main/bench/results): the published reports, one directory per set (`<date>-<version>-<set>/`)
