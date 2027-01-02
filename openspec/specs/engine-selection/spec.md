# engine-selection Specification

## Purpose
Says how the engine ids a user writes in `--engines` or a job file resolve to the browsers discovery found, including `webkit` as a portable name for the platform's WebKit engine.

## Requirements

### Requirement: webkit names this platform's WebKit
In `--engines` and in a job file's `engines`, the id `webkit` SHALL resolve to one discovered WebKit-family engine: on macOS `safari`; on Linux `webkitgtk` when discovered, else `wpe`. A discovered engine is listed once, even when it is named both directly and through `webkit`.

#### Scenario: Linux with WebKitGTK
- **GIVEN** a Linux machine where discovery finds `webkitgtk` and `wpe`
- **WHEN** the user runs `omnisnap <url> --engines chrome,firefox,webkit`
- **THEN** Chrome, Firefox and WebKitGTK are captured, and WPE is not

#### Scenario: macOS
- **GIVEN** a macOS machine where discovery finds `safari`
- **WHEN** a job file lists `"engines": ["chrome", "webkit"]`
- **THEN** Chrome and Safari are captured

#### Scenario: Named twice
- **WHEN** the user passes `--engines chrome,webkitgtk,webkit` on Linux with WebKitGTK
- **THEN** WebKitGTK is captured once, and no usage error is reported

### Requirement: Bundles record the resolved id
A bundle SHALL never contain the id `webkit` for an engine that ran. Its captures, `host.json`, `summary.json` and progress events SHALL use the resolved id (`webkitgtk`, `wpe` or `safari`).

#### Scenario: Resolved in the summary
- **WHEN** `--engines chrome,webkit` runs on Linux with WebKitGTK
- **THEN** the capture files are named `webkitgtk-a.json` and `webkitgtk-b.json`, and every result's `engine.engine` is `webkitgtk`

### Requirement: An alias with no engine is skipped with a reason
When `webkit` resolves to no discovered engine, the job SHALL list it in `skipped` with a reason that names the WebKit engines looked for on that platform. It SHALL NOT be reported as a usage error.

#### Scenario: Windows
- **GIVEN** a Windows machine
- **WHEN** the user runs `omnisnap <url> --engines chrome,firefox,webkit`
- **THEN** Chrome and Firefox are captured, the run exits 0, and `summary.json`'s `skipped` has `webkit` with a reason saying that no WebKit engine runs on Windows
