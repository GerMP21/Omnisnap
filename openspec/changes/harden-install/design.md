# Design

## Context

See proposal.md for the four problems. Where each one is in the code at `44d8299`:

- **The install's order** (`Firefox`, `internal/install/install.go`):

  ```
  resolve version
  if os.Stat(executablePath(dir)) == nil  -> "already installed"   (:79)   B11
  HEAD size; freeDisk(cache) err ignored  -> refuse if too small   (:100)  B10
  download into <cache>/downloads/
  verify SHA512SUMS signature, then SHA-512
  tmp := os.MkdirTemp(cache, "install-")                           (:137)  first write to <cache>
  unpackArchive(archive, tmp)
  finalize: os.Rename(src, <version>/firefox)                      (:221)  B9
  writeSource: os.Create + Fprintf of omnisnap-source.json         (:250)  B11
  remove the download; tmp removed by defer
  ```

  `CacheDir` (`cache.go:26`) only joins paths. On a first install `<cache>` does not exist until `os.MkdirTemp`, so `syscall.Statfs` and `GetDiskFreeSpaceExW` (`disk_unix.go`, `disk_windows.go`) fail, and `TestInstallRefusesLowDisk` replaces `freeDisk`, so it never sees the missing directory.
- **What reads the marker.** `Installed` (`cache.go:91`) lists only version directories with a parsable `omnisnap-source.json`. Discovery's cache source (`internal/discovery/cache.go`) has the same rule. `runUninstall` (`internal/cli/install.go:112`) prints "no Firefox installed by omnisnap" and removes nothing when `Installed` is empty. `Uninstall` (`cache.go:130`) removes `firefox/` and `downloads/`, not `install-*`.
- **Retries already in the package.** `removeAll` (`cache.go:152`) retries `os.RemoveAll` 20 times, 50 ms apart, for a Firefox that still holds its files after closing. `TestUninstallWaitsForAHeldFile` (`uninstall_windows_test.go`) reproduces the lock with `os.Open`, because Go's Windows open does not share delete access. The same trick makes a directory rename fail with "Access is denied".
- **Windows paths in discovery** (`internal/discovery/windows.go`). `lookPathWindows` keeps a `PATH` entry when `isAbsWindows` accepts it, and `isAbsWindows` accepts `C:\...`, `\\server\share` and `/dir`. `executableWindows` then passes the path through `resolve` (`discovery.go:159`), whose `path.Clean("/" + abs)` turns `//server/share/bin/chrome.exe` into `/server/share/bin/chrome.exe`. `rel` then gives `server/share/bin/chrome.exe`, and `driveFS.local` (`drivefs_windows.go:27`) reads that from the current drive's root. Registry `App Paths` values (`appPath`, `windows.go:157`) are used as given, and `fileVersionOf` reads the file's VERSIONINFO, which for a UNC value would go to the network.
- **Constraints.** Standard library first (CONVENTIONS "Dependencies"). `golang.org/x/sys` is already allowed and already used on Windows (`internal/process/job_windows.go`, `internal/discovery/winversion_windows.go`), and it names `ERROR_SHARING_VIOLATION`, which `syscall` does not. Discovery must stay under 300 ms on Windows (`SPEC-discovery.md`, success criterion 3).

## Goals / Non-Goals

**Goals:**
- Each of B9, B10, B11 and B14 gets a unit test that fails on today's code and passes with the fix, on the OS where the bug lives.
- The install's guarantees stay as they are: nothing reaches the cache before both checks pass, and discovery never lists a half install.

**Non-Goals:**
- A Windows runner with real-time scanning. The retry is tested with a held file, the same way the uninstall retry is.
- Locking against two concurrent `omnisnap install` runs. It was never promised, and nothing here makes it worse than today apart from the risk noted below.
- Changing the disk factor (6x Windows, 5x Linux and macOS), the download, the verification or the extractors.

## Decisions

### 1. One bounded retry helper for the move, with the error test per OS

`finalize` calls `renameRetry(src, dst)` instead of `os.Rename`. The helper takes the rename and the "is this transient?" test as arguments, so the loop is tested on every OS:

```
retryRename(rename func(old, new string) error, transient func(error) bool, tries int, wait time.Duration) error
renameRetry(src, dst) = retryRename(os.Rename, transientRename, 50, 100*time.Millisecond)
```

