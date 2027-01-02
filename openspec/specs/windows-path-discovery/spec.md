# windows-path-discovery Specification

## Purpose
Defines which absolute path forms Windows discovery reads when it looks for browsers on `PATH` and in the registry, and what it does with a UNC path to a network share, so that no path is silently read from the wrong place.

## Requirements

### Requirement: Drive-letter paths are read from their drive
On Windows, discovery SHALL read a `PATH` entry or a registry path that starts with a drive letter (`C:\...`) from that drive.

#### Scenario: A portable browser on PATH
- **GIVEN** `PATH` holds `D:\Portable` and `D:\Portable\chrome.exe` exists
- **WHEN** discovery runs on Windows
- **THEN** it lists Chrome with executable `D:\Portable\chrome.exe` and source `path`

### Requirement: UNC paths are read from their share
On Windows, discovery SHALL read a `PATH` entry or a registry path that names a network share (`\\server\share\...`, or `//server/share/...`) from that share, and SHALL NOT read it as a path on the current drive. The browser's executable SHALL be reported in the form it was found in (`\\server\share\...`).

#### Scenario: A browser on a network share
- **GIVEN** `PATH` holds `\\server\share\bin`, which holds `chrome.exe`, and no other Chrome is installed
- **WHEN** discovery runs on Windows
- **THEN** Chrome is listed with executable `\\server\share\bin\chrome.exe` and source `path`
- **AND** no file under `\server\share\` on the current drive is read

#### Scenario: Other PATH entries still count
- **GIVEN** `PATH` is `\\server\share\bin;C:\Portable`, and `C:\Portable\firefox.exe` exists
- **WHEN** discovery runs on Windows
- **THEN** Firefox is listed from `C:\Portable\firefox.exe`

### Requirement: Share lookups are bounded in time
On Windows, discovery SHALL bound the time it waits on network shares: each lookup on a share SHALL give up after a short timeout, a server whose lookup timed out SHALL NOT be asked again in the same discovery, and all share lookups together SHALL wait no longer than a fixed budget that keeps discovery within its time budget. A lookup that gives up SHALL count as "not found".

#### Scenario: An unreachable share does not slow discovery
- **GIVEN** `PATH` holds a UNC entry whose server does not answer
- **WHEN** discovery runs on Windows
- **THEN** it finishes within its usual time budget, and no browser is listed from that entry

#### Scenario: One dead server is asked once
- **GIVEN** `PATH` holds a UNC entry whose server does not answer, and discovery looks for several browsers there
- **WHEN** the first lookup on that server times out
- **THEN** the lookups for the other browsers on that server give up at once, without waiting again
