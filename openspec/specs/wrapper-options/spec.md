# wrapper-options Specification

## Purpose
Defines the options the npm and PyPI wrappers' `run()` accept and how each one reaches the binary, and how the wrappers' hand-written types are kept in step with the summary schema.

## Requirements

### Requirement: The wrappers can set the live-browser cap
npm `run()` SHALL accept `maxBrowsers` and PyPI `run()` SHALL accept `max_browsers`. When it is set, the wrapper SHALL pass `--max-browsers <value>` to the binary; when it is not set, no `--max-browsers` argument is passed and the binary's default (3) applies. The value is passed as given: the binary validates it.

#### Scenario: npm with a cap
- **WHEN** a test suite calls `run({ pages: ['http://localhost:3000/'], maxBrowsers: 2 })`
- **THEN** the binary is run with `--max-browsers 2`

#### Scenario: Python without a cap
- **WHEN** a test suite calls `run(["http://localhost:3000/"])`
- **THEN** the binary's arguments contain no `--max-browsers`, exactly as before this change

#### Scenario: An invalid cap
- **WHEN** a test suite calls `run(pages=[...], max_browsers=0)`
- **THEN** the call raises the wrapper's typed error with the binary's exit code 1 and its stderr, which names the flag

### Requirement: The wrappers can ask for neutral mode
npm `run()` and PyPI `run()` SHALL accept `neutral`. When it is set, the wrapper SHALL write it as the job file's `neutral` field; when it is not set, the job file has no `neutral` field.

#### Scenario: neutral set
- **WHEN** a test suite calls `run({ pages: ['http://localhost:3000/'], neutral: true })`
- **THEN** the job file the wrapper writes holds `"neutral": true`, and the binary is run with that job file

#### Scenario: neutral not set
- **WHEN** a test suite calls `run(pages=["http://localhost:3000/"])`
- **THEN** the job file holds no `neutral` field

### Requirement: Existing calls are unchanged
A `run()` call that uses none of the new options SHALL write the same job file and pass the same arguments as before this change.

#### Scenario: A call from v0.2.0-rc.5
- **GIVEN** a test suite written against `v0.2.0-rc.5` that calls `run({ pages, engines, allowSmallPages: true })`
- **WHEN** it runs against this change
- **THEN** the job file and the argument list are identical to rc.5's

### Requirement: The npm working directory option is documented
The npm README SHALL document `cwd`: the directory the binary is started in. It SHALL say that `out` and the job file path are resolved against the calling process's working directory, not against `cwd`.

#### Scenario: Reading the npm README
- **WHEN** a user reads the options of `run()` in `packages/npm/omnisnap/README.md`
- **THEN** `cwd`, `maxBrowsers` and `neutral` are listed with what they do

### Requirement: Wrapper types match the summary schema
The TypeScript declarations and the Python `TypedDict`s SHALL be hand-written, and their headers SHALL say so. A test in each wrapper SHALL fail when the field names of `Summary`, `Result` or `Cause` differ from the properties of the matching object in `schema/summary.schema.json`, naming the type and the field.

#### Scenario: A schema field added without the types
- **GIVEN** a new optional property added to `cause` in `schema/summary.schema.json`
- **WHEN** the npm and Python wrapper tests run
- **THEN** both fail, naming `Cause` and the new property

#### Scenario: The types today
- **WHEN** the tests run after this change
- **THEN** they pass: `blockedBy` is declared on `Cause` in both wrappers, and `kbDetail` on the Python `Cause`

#### Scenario: The headers
- **WHEN** a reader opens `index.d.ts` or `types.py`
- **THEN** the header says the file is written by hand and checked against `schema/summary.schema.json` by a test, and names no generator
