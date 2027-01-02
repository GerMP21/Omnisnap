# capture-color-scheme Specification

## Purpose
Says which colour theme pages are captured in, so that engines are compared in the same theme on any desktop, and what a run says when an engine could not be given that theme.

## Requirements

### Requirement: Pages are captured in the light theme

Omnisnap SHALL make Blink browsers, Firefox and WebKitGTK report `prefers-color-scheme: light` to every page they capture, from the page's first load, whatever theme the desktop is set to.

#### Scenario: A dark desktop
- **GIVEN** a Linux desktop whose colour scheme is set to prefer dark
- **WHEN** a job captures a page that has a dark theme under `prefers-color-scheme: dark` in Chrome, Firefox and WebKitGTK
- **THEN** all three capture its light theme

#### Scenario: The theme stays through a navigation
- **WHEN** the captured page redirects to another page, or holds an iframe from another origin
- **THEN** the page reached and the iframe also report `prefers-color-scheme: light`

### Requirement: A capture records the theme the page saw

Every capture SHALL record in `meta.colorScheme` the value the page reported, `light` or `dark`. The property SHALL be optional in `capture/1.json`, so that bundles written before it stay valid.

#### Scenario: A light capture
- **WHEN** a page is captured in WebKitGTK
- **THEN** its capture has `meta.colorScheme` `light`

#### Scenario: An older bundle
- **WHEN** a bundle whose captures have no `meta.colorScheme` is validated and compared
- **THEN** it is valid, and no theme warning is given

### Requirement: Engines that saw different themes are compared with a warning

When the two captures of a comparison record different themes, the engines SHALL still be compared, and the result SHALL carry a warning that names each engine and its theme.

#### Scenario: An engine that could not be set
- **GIVEN** a Chrome capture that records `light` and a Safari capture that records `dark`
- **WHEN** they are compared
- **THEN** the result has its causes and a warning that Chrome was captured in light and Safari in dark
