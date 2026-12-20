# Spec Delta

## ADDED Requirements

### Requirement: Captures record the build that made them

Whatever captures bundles for a benchmark (`bench run`, the mutation sessions) SHALL record the lab build that captured them: version, commit, and whether the tree was modified.

#### Scenario: A mutation session

- **WHEN** a mutation session finishes a site
- **THEN** that site's `session.json` holds the lab build's version, commit and modified flag

### Requirement: A report names the builds that captured its bundles

When some bundles were captured by a build other than the one scoring them, `report.json` SHALL list each capture build with the number of cases it captured, and `report.md` SHALL name them under its version line. When the scoring build captured every bundle, the report SHALL leave the list out, so earlier `bench-report/1` reports stay valid.

#### Scenario: Scoring bundles captured by an earlier build

- **GIVEN** a mutation set's bundles were all captured by a lab built from commit `e202b5f`, with a clean tree
- **WHEN** a lab built from the tagged release commit scores them
- **THEN** `report.json` names the release as the scoring build and `e202b5f` as the capture build of every case
- **AND** `report.md` says so under its version line

#### Scenario: Capturing and scoring in one run

- **WHEN** `bench run` captures and scores a set with one build
- **THEN** the report has no capture list, and is identical in form to a report written before this requirement

### Requirement: Scoring re-runs Omnisnap on the captures and keeps the captured answer key

`bench score` SHALL compute every case's cross-engine diff with the scoring build, from the captures, mutants included. A mutant's answer key (the elements the mutation changed, and whether it was effective) SHALL be the one written when it was captured, and its positive causes SHALL be the scoring build's causes on those elements, by the labelling rule in `SPEC-ground-truth.md` §2. No finding or positive cause written at capture time SHALL be used in the report.

#### Scenario: The capture build scores its own mutants

- **WHEN** the build that captured a mutation run scores it
- **THEN** every mutant's positive causes equal the `causes` its `labels.json` recorded at capture

#### Scenario: A later build with a triage fix

- **GIVEN** mutation bundles captured by build A, and build B whose triage turns a missed mutant's cause into a Report cause
- **WHEN** build B scores the bundles
- **THEN** the report counts that mutant as found in the Report tier, although its `labels.json` from build A lists no Report cause

### Requirement: Scoring in parallel gives the same report

`bench score` and `bench run` SHALL accept `--workers <n>` (1 by default) and score that many sites at once. Apart from the date and the times, the report SHALL be the same for every number of workers. When more than one worker scored, the report SHALL record how many, and `report.md` SHALL say that the diff-and-triage times were measured in parallel.

#### Scenario: Four workers

- **WHEN** the same bundles are scored with `--workers 1` and with `--workers 4`
- **THEN** the two `report.json` files differ only in their date, their times and the recorded number of workers

### Requirement: Kept captures are scored again only when the capture side is unchanged

`omnisnap-lab bench reuse-check --bundles <dir>` SHALL pass only when, for every capture build the bundles name, the build was clean, `git diff --name-only` from its commit to `HEAD` touches no path matched by `bench/capture-paths.txt`, and every engine's version on the machine equals the one the bundles recorded. On failure it SHALL print each capture build with the paths or engines that blocked it.

#### Scenario: A release that fixed only triage

- **GIVEN** bundles captured by a clean build at commit A, and a release commit whose diff from A touches only `internal/triage/` and docs
- **AND** the engines on the machine are the versions the bundles recorded
- **WHEN** `bench reuse-check` runs on those bundles at the release commit
- **THEN** it passes, and the set may be scored again from those bundles

#### Scenario: A release that changed the capture

- **GIVEN** the release's diff from the capture commit touches `internal/capture/`
- **WHEN** `bench reuse-check` runs
- **THEN** it fails, naming the capture commit and the changed paths, and the set has to be captured again

#### Scenario: An engine was updated

- **GIVEN** the bundles recorded Firefox 151 and the machine now runs Firefox 152
- **WHEN** `bench reuse-check` runs
- **THEN** it fails, naming Firefox and both versions

### Requirement: The capture path list covers the capture code

A test SHALL fail when a Go package that the capture code imports is not matched by `bench/capture-paths.txt`.

#### Scenario: A new package on the capture path

- **GIVEN** the capture code starts importing a package that no line of `bench/capture-paths.txt` matches
- **WHEN** the tests run
- **THEN** the coverage test fails, naming the package

### Requirement: Bundles without a recorded capture build are reused only after stamping

`bench reuse-check` SHALL fail on bundles that name no capture build. `omnisnap-lab bench stamp --bundles <dir> --binary <path>` SHALL record, for every site or the sites listed with `--sites`, the capture build read from the binary's own build information, marked as stamped rather than recorded at capture. It SHALL refuse a binary built from a modified tree, and a site whose session started before the binary file was written.

#### Scenario: Bundles from before capture builds were recorded

- **GIVEN** bundles that name no capture build
- **WHEN** `bench reuse-check` runs
- **THEN** it fails and says they can be stamped with `bench stamp` from the binary that captured them

#### Scenario: Stamping the sites a kept binary captured

- **GIVEN** a mutation run whose 55 listed sites were captured by a clean lab binary that is still on disk
- **WHEN** `bench stamp --sites <list> --binary <path>` runs on that run
- **THEN** those 55 sites record that build as stamped, the other sites are unchanged, and `bench reuse-check` counts the others as having no capture build

#### Scenario: Stamping from a binary built from a modified tree

- **WHEN** `bench stamp --binary <path>` reads a binary whose build information marks the tree as modified
- **THEN** it refuses and writes nothing

#### Scenario: A site older than the binary

- **WHEN** a site to stamp started its session before the binary file's modification time
- **THEN** `bench stamp` refuses, naming the site, and writes nothing

#### Scenario: A report from stamped bundles

- **WHEN** a set is scored from stamped bundles
- **THEN** `report.json` and `report.md` say the capture build was stamped