- `transientRename` lives in `rename_windows.go` (`errors.Is(err, windows.ERROR_ACCESS_DENIED) || errors.Is(err, windows.ERROR_SHARING_VIOLATION)`, `golang.org/x/sys/windows`) and in `rename_other.go` (always false). So Linux and macOS fail at once, as today.
- Fifty tries 100 ms apart bound the wait at about five seconds. A scan of a freshly unpacked Firefox is normally over in well under that, and a user waits much longer for the download.
- The error returned is the last attempt's, wrapped as today ("install: move into the cache: ..."), so the message does not change for a real failure.
- `finalize` already removes a half-written `dst` before the rename, so a failed attempt leaves nothing for the next one to trip on.

*Alternative:* reuse `removeAll`'s 20 x 50 ms (one second). Rejected: a Firefox closing is fast, an antivirus scan of about 90 files is slower, and B9's success criterion asks for "a short, bounded time", not one second. *Alternative:* copy instead of rename when the rename fails. Rejected: it is slower, it doubles the disk use the factor allows for, and the copy hits the same held file.

### 2. Measure free space at the nearest existing parent

A new `nearestExisting(dir string) string` walks up `filepath.Dir` until `os.Stat` succeeds, stopping at the volume root. The check becomes `freeDisk(nearestExisting(cache))`. The free space of a missing directory is the free space of the file system it will be created on, which is its nearest existing parent's, unless a mount point is created in between, which an install never does.

If `freeDisk` still fails (no parent at all, or a permission error), the install goes on without the check, as it does today when `HEAD` gives no size. Refusing to install because the space could not be measured would turn a rare odd setup into a hard failure.

*Alternative:* `os.MkdirAll(cache)` before the check. Rejected: the spec says the refusal comes before anything is written, and on a refused install it would leave an empty cache directory behind.

### 3. The marker decides; the marker is atomic; uninstall sweeps leftovers

- **"Already installed" reads the marker.** The `os.Stat(exe)` test at `install.go:79` becomes `installedAt(dir, version)`: the marker parses, names this version, and the executable exists. Otherwise, when `dir` exists, it is removed (`removeAll`, retried) before the install starts, so `finalize` and the marker work on a clean directory.
- **The marker is atomic.** `writeSource` writes a temp file in the version directory, closes it, and moves it to `omnisnap-source.json` with `renameRetry` (decision 1). That is the pattern of `fsutil.WriteAtomic` (`internal/fsutil/atomic.go`), which the bundle writers use, but `WriteAtomic`'s rename has no retry, and a scan of the fresh temp file can hold it just like the browser's files. A failed write removes the temp file, and the existing `os.RemoveAll(dir)` on a marker error stays.
- **Uninstall sweeps.** A new `Leftovers(cache) []string` lists version directories under `firefox/` without a valid marker, and `install-*` directories directly under `cache`. `Uninstall` also removes the `install-*` directories (it already removes all of `firefox/` and `downloads/`). `runUninstall` decides "nothing installed" only when `Installed` and `Leftovers` are both empty and `downloads/` is absent, and it prints, for example, `removed 1 Firefox build(s) and 2 leftover(s) of an interrupted install from <cache>`.

*Alternative:* write the marker first, with a "pending" state, and flip it at the end. Rejected: discovery would have to learn the state, and the marker would no longer mean "verified and complete", which is what discovery relies on.

### 4. Read UNC paths from their share, within a time budget (owner's call, 2026-11-30)

The owner chose to support network shares (task 4.1). Discovery names files by `rel()` of an absolute slash path, and today a UNC path loses its leading `//` in `path.Clean`, so it needs a name of its own:

