# Spec: discovery

Module id: `discovery` · Package: `internal/discovery` · Depends on: `bundle-schema` · Milestone: M0 · Conventions: [CONVENTIONS.md](CONVENTIONS.md)

## Objective

Find every browser installed on the machine, **without launching any**, and describe each one well enough for `process` to launch it and for the report to name it: id, family, engine, channel, executable, version, protocol, packaging (native, Flatpak, Snap, app bundle) and known restrictions.

Users: every `omnisnap` run (discovery runs first) and `omnisnap browsers`. Success: zero configuration on the three desktop OSes, under 300 ms on Windows and Linux.

## Tech stack

Standard library; `golang.org/x/sys/windows/registry` on Windows; `mdfind` / Info.plist parsing on macOS (plist parsing in-house, XML and binary formats, no dependency).

## Behaviour

### Output

```go
type Browser struct {
	ID         string   // "chrome", "chrome-beta", "chromium", "edge", "brave", "opera", "vivaldi", "firefox", "firefox-esr", "safari", "webkitgtk", "wpe"
	Name       string   // "Google Chrome"
	Family     Family   // blink | gecko | webkit
	Protocol   Protocol // cdp | bidi | classic
	Executable string
	Driver     string   // WebDriver binary for classic (safaridriver, WebKitWebDriver)
	Version    string   // "" when unreadable without launching
	Source     string   // registry | desktop-file | path | flatpak | snap | app-bundle | omnisnap-cache
	Notes      []string // restrictions, e.g. "snap: private /tmp", "safaridriver not enabled"
}
```

### Sources per OS (from PRD 1.0.0 Feature 1 and the 1.1.0 corrections)

| OS | Sources | Known pitfalls (must be handled) |
|---|---|---|
| Windows | `HKLM`/`HKCU` `SOFTWARE\Clients\StartMenuInternet\*\shell\open\command`; App Paths; well-known install folders | Chromium key has a hashed suffix (`Chromium.<HASH>`): match the prefix · Opera GX registers `opera.exe`, not `launcher.exe` · filter `IEXPLORE.EXE` · `chrome.exe --version` prints nothing: read the version from file metadata (VERSIONINFO) or the versioned install folder · a `\\server\share\...` entry on `PATH` is a network share, not a folder on the current drive, and a share that does not answer blocks a file call for the SMB timeout |
| Linux | `.desktop` files (XDG data dirs), `PATH`, Flatpak exports (`/var/lib/flatpak/exports/bin`, `~/.local/share/flatpak/exports/bin`), Snap (`/snap/bin`), WebKitGTK (`/usr/libexec/webkitgtk-6.0/MiniBrowser` + `WebKitWebDriver`, and the 4.1 paths), WPE (`wpe-webkit-2.0/MiniBrowser` under `/usr/lib`, `/usr/lib64` and the Debian multiarch dirs, + `WPEWebDriver` in `/usr/bin` or `/usr/local/bin`; `OMNISNAP_WPE_BROWSER` and `OMNISNAP_WPE_DRIVER` override the paths; `wpeSource` in `linux.go`) | Snap Firefox has a private `/tmp`: note it so `process` puts profiles where the snap can read them · `--version` of a Flatpak/Snap is slow: read versions from package metadata (`/snap/<name>/current/meta/snap.yaml`, Flatpak `metadata`/appdata) · WebKitGTK needs a display (`process` provides one) |
| macOS | `mdfind "kMDItemCFBundleIdentifier == '<id>'"` for known bundle ids; `/Applications`, `~/Applications` | Version from `Info.plist` `CFBundleShortVersionString` · Safari: `safaridriver` exists but needs a one-time `safaridriver --enable` (admin). Discovery reports the driver's path and never runs it: no flag only asks (`--diagnose` starts the driver and never exits, which hung discovery on 2026-11-19), so a driver not enabled is reported by the launch (`StartSafari` names `safaridriver --enable`) |

Browsers installed by `omnisnap install` (source `omnisnap-cache`) come from the install cache (`SPEC-install.md`).

On Windows every absolute path starts with a drive letter, and `os.DirFS` refuses a name that holds a `:`. Discovery's default file system there is `driveFS`, which reads `C:/...` names from that drive; without it the install-cache and `PATH` sources found nothing on a real machine until `v0.2.0-rc.1` (the fake trees hid it). Windows files have no execute bit, so on Windows any regular file at the expected path counts as the browser. A UNC path (`\\server\share\...`, `//server/share/...`, or `\\?\UNC\...`) on `PATH`, in `App Paths` or in `LOCALAPPDATA` is read from its share: discovery names it `UNC:/server/share/...` (`winName`), which `driveFS` reads from `\\server\share\...`, and the browser's executable is reported as written. Until `v0.3.0-rc.1` such a path was read as `\server\share\...` on the current drive (B14). A share that does not answer would block a file call for the SMB timeout, tens of seconds, against discovery's 300 ms, so share calls are bounded: each waits at most 100 ms, a server whose call timed out is not asked again in that discovery, and all share waits together stop at 200 ms. A call that gives up counts as "not found", so a browser on a share slower than that can be missing from one run.

