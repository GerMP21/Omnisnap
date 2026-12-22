# install-recovery Specification

## Purpose
Defines how `omnisnap install firefox` and `omnisnap uninstall firefox` recover when the machine gets in the way: a file held during the last move into the cache, a cache directory that does not exist yet, and an install killed before its marker was written.

## Requirements

### Requirement: A held file during the move into the cache is retried on Windows
On Windows, when moving the unpacked browser into its version directory fails with "access denied" or "sharing violation", the install SHALL retry the move for a bounded time of about five seconds. If the move still fails, the install SHALL fail with the original error and leave nothing in the version directory.

#### Scenario: A scan releases the files in time
- **GIVEN** a file in the unpacked browser is held open by another process when the move starts, and released after 200 ms
- **WHEN** `omnisnap install firefox` moves the browser into the cache on Windows
- **THEN** the install completes and `omnisnap browsers` lists the cached Firefox

#### Scenario: The files stay held
- **GIVEN** a file in the unpacked browser is held open for the whole install
- **WHEN** the move is attempted on Windows
- **THEN** the install fails within about five seconds with an error naming the move into the cache and the operating system's "access denied" error
- **AND** the version directory holds no browser and no `omnisnap-source.json`

### Requirement: Other move errors fail at once
A failed move into the cache that is not "access denied" or "sharing violation" on Windows, and any failed move on Linux or macOS, SHALL fail the install at once, without retrying.

#### Scenario: A missing source on Linux
- **WHEN** the move into the cache fails on Linux
- **THEN** the install fails on the first attempt with the move's error

### Requirement: The free-space check runs on a first install
Before downloading, the install SHALL measure the free space of the cache directory, or of its nearest existing parent when the cache directory does not exist yet, and SHALL refuse to start when that space is below the per-OS estimate. Only when no parent can be measured SHALL the install go on without the check.

#### Scenario: A first install on a nearly full disk
- **GIVEN** a machine where Omnisnap's cache directory does not exist yet, and the disk holding its parent has less free space than the estimate
- **WHEN** a user runs `omnisnap install firefox`
- **THEN** the install fails before downloading, and the error states the free space and the space needed
- **AND** nothing is written under the cache directory

#### Scenario: A first install with enough space
- **GIVEN** the cache directory does not exist yet and its parent's disk has enough free space
- **WHEN** a user runs `omnisnap install firefox`
- **THEN** the free-space check passes and the install proceeds to the download

### Requirement: An install is present only with its marker
`omnisnap install firefox` SHALL report a version as already installed only when its version directory holds a valid `omnisnap-source.json` and the browser's executable. A version directory without both SHALL be removed and installed again.

#### Scenario: A kill left the browser without its marker
- **GIVEN** a version directory holding the browser but no `omnisnap-source.json`, as a kill between the move and the marker leaves it
- **WHEN** a user runs `omnisnap install firefox` for that version
- **THEN** the install downloads, verifies and installs it again, writes the marker, and prints that it installed it, not that it was already installed
- **AND** `omnisnap browsers` lists it afterwards

#### Scenario: A complete install
- **GIVEN** a version directory with a valid marker and the browser's executable
- **WHEN** a user runs `omnisnap install firefox` for that version
- **THEN** it prints that the version is already installed and downloads nothing

### Requirement: The marker is never half written
The install SHALL write `omnisnap-source.json` so that a kill during the write leaves either no marker or the complete one.

#### Scenario: A kill during the marker's write
- **GIVEN** the install is killed while it writes the marker
- **WHEN** discovery or the next install reads the version directory
- **THEN** the directory has either no `omnisnap-source.json` or a complete, valid one

### Requirement: Uninstall removes every leftover of an install
`omnisnap uninstall firefox` SHALL remove every cached Firefox build, with or without a marker, the downloads, and the temporary directories an interrupted install left in the cache. It SHALL report what it removed, and SHALL say that nothing is installed only when none of these exist.

#### Scenario: Only leftovers are present
- **GIVEN** the cache holds a version directory without a marker and an `install-*` temporary directory, and no complete install
- **WHEN** a user runs `omnisnap uninstall firefox`
- **THEN** both are removed, the command exits 0 and its output says that it removed leftovers of an interrupted install
- **AND** the cache's `firefox/`, `downloads/` and `install-*` entries are gone

#### Scenario: Nothing is in the cache
- **GIVEN** the cache holds no Firefox build, download or temporary directory
- **WHEN** a user runs `omnisnap uninstall firefox`
- **THEN** it prints that no Firefox is installed by Omnisnap and exits 0
