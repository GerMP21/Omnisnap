# Spec Delta

## Purpose

Says what Omnisnap does when the machine's network changes, or one call to the browser fails, while it captures a page, so that a passing problem does not become a missing capture or a false difference.

## ADDED Requirements

### Requirement: A page that lost requests to a network change is loaded again

When the navigation or any request of a page fails with `ERR_NETWORK_CHANGED`, Omnisnap SHALL load the page again, at most three loads in all, and SHALL use the last one.

#### Scenario: The network changes once
- **GIVEN** a page whose first load has a request that failed with `ERR_NETWORK_CHANGED`
- **WHEN** Omnisnap captures it
- **THEN** the page is loaded a second time, and the capture comes from that load

#### Scenario: The network keeps changing
- **GIVEN** a page that loses a request to `ERR_NETWORK_CHANGED` on every load
- **WHEN** Omnisnap captures it
- **THEN** it is loaded three times, and the third load is captured with its failed requests recorded

#### Scenario: Another network error
- **GIVEN** a page with a request that failed for another reason
- **WHEN** Omnisnap captures it
- **THEN** it is loaded once

### Requirement: A longer load limit applies in every browser

When a job gives pages longer than the default 30 s to load, or scripts longer than 60 s, every browser SHALL get that time.

#### Scenario: WebKitGTK with a longer limit
- **GIVEN** a job with a navigation timeout of 60 s
- **WHEN** WebKitGTK loads a page that takes 40 s
- **THEN** the page is captured

### Requirement: A call that runs out of time fails alone

A browser call that runs out of time SHALL fail with a timeout, and SHALL NOT close the connection that the browser's other pages use.

#### Scenario: A call that is already late
- **GIVEN** a browser connection in use
- **WHEN** a call is made whose time has already run out
- **THEN** it fails with a timeout, and the next call on the connection is answered
