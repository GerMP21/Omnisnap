# cli-version Specification

## Purpose
Says what `omnisnap version` prints, so a bug report or a CI log names the binary, the schema majors it writes and the model it ranks with.

## Requirements

### Requirement: The first line names the release
`omnisnap version` SHALL print `omnisnap <version>` as its first line, exactly as before, where `<version>` is the release tag the binary was built with, or `dev` for a plain build.

#### Scenario: A release build
- **WHEN** the user runs `omnisnap version` with the `v0.3.0-rc.1` binary
- **THEN** the first line of stdout is `omnisnap v0.3.0-rc.1`
- **AND** the exit code is 0

#### Scenario: Arguments are rejected
- **WHEN** the user runs `omnisnap version extra`
- **THEN** Omnisnap exits with code 1 and says that `version` takes no arguments

### Requirement: The output lists the schema versions
`omnisnap version` SHALL print one line that names every schema the binary writes, each as `<name>/<major>`: `capture`, `host`, `job`, `progress` and `summary`.

#### Scenario: Schema line
- **WHEN** the user runs `omnisnap version`
- **THEN** a line reads `schemas: capture/1 host/1 job/1 progress/1 summary/1`

### Requirement: The output names the shipped model
`omnisnap version` SHALL print one line that identifies the embedded ranking model by its training date and by the first 12 hex digits of the SHA-256 of its evaluated model file, so two binaries with different models print different lines.

#### Scenario: Model line
- **WHEN** the user runs `omnisnap version` with the model trained on 2026-11-19
- **THEN** a line starts with `model: trained 2026-11-19` and ends with a 12-character hex digest
