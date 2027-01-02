# Testing and CI

How Omnisnap is tested, what each test level needs, and what every workflow in [`.github/workflows`](https://github.com/GerMP21/Omnisnap/tree/main/.github/workflows) does.

## Test levels

| Level | Run with | Needs | What it covers |
|---|---|---|---|
| Unit | `go test ./...` | nothing | every package, on fixtures: fake sessions, recorded driver transcripts, golden captures, schema examples, a fake Firefox for install |
| Golden parity | part of `go test ./...` | nothing | the Go port reproduces the spike's results on [`testdata/golden/planted`](https://github.com/GerMP21/Omnisnap/tree/main/testdata/golden/planted): alignment ([`layoutdiff`](https://github.com/GerMP21/Omnisnap/blob/main/internal/layoutdiff/golden_test.go)), triage ([`triage`](https://github.com/GerMP21/Omnisnap/blob/main/internal/triage/golden_test.go)), ink, model and feature parity |
| Ground-truth gates | `go test -tags e2e ./test/e2e/... -run Planted` | nothing (golden captures) | [`TestPlantedGates`](https://github.com/GerMP21/Omnisnap/blob/main/test/e2e/planted_test.go): planted recall, control pages, KB fixtures, budgets ([Ground truth and the model](Ground-Truth-and-the-Model)). [`TestPlantedBenchParity`](https://github.com/GerMP21/Omnisnap/blob/main/test/e2e/bench_parity_test.go) checks that the benchmark scorer agrees with it case by case ([Benchmarks](Benchmarks)). The same `-run` also captures with the runner's Chrome and Firefox: the planted audit and appearance pages, and [`TestPlantedSelectors`](https://github.com/GerMP21/Omnisnap/blob/main/test/e2e/selector_test.go), which pastes every cause's selector into the live baseline page and checks it selects the element with the cause's box ([Layout diff](Layout-Diff), "Selectors") |
| Wiki | `go test ./test/internals/` (part of `go test ./...`) | nothing | the pages in `docs/internals/` against the repository ([below](#the-wikis-own-check)) |
| Browsers | `go test -tags browsers ./internal/...` | installed browsers | discovery on the real machine, launch and cleanup cycles, driver conformance, viewport, the viewer in Chrome, branded warming, the planted-engines user-agent classes |
| End to end | `go test -tags e2e ./test/e2e/...` | browsers | geometry parity of live captures, the audit and appearance planted pages, a page that opens dialogs and one with rules for touch screens through the whole product ([`TestPlantedProductPages`](https://github.com/GerMP21/Omnisnap/blob/main/test/e2e/product_test.go)); with Chrome, Firefox and WebKitGTK installed, [`TestProgressStreamWithinTheCap`](https://github.com/GerMP21/Omnisnap/blob/main/test/e2e/progress_test.go) checks that a job within `--max-browsers` emits the progress stream recorded before the cap ([`testdata/progress`](https://github.com/GerMP21/Omnisnap/tree/main/testdata/progress)) |
| Network | `go test -tags network ./internal/install/...` | the internet | installing Mozilla's real Firefox ESR |

Build tags: `browsers` (needs installed browsers), `e2e` (end to end), `network` (downloads), plus the OS tags for per-platform code.

Tests read 13 environment switches:

- `CI`: set on GitHub's runners. A missing browser or tool then fails a test instead of skipping it: the out-of-memory test ([`oom_browsers_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/process/oom_browsers_test.go)), the Windows kill test ([`terminate_windows_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/process/terminate_windows_test.go)) and the install fixture's tools ([`fixture_tool_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/fixture_tool_test.go)).
- `OMNISNAP_EXPECT_BROWSERS` ([`expect_browsers_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/expect_browsers_test.go)) and `OMNISNAP_EXPECT_ENGINES` ([`conformance_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/conformance_test.go)): CI lists what the runner image has, so a missing browser fails instead of skipping.
- `OMNISNAP_COST=1`: the two cost tests, lane timing and disk use ([`cost_browsers_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/capture/cost_browsers_test.go)).
- `OMNISNAP_GOLDEN_WEBKIT=1`: the geometry gate also compares WebKitGTK, on a machine with the goldens' WebKit stack ([`geometry_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/test/e2e/geometry_test.go)).
- `OMNISNAP_WEBKIT_CONFORMANCE=0` ([`conformance_webkit_linux_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/conformance_webkit_linux_test.go)) and `OMNISNAP_WEBKIT_VIEWPORT=0` ([`viewport_browsers_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/capture/viewport_browsers_test.go)): skip WebKitGTK in conformance or in the viewport test even with Weston installed.
- Browser paths for the harnesses, when a browser is not where the test looks: `OMNISNAP_CHROME` ([`browser_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/cdp/browser_test.go)), `OMNISNAP_FIREFOX` ([`browser_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/bidi/browser_test.go), [`gecko_browsers_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/process/gecko_browsers_test.go)), `OMNISNAP_WEBKIT_DRIVER` and `OMNISNAP_WEBKIT_BROWSER` (WebKitGTK conformance, [`webkit_browsers_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/process/webkit_browsers_test.go), and the geometry test), `OMNISNAP_SAFARIDRIVER` ([`conformance_webkit_darwin_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/drivers/conformance_webkit_darwin_test.go)).
- `WEBKIT_HEADLESS`: the WebKitGTK launch test logs that its windows are visible (no Weston) unless it is `0`, which asked for them ([`webkit_browsers_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/process/webkit_browsers_test.go)).

The product reads these, and tests or CI set them:

- `OMNISNAP_NO_SANDBOX=1`: restricted hosts such as CI; Blink gets `--no-sandbox --disable-dev-shm-usage`, and WebKitGTK and WPE get `WEBKIT_DISABLE_SANDBOX_THIS_IS_DANGEROUS=1` ([`blink.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/process/blink.go), [`webkit.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/process/webkit.go)).
- `OMNISNAP_WEBKIT=wpe|gtk`: which WebKit port discovery picks ([`discovery.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/discovery.go)).
- `OMNISNAP_WPE_DRIVER` and `OMNISNAP_WPE_BROWSER`: where WPE's driver and MiniBrowser are ([`linux.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/linux.go), [`wpe.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/process/wpe.go)).
- `WEBKIT_HEADLESS=0`: show WebKitGTK windows instead of using the private Weston display ([`webkit.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/process/webkit.go)).
- `OMNISNAP_BINARY`: the binary the npm and PyPI wrappers run, checked before the platform package's own; the **packages** job sets it ([Wrappers](Wrappers)).

Lint: [`.golangci.yml`](https://github.com/GerMP21/Omnisnap/blob/main/.golangci.yml). The in-page scripts are pinned by `SHA256SUMS` and checked by [`inject_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/assets/inject/inject_test.go).

## Workflows

| Workflow | Trigger | Jobs and what they check |
|---|---|---|
| [`ci.yml`](https://github.com/GerMP21/Omnisnap/blob/main/.github/workflows/ci.yml) | push to `main`, every pull request | **test** (Linux, Windows, macOS): build, `omnisnap version`, `go test ./...`, on Windows the file-lock and network-share tests again by name (`-run 'Finalize|UNCPaths' -v`, which Wine cannot reproduce), on Linux the planted fixtures match the spike (`export-planted.mjs --check`) and the website build tests (`python3 -m unittest discover tools/site`), lint. **planted-gates**: the e2e gates. **conformance**: on all three OSes, discovery with the runner's browsers and driver conformance. On Linux, the viewer in Chrome and the out-of-memory score on real browsers (it fails under CI when a browser is missing; Firefox logs its priority writes, uploaded as `oom-moz-log-<attempt>` on failure: backlog B30). On Windows, process cleanup with Job Objects and `TerminateProcess`, the install fixture and each extractor alone (verbose), and branded blocking (Edge headed as shipped and under the neutral launch, kept as the `branded-blocked` artifact). On macOS, enabling Safari first. **packages** (three OSes): the npm and PyPI wrappers' tests, then the packages as published in a fresh project and venv, `run()` on the planted suite, and the planted gates on its summary. |
| [`walkthrough.yml`](https://github.com/GerMP21/Omnisnap/blob/main/.github/workflows/walkthrough.yml) | push to `main`, pull requests, manual | the README walkthrough on every OS |
| [`e2e-action.yml`](https://github.com/GerMP21/Omnisnap/blob/main/.github/workflows/e2e-action.yml) | manual (optional `tag`), and called by every release run (`release.yml`, job `e2e-action`) | the composite action, built and checked out at the tag (or the ref the run started from), on the planted suite on three OSes; Windows injects a failure; the merged comment must name the planted finding; a capture its browser left unpainted fails it (B17). Artifacts `selftest-action-<os>` and `selftest-action-merged`, so they never mix with the website demo's in a release run ([GitHub Action](GitHub-Action)) |
| [`e2e-report.yml`](https://github.com/GerMP21/Omnisnap/blob/main/.github/workflows/e2e-report.yml) | manual (optional `tag`), pull requests touching `report.yml` or `action/`, and called by every release run (`release.yml`, job `e2e-report`, after the release's assets are up) | calls `report.yml` the way a consumer does, then asserts on the result. The binary is the given tag's (a release without `SHA256SUMS` fails in `pick`), otherwise the newest release with `SHA256SUMS`. It passes `artifact-prefix: selftest-report`, so its artifacts are `selftest-report-*`; a capture its browser left unpainted fails it (B17), and so does an OS (Linux, Windows or macOS) with no `ok` or `diverged` result for `03-overflow`, the one page every host compares (B8), or one that compares `bot-wall.html` instead of rejecting it as a bot wall |
| [`install.yml`](https://github.com/GerMP21/Omnisnap/blob/main/.github/workflows/install.yml) | weekly (Mondays 04:17 UTC), manual, and pull requests that touch `internal/install/`, `internal/discovery/` or the workflow | the network install test on Linux and Windows: Mozilla's real ESR installed, discovered, launched and removed, with its unpacked size logged ([Install](Install)) |
| [`bench.yml`](https://github.com/GerMP21/Omnisnap/blob/main/.github/workflows/bench.yml) | weekly (Mondays 06:17 UTC), manual (optional `min_recall` and `max_false_alarms`) | the planted-engines benchmark, live: on Linux with Chrome, Firefox and WebKitGTK, on macOS with Chrome, Firefox and Safari, two runs each; uploads `report.json` and `report.md` as `bench-<os>`, then fails when a set threshold is not met (none set yet; [Benchmarks](Benchmarks#the-scheduled-run)) |
| [`safari-smoke.yml`](https://github.com/GerMP21/Omnisnap/blob/main/.github/workflows/safari-smoke.yml) | manual only | does Safari run unattended on a hosted macOS runner (hosted macOS is billed at about 10×) |
| [`release.yml`](https://github.com/GerMP21/Omnisnap/blob/main/.github/workflows/release.yml) | a pushed `v*` tag, manual | the unit tests, the five binaries (refused if the packages were not bumped), the GitHub release, a check that the assets download, the Action and `report.yml` self-tests ([`e2e-action.yml`](https://github.com/GerMP21/Omnisnap/blob/main/.github/workflows/e2e-action.yml), [`e2e-report.yml`](https://github.com/GerMP21/Omnisnap/blob/main/.github/workflows/e2e-report.yml)) with the tag (the Action's builds from the tag and starts at once; `report.yml`'s waits for the assets), then npm and PyPI by trusted publishing (job `packages`, which waits for both self-tests) and the website deploy, which does not wait (for a candidate, only while no stable release is published; [Release process](Release-Process)) |
| [`deploy.yml`](https://github.com/GerMP21/Omnisnap/blob/main/.github/workflows/deploy.yml) | called by `release.yml` after the assets are verified; manual (optional `tag`, else the newest stable release, or the newest candidate while there is none) | captures the demo through `report.yml`, builds [the website](Website) from the tag and deploys the Worker to `omnisnap.org` |
| [`wiki.yml`](https://github.com/GerMP21/Omnisnap/blob/main/.github/workflows/wiki.yml) | push to `main` touching `docs/internals/`, `scripts/publish-wiki.sh` or itself; manual | publishes this wiki ([below](#the-wikis-own-check)) |
| [`contributions.yml`](https://github.com/GerMP21/Omnisnap/blob/main/.github/workflows/contributions.yml) | every pull request (`pull_request_target`), and comments on one that sign the CLA or ask for a `recheck` | the DCO and CLA checks, which set the `Omnisnap DCO` and `Omnisnap CLA` statuses ([Contribution checks](Contribution-Checks)) |
| [`report.yml`](https://github.com/GerMP21/Omnisnap/blob/main/.github/workflows/report.yml) | `workflow_call` | the reusable workflow consumers call; not a test |
| [`report-comment.yml`](https://github.com/GerMP21/Omnisnap/blob/main/.github/workflows/report-comment.yml) | `workflow_call` | the fork-safe comment; not a test |

## The wiki's own check

This wiki's pages are in [`docs/internals/`](https://github.com/GerMP21/Omnisnap/tree/main/docs/internals). [`test/internals/internals_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/test/internals/internals_test.go) checks them on every `go test ./...`, so CI's test job runs it on all three OSes:

| Test | Fails when |
|---|---|
| `TestEveryPageListsItsSourceFiles` | a page other than Home, Glossary, `_Sidebar` and `_Footer` has no final `## Source files` section, or the section lists something other than repository links |
| `TestEveryRepositoryLinkExistsOnMain` | a code link names a path that does not exist, points at a ref other than `main`, carries a line anchor (`#L…`), or uses `blob/` for a directory or `tree/` for a file |
| `TestEverySourceFileIsNamed` | a non-test Go file under `cmd/`, `internal/`, `tools/` or `assets/` is named in no page's "Source files", or a top-level item of `.github/workflows/`, `action/`, `packages/`, `schema/`, `scripts/`, `test/` or `tools/` has nothing under it named |
| `TestWikiLinksResolve` | a link between pages, or to a heading on one, does not resolve (GitHub's anchor rule, with `-1`, `-2` on repeated headings) |
| `TestSidebarLinksEveryPage` | a page is missing from `_Sidebar.md` |
| `TestReadmeMatchesTheCitedReport` ([`readme_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/test/internals/readme_test.go)) | the README's "Measured results" cites no report under `bench/results/`, or a row that names a report metric in a code span shows another value than the cited `report.json` that measures its set ([Benchmarks](Benchmarks#publishing-numbers)) |

Each test lists every offending page and item at once. Links inside code (fenced or inline) are not checked. The test cannot tell whether a page still says what the code does; the rule in [`CONTRIBUTING.md`](https://github.com/GerMP21/Omnisnap/blob/main/CONTRIBUTING.md) covers that.

Publishing: [`wiki.yml`](https://github.com/GerMP21/Omnisnap/blob/main/.github/workflows/wiki.yml) runs on every push to `main` that changes the pages, the script or itself, and by hand. It clones `Omnisnap.wiki.git` with the workflow's token (`contents: write`), runs [`scripts/publish-wiki.sh`](https://github.com/GerMP21/Omnisnap/blob/main/scripts/publish-wiki.sh), and pushes. The script removes every file in the clone, copies `docs/internals/*.md` in, and commits "Publish docs/internals from <sha>" only when something changed, so the wiki holds exactly the pages of that commit. A newer run cancels an older one. If the clone fails, the wiki has no first page yet: create one in the Wiki tab, then run the workflow again.

## Fixtures

| Directory | Holds |
|---|---|
| [`testdata/golden`](https://github.com/GerMP21/Omnisnap/tree/main/testdata/golden) | the spike's captures and findings for the planted suite ([README](https://github.com/GerMP21/Omnisnap/blob/main/testdata/golden/README.md): Chrome 155, Firefox 153.6 ESR, WebKitGTK 2.50.4, Linux, 1280×800). Real-site goldens are local only. |
| [`testdata/planted`](https://github.com/GerMP21/Omnisnap/tree/main/testdata/planted) | the planted pages and `expectations.json` |
| [`testdata/planted-engines`](https://github.com/GerMP21/Omnisnap/tree/main/testdata/planted-engines) | the planted-engines templates and the pages generated from them ([Ground truth and the model](Ground-Truth-and-the-Model#the-planted-engines-suite)) |
| [`testdata/drivers/transcripts`](https://github.com/GerMP21/Omnisnap/tree/main/testdata/drivers/transcripts) | recorded CDP, BiDi and Classic sessions |
| [`testdata/discovery`](https://github.com/GerMP21/Omnisnap/tree/main/testdata/discovery) | `reg query` dumps and `Info.plist` files |
| [`testdata/schema`](https://github.com/GerMP21/Omnisnap/tree/main/testdata/schema) | valid and invalid examples per schema, in `<name>/{valid,invalid}/`; any of them, or a real bundle file, can be checked by hand with `go run ./internal/schema/cmd/validate <file>` ([Data contracts](Data-Contracts#validating-a-file-by-hand)) |
| [`testdata/install`](https://github.com/GerMP21/Omnisnap/tree/main/testdata/install) | a fake Firefox, signed sums, the test key |
| [`testdata/model/parity.json`](https://github.com/GerMP21/Omnisnap/blob/main/testdata/model/parity.json) | 30 rows scored by LightGBM, for the Go evaluator |
| [`testdata/progress`](https://github.com/GerMP21/Omnisnap/tree/main/testdata/progress) | `three-engines-planted.ndjson`, the `--json` progress stream recorded before the browser cap, read by [`TestProgressStreamWithinTheCap`](https://github.com/GerMP21/Omnisnap/blob/main/test/e2e/progress_test.go) |
| [`testdata/viewer`](https://github.com/GerMP21/Omnisnap/tree/main/testdata/viewer) | summaries for the viewer, single and merged |
| [`testdata/branded/trackers.html`](https://github.com/GerMP21/Omnisnap/blob/main/testdata/branded/trackers.html) | a page with tracker requests, for the branded checks |

## Source files

- [`.github/workflows/ci.yml`](https://github.com/GerMP21/Omnisnap/blob/main/.github/workflows/ci.yml): tests, gates, conformance, packages
- [`.github/workflows/walkthrough.yml`](https://github.com/GerMP21/Omnisnap/blob/main/.github/workflows/walkthrough.yml): the README walkthrough
- [`.github/workflows/install.yml`](https://github.com/GerMP21/Omnisnap/blob/main/.github/workflows/install.yml): the network install test (weekly, manual, and on pull requests that touch the installer or discovery)
- [`.github/workflows/safari-smoke.yml`](https://github.com/GerMP21/Omnisnap/blob/main/.github/workflows/safari-smoke.yml): the Safari smoke test
- [`.github/workflows/deploy.yml`](https://github.com/GerMP21/Omnisnap/blob/main/.github/workflows/deploy.yml): deploys omnisnap.org
- [`.github/workflows/wiki.yml`](https://github.com/GerMP21/Omnisnap/blob/main/.github/workflows/wiki.yml): publishes this wiki
- [`scripts/publish-wiki.sh`](https://github.com/GerMP21/Omnisnap/blob/main/scripts/publish-wiki.sh): mirrors this wiki into the GitHub Wiki
- [`test/internals/internals_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/test/internals/internals_test.go): the checks on this wiki
- [`test/e2e`](https://github.com/GerMP21/Omnisnap/tree/main/test/e2e): the end-to-end and ground-truth gates
- [`test/wrappers`](https://github.com/GerMP21/Omnisnap/tree/main/test/wrappers): the wrappers' planted runs
- [`tools/smoke/safari/main.go`](https://github.com/GerMP21/Omnisnap/blob/main/tools/smoke/safari/main.go): the Safari smoke command
- [`tools/site/build.py`](https://github.com/GerMP21/Omnisnap/blob/main/tools/site/build.py): builds omnisnap.org
- [`tools/README.md`](https://github.com/GerMP21/Omnisnap/blob/main/tools/README.md): what each tool is for
- [`internal/testutil/sha256sums.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/testutil/sha256sums.go): reading SHA256SUMS in tests
- [`.golangci.yml`](https://github.com/GerMP21/Omnisnap/blob/main/.golangci.yml): the lint configuration
