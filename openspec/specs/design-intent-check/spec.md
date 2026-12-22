# design-intent-check Specification

## Purpose
Says which engines give the third opinion when design intent and consensus evidence compare a pair of engines, so that several engines of one family, which lay pages out the same way, count as one opinion.

## Requirements

### Requirement: One third opinion per other engine family
For a pair of compared engines, the third opinions SHALL come from at most one engine per family, and never from the family of either compared engine. Within a family, the engine whose capture matches the baseline's best is used, ties broken by engine id. Several engines of one family SHALL NOT count as more than one family keeping a relation.

#### Scenario: Eight engines, Chrome against Firefox
- **GIVEN** a job with Brave, Chrome (baseline), Chromium, Edge, Firefox, Firefox ESR, WebKitGTK and WPE
- **WHEN** Chrome is compared with Firefox
- **THEN** the only third opinion is the WebKit-family engine whose capture matches Chrome's best (WebKitGTK or WPE)
- **AND** Brave, Chromium, Edge and Firefox ESR give no opinion in that pair

#### Scenario: Two Blink engines compared
- **GIVEN** the same job
- **WHEN** Chrome is compared with Edge
- **THEN** the third opinions are one Gecko engine and one WebKit engine

#### Scenario: Every engine is Blink
- **GIVEN** a job with only Chrome, Brave and Edge
- **WHEN** Chrome is compared with Edge
- **THEN** there is no third opinion, and the pair's intent result says it needs a third engine family

### Requirement: Jobs with one engine per family are unchanged
A job whose engines are each of a different family SHALL get the same intent violations, consensus evidence, causes and tiers as before.

#### Scenario: The planted gates
- **WHEN** the planted suite is compared with Chrome, Firefox and WebKit
- **THEN** the planted gates and the golden cause parity pass with the same results as before the change

### Requirement: A page stays within its budget with many engines
With engine families represented more than once, every planted page SHALL stay within its finding budget (`maxFindings` in `testdata/planted/expectations.json`), and the planted recall SHALL not change.

#### Scenario: Eight-engine planted run
- **WHEN** the planted suite runs with the eight engines above and `--max-browsers 3`
- **THEN** `28-table-layout` has at most 3 causes for every engine, and 24 of 24 planted findings are in the Report tier
