# report-viewer Specification

## Purpose
Says how the HTML report numbers the boxes it draws on the screenshots, so that they match the cause list, and which keyboard shortcuts it offers.

## Requirements

### Requirement: Boxes are numbered like the cause list

Each box the viewer draws on a screenshot SHALL show the number of its cause, and the cause list SHALL show the same number next to the cause. Numbers SHALL count a result's causes in list order: the Report causes first, then the Info causes, starting at 1. Only a cause's own box SHALL be drawn, not boxes for its other instances.

#### Scenario: Two causes
- **WHEN** a result has one Report cause and one Info cause, each with a box on both sides
- **THEN** both screenshots show a box labelled 1 and a box labelled 2, and the list shows 1 before the Report cause and 2 before the Info cause

### Requirement: Result shortcuts leave focused controls alone

The `j`, `k`, Home and End shortcuts SHALL move between results only when the focus is not in a text field, editable content, a `<select>` or a screenshot pane, and no Ctrl, Meta or Alt key is held.

#### Scenario: The host selector has focus
- **WHEN** the host `<select>` has focus and the user presses `j` or End
- **THEN** the focused result does not change, and the select handles the key

#### Scenario: A pane has focus
- **WHEN** a screenshot pane has focus and the user presses End
- **THEN** the pane scrolls and the focused result does not change

#### Scenario: Ctrl+End
- **WHEN** the page has focus and the user presses Ctrl+End
- **THEN** the focused result does not change
