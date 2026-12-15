# Spec Delta

## Purpose

Synthetic pages with known cross-engine bugs, controls and expected differences, planted in every engine family, so that recall and false alarms can be measured on more than one engine pair and on cases the rules were not tuned to.

## ADDED Requirements

### Requirement: Bugs are planted in every engine family

Every bug template SHALL be generated as three pages: one with the bug planted in Gecko, one in WebKit and one in Blink. A generated page SHALL plant its bug only in its engine family, so every other engine renders the control.

The suite SHALL hold at least 40 bug templates.

#### Scenario: A WebKit-planted page

- **WHEN** the WebKit page of a template is captured in Chrome, Firefox and WebKitGTK
- **THEN** only the WebKitGTK capture shows the planted difference, and Chrome and Firefox render the page identically

#### Scenario: A Blink-planted page

- **WHEN** the Blink page of a template is captured in Chrome, Firefox and WebKitGTK
- **THEN** only the Chrome capture shows the planted difference, and both compared pairs see it on the baseline side

### Requirement: Each template records what it models and where it belongs

Each template SHALL record its category, its expected elements, its Report budget and the real-world cross-engine difference it models, with a link to where that difference is documented.

The categories SHALL cover every category listed in the proposal, with at least two templates in each.

#### Scenario: A template without a source

- **WHEN** a template has no link to the difference it models
- **THEN** `omnisnap-lab planted gen` fails and names the template

### Requirement: Controls and expected differences are part of the suite

The suite SHALL hold at least 30 control pages and at least 10 expected-difference pages.

A control page has no planted bug. An expected-difference page shows a real engine difference that is acceptable.

Each of the two kinds SHALL appear in the benchmark set, so false alarms can be measured on them.

#### Scenario: A control built from a bug template

- **WHEN** a template is generated with its planted rule switched off
- **THEN** the result is a control page, and the set lists it as `control`

### Requirement: Pages are generated and kept current

The pages and the benchmark set's manifest SHALL be generated from the templates by `omnisnap-lab planted gen`. The generated files SHALL be committed. A test SHALL fail when regenerating them would change any byte.

#### Scenario: A template edited without regenerating

- **WHEN** a template changes and the generated pages are not regenerated
- **THEN** the test fails, naming the out-of-date page

### Requirement: Half the templates are held out

The templates SHALL be split into a development half and a held-out half, by a fixed rule on the template id that does not change once a template exists.

Reports SHALL give recall and false alarms for each half separately, as well as for the whole suite.

#### Scenario: Reporting the halves

- **WHEN** the planted-engines set is scored
- **THEN** the report shows recall and false alarms for the development half, for the held-out half, and for both together

### Requirement: The existing planted pages do not change

The 31 pages in `testdata/planted`, their expectations and their golden captures SHALL stay unchanged. `TestPlantedGates` SHALL keep gating them on every pull request.

#### Scenario: The existing gate after this change

- **WHEN** `go test -tags e2e ./test/e2e/... -run Planted` runs after the new suite lands
- **THEN** it reads the same 31 pages and golden captures, and gives the same results as before

### Requirement: The suite runs live on a schedule

A workflow SHALL run the benchmark on the expanded suite with two runs per case, weekly and when started by hand:
- on Linux with Chrome, Firefox and WebKitGTK;
- on macOS with Chrome, Firefox and Safari.

It SHALL upload each report as an artifact. It SHALL fail only on thresholds the owner has set. Until then, it reports and does not fail.

#### Scenario: Before thresholds are set

- **WHEN** the scheduled run measures a Report-tier recall of 70% on the WebKit pages
- **THEN** the workflow succeeds, and the report artifact shows the 70%
