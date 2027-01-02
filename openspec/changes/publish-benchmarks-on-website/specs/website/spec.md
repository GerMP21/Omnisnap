# Spec Delta

## ADDED Requirements

### Requirement: Benchmarks page
The site SHALL serve at `/benchmarks/` a page that explains Omnisnap's measured accuracy. It SHALL start with a summary table with one row per benchmark set: what it measures, its headline figure with its 95% interval, and the release it was measured with.

#### Scenario: A visitor opens the benchmarks page
- **WHEN** a browser requests `https://omnisnap.org/benchmarks/`
- **THEN** the response is an HTML page with status 200 that has a summary table with one row per benchmark set, and a section for each set
- **AND** every set's section links to that set's `report.md` on `github.com/GerMP21/Omnisnap` at the deployed release's tag

#### Scenario: Charts work without JavaScript
- **GIVEN** JavaScript is turned off in the browser
- **WHEN** a visitor opens `/benchmarks/`
- **THEN** every chart and every table is shown

#### Scenario: The page is reachable
- **WHEN** a visitor opens any generated page
- **THEN** its nav links to `/benchmarks/`

### Requirement: Each benchmark set is explained and shown in full
For each benchmark set, the benchmarks page SHALL say how the cases are made, how their answers are known and what the set does not measure. It SHALL show every figure and every breakdown in the set's report, each proportion with its 95% interval and each chart with the table it is drawn from. It SHALL name the release, the machine and the engine versions the set was measured with, and link to the set's report and manifest at the tag.

#### Scenario: A result shows its interval
- **GIVEN** a shown report gives Report-tier recall 88/138 with a 95% interval of 55.5–71.3%
- **WHEN** the page shows that recall
- **THEN** it shows 88/138 and the interval, not the rate alone

#### Scenario: Everything in the report is shown
- **GIVEN** a shown report has a breakdown by category, by engine pair and by half
- **WHEN** the page shows that set
- **THEN** each of those breakdowns is on the page with every one of its rows

#### Scenario: Weak results are shown
- **GIVEN** a shown report's breakdown has a category with Report-tier recall 0/9
- **WHEN** the page shows that set's breakdown
- **THEN** the 0/9 row is shown like every other row

#### Scenario: Limits are stated
- **WHEN** a visitor reads the section of a synthetic set such as `planted-engines`
- **THEN** it says that the set measures bugs of known shape and not precision on real sites

### Requirement: The benchmarks page has a precision section
The benchmarks page SHALL show precision on real sites in its own section: held-out Report-tier precision per engine pair, the false-alarm categories, the real bugs found in the Info sample, the agreement between the labelling model and the owner, and the labelling model's id and prompt hash.

#### Scenario: Precision is measured
- **GIVEN** a usable report measures precision on real sites
- **WHEN** a visitor reads the precision section
- **THEN** it shows held-out precision per engine pair with its interval, the category counts, the blind-sample kappa and the labelling model's id

### Requirement: Benchmark numbers come only from reports measured with a release
Every measured figure on `/benchmarks/` and in the landing page's summary SHALL be read, when the site is built, from a report committed under `bench/results/` at the deployed release's tag. A report SHALL be used only if the version it was measured with is a release tag (`vX.Y.Z`, optionally followed by `-alpha.N`, `-beta.N` or `-rc.N`); a report measured with a development build (for example `v0.3.0-10-g0c7ba42`) SHALL be skipped. For each set, the newest usable report SHALL be shown.

#### Scenario: A report measured with the deployed release
- **GIVEN** the site is deployed for `v0.4.0` and the tag holds a clean `planted` report measured with `v0.4.0`
- **WHEN** the site is built
- **THEN** every `planted` figure on the site comes from that report, and the page names `v0.4.0` as the release it was measured with

#### Scenario: A development-build report is skipped
- **GIVEN** the tag holds a `planted` report measured with `v0.3.0-10-g0c7ba42` and another measured with `v0.4.0`
- **WHEN** the site is built
- **THEN** the `planted` figures come from the `v0.4.0` report
- **AND** nothing from the `v0.3.0-10-g0c7ba42` report appears on the site

#### Scenario: Figures match the report
- **WHEN** the site's tests build the page from fixture reports
- **THEN** every figure on the built page equals the matching value in its fixture report

### Requirement: A result scored from kept captures names the build that captured them
When a usable report names capture builds other than the release that scored it, the benchmarks page SHALL name each of them by commit beside the release, and SHALL NOT call a development build a release.

