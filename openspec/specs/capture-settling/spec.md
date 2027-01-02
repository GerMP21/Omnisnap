# capture-settling Specification

## Purpose
Says what the settling step does before a page is measured, so that content which appears on scroll is shown in every engine's capture.

## Requirements

### Requirement: Settling scrolls over the whole page

Before measuring, Omnisnap SHALL scroll through the page in steps no larger than the viewport, up to 30,000 px, and SHALL be at each step's position before it moves to the next, whatever `scroll-behavior` the page sets. It SHALL be back at the top before measuring.

#### Scenario: Content revealed on scroll, with smooth scrolling
- **GIVEN** a page several screens tall with `html { scroll-behavior: smooth }`, whose sections are transparent until an `IntersectionObserver` sees them
- **WHEN** Chrome, Firefox and WebKitGTK capture it
- **THEN** every section is visible in all three captures, and none is reported as missing

#### Scenario: The same page without smooth scrolling
- **WHEN** the page above is captured without that rule
- **THEN** the result is the same

#### Scenario: Back at the top
- **WHEN** settling ends on a page with smooth scrolling
- **THEN** the page's scroll position is 0

### Requirement: Loaded images are decoded before the screenshot

Before freezing the page, Omnisnap SHALL ask the browser to decode every `<img>` that has loaded, and SHALL wait for that no longer than 3 s. An image that cannot be decoded SHALL NOT fail the capture.

#### Scenario: A loaded image far from the viewport
- **GIVEN** an image with `decoding="async"` several screens down, loaded and visible
- **WHEN** Chrome captures the page
- **THEN** the image is drawn in the screenshot

#### Scenario: An image that cannot be decoded
- **WHEN** decoding an image fails
- **THEN** the capture goes on

### Requirement: A loading video has its size before the page is measured

Omnisnap SHALL wait for the size of every video that is loading, or that says it is ready without having a size, when the settling scroll ends. The limit is 15 s after the scroll, and less after a slow scroll, but never under 5 s.

#### Scenario: A video that answers late
- **GIVEN** a page with a video whose data arrives one second after the page loads
- **WHEN** Omnisnap settles the page in a browser that can play it
- **THEN** the video has its own height when the page is measured

#### Scenario: A video that is ready before it has a size
- **GIVEN** a video that says it is ready to play, and whose size arrives 7 s later
- **WHEN** Omnisnap settles the page
- **THEN** the video has its own height when the page is measured
