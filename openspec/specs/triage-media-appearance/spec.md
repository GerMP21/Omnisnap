# triage-media-appearance Specification

## Purpose
When triage puts an appearance cause on a media element in Info, and when it keeps it in Report.

## Requirements

### Requirement: A recoloured media element stays in Report

A cause whose only kind and only consequence are `appearance`, on a media element (`img`, `svg`, `video`, `canvas`, `picture`, `iframe`), with mechanism `lh`, SHALL be Info unless its two crops are recoloured. A recoloured cause SHALL follow the other tier rules.

#### Scenario: An image swapped for another colour
- **WHEN** an `img` shows a blue box in Chrome and the same box in yellow in Firefox, with no geometry change
- **THEN** its appearance cause is Report

#### Scenario: A lazy image's placeholder
- **WHEN** an `img` shows a photograph in Chrome and a flat grey placeholder in Firefox, with no geometry change
- **THEN** its appearance cause is Info

#### Scenario: Not a media element
- **WHEN** a `div`'s background image is drawn differently, with no geometry change
- **THEN** its appearance cause is Report, recoloured or not

### Requirement: Recoloured means one shape in another colour

Two crops SHALL be recoloured when their mean luminance differs by at least 64 of 255 levels and they draw the same shape: their ink agrees at 0.9 or more, or neither crop has ink against its own background.

#### Scenario: A small brightness change
- **WHEN** an `img` is flat white in Chrome and flat light grey (30 levels darker) in Firefox
- **THEN** its appearance cause is Info
