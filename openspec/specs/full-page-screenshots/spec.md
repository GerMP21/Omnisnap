# full-page-screenshots Specification

## Purpose
Says what a full-page screenshot must show when the engine can only photograph its viewport and Omnisnap joins several pictures, so that every element's pixels are where the capture says its box is.

## Requirements

### Requirement: Each picture is taken at its intended position

When Omnisnap scrolls a page to photograph it, the page SHALL be at the intended position when each picture is taken, or at the end of the page when it cannot scroll further, whatever `scroll-behavior` the page sets.

#### Scenario: A page with smooth scrolling
- **GIVEN** a page several screens tall with `html { scroll-behavior: smooth }`
- **WHEN** WebKitGTK captures it
- **THEN** the screenshot shows every part of the page once, at the height its elements' boxes record, down to the footer

### Requirement: Fixed elements appear once

An element that is fixed or sticky, or becomes so while Omnisnap scrolls, SHALL NOT be repeated further down the joined screenshot.

#### Scenario: A header that turns fixed after scrolling
- **GIVEN** a page whose header becomes `position: fixed` once the page has scrolled 100 px, through a `scroll` listener in either phase or an `IntersectionObserver`
- **WHEN** WebKitGTK captures it
- **THEN** the header appears once, at the top of the screenshot

### Requirement: Sticky content below the first screen is shown

A sticky element SHALL appear in the joined screenshot at the place its box records, wherever it is on the page.

#### Scenario: Sticky sections further down
- **GIVEN** a page with a sticky header and sticky elements several screens down
- **WHEN** WebKitGTK or WPE captures it
- **THEN** the header and every other sticky element appear once, where their boxes record them

### Requirement: The screenshot shows the state the geometry was read in

Changes that a page makes to its elements' `class`, `style` or `hidden` attributes in answer to Omnisnap's scrolling SHALL NOT show in the joined screenshot.

#### Scenario: Content under a header that leaves the flow
- **GIVEN** the page above, whose content moves up when the header becomes fixed
- **WHEN** WebKitGTK captures it
- **THEN** every element below the header is painted within 2 px of its recorded box

#### Scenario: The page is left as it was
- **WHEN** the screenshot is done, or fails half way
- **THEN** no attribute, style or observer that Omnisnap added for it remains in the page
