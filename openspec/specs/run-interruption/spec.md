# run-interruption Specification

## Purpose
Defines how an `omnisnap` command ends when the user or the system stops it with an interrupt: the exit code a caller sees, what is left on disk, and how the job is finished afterwards.

## Requirements

### Requirement: An interrupt has its own exit code
A command that stops because of an interrupt (Ctrl-C, SIGINT, SIGTERM or SIGHUP on Unix; Ctrl-C or Ctrl-Break on Windows) SHALL exit with code 130, on every operating system, wherever the interrupt arrives: while engines launch, between engine groups, before or during a page's captures, or during an install's download.

#### Scenario: Ctrl-C between engine groups
- **GIVEN** a job with five engines and `--max-browsers 3`
- **WHEN** the user presses Ctrl-C after the first group's captures and before the second group launches
- **THEN** `omnisnap` exits 130

#### Scenario: Interrupted while the baseline launches
- **WHEN** a SIGTERM arrives while the baseline browser is launching
- **THEN** `omnisnap` exits 130, not 2 ("no usable browsers")

#### Scenario: Interrupted during an install
- **WHEN** the user presses Ctrl-C while `omnisnap install firefox` downloads
- **THEN** it exits 130 and the partial download stays in `downloads/` for the next attempt to resume

### Requirement: Exit code 4 means only an internal error
Exit code 4 SHALL be returned only for an internal error, a bug whose message asks for a report, and never for an interrupt.

#### Scenario: A bug
- **GIVEN** a run that hits an internal error with no interrupt
- **WHEN** it ends
- **THEN** it exits 4 and its message asks for a report

### Requirement: An interrupted run leaves a resumable bundle and no summary
An interrupted `omnisnap <url>` or `omnisnap run` SHALL close every browser it launched, SHALL NOT write `summary.json`, and SHALL leave the captures it finished so that `--resume` completes the job. Under `--json`, the last event SHALL be an `error` event that says the run was interrupted.

#### Scenario: Resume after Ctrl-C
- **GIVEN** a job interrupted with Ctrl-C after two of four pages
- **WHEN** the user runs the same command with `--resume`
- **THEN** only the remaining pages are captured, and the job writes its `summary.json` and exits 0

#### Scenario: Progress stream of an interrupted run
- **GIVEN** a run with `--json`
- **WHEN** it is interrupted
- **THEN** the last line is an `error` event whose message says the run was interrupted, and no `done` event is written