#### Scenario: A release scores captures kept from an earlier build
- **GIVEN** the `mutation` report shown was scored with `v0.4.0` from bundles captured by a development build at commit `e202b5f`
- **WHEN** a visitor reads the `mutation` results
- **THEN** the page names `v0.4.0` as the release they were measured with, and says the pages were captured with commit `e202b5f`
- **AND** it does not call `e202b5f` a release

### Requirement: A bad report stops the deploy
A report under `bench/results/` that cannot be read, has a format the build does not know, records that it was measured or captured from a modified tree, or names a release later than the deployed one SHALL stop the site build, with an error naming the file, and so the deploy. The live site SHALL then keep serving the previous deployment.

#### Scenario: A report from a modified tree stops the deploy
- **GIVEN** a committed `report.json` measured with `v0.4.0` records that the tree was modified
- **WHEN** a deploy runs
- **THEN** the build fails with an error naming that file
- **AND** `https://omnisnap.org/` keeps serving the previous deployment

#### Scenario: A report from a later release stops the deploy
- **GIVEN** the site is deployed for `v0.4.0` and the tag holds a report measured with `v0.5.0`
- **WHEN** a deploy runs
- **THEN** the build fails with an error naming that file and both versions

#### Scenario: A capture build from a modified tree stops the deploy
- **GIVEN** a committed `report.json` measured with `v0.4.0` names a capture build whose tree was modified
- **WHEN** a deploy runs
- **THEN** the build fails with an error naming that file and the capture commit

#### Scenario: A broken report stops the deploy
- **GIVEN** a committed `report.json` is not valid JSON
- **WHEN** a deploy runs
- **THEN** the build fails with an error naming that file
- **AND** `https://omnisnap.org/` keeps serving the previous deployment

### Requirement: Unmeasured results are shown as not measured
A benchmark set or metric that the page describes SHALL be shown as "not measured yet" with the reason when it has no usable report, or when its report says it was not measured. It SHALL NOT be shown as a number or left off the page.

#### Scenario: Precision has no report yet
- **GIVEN** no usable report measures precision on real sites
- **WHEN** a visitor reads the precision section
- **THEN** it says "not measured yet" and why, and shows no precision figure

#### Scenario: Only development-build reports exist
- **GIVEN** every committed report for set `mutation` was measured with a development build
- **WHEN** the site is built
- **THEN** the `mutation` section says "not measured yet" and why

#### Scenario: A metric the report did not measure
- **GIVEN** a set's report has no control pages, so it gives no false alarms
- **WHEN** the page shows that set
- **THEN** false alarms read "not measured" with the report's reason, not 0

### Requirement: The landing page summarises how Omnisnap is measured
The landing page SHALL show a short block that says in a few sentences how Omnisnap is measured. It SHALL give one headline figure per benchmark set, each naming its set and the release it was measured with, taken from the same reports as `/benchmarks/`, and SHALL link to `/benchmarks/`.

#### Scenario: A visitor reads the summary
- **WHEN** a visitor scrolls the landing page
- **THEN** they see how Omnisnap is measured, the headline figures with the sets and releases they come from, and a link to `/benchmarks/`

#### Scenario: The summary agrees with the page
- **WHEN** the site is built
- **THEN** every figure in the landing block also appears, with the same value, on `/benchmarks/`

### Requirement: The benchmarks page shows no third-party content
The benchmarks page SHALL NOT show screenshots, crops or captures of third-party sites. It SHALL link to the committed lists of real sites rather than reproduce them.

#### Scenario: Real-site results
- **WHEN** a visitor reads the results measured on real sites
- **THEN** they see figures, tables and charts, and a link to the site list, with no picture of a third-party page

## MODIFIED Requirements

### Requirement: Versions on the site match the deployed release
Every Omnisnap version string on the landing page and in the docs pages SHALL name the release the site was deployed with. The one exception is the release a benchmark result was measured with, shown on `/benchmarks/` and in the landing page's summary. It is always a release, never a development build. When it is earlier than the deployed release, the page SHALL name it as an earlier release.

#### Scenario: Install commands name the deployed release
- **GIVEN** the site was deployed for release `v0.1.0-rc.7`
- **WHEN** a visitor reads an install command or an Action snippet on the landing page or in the docs
- **THEN** it names `v0.1.0-rc.7` (or `0.1.0-rc.7` / `0.1.0rc7` for npm and PyPI), not a later unreleased version

#### Scenario: A patch release reuses earlier results
- **GIVEN** the site is deployed for `v0.4.1`, and the newest usable `mutation` report was measured with `v0.4.0`
- **WHEN** a visitor reads the `mutation` results
- **THEN** the page names `v0.4.0` as the release they were measured with, and says it is an earlier release than `v0.4.1`
