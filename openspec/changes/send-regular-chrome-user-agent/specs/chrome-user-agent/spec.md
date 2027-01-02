# Spec Delta

## Purpose

Says how Blink browsers identify themselves to the pages they capture, so that the baseline is the page a visitor with that browser gets.

## ADDED Requirements

### Requirement: Blink browsers send their regular user agent

Chrome, Chromium, Edge and Brave SHALL send, from the page's first request, the user agent they send when they run with a window, to the page, its frames and its dedicated workers. Only the word `HeadlessChrome` SHALL differ from what the browser would send without this rule. Shared and service workers MAY keep the browser's own user agent.

#### Scenario: The first request
- **WHEN** Omnisnap captures a page in Chrome
- **THEN** the server receives a user agent with `Chrome/` and without `HeadlessChrome`

#### Scenario: A frame and a worker
- **GIVEN** a page with an iframe from another origin and a dedicated worker that makes a request
- **WHEN** Omnisnap captures it in Chrome, Edge or Brave
- **THEN** both requests carry the same user agent as the page

### Requirement: The client hints stay the browser's own

The client hints a page can read or receive SHALL be the ones the browser gives without this rule.

#### Scenario: Reading the hints
- **WHEN** a page asks for the full version list, the architecture and the bitness in Edge
- **THEN** it gets Edge's own values, none of them empty

### Requirement: Automation is not hidden

Omnisnap SHALL NOT change `navigator.webdriver` or any other sign that the browser is automated, apart from the user agent.

#### Scenario: A page that asks
- **WHEN** a captured page reads `navigator.webdriver` in Chrome
- **THEN** it is `true`

### Requirement: A capture that kept the headless user agent says so

When the regular user agent could not be set, the page SHALL still be captured, the capture SHALL record the user agent that was sent, and the result SHALL carry a warning.

#### Scenario: The hints cannot be read
- **GIVEN** a Blink browser that does not give its client hints
- **WHEN** a page is captured in it
- **THEN** the result has a warning that the browser identified itself as headless
