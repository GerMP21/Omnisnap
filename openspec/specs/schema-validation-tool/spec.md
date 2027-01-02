# schema-validation-tool Specification

## Purpose
Gives contributors one command that checks any Omnisnap artifact against the published JSON Schemas, without writing a test.

## Requirements

### Requirement: The command validates files against their schema
`go run ./internal/schema/cmd/validate <file>...` SHALL validate each file against one of the schemas in `schema/`. It picks the schema from the file's `$schema` value. Without one, it goes by the file's name in a bundle: `host.json`, `summary.json`, `<engine>-<run>.json` is a capture, and `.ndjson` is progress. `-schema <name>` overrides both. It SHALL print `ok <file>` for a valid file, or the file and the validator's errors for an invalid one.

#### Scenario: A valid bundle
- **WHEN** a contributor runs the command on `omnisnap-out/summary.json omnisnap-out/host.json`
- **THEN** it prints `ok` for each file and exits 0

#### Scenario: An invalid fixture
- **WHEN** it runs on a file from `testdata/schema/summary/invalid/`
- **THEN** it prints that file with the error and exits 1

#### Scenario: Progress stream
- **WHEN** it runs on an NDJSON progress file
- **THEN** each line is validated against the progress schema, and an invalid line is named by its line number

#### Scenario: Unknown file
- **WHEN** a file has no `$schema`, no known name and no `-schema`
- **THEN** the command says it cannot tell the schema and exits 2

### Requirement: The validator is not shipped
The JSON Schema validator SHALL NOT be linked into the `omnisnap` binary.

#### Scenario: Dependency check
- **WHEN** `go list -deps ./cmd/omnisnap` runs for linux, darwin and windows
- **THEN** `github.com/santhosh-tekuri/jsonschema/v6` is not in the list