- **The name.** A new `winName(p string) string` turns a Windows path into discovery's absolute slash name: `C:\x` becomes `C:/x`, as today; `\\server\share\x` and `//server/share/x` become `UNC:/server/share/x`; the long-path forms `\\?\C:\x` and `\\?\UNC\server\share\x` become `C:/x` and `UNC:/server/share/x`. A device path (`\\.\...`), or a UNC path with no server or no share, gives `""`, which finds nothing. `executableWindows` and the cache source's `LOCALAPPDATA` (`internal/discovery/cache.go`) use it instead of `strings.ReplaceAll`. `UNC:` can never be a folder on a drive, since `:` is not allowed in a Windows file name, so the name is never confused with a path on the current drive. `resolve` and `rel` keep it as it is (`path.Clean("/UNC:/server/share/x")`).
- **The file system.** `driveFS.local` maps `UNC:/server/share/rest` to `\\server\share\rest`, rejecting an empty server or share and the same characters it rejects after a drive (`:` and `\`). A symlink target that is a UNC path comes back from `ReadLink` as `/UNC:/server/share/...`, as a drive target comes back as `/C:/...`.
- **The time budget.** Every `driveFS` call on a `UNC:` name goes through a `uncGate` (a new `internal/discovery/uncgate.go`, with no build tag, so its logic is tested on every OS): each call waits at most `uncTimeout` (100 ms); a server whose call timed out is not asked again in that discovery; and the waits on all shares together stop at `uncBudget` (200 ms), after which every share call gives up at once. A call that gives up returns an error, so the browser counts as not found. The operating system's call goes on in its goroutine until SMB returns; the gate only stops waiting for it. Each `Find` gets a new gate (`platformDefaults`), and a zero `driveFS{}` (tests of `local`) has none and calls straight through.
- **What is reported.** The executable keeps the form it was found in (`lookPathWindows` joins the `PATH` entry as written, and an `App Paths` value is used as given), so `process` launches it as the user wrote it. `fileVersionOf` reads VERSIONINFO only for a file that was already found in time; registry values are not checked for existence, as today.

The 300 ms discovery budget then holds with a dead share on `PATH`: the first lookup on its server costs at most 100 ms, the rest cost nothing, and no number of dead servers costs more than 200 ms.

*Alternative:* skip UNC paths without network access (this decision as proposed, the recommendation). Not taken: the owner wants a browser on a share to be found. *Alternative:* one timeout per lookup with no memo and no budget. Rejected: nine catalog names on one dead `PATH` entry would wait nine times.

The unit cases go in `internal/discovery/windows_test.go`, which runs on every OS on fake trees (`winTree`, `findWindows`), and in a new `uncgate_test.go`. A Windows-only test in `drivefs_windows_test.go` reads a real share, the runner's own administrative share `\\localhost\C$`, and skips when it cannot be reached.

## Risks / Trade-offs

- [An antivirus holds the files for longer than five seconds] → the install fails with the same error as today, and running it again usually succeeds. The error text does not change, so nothing that matches it breaks. If reports show longer holds, the bound is one constant.
- [`uninstall` removes the `install-*` directory of an install running at the same moment] → that install fails at unpack or move with a clear error, and leaves no marker, so nothing half-installed is listed. Running `uninstall` during an `install` was never supported.
- [`nearestExisting` crosses a mount point] → the cache path is under the user's home or `%LOCALAPPDATA%`, and nothing mounts there during an install. The worst case is the check measuring the wrong disk, which is today's behaviour on a first install, minus the check.
- [Removing a marker-less version directory removes something the user put there by hand] → the directory is Omnisnap's own cache (`<cache>/firefox/<version>/`), documented as such. `uninstall` already removes all of `firefox/`.
- [A share answers slowly but does answer] → a lookup slower than 100 ms counts as not found, and the server is not asked again in that run. A browser on a slow share can then be missing from one run and present in the next. `SPEC-discovery.md` and `docs/internals/Discovery.md` say so; the bound is two constants.
- [A share's call outlives discovery] → its goroutine waits for SMB in the background and is dropped when it returns. At most one per server is started before the server is marked dead, so a run leaks a handful at worst, for the SMB timeout.

## Migration Plan

- No persisted state changes. A cache left broken by B11 on any earlier version is repaired by the next `omnisnap install firefox` (the marker-less directory is replaced) or by `omnisnap uninstall firefox` (the leftovers are removed).
- Rollout: lands on `dev`, ships in `v0.2.0-rc.6` (`release-v0-2-0`). Its gate is the unit jobs on Linux, Windows and macOS and "Install (network)" on `ubuntu-latest` and `windows-latest`, which runs on the pull request because it touches `internal/install/` and `internal/discovery/`.
- Rollback: revert the change. The cache layout and the marker's content are unchanged, so caches written with the change stay readable without it.

## Open Questions

- **B14: skip network shares, or support them?** Answered by the owner on 2026-11-30: support them (task 4.1). Decision 4 is rewritten for it, with a time budget on share lookups.
