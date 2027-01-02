# host-engine-record Specification

## Purpose
Says what a bundle records about each engine's profile and blocking components, so a reader can tell whether a branded browser captured with its lists loaded and which lists they were.

## Requirements

### Requirement: The profile records how the engine really started
Each engine entry in `host.json`, in `summary.json`'s hosts and in each result's `engine` SHALL carry `profile`. It is `warm` when the engine's profile was a copy of a warmed template, else `neutral` when the job is neutral, else `fresh`.

#### Scenario: A warmed Brave
- **GIVEN** a fresh Brave template exists
- **WHEN** a job captures Brave without `--neutral`
- **THEN** Brave's entry in `host.json` has `"profile": "warm"`, and so does every Brave result's `engine.profile` in `summary.json`

#### Scenario: Chrome stays fresh
- **WHEN** the same job captures Chrome
- **THEN** Chrome's entry has `"profile": "fresh"`

#### Scenario: A neutral job without a template
- **GIVEN** no Brave template
- **WHEN** the user runs the job with `--neutral`
- **THEN** every engine's entry has `"profile": "neutral"`

### Requirement: A warmed engine lists its blocking components
An engine entry whose profile is `warm` SHALL carry `components`: the blocking-list and component versions found in the template when it was warmed, each as `{name, version}`. The field SHALL be absent for other profiles and empty when none was found. It is optional in `https://omnisnap.org/schema/host/1.json`, so every bundle that validated before still validates.

#### Scenario: Edge's tracking-prevention lists
- **GIVEN** an Edge template whose profile holds the Trust Protection Lists component at version `1.0.0.62`
- **WHEN** a job captures Edge from it
- **THEN** Edge's entry in `host.json` has `components` with one item whose `version` is `1.0.0.62`

#### Scenario: Older bundles stay valid
- **WHEN** a `host.json` written by `v0.2.0-rc.5` is validated against the host schema of this change
- **THEN** it is valid
