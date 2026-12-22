# Spec Delta

## Purpose

Says how a captured element's classes are read and how its selector is written, so the selector a cause, an intent violation or an audit finding shows selects that element with `document.querySelector`.

## ADDED Requirements

### Requirement: Classes are split on ASCII whitespace only
The capture and every reader of its class list SHALL separate class names only on ASCII whitespace (U+0009, U+000A, U+000C, U+000D, U+0020), as HTML does. Any other character, a non-breaking space (U+00A0) among them, is part of a class name.

#### Scenario: A non-breaking space inside a class
- **WHEN** a page has `<button class="btn&nbsp;primary">` and it is captured
- **THEN** the capture's class value holds one class, `btn` U+00A0 `primary`

#### Scenario: Ordinary spaces
- **WHEN** a page has `<button class="btn  primary">`
- **THEN** the capture holds two classes, `btn` and `primary`, as before

### Requirement: Selectors escape non-ASCII whitespace
A selector SHALL write every non-ASCII whitespace character in a tag, id or class as a CSS hex escape followed by a space (U+00A0 as `\a0 `). Every other character SHALL be serialized as `CSS.escape()` does.

#### Scenario: The selector of that button
- **WHEN** a cause is reported on the button above, inside `<main id="m">`
- **THEN** its selector is `main#m > button.btn\a0 primary`
- **AND** `document.querySelector` of that selector, run in the captured page, returns the button

#### Scenario: Other characters are unchanged
- **WHEN** a class is `md:w-1/2` or `été`
- **THEN** the selector writes `md\:w-1\/2` and `été`, exactly as `CSS.escape()` does

### Requirement: Grouping reads the same classes
Grouping repeated causes and the design-intent check's "same component" test SHALL read an element's classes with the same split as the selector, so one class with a non-breaking space counts as one class everywhere.

#### Scenario: Two buttons with the same class
- **WHEN** two sibling buttons both have `class="btn&nbsp;primary"` and the same change in one engine
- **THEN** they group into one cause, with a signature that names one class, not two
