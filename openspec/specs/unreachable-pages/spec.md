# unreachable-pages Specification

## Purpose
How a run reports a page whose baseline could not be loaded or showed a bot wall.

## Requirements

### Requirement: An unreachable page is reported as unreachable

When the capture marked a page unreachable (`<slug>/failed.json` exists), every result of that page in `summary.json` SHALL have status `unreachable` and carry the reason from `failed.json` as a warning, and the page's `page-done` progress event SHALL have status `unreachable`.

#### Scenario: A bot wall
- **WHEN** the baseline's run a renders 12 elements titled "Just a moment..." and the bot-wall rule applies
- **THEN** every result of the page has status `unreachable` and the warning `baseline rendered 12 elements titled "Just a moment...": a bot wall or an error page`, the `page-done` event says `unreachable`, and `summary.json` validates against `summary/1`

#### Scenario: A baseline timeout
- **WHEN** the baseline's run a times out
- **THEN** every result of the page has status `unreachable` and a warning that starts with `baseline timed out`

### Requirement: A missing capture of a reachable page stays failed

A result whose baseline or engine capture is missing while the page has no `failed.json` SHALL keep status `failed` and the warning naming the missing capture.

#### Scenario: An engine capture fails
- **WHEN** Firefox's capture of a page fails and the baseline's succeeds
- **THEN** the Firefox result has status `failed` and the warning `firefox capture missing: …`
