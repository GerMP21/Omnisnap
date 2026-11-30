# Spec Delta

## Purpose

Defines where the settings of an `omnisnap` job come from, in which order they win, and that one job captures one viewport, so that callers know which inputs can change a run in the `0.3.x` line.

## ADDED Requirements

### Requirement: Settings come from flags, the job file and defaults only
A job's settings SHALL come from the command-line flags, then the job file given to `omnisnap run`, then the built-in defaults, in that order of precedence. No other file, such as an `omnisnap.json` in the working directory or the project, SHALL be read for settings.

#### Scenario: A file named omnisnap.json in the project
- **GIVEN** the working directory holds an `omnisnap.json` with `"runs": 5`
- **WHEN** the user runs `omnisnap https://localhost:3000`
- **THEN** the job uses the default of 2 runs, and the file is not read

#### Scenario: A flag overrides the job file
- **GIVEN** a job file with `"runs": 1`
- **WHEN** the user runs `omnisnap run job.json --runs 2`
- **THEN** each engine captures each page twice

### Requirement: A job captures one viewport
Each job SHALL capture every page at one viewport, taken from `--viewport`, the job file's `viewport`, or the default of 1280×800 at device scale factor 1, within the job schema's bounds. Capturing several viewports SHALL take one job per viewport.

#### Scenario: A mobile width
- **WHEN** the user runs `omnisnap https://localhost:3000 --viewport 390x844`
- **THEN** every engine captures every page at 390×844 CSS px, and `summary.json`'s `job.viewport` says so

#### Scenario: A viewport outside the bounds
- **WHEN** the user runs `omnisnap https://localhost:3000 --viewport 3000x800`
- **THEN** the command exits 1 (usage) before discovery, naming the accepted range
