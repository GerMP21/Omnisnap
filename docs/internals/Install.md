# Install

**Role.** `omnisnap install firefox`: download the official Mozilla Firefox build for this OS and architecture, verify it, unpack it into the Omnisnap cache, and make it discoverable. A machine with only Blink browsers cannot compare engine families; this gives it Gecko. It is opt-in: no other command downloads anything. Module `install`, package [`internal/install`](https://github.com/GerMP21/Omnisnap/tree/main/internal/install).

## Commands

```
omnisnap install firefox [--channel release|esr] [--version <v>]
omnisnap uninstall firefox [--channel release|esr]
```

When a job has only one engine family, the CLI prints a hint naming `omnisnap install firefox` ([`run.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/run.go)).

## How it works

[`Firefox`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/install.go), in order. Nothing is written into the cache before both checks pass.

1. **Version.** Without `--version`, ask Mozilla's version feed (`product-details.mozilla.org`) for the channel's latest ([`ResolveVersion`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/mozilla.go)). The version counts as already installed only when [`installedAt`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/cache.go) finds its marker valid and naming it, and the executable there; a version directory without one (a kill between the move and the marker) is removed and installed again.
2. **Disk space.** The archive's size from a `HEAD` request; refuse to start when the cache directory, or on a first install its nearest existing parent ([`nearestExisting`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/install.go)), has less than [`diskFactor`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/install.go) times that free: 6x on Windows (the download, the carved 7z archive and the unpacked `core/`, about 4x), 5x on Linux and macOS (the download and the unpacked tree). The refusal states the free space and the space needed; only when no parent can be measured does the install go on without the check. Measured on 153.8.0esr for Linux: 82 MB download, 310 MB unpacked (3.78x); `TestInstallESRFromMozilla` logs the ratio on each run.
3. **Download** from `ftp.mozilla.org/pub/firefox/releases/` into the cache's `downloads/` folder, **resuming** a partial file with a `Range` request ([`download`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/download.go)). Progress and size are printed.
4. **Verify.** Fetch the release's `SHA512SUMS` and `SHA512SUMS.asc`; verify the detached OpenPGP signature against Mozilla's release key, which is pinned in the binary ([`mozilla-key.asc`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/mozilla-key.asc)), in pure Go: RFC 4880 v4 RSA signatures, PKCS#1 v1.5, no gpg ([`VerifyDetached`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/verify.go)). Then check the archive's SHA-512 against its line in the signed sums (listed under its release path, since macOS and Windows archives are renamed on download).
5. **Unpack** into a temp dir inside the cache, then move it into place:
   - Linux: `.tar.xz`, decompressed with `xz(1)` (Go's standard library has no xz decoder, and the project takes no dependency for one);
   - macOS: the `.dmg` mounted read-only, `Firefox.app` copied out, detached;
   - Windows: Omnisnap downloads `Firefox Setup <v>.exe`. That is a 7-Zip self-extracting archive: a PE stub, then a 7z archive (LZMA + BCJ2, the browser under `core/`, the NSIS `setup.exe` beside it), then the Authenticode signature. Mozilla's Windows Installer package only wraps this same `.exe` and runs it, so an administrative install of it copies nothing (backlog B4). The install never runs anything from the download, writes nothing outside the cache, and needs no administrator rights:
     - [`find7z`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/sfx.go) scans the verified `.exe` for the 7z signature. A hit counts only with a valid start header (major version 0, a matching start-header CRC, an archive that ends inside the file), so a stray copy of the signature bytes is skipped.
     - [`carve7z`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/sfx.go) copies exactly the archive to `<tmp>/firefox.7z`.
     - [`extract7z`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/sfx.go) tries `%SystemRoot%\System32\tar.exe` (bsdtar) by its full path, never a `tar` on `PATH`, since Git Bash's GNU tar cannot read 7z. It then tries 7-Zip (`7z` on `PATH`, or `%ProgramFiles%\7-Zip\7z.exe`). An attempt counts only if it leaves `core/firefox.exe`, and the temp dir is emptied between attempts. When neither works, the error names each attempt and says to install 7-Zip from https://www.7-zip.org.
     - `finalize` moves `core/` to `<version>/firefox/`. `setup.exe` is deleted with the temp dir and never run.

   On every OS the move is one rename, [`renameRetry`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/install.go). On Windows a rename that fails with "Access is denied" or a sharing violation, because an antivirus scan or a closing browser holds a file, is retried for about five seconds (50 tries, 100 ms apart; [`transientRename`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/rename_windows.go)); elsewhere it fails at once ([`rename_other.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/rename_other.go)).
6. **Mark** the install with `omnisnap-source.json` (what was downloaded, and when), last and atomically: [`writeSource`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/install.go) writes a `.omnisnap-source.json.tmp-*` file, closes it, and moves it into place with `renameRetry`, so a kill leaves no marker or the whole one. Discovery and `Installed` list only versions with a valid marker.

The browsers cache ([`CacheDir`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/cache.go)) is `%LOCALAPPDATA%\omnisnap\browsers` on Windows, `~/Library/Caches/omnisnap/browsers` on macOS, and `$XDG_CACHE_HOME/omnisnap/browsers` (or `~/.cache/omnisnap/browsers`) elsewhere; downloads go in its `downloads/` folder. Warmed templates live next to it, under `omnisnap/templates/`. [Discovery](Discovery) finds them as source `omnisnap-cache`, with ESR under its own id.

Key rotation by Mozilla means a new Omnisnap release with the new key. `TestMozillaKeyIsTheReleaseKey` pins the fingerprint.

## Failure handling

A tampered archive, tampered sums, a bad signature, a full disk or a failed unpack stop the install before anything reaches the cache. A held file during the move into the cache is retried on Windows for about five seconds, then fails with the same error as before. A kill between the move and the marker leaves a version directory nothing lists: the next `install` replaces it, and `uninstall` removes it, along with any `install-*` temp dir a killed install left, and reports them as leftovers of an interrupted install. An interrupted download stays in `downloads/` so the next attempt resumes it; once the download is complete, a failed check or a failed unpack deletes it (on Windows, "install 7-Zip and retry" downloads the setup again).

## Tests

- [`install_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/install_test.go), against a local server with a fake Firefox from [`testdata/install`](https://github.com/GerMP21/Omnisnap/tree/main/testdata/install) and sums signed by a test key: `TestInstallVerifiesAndUnpacks`, `TestInstallRejectsTamperedArchive`, `TestInstallRejectsTamperedSums`, `TestDownloadResumes`, `TestInstallRefusesLowDisk` (just below, well below and exactly at this OS's disk factor), `TestInstallRefusesLowDiskOnAFirstInstall` (a cache three levels below an existing directory is measured at that directory, and nothing is written), `TestNearestExisting`, `TestFreeBytesOfAMissingCache` (the real reading, on every OS), `TestInstallReplacesADirectoryWithoutMarker` (no marker, a truncated one), `TestWriteSourceIsAtomic` (a write failing halfway leaves nothing) and `TestUninstallRemovesLeftovers`. On Windows the fixture is a setup `.exe` in Mozilla's shape (stub with a decoy signature, LZMA + BCJ2 7z archive, trailing signature bytes), built with 7-Zip at test time ([`buildSetupExe`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/sfx_fixture_test.go)); on macOS a DMG built with `hdiutil`; on Linux the committed `.tar.xz`.
- [`sfx_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/sfx_test.go), on every OS with no tools: `TestFind7zSkipsADecoyAndCarvesExactly`, `TestFind7zAcrossTheChunkBoundary`, `TestCarve7zRejects` (corrupt CRC, truncated, no signature, only a decoy), and `TestExtract7zChain` with fake extractors (this test binary re-run): the first works; the first exits 0 without the browser and the second works; both fail; 7-Zip missing; no extractors.
- [`sfx_fixture_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/sfx_fixture_test.go): `TestCarveAndExtractARealArchive` builds a real archive with 7-Zip and extracts it with bsdtar and 7-Zip; it skips without 7-Zip.
- [`fixture_windows_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/fixture_windows_test.go): `TestWindowsExtractorsEachAlone` runs `tar.exe` and 7-Zip each alone on the fixture and logs which one works on the runner; at least one must. On `windows-latest` (2026-11-26, run 45868538448), both unpack Mozilla's archive: `tar.exe` (`C:\Windows\System32\tar.exe`) and 7-Zip (`C:\ProgramData\Chocolatey\bin\7z.exe`).
- [`rename_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/rename_test.go): `TestRetryRename`, on every OS with a fake rename: two held attempts then success, an error that is not transient (one call), held throughout (every try, the last error).
- [`finalize_windows_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/finalize_windows_test.go): `TestFinalizeWaitsForAHeldFile` holds `core/firefox.exe` open, checks that a plain rename fails, releases it after 200 ms and expects the move to succeed; `TestFinalizeGivesUpOnAFileStillHeld` holds it throughout and expects the Windows error and no `firefox/` in the version directory. Wine does not block a directory rename for a held file, so these run only on a real Windows (the `windows-latest` unit job).
- [`uninstall_windows_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/uninstall_windows_test.go): `Uninstall` removes a `firefox.exe` held open for 200 ms, and gives up on one held throughout. It retries for about a second because a Firefox closed a moment ago can still hold its executable on Windows (the network test uninstalls right after closing the browser).
- [`verify_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/verify_test.go): a real Mozilla signature verifies; tampered data, a corrupt signature and a garbage key are rejected.
- [`network_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/network_test.go) (`network` tag): `TestInstallESRFromMozilla` installs a real ESR from Mozilla. It installs Mozilla's real ESR, discovers it, launches it and uninstalls it, leaving nothing. The `install.yml` workflow runs it on Linux and Windows: weekly, by hand, and on pull requests that touch `internal/install/` or `internal/discovery/` ([Testing and CI](Testing-and-CI)). It also logs the unpacked size against the download. Discovery keeps the first browser it finds per id, so on a machine with a system Firefox ESR the cache copy is not the one listed and the test fails at discovery. The CI runners have no system ESR. On Windows it also checks that the install changes no registry key: `Software\Mozilla` and the `Uninstall` keys (what "Apps & features" lists), compared before and after the install and before the launch, since Firefox writes its own keys when it starts ([`network_registry_windows_test.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/network_registry_windows_test.go)). [`registryChanges`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/registrydiff_test.go) blames any change under HKLM or the Uninstall keys, and a line under `HKCU\Software\Mozilla` that names the browser cache. Other `HKCU\Software\Mozilla` changes are logged as another Firefox's: the runner image's Firefox in `C:\Program Files` can start on its own mid-test and write its Launcher keys (`v0.2.0-rc.1`'s run 46008712513). `TestRegistryChanges` covers that diff on every OS.

## Where the code differs from the spec

- **`uninstall --channel` is ignored.** The flag is accepted and validated, but [`Uninstall`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/cache.go) removes every cached Firefox build, whatever the channel.
- **Windows needs a 7z-capable `tar.exe` or 7-Zip.** Unpacking runs Windows' own `tar.exe`, then 7-Zip. A `tar.exe` built without LZMA (Windows 10's libarchive 3.5.2) fails, and the user has to install 7-Zip.
- **Linux needs `xz(1)`.** The spec's "no external tool" is about signature verification, which is pure Go; unpacking a `.tar.xz` on Linux runs `xz`.

