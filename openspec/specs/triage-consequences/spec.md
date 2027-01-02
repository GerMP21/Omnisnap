# triage-consequences Specification

## Purpose
When triage gives a cause the `structural` consequence, and what knowledge-base entry K8 explains.

## Requirements

### Requirement: Structural skips inline elements

A cause's element SHALL get the `structural` consequence when it is not `display: inline` and its width or x position changes by at least `max(8 px, 10%)` of its width, or its height or y position changes by at least `max(8 px, 10%)` of its height. The children of a `children-moved` cause SHALL follow the same rule.

#### Scenario: An inline element moves 20 px
- **WHEN** a `span` whose display is `inline` moves 20 px down, and nothing else about it changes
- **THEN** its cause has no `structural` consequence

#### Scenario: A block moves 20 px
- **WHEN** a 100 px tall `div` moves 20 px down
- **THEN** its cause has the `structural` consequence

### Requirement: K8 covers any native form control size difference

Knowledge-base entry K8 SHALL explain a cause on a native form control (`input`, `select`, `textarea`, `button`) whose width or height differs, whether or not the page sets the control's size, as an engine default for padding, border and size.

#### Scenario: A control with an explicit size
- **WHEN** an `input` styled `width: 200px; height: 30px` renders 2 px taller in one engine
- **THEN** its cause is explained by K8
