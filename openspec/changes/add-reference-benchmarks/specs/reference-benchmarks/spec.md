# Spec Delta

## Purpose

Measure Omnisnap against known answers that come from outside the project, such as Web Platform Tests and published cross-browser datasets, so that its results can be checked against sources others already trust.

## ADDED Requirements

### Requirement: WPT candidates come from one pinned set of wpt.fyi runs

The WPT set SHALL be chosen from one set of aligned wpt.fyi stable runs for Chrome, Firefox and Safari, recorded by run id, and from one WPT commit.

A reftest that fails in exactly one of the three engines SHALL be a `bug` candidate for that engine. A reftest that passes in all three SHALL be a `control` candidate.

#### Scenario: A test failing in two engines

- **WHEN** a reftest fails in Firefox and in Safari and passes in Chrome
- **THEN** it is not a candidate, and the selection counts it as excluded

### Requirement: Every WPT case is confirmed on the engines measured

Before a WPT case enters the set, the lab SHALL render the test and its reference in each engine the benchmark uses, and compare the screenshots within the test's declared fuzzy tolerance.

A candidate whose local outcome differs from its wpt.fyi outcome SHALL be dropped and counted. The set SHALL record the engine versions it was confirmed with.

#### Scenario: A bug fixed in the local engine

- **WHEN** a candidate that fails in wpt.fyi's Firefox run passes locally in a newer Firefox
- **THEN** it is dropped, and the report's confirmation counts include it among the dropped

#### Scenario: Confirmed with WebKitGTK

- **WHEN** the benchmark machine's WebKit engine is WebKitGTK and a Safari-failing candidate also fails locally in WebKitGTK
- **THEN** it enters the set as a WebKit `bug` case, recorded as confirmed with that WebKitGTK version

### Requirement: WPT cases are scored at page level

A WPT `bug` case SHALL count as found when a Report cause sits on any element inside the test page's body, in the pair that includes the failing engine. Every Report cause on a WPT `control` case SHALL count as a false alarm.

#### Scenario: A control with a Report cause

- **WHEN** a WPT control case has one Report cause in the Firefox pair
- **THEN** one false alarm is counted for that pair

### Requirement: Outside sources are pinned and not vendored

The WPT set SHALL pin a WPT commit, and SHALL be fetched into a local cache by the lab. No WPT file SHALL be committed.

The manifest SHALL record the commit, the run ids and the licence. A benchmark run SHALL read only the cache.

#### Scenario: Running without network

- **WHEN** the cache holds the pinned tests and the machine has no network
- **THEN** `omnisnap-lab bench run --set bench/sets/wpt` captures and scores every case

### Requirement: A published dataset is used only when it is available and licensed

A dataset from the literature or from public bug reports SHALL become a set only when its pages or reports can be obtained, its licence allows the use, and each answer names an engine.

Every source that is checked and not used SHALL be recorded with the reason.

#### Scenario: A dataset with no licence

- **WHEN** a paper's subject pages can be downloaded but carry no licence
- **THEN** they are not imported, and the wiki records the source with "no licence" as the reason
