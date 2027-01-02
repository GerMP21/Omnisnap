# dynamic-content Specification

## Purpose
Says which parts of a page a comparison leaves out because they change by themselves, so that a carousel at another moment is not reported as a browser difference.

## Requirements

### Requirement: Elements that keep changing after the page settled are not compared

Omnisnap SHALL mark an element that changes by itself more than 2.5 s after its settling scroll ended, and SHALL leave it and its content out of the causes when either of an engine's runs marked it.

#### Scenario: A rotating text
- **GIVEN** a page with a text that changes every 400 ms on a timer, and a text that does not
- **WHEN** Omnisnap captures it
- **THEN** only the changing text is marked

#### Scenario: Content revealed by the scroll
- **GIVEN** a section that appears half a second after the scroll reaches it, and then stays
- **WHEN** Omnisnap captures it
- **THEN** the section is not marked

#### Scenario: Both runs look the same
- **GIVEN** a carousel marked in one run and with the same geometry in both
- **WHEN** the engines are compared
- **THEN** the carousel and its content are left out of the causes

### Requirement: The whole page is never ignored

A change in `html` or `body` SHALL NOT leave the page's other elements out of the comparison.

#### Scenario: The page's height differs between runs
- **GIVEN** two runs of an engine whose `body` has different heights
- **WHEN** the engines are compared
- **THEN** the elements inside `body` that did not change are compared
