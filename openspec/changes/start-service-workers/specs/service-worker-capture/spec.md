# Spec Delta

## Purpose

Says that service workers run in captured pages in every engine, so that a page which depends on one is captured complete.

## ADDED Requirements

### Requirement: Service workers start in captured pages

A service worker that a page registers SHALL start while the page is captured, in every engine that has service workers.

#### Scenario: A page that waits for its worker
- **GIVEN** a page that asks its service worker for a text
- **WHEN** it is opened in Chrome through the driver
- **THEN** it gets the text the worker answers

### Requirement: No request of a child target is missed

Network tracking SHALL be asked for before a paused child target is resumed.

#### Scenario: A target that answers late
- **GIVEN** a child target that answers no call until it is resumed
- **WHEN** it is attached
- **THEN** it is resumed at once, and its requests are tracked
