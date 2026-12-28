# Spec Delta

## Purpose

Says what happens when a page opens a JavaScript dialog while Omnisnap captures it, so that no engine loses a page that the others capture.

## ADDED Requirements

### Requirement: Dialogs are dismissed

When a page opens an `alert`, `confirm` or `prompt` dialog, at any moment of a capture, Omnisnap SHALL dismiss it and SHALL go on with the capture, in Blink browsers, Firefox, WebKitGTK and WPE. The page SHALL get `false` from `confirm` and `null` from `prompt`.

#### Scenario: A dialog while the page loads
- **GIVEN** a page whose script calls `alert`, `confirm` and `prompt` in turn and then builds its content
- **WHEN** Chrome, Firefox, WebKitGTK and WPE capture it
- **THEN** all four captures hold the content, and no page is reported unreachable

#### Scenario: A dialog while the page settles
- **GIVEN** a page that calls `alert` 300 ms after its load event
- **WHEN** it is captured in the same engines
- **THEN** all four captures are made

### Requirement: A page cannot hold on to the tab

A page that asks to confirm before it is left SHALL NOT stop the next page from loading.

#### Scenario: Leaving a page that asks
- **GIVEN** a page with a `beforeunload` listener that asks for confirmation
- **WHEN** another page is loaded in the same tab
- **THEN** it loads