## Spec

[`specs/SPEC-install.md`](https://github.com/GerMP21/Omnisnap/blob/main/specs/SPEC-install.md).

## Source files

- [`internal/cli/install.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/cli/install.go): `omnisnap install` and `uninstall`
- [`internal/install/install.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/install.go): `Firefox`: the whole install, end to end
- [`internal/install/mozilla.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/mozilla.go): channels, targets, version resolution, archive URLs
- [`internal/install/download.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/download.go): the download, its progress and the checksum
- [`internal/install/verify.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/verify.go): the OpenPGP check of SHA512SUMS against the pinned key
- [`internal/install/embed.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/embed.go): Mozilla's release signing key, embedded
- [`internal/install/cache.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/cache.go): the cache layout, what is installed (`Installed`, `installedAt`: the marker decides), an interrupted install's `Leftovers`, and `Uninstall` (builds, downloads and `install-*` temp dirs; its removals retried for about a second)
- [`internal/install/unpack_linux.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/unpack_linux.go): unpacking on Linux (needs `xz`)
- [`internal/install/unpack_darwin.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/unpack_darwin.go): unpacking on macOS
- [`internal/install/sfx.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/sfx.go): finding and copying out the 7z archive in Windows' setup `.exe`, and the extractor chain
- [`internal/install/unpack_windows.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/unpack_windows.go): unpacking on Windows (carve, then `tar.exe`, then 7-Zip)
- [`internal/install/rename_windows.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/rename_windows.go): which failed moves are a held file, retried (Windows)
- [`internal/install/rename_other.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/rename_other.go): none are, elsewhere
- [`internal/install/disk_unix.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/disk_unix.go): free disk space, on Unix
- [`internal/install/disk_windows.go`](https://github.com/GerMP21/Omnisnap/blob/main/internal/install/disk_windows.go): free disk space, on Windows
