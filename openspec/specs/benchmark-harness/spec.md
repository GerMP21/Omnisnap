# benchmark-harness Specification

## Purpose
Measure Omnisnap's accuracy, stability and speed on sets of cases with known answers, the same way on every run, and publish the result as a versioned report that every public number can be traced to.

## Requirements

### Requirement: A benchmark set declares every case and its known answer

A benchmark set SHALL be a directory under `bench/sets/` with a manifest, `set.json`, that lists every case.

Each case SHALL have an id, a page, a kind (`bug`, `control` or `expected-difference`) and the provenance of its answer. A `bug` case SHALL also have its engine family, its expected elements, a category and a budget.

An incomplete manifest SHALL be rejected before capture, with an error that names the case and the field.

#### Scenario: An outside case without a licence

- **WHEN** a case whose page comes from outside the project has no licence
- **THEN** the manifest is rejected, and the error names the case and `licence`

#### Scenario: A valid manifest is accepted

- **WHEN** `omnisnap-lab bench run --set bench/sets/planted` reads a manifest in which every case has the required fields
- **THEN** every case is scheduled, and the report lists the set with the SHA-256 of its manifest

#### Scenario: A bug case without expected elements is rejected

- **WHEN** a manifest has a `bug` case with no expected elements
- **THEN** the command exits non-zero before any browser is launched, and the error names the case id and the missing field

### Requirement: Every case is run more than once and stability is reported

`omnisnap-lab bench run` SHALL capture and score every case `--runs` times, with a default of 2.

A case SHALL be stable when its Report causes are the same in every run: the same kinds and side, on elements that the runs' trees match.

The report SHALL give:
- the share of stable cases;
- each case that was not stable, with the causes that changed;
- recall and false alarms both for the first run and as the worst value over all runs.

#### Scenario: A cause that appears in one run only

- **WHEN** a control case has no Report cause in run 1 and one Report cause in run 2
- **THEN** the case is counted as unstable and listed with that cause, the first run counts no false alarm for it, and the worst-run value counts one

#### Scenario: One run only

- **WHEN** the command is given `--runs 1`
- **THEN** the report states that stability was not measured, and does not show a stability percentage

### Requirement: Recall has a fixed definition

Recall SHALL be the share of `bug` cases where at least one Report cause sits on an expected element in an engine pair that includes the case's engine. A bug whose engine is the baseline's family SHALL count as found only when it is found in every compared pair.

The report SHALL also give recall for the Report and Info tiers together. It SHALL break recall down by set, source, engine pair and category, with the counts and a 95% Wilson interval.

#### Scenario: A planted bug found at the expected element

- **WHEN** a `bug` case planted in Firefox has a Report cause on one of its expected elements in the Chrome-to-Firefox pair
- **THEN** it counts as found for recall in the Firefox pair and in its category

#### Scenario: A bug found only in the Info tier

- **WHEN** a `bug` case's only cause on an expected element is in the Info tier
- **THEN** it counts as missed for Report-tier recall and as found for Report-or-Info recall

#### Scenario: A baseline-family bug found in one pair only

- **WHEN** a `bug` case planted in Blink is found in the Firefox pair but not in the WebKit pair
- **THEN** it counts as missed

### Requirement: Precision is reported only on labelled sets

Precision SHALL be the number of Report causes labelled as real bugs, divided by the number of labelled Report causes. It SHALL carry its counts and a 95% Wilson interval.

Causes labelled `unclear` SHALL be counted apart and left out of both terms. A set without per-cause labels SHALL have no precision.

#### Scenario: Precision on a set without labels

- **WHEN** a report covers only the planted set
- **THEN** the precision field is absent for that set, and the Markdown report says "not measured: no labels"

#### Scenario: Unclear labels

- **WHEN** a labelled set has 90 Report causes labelled bug, 8 labelled not a bug and 2 labelled unclear
- **THEN** precision is 90/98, and the 2 unclear causes are shown apart

### Requirement: False alarms per page have a fixed definition

