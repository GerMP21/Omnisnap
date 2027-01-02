# shadow-tree-output Specification

## Purpose
Elements inside one open shadow tree share their shadow host's selector. This capability says how the shipped output lists such elements: each selector once where the output is a list of selectors, and each cause once where the output is a list of causes.

## Requirements

### Requirement: A cause's instances name each selector once

A cause's `instances` SHALL list each distinct selector of the elements with that cause once, in the order the elements were found, at most 50. A cause's `count` SHALL still be the number of elements with that cause, so `count` may exceed the length of `instances`.

#### Scenario: Three elements inside one component
- **WHEN** a cause covers three elements inside the shadow tree of `my-card`, whose selector is `main > my-card`
- **THEN** its `count` is 3 and its `instances` is `["main > my-card"]`

#### Scenario: A page without shadow trees
- **WHEN** a cause covers elements whose selectors all differ
- **THEN** its `instances` is the same as before this change

### Requirement: Dynamic regions name each selector once

The dynamic regions of a result (`dynamic` in `summary.json` and `findings.json`, and the regions the "page changes over time" warning names) SHALL list each selector once per side, up to five distinct selectors per side.

#### Scenario: A changing component
- **WHEN** two elements inside one shadow tree change between two runs of the baseline
- **THEN** the baseline's dynamic regions name the host's selector once

### Requirement: Symptoms are listed once per selector and kind

A result's symptoms SHALL contain each (selector, kind) pair at most once.

#### Scenario: Two overflowing elements inside one component
- **WHEN** two elements inside one shadow tree each overflow horizontally, and another element explains both
- **THEN** the symptoms list has one `overflow-x` entry for the host's selector

### Requirement: The PR comment shows one row per Report cause

The PR comment SHALL show each Report cause of a page once, however many browsers and hosts show it. Two Report causes of one result that have the same title and the same selector SHALL be two rows, not one. A cause in another result is the same row when it has the same title and selector and the same position among that result's causes with that title and selector.

#### Scenario: Two causes inside one component
- **WHEN** one result has two Report causes titled "Width differs", both with the selector `main > my-card`
- **THEN** the page's list in the comment has two rows titled "Width differs" at `main > my-card`

#### Scenario: The same cause in two browsers
- **WHEN** Firefox and WebKitGTK both have a Report cause "Width differs" at `div#target` on one page
- **THEN** the comment has one row for it, naming both browsers

### Requirement: The viewer says when instances share a selector

When a cause lists fewer selectors than it has elements (up to 50), the viewer's instances list SHALL say that some elements share a selector because they are inside one shadow tree.

#### Scenario: Three elements, one selector
- **WHEN** a cause has `count` 3 and one selector in `instances`
- **THEN** the viewer shows "3 instances" and a note that some share a selector
