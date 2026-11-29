# Spec Delta

## Purpose

Defines when a page counts as unreachable instead of being compared across engines, including the bot-wall rule for pages that render almost nothing and the flag that turns it off, so that which pages a run compares stays the same through the `0.2.x` line.

## ADDED Requirements

### Requirement: A baseline under 50 elements marks the page unreachable
In `omnisnap <url>` and `omnisnap run`, when the baseline's first run renders fewer than 50 elements, the page SHALL be marked unreachable as a likely bot wall or broken page: no other engine captures it, it is not compared, and the PR comment lists it as not checked. Pages with 50 elements or more SHALL be compared.

#### Scenario: A challenge page
- **GIVEN** a live URL whose baseline capture renders 12 elements
- **WHEN** the run reaches it
- **THEN** the page is marked unreachable with a reason that names the element count, and no other engine captures it

#### Scenario: A page just over the threshold
- **GIVEN** a page whose baseline capture renders 82 elements, such as the planted `03-overflow.html` served over HTTP
- **WHEN** the run reaches it
- **THEN** every engine captures it and it is compared

### Requirement: --allow-small-pages turns the size rule off
With `--allow-small-pages`, a page SHALL NOT be marked unreachable for its element count. The timeout and navigation rules SHALL still apply.

#### Scenario: A small test page
- **GIVEN** a test page whose baseline capture renders 47 elements
- **WHEN** the run uses `--allow-small-pages`
- **THEN** every engine captures it and it is compared

#### Scenario: A small page that does not load
- **GIVEN** `--allow-small-pages` and a URL whose baseline navigation times out
- **WHEN** the run reaches it
- **THEN** the page is marked unreachable for the timeout
