# knowledge-base Specification

## Purpose
Keeps the knowledge base of expected engine differences as versioned data that ships inside the binary, so an entry's text, thresholds and the engine versions it was validated on can be reviewed and changed without reading Go code.

## Requirements

### Requirement: Each entry is a versioned data file
Each knowledge-base entry SHALL be one JSON file in `assets/kb/`, embedded in the binary. It holds the entry's id, revision, title, whether the difference is expected, its explanation and fix templates, the detection rule it uses and that rule's parameters, the engine versions it was validated on, and its fixture page when one exists.

#### Scenario: The shipped entries
- **WHEN** the binary is built
- **THEN** `assets/kb/` holds `K1.json`, `K2.json`, `K4.json`, `K5.json` and `K8.json`, and each one validates against the entry format the triage tests check

#### Scenario: A malformed entry fails the build's tests
- **WHEN** an entry has an unknown field, an unknown rule or a template placeholder its rule does not provide
- **THEN** `go test ./internal/triage/...` fails and names the file

### Requirement: Matching is the same as before the move
For every cause, matching against the data files SHALL return the same entry, with the same `kb` id, `expected` flag, title, explanation and fix text, as the Go-coded knowledge base of `v0.2.0-rc.5`. Entries are tried in the same order: K1, K2, K5, K8, K4.

#### Scenario: Parity on the golden suite
- **WHEN** every cause of the planted suite's golden captures, for Firefox and for WebKit, is matched against both the data files and the previous matcher
- **THEN** every match and every text is byte-identical

#### Scenario: Planted KB pages
- **WHEN** `14-kb-line-height` and `15-kb-line-height-normal` are compared in every engine
- **THEN** they have 0 Report causes and 0 Info causes without a KB explanation, as before
