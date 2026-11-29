# Spec Delta

## Purpose

Defines which absolute path forms Windows discovery reads when it looks for browsers on `PATH` and in the registry, and what it does with a UNC path to a network share, so that no path is silently read from the wrong place.

## ADDED Requirements

### Requirement: Drive-letter paths are read from their drive
On Windows, discovery SHALL read a `PATH` entry or a registry path that starts with a drive letter (`C:\...`) from that drive.

#### Scenario: A portable browser on PATH
- **GIVEN** `PATH` holds `D:\Portable` and `D:\Portable\chrome.exe` exists
- **WHEN** discovery runs on Windows
- **THEN** it lists Chrome with executable `D:\Portable\chrome.exe` and source `path`

### Requirement: UNC paths are skipped without network access
On Windows, discovery SHALL skip a `PATH` entry or a registry path that names a network share (`\\server\share\...`, or `//server/share/...`) without opening, reading or resolving anything on the share, and SHALL NOT read it as a path on the current drive.

#### Scenario: A browser on a network share
- **GIVEN** `PATH` holds `\\server\share\bin`, which holds `chrome.exe`, and no other Chrome is installed
- **WHEN** discovery runs on Windows
- **THEN** Chrome is not listed
- **AND** no file under `\server\share\` on the current drive is read, and no request is made to `server`

#### Scenario: Other PATH entries still count
- **GIVEN** `PATH` is `\\server\share\bin;C:\Portable`, and `C:\Portable\firefox.exe` exists
- **WHEN** discovery runs on Windows
- **THEN** Firefox is listed from `C:\Portable\firefox.exe`

#### Scenario: An unreachable share does not slow discovery
- **GIVEN** `PATH` holds a UNC entry whose server does not answer
- **WHEN** discovery runs on Windows
- **THEN** it finishes within its usual time budget, because the entry is never accessed
