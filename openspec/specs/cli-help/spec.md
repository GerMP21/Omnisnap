# cli-help Specification

## Purpose
Defines what `--help` and `-h` do on `omnisnap` and on each of its subcommands, so a user who asks a command for help gets its usage and not an unrelated error.

## Requirements

### Requirement: Every subcommand answers --help with its usage
`omnisnap <command> --help` and `omnisnap <command> -h` SHALL print that command's usage on stdout and exit 0, for every command: `run`, `report`, `merge`, `comment`, `browsers`, `check-fonts`, `warm`, `install`, `uninstall` and `version`. Nothing else SHALL happen: no discovery, no browser launch, no file read or written.

#### Scenario: Help for merge
- **WHEN** the user runs `omnisnap merge --help`
- **THEN** stdout holds the `merge` usage line with `-o <merged-dir>` and `--rename-hosts`
- **AND** the exit code is 0 and stderr is empty

#### Scenario: Help for warm is not read as a browser name
- **WHEN** the user runs `omnisnap warm --help`
- **THEN** stdout holds the `warm` usage line, the exit code is 0, and no message says `--help is not installed`

#### Scenario: Help for run, with other arguments
- **WHEN** the user runs `omnisnap run job.json --help`
- **THEN** stdout holds the usage of `run` with its flags, the exit code is 0, and `job.json` is not read

#### Scenario: Short form
- **WHEN** the user runs `omnisnap install -h`
- **THEN** the output and exit code are the same as for `omnisnap install --help`

### Requirement: Help on a URL capture prints the capture usage
`omnisnap <url> --help` SHALL print the top-level usage on stdout and exit 0 without capturing anything.

#### Scenario: A URL and --help
- **WHEN** the user runs `omnisnap https://example.com/ --help`
- **THEN** stdout holds the top-level usage, the exit code is 0, and no browser is launched

### Requirement: Help runs no cleanup
Asking for help SHALL NOT run the sweep for leftovers of a previous run, exactly as `omnisnap --help` and `omnisnap version` do not today: help reads nothing and changes nothing.

#### Scenario: Help leaves a leftover for the next real command
- **GIVEN** a temporary profile left behind by an Omnisnap run that was killed
- **WHEN** the user runs `omnisnap merge --help`
- **THEN** the leftover is still there afterwards, and the next `omnisnap run` sweeps it as today

### Requirement: The usage lists every flag
The top-level usage and each command's usage SHALL list every flag the command accepts, with its default where it has one.

#### Scenario: The comment limit is listed
- **WHEN** the user runs `omnisnap --help`
- **THEN** the `comment` line lists `--limit N` next to `--report-url` and `--run-url`

#### Scenario: A flag added later is listed
- **GIVEN** a flag that a command accepts
- **WHEN** the help text is compared with the command's flag definitions in a test
- **THEN** the flag appears in the help text, and the test fails if it does not

### Requirement: Usage errors keep exit code 1
A wrong argument that is not a help request SHALL still be a usage error: a one-line message on stderr and exit code 1, as today.

#### Scenario: An unknown flag on merge
- **WHEN** the user runs `omnisnap merge --bogus a b -o out`
- **THEN** stderr names `--bogus` and the exit code is 1
