# branded-warm-profiles Specification

## Purpose
Decides when a branded browser (Brave, Edge) gets a warmed template profile, so that it captures with its blocking lists loaded, and how the user is told that a run warms and reaches the network.

## Requirements

### Requirement: A run warms Brave and Edge on first use
When a capture job includes Brave or Edge, the job is not neutral, and no fresh template exists for that browser's major version, Omnisnap SHALL build the template before the first capture browser launches. That engine's captures then use a copy of it. A template is fresh for 7 days and for one browser major version.

#### Scenario: First run with Brave
- **GIVEN** Brave is installed and the cache holds no Brave template
- **WHEN** the user runs `omnisnap <url>`
- **THEN** Omnisnap warms Brave before it launches any capture browser
- **AND** Brave's captures run from a copy of the new template

#### Scenario: A fresh template is reused
- **GIVEN** a Brave template warmed 2 days ago for the installed major version
- **WHEN** the user runs `omnisnap <url>`
- **THEN** no warm happens and Brave's captures use a copy of that template

#### Scenario: Other browsers never warm
- **WHEN** a job includes Chrome, Chromium, Firefox, WebKitGTK and no branded browser
- **THEN** no warm happens and no page outside the job is visited

### Requirement: The user is told before a run warms
Before a warm starts, Omnisnap SHALL print a line that names the browser and its version, the pages it visits, and about how long it takes: on stdout, or on stderr under `--quiet`. With `--json`, it SHALL instead emit a `warm` progress event with status `started`, and later one with `done` or `failed`. Consumers that do not know the type ignore it.

#### Scenario: TTY message
- **WHEN** a run without `--json` warms Edge 157
- **THEN** stdout shows a line naming Edge 157, `https://example.com/` and `https://www.wikipedia.org/`, and the expected duration

#### Scenario: Quiet run
- **WHEN** a run with `--quiet` warms Edge
- **THEN** the same line appears on stderr

#### Scenario: JSON progress
- **WHEN** a run with `--json` warms Brave
- **THEN** stdout carries a `warm` event with `engine: "brave"` and `status: "started"`, then one with `status: "done"`
- **AND** every line validates against `https://omnisnap.org/schema/progress/1.json`

### Requirement: A failed warm does not stop the run
When a warm fails (no page loaded, the browser did not start, or a timeout), Omnisnap SHALL save no template, emit the `warm` event with status `failed` and the reason, and capture that engine from a fresh profile. The job's exit code SHALL not change because of the failed warm.

#### Scenario: Offline machine
- **GIVEN** a machine with no network access and no Brave template
- **WHEN** the user runs `omnisnap <local url>` with Brave installed
- **THEN** the warm fails, no template is written, and Brave is captured from a fresh profile
- **AND** `host.json` records Brave's profile as `fresh`

### Requirement: A neutral job never warms
A job with `neutral: true` or `--neutral` SHALL NOT warm any browser.

#### Scenario: Neutral run with no template
- **GIVEN** no Brave template
- **WHEN** the user runs `omnisnap <url> --neutral`
- **THEN** no warm happens and no page outside the job is visited

### Requirement: An interrupt during a warm ends the run
An interrupt (Ctrl-C, SIGTERM) during a warm SHALL close the warming browser, save no template, and end the run with exit code 4 and no `summary.json`, like any other interrupt.

#### Scenario: Ctrl-C while warming
- **WHEN** the user presses Ctrl-C while Brave is warming
- **THEN** Omnisnap exits 4, no Brave process is left, and the cache holds no new Brave template
