# Spec Delta

## Purpose

Says that every navigation of a capture loads the page anew, and that the job's timeouts decide how long it may take, in every engine.

## ADDED Requirements

### Requirement: Every navigation loads the page anew

When Omnisnap navigates to an address, the page SHALL be loaded from the start, also when the tab already shows that address or one that differs from it only in its fragment.

#### Scenario: The same address with a fragment
- **GIVEN** a tab that shows `/page#part`, where a script set a variable
- **WHEN** Omnisnap navigates to `/page#part` again in Chrome, Firefox, WebKitGTK or WPE
- **THEN** the navigation ends without an error and the variable is gone

#### Scenario: Another route of an application
- **GIVEN** a tab that shows `/app#/one`
- **WHEN** Omnisnap navigates to `/app#/two`
- **THEN** the page is loaded from the start

### Requirement: The job's timeouts hold in every engine

A navigation or a script SHALL be able to last as long as the job allows, in every engine.

#### Scenario: A long script timeout in WebKit
- **GIVEN** a job that allows 3 minutes for scripts
- **WHEN** a script takes 2 minutes and 10 seconds in WebKitGTK
- **THEN** the capture is made
