# progress-warnings Specification

## Purpose
Defines the `warning` progress event of `--json` runs and which messages it carries, so that a caller reading the progress stream sees what a person reading the human output sees.

## Requirements

### Requirement: Human-only warnings are also progress events
Under `--json`, every message that a run prints as a warning, hint or skip note in its human output SHALL also be written as a progress event `{"ts", "type": "warning", "message"}`, with `engine` when the message is about one engine and `page` (the slug) when it is about one page. This SHALL cover the font check's warnings, engines skipped before the run, the single-family hint, and the pages `--resume` skips. The human output SHALL NOT change.

#### Scenario: A skipped engine
- **GIVEN** a run with `--json` that asks for `--engines chrome,brave` on a machine without Brave
- **WHEN** the run starts
- **THEN** the stream holds a `warning` event with `engine` `brave` and a message that says it was skipped and why

#### Scenario: A page skipped by --resume
- **GIVEN** a run with `--json --resume` on a bundle where page `a` is already captured
- **WHEN** the run reaches page `a`
- **THEN** the stream holds a `warning` event with `page` `a`

### Requirement: The warning event is in the progress schema
`progress/1.json` SHALL list `warning` as a known event type, with `message` required and `engine` and `page` optional. Consumers that do not know the type SHALL still be able to ignore it, as the schema already requires for unknown types.

#### Scenario: Validation
- **GIVEN** a `--json` stream that holds `warning` events
- **WHEN** each line is validated against `progress/1.json`
- **THEN** every line is valid
