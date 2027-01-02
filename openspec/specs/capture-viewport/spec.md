# capture-viewport Specification

## Purpose
Says what a capture records when an engine cannot be sized to the job's viewport, and that such an engine is still compared, with the mismatch stated (backlog B19, closed as won't do).

## Requirements

### Requirement: A capture records the viewport it got
Every capture SHALL record, in `meta.vw` and `meta.vh`, the viewport the page actually got. When that differs from the job's viewport, `meta.shotNote` SHALL say `viewport could only be sized to <W>x<H>`.

#### Scenario: WebKitGTK without a private display
- **GIVEN** a Linux machine with WebKitGTK and no `weston` on `PATH`
- **WHEN** a job with the default 1280×800 viewport captures WebKitGTK and the window can only be sized to 671×680
- **THEN** WebKitGTK's capture has `meta.vw` 671 and `meta.vh` 680, and its `meta.shotNote` contains `viewport could only be sized to 671x680`

### Requirement: An engine that could not be sized is still compared
An engine whose captures have a different viewport SHALL still be compared with the baseline for cross-engine causes. It SHALL NOT be skipped. When the layout widths differ, the result SHALL carry the warning `layout viewport differs`.

#### Scenario: Compared with a warning
- **WHEN** the WebKitGTK capture above is compared with Chrome's 1280-wide capture
- **THEN** a WebKitGTK result exists with its causes, `summary.json` does not list WebKitGTK in `skipped`, and the result's warnings contain `layout viewport differs`

#### Scenario: With a private display nothing changes
- **GIVEN** `weston` on `PATH`
- **WHEN** the same job runs
- **THEN** WebKitGTK reports 1280×800 and its captures have no viewport note
