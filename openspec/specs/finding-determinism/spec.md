# finding-determinism Specification

## Purpose
Comparing and triaging the same captures gives the same findings on every run, so a cause's id is a stable handle and a benchmark scored twice gives the same report.

## Requirements

### Requirement: The same captures give the same findings

Comparing and triaging the same captures with the same build SHALL give the same causes on every run: the same ids, in the same order, with the same tiers, kinds, selectors and instances.

#### Scenario: A carousel whose slides tie

- **GIVEN** a page where several carousel slides exist only in Chrome, under different parents, at the same height and with the same weight and visibility
- **WHEN** the same Chrome and Firefox captures are compared and triaged 50 times
- **THEN** every run names the group after the same slide, and gives the same causes in the same order

#### Scenario: A benchmark scored twice

- **WHEN** `omnisnap-lab bench score` scores the same bundles twice with the same binary
- **THEN** the two reports differ only in their date and their times

### Requirement: Ties are broken by document order

When several elements or values are equally good candidates (to name a group of causes, as the dominant line height, or as the dominant font), the one met first in document order SHALL win.

#### Scenario: Two parents with elements only in one engine

- **GIVEN** two parents, each with a child present only in Chrome, the first parent earlier in the document
- **WHEN** the captures are compared
- **THEN** the cause for the first parent's child comes before the cause for the second's

#### Scenario: Two line heights with the same weight

- **GIVEN** an element whose text uses two line heights with the same total weight
- **WHEN** triage picks the dominant line height
- **THEN** it picks the one met first in the element's subtree, on every run
