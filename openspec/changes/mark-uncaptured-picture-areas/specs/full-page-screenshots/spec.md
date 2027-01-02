# Spec Delta

## ADDED Requirements

### Requirement: What was photographed stays in the picture

A part of the page that one screen of the joined screenshot shows SHALL NOT be replaced by a later screen.

#### Scenario: A bar at the bottom of a short page
- **GIVEN** a page 1000 px tall in an 800 px tall window, with a red bar fixed to the bottom of the window
- **WHEN** Chrome, Firefox and WebKitGTK capture it
- **THEN** all three pictures show the bar once, between 740 and 800 px

#### Scenario: A page that does not scroll
- **GIVEN** a page whose `html` and `body` have `height: 100%` and `overflow: hidden`, with content 2400 px tall and a fixed header
- **WHEN** Chrome and WebKitGTK capture it
- **THEN** the picture shows the header at the top

### Requirement: Parts that were not photographed are transparent

Where the joined screenshot has no picture of the page, below the last screen or past the right edge of the window, it SHALL be fully transparent. Everywhere else it SHALL be opaque.

#### Scenario: Wider than the window
- **GIVEN** a page 1600 px wide in a 1280 px wide window
- **WHEN** WebKitGTK captures it
- **THEN** the picture is 1600 px wide, opaque up to 1280 px and transparent from there

#### Scenario: Below a page that does not scroll
- **WHEN** the page that does not scroll, above, is captured in WebKitGTK
- **THEN** the picture is transparent below the first screen

#### Scenario: An ordinary page
- **GIVEN** a page several screens tall and as wide as the window
- **WHEN** it is captured in any engine
- **THEN** no pixel of the picture is transparent
