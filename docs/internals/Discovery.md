# Discovery

**Role.** Find every browser installed on the machine, with its engine family, protocol and version, **without launching any**. It is the first thing a job does, and `omnisnap browsers` prints its result. Module `discovery`, package [`internal/discovery`](https://github.com/GerMP21/Omnisnap/tree/main/internal/discovery).

## Inputs and outputs

- **In:** the machine: its file system, environment, and on Windows the registry. Everything is reached through [`Options`](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/discovery.go): a file system, `Getenv`, a registry query, a file-version reader, a Spotlight query and a Safari-enabled check. Tests replace each one with fixtures. The default file system is `os.DirFS("/")`, except on Windows: there every absolute path starts with a drive letter, which `os.DirFS` refuses, so the default is [`driveFS`](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/drivefs_windows.go), which reads `C:/...` names from that drive. Without it the PATH and install-cache sources found nothing on a real Windows machine (fixed in `v0.2.0-rc.1`; the fixtures had hidden it). A network share (`\\server\share\...`) gets a name of its own, `UNC:/server/share/...` ([`winName`](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/windows.go)), since `path.Clean` would turn `//server/share` into a folder on the current drive (B14, fixed in `v0.3.0-rc.1`). `driveFS` reads it from the share, and every call on a share goes through [`uncGate`](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/uncgate.go): at most 100 ms a call, a server that timed out is not asked again, and 200 ms for all share waits in one `Find`, so a dead share on `PATH` cannot push discovery past 300 ms. A call that gives up counts as not found.
- **Out:** a sorted list of [`Browser`](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/discovery.go): `id` (`chrome`, `firefox-esr`, `webkitgtk`, `wpe`, `safari`…; never `webkit`, which is a job-level alias the CLI resolves to this platform's WebKit: `safari` on macOS, `webkitgtk` then `wpe` on Linux, none on Windows; [CLI and orchestration](CLI-and-Orchestration)), name, family, protocol (`cdp`, `bidi`, `classic`), executable, WebDriver binary for Classic, version (`""` when no file says), source, and notes the caller must respect.

## How it works

[`Find`](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/discovery.go) runs the platform's **sources** in order, best first. Each source returns what it can and never fails the whole discovery. When two sources find the same id, the first wins.

| OS | Sources, in order |
|---|---|
| Linux | [`.desktop` files](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/linux.go), [`PATH`](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/linux.go), [Snap](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/linux.go), [Flatpak](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/linux.go), [WebKitGTK](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/linux.go) (MiniBrowser and WebKitWebDriver at the known paths for 6.0 and 4.1), [WPE](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/linux.go) (WPEWebDriver and MiniBrowser at the known paths, or where `OMNISNAP_WPE_DRIVER` and `OMNISNAP_WPE_BROWSER` point instead), the install cache |
| Windows | [the registry](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/windows.go) (`App Paths` for the executable, `Uninstall` for the version and Opera GX's name; HKLM, WOW6432Node and HKCU), [`PATH`](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/windows.go) (drive-letter and UNC entries), the install cache |
| macOS | [app bundles](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/darwin.go) in `~/Applications` and `/Applications` (`Info.plist`), [Spotlight](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/darwin.go) (`mdfind` by bundle id), [Safari](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/darwin.go), the install cache |

The **catalog** ([`catalog.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/catalog.go)) lists what discovery recognizes and every name each browser goes by: Chrome, Chrome Beta, Chromium, Brave, Edge, Opera, Vivaldi (Blink, CDP); Firefox and Firefox ESR (Gecko, BiDi); WebKitGTK and WPE (WebKit, Classic); Safari on macOS. [`FamilyOf`](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/catalog.go) gives an id's family from the catalog (plus `safari`, and `webkit`, the goldens' name), or "" for an unknown id, for bundles without a `host.json` (the lab's).

The **install cache** source ([`cache.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/cache.go)) finds the Firefox builds `omnisnap install firefox` put in the user cache (source `omnisnap-cache`). It duplicates install's two path rules instead of importing `install`, which itself depends on discovery. On Windows it accepts the `firefox.exe` it finds without an execute bit, as the registry and PATH sources do: Go reports every Windows file as `0666` or `0444`.

### Versions without launching

`--version` of a snap or flatpak takes seconds, and `chrome.exe --version` prints nothing on Windows, so versions come from files, cheapest first ([`version.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/version.go)):

1. a snap's `meta/snap.yaml`;
2. for Gecko, `application.ini` next to the executable;
3. the dpkg or pacman database, for the catalog's package names.

On Windows, the executable's VERSIONINFO resource; on macOS, `CFBundleShortVersionString` in `Info.plist`. When nothing says, the version is `""` and a note explains why (rpm is not read).

### Notes the caller must respect

- **Snap:** private `/tmp`, so profiles must be created where the snap can read them. [Process management](Process-Management) puts Snap Firefox's profile under `~/snap/firefox/common/`.
- **Flatpak:** sandboxed file system, same consequence.
- **WebKitGTK:** needs a display; process management provides a private headless one.
- **Safari:** `safaridriver` needs a one-time `safaridriver --enable` (admin). Discovery reports the driver's path and never runs it: the only flag that would ask, `--diagnose`, starts the driver and never exits, which hung discovery on 2026-11-19. A driver that is not enabled is reported at launch time.

### Choosing a WebKit

When both WebKitGTK and WPE are installed, `OMNISNAP_WEBKIT=wpe` keeps only WPE and `OMNISNAP_WEBKIT=gtk` only WebKitGTK; unset lists both ([`discovery.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/discovery.go)). For a WPE outside the known paths, `OMNISNAP_WPE_DRIVER` and `OMNISNAP_WPE_BROWSER` name the driver and MiniBrowser; each, when set, replaces the search for that file ([`wpeSource`](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/linux.go)), and the launch reads the same two ([`FindWPE`](https://github.com/GerMP21/Omnisnap/blob/main/internal/process/wpe.go)).

## Failure handling

A source that cannot read something returns fewer browsers, not an error. An executable that is not executable is ignored. `Find` fails only when its context is cancelled.

## Tests

- Per-OS tests on fixtures: [`linux_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/linux_test.go) (desktop files and dpkg, `PATH` and pacman, Snap, Flatpak, WebKitGTK, de-duplication, unknown versions), [`windows_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/windows_test.go) on recorded `reg query` dumps in [`testdata/discovery/windows`](https://github.com/GerMP21/Omnisnap/tree/main/testdata/discovery/windows) (the registry pitfalls: Chromium's hashed key, Opera GX, IEXPLORE; `TestWindowsPathReadsUNC`, a share on `PATH` read from the share and not from the current drive; `TestWinName`, `TestIsAbsWindows`), [`darwin_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/darwin_test.go) on `Info.plist` fixtures.
- [`uncgate_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/uncgate_test.go): `TestUNCGate`, a share that never answers gives up after the timeout, its server is not asked again, and once the budget is spent nothing waits; `TestUNCServer`.
- [`drivefs_windows_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/drivefs_windows_test.go) (Windows only): `TestDriveFSLocal` (drive, current-drive and `UNC:/` names, and what is rejected), `TestFindReadsDriveLetterPaths` on a real temp dir, and `TestFindReadsUNCPaths`, a portable `chrome.exe` reached through `\\localhost\C$` on `PATH` (it skips when the share cannot be reached, as under Wine).
- `TestDiscoveryNeverLaunchesBrowsers` and `TestDarwinDefaultsNeverRunSafaridriver`: nothing is started.
- [`TestDiscoveryTiming`](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/timing_browsers_test.go): median of 10 runs under 300 ms on Linux and Windows, under 1 s on macOS, on the CI runners.
- [`TestFamilyOf`](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/family_test.go): every catalog id, the WebKit ports, `safari`, `webkit`, and an unknown id.
- `TestExpectedBrowsers` checks, on each CI runner, that the browsers the runner image is known to have are found.

## Where the code differs from the spec

- **Windows sources.** The spec lists `StartMenuInternet\*\shell\open\command` keys and well-known install folders. The code reads `App Paths` and `Uninstall` (in HKLM, WOW6432Node and HKCU) and `PATH`, and no install folders.

## Spec

[`specs/SPEC-discovery.md`](https://github.com/GerMP21/Omnisnap/blob/main/specs/SPEC-discovery.md).

## Source files

- [`internal/discovery/discovery.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/discovery.go): `Find`, the types and the sources it runs
- [`internal/discovery/catalog.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/catalog.go): the known browsers and every name they go by
- [`internal/discovery/version.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/version.go): version reading per install kind
- [`internal/discovery/cache.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/cache.go): browsers installed by `omnisnap install`
- [`internal/discovery/linux.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/linux.go): Linux sources: PATH and desktop files
- [`internal/discovery/darwin.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/darwin.go): macOS sources: app bundles and Spotlight
- [`internal/discovery/windows.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/windows.go): Windows sources: the registry and PATH, and `winName`, the name of a Windows path (drive or UNC) in discovery's file system
- [`internal/discovery/winversion_windows.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/winversion_windows.go): `reg query` and file versions on Windows
- [`internal/discovery/plist.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/plist.go): the Info.plist reader, binary and XML
- [`internal/discovery/plist_xml.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/plist_xml.go): the XML plist decoder
- [`internal/discovery/platform_linux.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/platform_linux.go): the Linux source list
- [`internal/discovery/platform_darwin.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/platform_darwin.go): the macOS source list
- [`internal/discovery/platform_windows.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/platform_windows.go): the Windows source list
- [`internal/discovery/drivefs_windows.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/drivefs_windows.go): the default file system on Windows, which reads drive-letter and UNC (`UNC:/`) names
- [`internal/discovery/uncgate.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/uncgate.go): the time bounds on network-share calls (`uncGate`)
- [`internal/discovery/platform_other.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/platform_other.go): other systems: no sources
- [`internal/discovery/timing_browsers_test_os.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/discovery/timing_browsers_test_os.go): a helper for the `browsers`-tagged timing test
