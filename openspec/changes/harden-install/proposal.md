# Proposal

## Why

The pre-release review of PR #20 (2026-11-26) and the release review before `v0.2.0-rc.1` found four ways `omnisnap install firefox` and Windows discovery fail on real machines but not on the CI runners: backlog B9, B10, B11 and B14. The documentation audit of 2026-11-29 (History ZANZIBAR-93) checked them against `44d8299`, and all four are still in the code:

- **B9.** An antivirus scan can fail the last move into the cache. `finalize` (`internal/install/install.go:221`) renames once, and on a real Windows machine a scan of the freshly unpacked files can hold them for a moment, so the rename fails with "Access is denied". The runners have no real-time scanning, and `fix-windows-firefox-install` task 6.2, which was to check it, was replaced by CI checks.
- **B10.** On a first install, the usual case, the free-space check never runs. `freeDisk(cache)` (`install.go:100`) is called before the cache directory exists, the error is ignored, and a nearly full disk fails part-way through unpacking.
- **B11.** A kill after the move and before `omnisnap-source.json` is written leaves an install that nothing can see or remove. `install` says "already installed", discovery does not list it, and `uninstall` says nothing is installed.
- **B14.** A `\\server\share\...` entry on `PATH` is read from the current drive (`\server\share\...`), so discovery silently looks in the wrong place.

The owner put this work into `v0.3.0-rc.1` (2026-11-29), so it ships before the stable `v0.3.0`.

## What Changes

- **The move into the cache retries a held file (B9).** On Windows, a move that fails with `ERROR_ACCESS_DENIED` or `ERROR_SHARING_VIOLATION` is retried for a short, bounded time (about five seconds). If it still fails, the install fails with the original error. Other errors, and every error on Linux and macOS, fail at once, as today.
- **The free-space check runs on a first install (B10).** The check measures the nearest existing parent of the cache directory. When even that reading fails, the install goes on without the check, as it does today when the server gives no size.
- **"Already installed" needs the marker (B11).** An install counts as present only when its `omnisnap-source.json` is valid and its browser is there. A version directory without a valid marker is removed and installed again. The marker is written atomically, so a kill can no longer leave half a marker.
- **`uninstall` removes every leftover (B11).** `omnisnap uninstall firefox` also removes version directories without a marker and `install-*` temporary directories left by a killed install, and reports what it removed. It no longer answers "no Firefox installed" while such files exist.
- **UNC paths are read from their share (B14).** Discovery on Windows reads a `PATH` entry or a registry path that starts with `\\` (or `//`) from that network share, instead of from the current drive, and reports the executable as `\\server\share\...`. Lookups on shares are bounded in time (100 ms each, a server that timed out is not asked again, 200 ms for all shares together), so an unreachable share cannot push discovery past its 300 ms budget. The owner chose support over skipping on 2026-11-30 (design.md, decision 4).

No flag, exit code, schema, progress event, Action input or wrapper API changes. Output changes: `uninstall` can report leftovers it removed, and `install` can now install where it used to say "already installed" for a broken directory.

## Capabilities

### New Capabilities

- `install-recovery`: how `omnisnap install firefox` and `uninstall firefox` behave when the machine gets in the way: a held file during the last move, a cache directory that does not exist yet, and an install killed before its marker was written.
- `windows-path-discovery`: which absolute path forms Windows discovery reads from `PATH` and the registry, and what it does with a UNC path.

### Modified Capabilities

None. The `firefox-install` capability (change `fix-windows-firefox-install`) keeps its requirements: its "Disk space covers the unpacked browser" still holds, and `install-recovery` adds that the check also runs before the cache directory exists, and how an install recovers from a held file or a kill. Those rules go in their own capability because they apply to every OS and to `uninstall` too. The normative project specs are updated in the same change: `specs/SPEC-install.md` (Behaviour, Testing strategy, Success criteria) and `specs/SPEC-discovery.md` (the Windows paragraph and its pitfalls).

## Impact

- **Code:**
  - `internal/install/install.go`: `finalize` (the retried move), the free-space check, the "already installed" test, and `writeSource` (a temp file moved into place).
  - A new retry helper, with its Windows error test in a `_windows.go` file that uses `golang.org/x/sys/windows`, which is already a dependency.
  - `internal/install/cache.go`: `Uninstall` and a new listing of leftovers.
  - `internal/cli/install.go`: `runUninstall` reports and removes leftovers.
  - `internal/discovery/windows.go`: `winName` gives a UNC path its own name (`UNC:/server/share/...`), used by `executableWindows`; `internal/discovery/cache.go` uses it for `LOCALAPPDATA`.
  - `internal/discovery/drivefs_windows.go`: `driveFS.local` maps `UNC:/` names to `\\server\share\...`, and every share call goes through a new `uncGate` (`internal/discovery/uncgate.go`), the time budget.
- **Tests:** `internal/install/install_test.go` (first install with missing parents, marker-less version directory, retry with a fake rename), a new `internal/install/finalize_windows_test.go` (a held file released after 200 ms, and one held throughout), `internal/cli/run_test.go` or a new `install_test.go` case for `uninstall`, `internal/discovery/windows_test.go` (a UNC `PATH` entry, `winName`), a new `internal/discovery/uncgate_test.go` (the timeout, the dead-server memo, the budget), and `internal/discovery/drivefs_windows_test.go` (`local` for `UNC:/` names, and a real read of `\\localhost\C$`).
- **Dependencies:** none added.
- **Public surface:** no flag, exit code, schema, event, Action input or wrapper API changes, so it is backward compatible with `v0.2.0-rc.5`.
- **CI:** the change's pull request touches `internal/install/` and `internal/discovery/`, so "Install (network)" (`.github/workflows/install.yml`) runs on it, on `ubuntu-latest` and `windows-latest`. No workflow file changes.
- **Docs and specs:** `specs/SPEC-install.md`, `specs/SPEC-discovery.md`, and the developer wiki pages that describe the touched files: `docs/internals/Install.md` and `docs/internals/Discovery.md`, plus any other page `grep -rl` finds (`Architecture.md`, `Repository-Layout.md`, `Testing-and-CI.md`, `Extending-Omnisnap.md` name these packages). `docs/release-notes/v0.3.0.md` and the v0.3.0-rc.1 notes name the fixes.
- **Records:** `tasks/backlog.md` B9, B10, B11 and B14 point their Status lines at this change.
- **Release:** ships in `v0.3.0-rc.1`, handed to `release-v0-3-0`. This change tags nothing.
- **Out of scope:** a real-time-scanning Windows VM in CI, and the `uninstall --channel` gap (`docs/internals/Install.md`, "Where the code differs from the spec").
