# resume-retry Specification

## Purpose
Defines what `--resume` skips when a job is run again into the same output directory, and what `--retry-failed` takes again: unreachable pages, and the failed or skipped captures of a page that loaded.

## Requirements

### Requirement: Resume skips pages attempted to the end
With `--resume` and without `--retry-failed`, Omnisnap SHALL skip a page when every engine of the job was attempted to the end on it (each run captured or failed, or run a failed), and SHALL skip a page marked unreachable. A skipped page's files are left untouched.

#### Scenario: A page with a failed capture is skipped without --retry-failed
- **GIVEN** a bundle with `runs: 2` where page `example.com` has `chrome-a`, `chrome-b` and `firefox-a` captures and `firefox-b.error.txt`
- **WHEN** the user runs the same job with `--resume`
- **THEN** no browser opens `example.com`
- **AND** the progress output says the page was skipped as already done

#### Scenario: An unreachable page is skipped without --retry-failed
- **GIVEN** a bundle where page `example.com` is marked unreachable
- **WHEN** the user runs the same job with `--resume`
- **THEN** no browser opens `example.com`

### Requirement: Retry-failed takes failed captures again
With `--resume --retry-failed`, Omnisnap SHALL capture again, on a page that loaded, every capture that has an error file (a failed capture, or one skipped after a crash) and every later run that the failure skipped. Captures that finished SHALL be kept and not taken again.

#### Scenario: One failed capture of a reachable page
- **GIVEN** a bundle with `runs: 2` where page `example.com` has `chrome-a`, `chrome-b` and `firefox-a` captures and `firefox-b.error.txt`
- **WHEN** the user runs the same job with `--resume --retry-failed`
- **THEN** only Firefox opens `example.com`, for run b
- **AND** when run b succeeds, `firefox-b.json` replaces `firefox-b.error.txt`, and the existing `chrome-a`, `chrome-b` and `firefox-a` files are unchanged

#### Scenario: A failed run a and the run b it skipped
- **GIVEN** a bundle with `runs: 2` where Firefox's run a failed on `example.com`, so `firefox-a.error.txt` exists and there is no `firefox-b` file
- **WHEN** the user runs the same job with `--resume --retry-failed` and Firefox loads the page this time
- **THEN** Firefox captures run a and then run b of `example.com`

#### Scenario: Captures skipped after a lost engine
- **GIVEN** a bundle where a crash took WebKitGTK out of the job and its later captures were recorded as skipped error files
- **WHEN** the user runs the same job with `--resume --retry-failed`
- **THEN** WebKitGTK captures the pages it skipped, and no other engine recaptures a page it already captured

#### Scenario: The capture fails again
- **GIVEN** a bundle where `firefox-a.error.txt` exists for `example.com`
- **WHEN** the user runs the same job with `--resume --retry-failed` and Firefox fails again
- **THEN** `firefox-a.error.txt` holds the new error, and the job still exits 0 when other captures succeeded

### Requirement: Retry-failed takes unreachable pages again
With `--resume --retry-failed`, Omnisnap SHALL capture a page marked unreachable again, starting with the baseline's run a, as for a page never captured.

#### Scenario: An unreachable page is retried
- **GIVEN** a bundle where page `example.com` is marked unreachable because the baseline timed out
- **WHEN** the user runs the same job with `--resume --retry-failed` and the page loads
- **THEN** every engine captures every run of `example.com`, and the page is no longer marked unreachable

### Requirement: Retry-failed without resume changes nothing
`--retry-failed` SHALL only change what `--resume` skips. Without `--resume`, every page is captured from scratch, as today.

#### Scenario: Retry-failed alone
- **WHEN** the user runs a job with `--retry-failed` and without `--resume`
- **THEN** every page is captured in every engine, as without the flag

### Requirement: The help and the docs describe the flag the same way
The `--retry-failed` line in `omnisnap --help`, the README's flags table and the capture spec SHALL say that the flag retries failed captures and unreachable pages, with `--resume`.

#### Scenario: Reading the help line
- **WHEN** the user runs `omnisnap --help`
- **THEN** the `--retry-failed` line names both failed captures and unreachable pages
