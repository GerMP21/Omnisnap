# job-configuration Specification

## Purpose
Defines where the settings of an `omnisnap` job come from and in which order they win (flags, the job file, the project's `omnisnap.config.json`, defaults), which viewports a job captures, and the host id it records, so that callers know which inputs can change a run in the `0.3.x` line.

## Requirements

### Requirement: Settings come from flags, the job file, the config file and defaults
A job's settings SHALL come from the command-line flags, then the job file given to `omnisnap run`, then the config file, then the built-in defaults, in that order of precedence. The config file SHALL be `omnisnap.config.json` in the working directory when it exists, or the file `--config <path>` names; with `--no-config` no config file SHALL be read. Parent directories SHALL NOT be searched, and no other file, such as an `omnisnap.json`, SHALL be read for settings.

#### Scenario: A config file in the working directory
- **GIVEN** the working directory holds an `omnisnap.config.json` with `"runs": 3`
- **WHEN** the user runs `omnisnap https://localhost:3000`
- **THEN** each engine captures each page three times, and the run names `omnisnap.config.json` as the config file it read

#### Scenario: A flag overrides the config file
- **GIVEN** an `omnisnap.config.json` with `"runs": 3`
- **WHEN** the user runs `omnisnap https://localhost:3000 --runs 1`
- **THEN** each engine captures each page once

#### Scenario: The job file overrides the config file
- **GIVEN** an `omnisnap.config.json` with `"runs": 3` and a job file with `"runs": 1`
- **WHEN** the user runs `omnisnap run job.json`
- **THEN** each engine captures each page once

#### Scenario: --no-config
- **GIVEN** an `omnisnap.config.json` with `"runs": 3`
- **WHEN** the user runs `omnisnap https://localhost:3000 --no-config`
- **THEN** the job uses the default of 2 runs

#### Scenario: A file named omnisnap.json is not a config file
- **GIVEN** the working directory holds an `omnisnap.json` with `"runs": 5` and no `omnisnap.config.json`
- **WHEN** the user runs `omnisnap https://localhost:3000`
- **THEN** the job uses the default of 2 runs, and the file is not read

#### Scenario: An invalid config file
- **GIVEN** an `omnisnap.config.json` with a field the `config/1.json` schema does not define, or a `pages` field
- **WHEN** the user runs `omnisnap https://localhost:3000`
- **THEN** the command exits 1 (usage) before discovery, naming the file and the field

### Requirement: A job captures one or more viewports
Each job SHALL capture every page at each viewport it lists: from `--viewport`, which MAY be repeated, or else the job file's or config file's `viewport` or `viewports` (1 to 8 viewports, mutually exclusive), or else the default of 1280×800 at device scale factor 1, each within the job schema's bounds.

#### Scenario: The default
- **WHEN** a job names no viewport
- **THEN** every page is captured at 1280×800, device scale factor 1

### Requirement: Each viewport of a job is its own page in the bundle
With one viewport, page slugs SHALL be as without viewports. With more than one, each page's slug SHALL end with `--<width>x<height>`, plus `-<scale>x` when the device scale factor is not 1, within the published slug pattern, and each result SHALL carry its `viewport`.

#### Scenario: A mobile width
- **WHEN** the user runs `omnisnap https://localhost:3000 --viewport 390x844`
- **THEN** every engine captures every page at 390×844 CSS px, the page's slug is unchanged, and `summary.json`'s `job.viewport` says 390×844

#### Scenario: Two viewports
- **WHEN** the user runs `omnisnap https://localhost:3000 --viewport 1280x800 --viewport 390x844`
- **THEN** every engine captures the page twice, under the slugs `localhost-3000--1280x800` and `localhost-3000--390x844`, each result's `viewport` names its viewport, and `summary.json`'s `job.viewports` lists both

#### Scenario: A viewport outside the bounds
- **WHEN** the user runs `omnisnap https://localhost:3000 --viewport 3000x800`
- **THEN** the command exits 1 (usage) before discovery, naming the accepted range

#### Scenario: The same viewport twice
- **WHEN** the user runs `omnisnap https://localhost:3000 --viewport 390x844 --viewport 390x844`
- **THEN** the command exits 1 (usage), naming the duplicate

### Requirement: A job can name its machine
With `--host-id <label>` or the job field `hostId`, the run SHALL record the label as `host.json`'s `machine.id` and as every result's `host.id`, so `omnisnap merge` uses it instead of `<os>-<arch>`. A label SHALL be 1 to 40 characters of lowercase letters, digits, `.`, `_` and `-`, starting with a letter or digit; any other label SHALL exit 1 (usage) before discovery.

#### Scenario: Two Linux machines merged
- **GIVEN** two bundles from Linux x64 machines, run with `--host-id ci-runner` and `--host-id laptop`
- **WHEN** the user runs `omnisnap merge` on both without `--rename-hosts`
- **THEN** the merged report has two hosts, `ci-runner` and `laptop`

#### Scenario: No host id
- **WHEN** a job runs without `--host-id` or `hostId`
- **THEN** `host.json` has no `machine.id`, and merge names the host `<os>-<arch>` as before
