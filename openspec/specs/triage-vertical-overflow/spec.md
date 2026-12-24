# triage-vertical-overflow Specification

## Purpose
When triage puts a cause that is only a vertical overflow in Info, and when it keeps it in Report.

## Requirements

### Requirement: A vertical overflow on its own is Info
A cause whose only kind is `overflow-y` and whose only consequence is `overflow` SHALL be Info when its element has the same size, place and line count in both engines. A cause with a second kind, a second consequence or a hard consequence SHALL follow the other tier rules.

#### Scenario: A heading with a tight line height
- **WHEN** a heading's content reaches 7 px below its box in Chrome and 0 px in WebKitGTK, its overflow is visible, and its box and line count are the same in both
- **THEN** its cause is Info

#### Scenario: A box that clips its content
- **WHEN** the same difference is on a box with `overflow: hidden`
- **THEN** its cause is Report

#### Scenario: The text also wraps
- **WHEN** a fixed-height box overflows in one engine because its text takes one more line there
- **THEN** its cause is Report

#### Scenario: Horizontal overflow
- **WHEN** a box's content reaches 7 px past its right edge in one engine only
- **THEN** its cause is Report