### Out of scope

Arc (maintenance mode), Tor Browser (blocks remote automation by design), mobile browsers.

## Commands

```
go test ./internal/discovery/...                           # fixture-based, all OSes
go test -tags browsers ./internal/discovery/...            # real machine: lists what it finds, checks timings
go run ./cmd/omnisnap browsers --json                      # manual check
```

## Project structure

`internal/discovery/{discovery.go, catalog.go, windows.go, linux.go, darwin.go, platform_windows.go, platform_linux.go, platform_darwin.go, platform_other.go, plist.go, plist_xml.go, version.go, cache.go, drivefs_windows.go, uncgate.go, winversion_windows.go}` with build tags per OS (`catalog.go` lists the browsers discovery knows; `timing_browsers_test_os.go` is a `browsers`-tag test helper); `testdata/discovery/{darwin,windows}/` app bundles' `Info.plist` files and registry dumps.

## Code style

Per conventions. Each source is a small type implementing `scan(ctx context.Context, e *env) []Browser` (`discovery.go`): it returns what it can and never fails the whole discovery, so it has no error. The OS file only lists which sources apply. Sources must not shell out to a browser. The one process discovery runs is on Windows: a portable build's version falls back to the executable's PE VERSIONINFO, which PowerShell's `FileVersionInfo` reads once, and only when the registry has no `DisplayVersion` (`winversion_windows.go`), because neither the standard library nor `x/sys` has a VERSIONINFO reader.

## Testing strategy

- **Unit (all OSes):** fake filesystems (`fs.FS`) and recorded registry dumps reproduce each pitfall above; a test per pitfall. Fake trees cannot show how the real file system resolves paths, so Windows also has a test on a real temporary directory (`TestFindReadsDriveLetterPaths`) and one on a real share, the runner's `\\localhost\C$` (`TestFindReadsUNCPaths`, which skips when the share cannot be reached). UNC paths are covered on every OS by `TestWindowsPathReadsUNC` (a fake tree with a decoy where the old code looked) and `TestWinName`, and the time bounds by `TestUNCGate`.
- **Timing:** a benchmark on the fixture trees; the integration test asserts < 300 ms wall time on CI runners (Windows, Ubuntu), < 1 s on macOS (`mdfind` cost).
- **Integration:** on each CI runner, the expected browsers are found with non-empty versions (GitHub runners ship Chrome, Edge and Firefox).
- **Runners in use:** the CI matrices are `ubuntu-latest`, `windows-latest` and `macos-latest` (since 2026-11-19; macOS adds Safari as the third family). The manual `safari-smoke.yml` stays as a separate smoke test.

## Boundaries

- **Always:** return partial results with notes rather than failing the whole discovery.
- **Ask first:** adding a browser with its own handler (one adapter per engine family is the rule).
- **Never:** launch a browser, run `safaridriver --enable`, or read the user's profile directories beyond detecting that they exist.

## Success criteria

1. On the author's machines (Windows + Opera GX, Chromium; AlmaLinux 10 WSL2 with Chrome, Chromium, Brave, Edge, Firefox ESR, WebKitGTK) every installed browser is found with the right family, executable and version.
2. On GitHub's ubuntu, windows and macos runners: Chrome, Edge and Firefox found with versions; on `macos-latest`, Safari as well.
3. Wall time < 300 ms on Windows and Linux (median of 10 runs, warm file cache), < 1 s on macOS.
4. Each pitfall in the table has a passing fixture test.
5. `omnisnap browsers --json` output validates against the host schema's engine list.

## Open questions

- ~~Should discovery report browsers it found but can't drive (e.g. Safari without `--enable`) as entries with a note, or omit them? Proposed: include with a note; `capture` skips them with a warning.~~ Answered by the code, confirmed by the owner 2026-11-30 (backlog B7, change settle-public-surface-questions): listed, with a note where discovery can tell ("safaridriver not found", "WebKitWebDriver not found: cannot be driven"); a Safari whose driver is not enabled is listed without one, because finding out would mean running `safaridriver`, and its launch failure is reported as a failed and skipped engine.
- Opera and Vivaldi: drive as Blink via CDP like Chrome (assumed); verify on Windows.