False alarms per page SHALL count four things:
- every Report cause on a `control` or `expected-difference` case;
- every Report cause on a `bug` case beyond its budget, in a pair the bug lives in;
- every Report cause on a `bug` case in a pair the bug does not live in;
- on labelled sets, every Report cause labelled as not a bug.

The total SHALL be divided by the number of cases scored. The report SHALL give it per set and per engine pair, with the counts.

#### Scenario: A control page with a Report cause

- **WHEN** a `control` case has one Report cause in the WebKit pair
- **THEN** that pair's false-alarm count rises by one

#### Scenario: A bug page over budget

- **WHEN** a `bug` case with a budget of 2 has 4 Report causes, one of them on its expected element
- **THEN** it counts as found, and 2 false alarms are added

#### Scenario: A Report cause in the pair the bug does not live in

- **WHEN** a `bug` case planted in Firefox has one Report cause in the Chrome-to-WebKit pair
- **THEN** the WebKit pair's false-alarm count rises by one

### Requirement: Budget breaks are counted as the gate counts them

The report SHALL count budget breaks: pairs that a `bug` case lives in where the case has more causes, of any tier, than its budget. This is the planted gate's rule.

#### Scenario: Info causes break a budget

- **WHEN** a `bug` case with a budget of 2 has 1 Report cause and 2 Info causes in the pair it lives in
- **THEN** a budget break is counted, and no false alarm is added

### Requirement: Time per page is measured

For each case, engine and run, the report SHALL record:
- the capture time, taken from the capture's own `ms`;
- the time to diff and triage that engine against the baseline.

It SHALL give the median and the 95th percentile of each, per engine and over all engines. It SHALL also record the machine: OS, CPU model, logical CPUs and memory, and whether the run was on a CI runner.

#### Scenario: Times per engine

- **WHEN** a run captures every case in Chrome, Firefox and WebKitGTK
- **THEN** the report gives median and p95 capture times for each of the three engines, and median and p95 diff-and-triage times for the two compared engines

### Requirement: Scoring works on bundles already on disk

`omnisnap-lab bench score --set <dir> --bundles <dir>` SHALL score bundles that are already on disk without launching a browser. Its metrics SHALL be identical to the ones `bench run` would compute from the same captures. A case with no bundle SHALL be reported as missing, and SHALL NOT be scored as missed.

#### Scenario: Scoring the golden planted captures

- **WHEN** `bench score` runs on `bench/sets/planted` with the captures in `testdata/golden/planted`
- **THEN** its Report-tier recall per engine pair, its budget results and its control results are the same as `TestPlantedGates` computes from those captures

#### Scenario: A missing bundle

- **WHEN** a case in the manifest has no bundle directory
- **THEN** the report lists the case as missing, and recall's denominator does not count it

### Requirement: The report is versioned

Each run SHALL write `report.json`, valid against `bench/report.schema.json` (`bench-report/1`), and `report.md`. Both SHALL record:
- the Omnisnap version and commit, and whether the tree had uncommitted changes;
- each engine's name and version;
- the machine and the date;
- each set's name, version and manifest hash;
- the command line.

#### Scenario: A run from a modified tree

- **WHEN** the binary was built from a tree with uncommitted changes
- **THEN** the report records it, and the Markdown report says so in its first lines

### Requirement: Scoring is reproducible

Two scorings of the same bundles with the same binary SHALL write byte-identical `report.json` files, apart from the date field and the measured times (`timing`), which change from run to run.

#### Scenario: Scoring twice

- **WHEN** `bench score` runs twice on the same bundles and set
- **THEN** the two `report.json` files differ only in their date and their `timing` sections

### Requirement: Published numbers come from a committed report

A report that the project publishes SHALL be committed under `bench/results/<YYYY-MM-DD>-<version>-<set>/`, where `<set>` is the name of the set it measures, with its `report.json` and `report.md` and without captures.

The README's "Measured results" section SHALL name the report it cites. A test SHALL fail when a number in that section differs from the cited report.

#### Scenario: The README drifts from the report

- **WHEN** the README's table says a recall of 24/24 while the cited `report.json` says 23/24
- **THEN** the README test fails, naming the row and both values
