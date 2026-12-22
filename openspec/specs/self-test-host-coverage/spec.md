# self-test-host-coverage Specification

## Purpose
Defines what the reusable-workflow self-test proves about each operating system before a release reaches npm and PyPI: every host in the merged report contributed a successful capture of the page the test expects to compare, not only a bundle.

## Requirements

### Requirement: Every host captures the compared page
The reusable-workflow self-test SHALL fail unless, in its merged `summary.json`, each of the Linux, Windows and macOS hosts has at least one result whose page URL is the planted `03-overflow.html` it serves, with status `ok` or `diverged`.

#### Scenario: Windows captures nothing
- **GIVEN** a release binary that fails every capture on Windows, while Linux and macOS capture normally and the planted finding reaches the comment from them
- **WHEN** the reusable-workflow self-test runs for that release
- **THEN** its assert job fails
- **AND** the release run publishes nothing to npm or PyPI

#### Scenario: Every host captures
- **GIVEN** each of the three hosts has a result for `03-overflow.html` with status `ok`
- **WHEN** the assert job runs
- **THEN** this check passes

#### Scenario: A host with only failed results
- **GIVEN** the macOS host's only results for `03-overflow.html` have status `failed`
- **WHEN** the assert job runs
- **THEN** it fails

### Requirement: The failure names the hosts that captured nothing
When the host check fails, the self-test SHALL report each operating system that has no successful result for `03-overflow.html`, with the statuses its results did have.

#### Scenario: The error names Windows
- **GIVEN** the Windows host's results for `03-overflow.html` all have status `failed`
- **WHEN** the assert job fails
- **THEN** its error annotation names `windows` and the status `failed`

### Requirement: The existing assertions stay
The host check SHALL be added to the self-test's existing assertions: three hosts in the merged report, the comment's marker and the planted finding `table#target`, and no capture left unpainted.

#### Scenario: Three hosts but no finding
- **GIVEN** every host captured `03-overflow.html`, but the comment does not contain `table#target`
- **WHEN** the assert job runs
- **THEN** it fails, as it does today
