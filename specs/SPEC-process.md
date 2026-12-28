# Spec: process

Module id: `process` · Package: `internal/process` · Depends on: `discovery` · Milestone: M0 · Conventions: [CONVENTIONS.md](CONVENTIONS.md)

## Objective

Start browsers in a known, isolated state and **always** clean them up: every child process, every temporary profile, every headless display, even when `omnisnap` is killed. Users never see browser windows, never find their real profile touched, and never lose disk space or memory to leftovers.

Why it matters (spike evidence): killed runs left orphaned Firefox profiles in `/tmp` (2.5 GB, up to 600 MB each from HTTP cache); two parallel capture processes ran an 8 GB WSL VM out of memory; WebKitGTK popped up windows until a private headless display was used.

## Tech stack

`os/exec`; Windows Job Objects via `golang.org/x/sys/windows` (`JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`); Unix process groups (`Setpgid`, kill by negative pgid); Weston (`--backend=headless`) for WebKitGTK; without Weston the lane runs on the desktop session (see Testing strategy).

## Behaviour

### Launch configuration per family

| Family | Flags / prefs (from the spike, `lib/engines.mjs`) |
|---|---|
| Blink | `--headless=new`, `--hide-scrollbars`, `--no-first-run`, `--no-default-browser-check`, `--force-device-scale-factor=1`, `--disk-cache-size=1`, `--media-cache-size=1`, `--blink-settings=primaryHoverType=2,availableHoverTypes=2,primaryPointerType=4,availablePointerTypes=4`, `--remote-debugging-port=0`, `--user-data-dir=<temp>` |
| Gecko | `--headless`, `--remote-debugging-port=0`, profile in `<temp>` with prefs: `ui.useOverlayScrollbars=1`, `widget.gtk.overlay-scrollbars.enabled=true`, `layout.css.devPixelsPerPx=1.0`, `browser.cache.disk.enable=false`, `browser.cache.disk.capacity=0`, `layout.css.prefers-color-scheme.content-override=1` (the light theme), on Linux `intl.accept_languages="en-US, en"` (Firefox's own build can be in another language), font-parity prefs (`font.name.<generic>.<lang>`) |
| WebKitGTK | `WebKitWebDriver --port=<free>`; MiniBrowser `--automation` with font-parity args (`--default-font-family`, `--serif-font-family`, `--sans-serif-font-family`, `--monospace-font-family`); `GSETTINGS_BACKEND=memory`, with or without the private display, so GTK does not read the desktop's settings and pages see the light theme (`GTK_THEME` and `settings.ini` do not change what the page sees, and moving `XDG_CONFIG_HOME` resizes form controls; the planted pages are pixel-identical with and without it, 2026-12-22); `GDK_BACKEND=wayland`, `WAYLAND_DISPLAY=<private weston socket>`, `DISPLAY` unset. Headless Weston has no GPU: `GSK_RENDERER=cairo` and `WEBKIT_DISABLE_DMABUF_RENDERER=1`, or the browser dumps core before the first frame. It has no desktop session either: `GDK_DEBUG=no-portals` (appended to any inherited `GDK_DEBUG`), or GDK waits 25 s per portal query on a session bus whose xdg-desktop-portal never answers (CI runners) and `POST /session` times out |
| WPE (optional) | `WPEWebDriver --port=<free>`; MiniBrowser `--automation --headless --size=<viewport>` and `--config-file` with a `[websettings]` block carrying the same four font families (WPE has no `--*-font-family` flags). No compositor needed. `OMNISNAP_WEBKIT=wpe` selects it over WebKitGTK; discovery lists both and the id is `wpe` |
| Safari | `safaridriver --port=<free>` (macOS); visible window by design (no headless mode) |

The Blink row is exactly what `blinkArgs` returns (`TestBlinkArgsMatchTheSpec` reads it, so the row holds only the flags, in order). `OMNISNAP_NO_SANDBOX=1` adds `--no-sandbox --disable-dev-shm-usage` for restricted hosts such as containers and CI runners (`blink.go`); the product never sets it itself.

A neutral launch (`--neutral`, `SPEC-branded.md`) uses `process.StartBlinkWith`: the per-browser switches of `branded.NeutralLaunch` go after the Blink row's, and its preferences are written as `<temp>/profile/Default/Preferences` before the browser starts. Today only Brave has an entry, and it is preferences only, so no Blink switch changes. Empty options are the Blink row exactly.

For the branded checks only, `process.StartBlinkVisible` drops `--headless=new` and, on Linux, runs the browser on the same private Weston display (`--ozone-platform=wayland`): Edge's tracking prevention is off in headless mode (`SPEC-branded.md`). The product always launches Blink headless.

Font parity (generic families resolve to the same fonts as Blink: Liberation Serif/Sans, Noto Sans Mono by default) is applied here because it is a launch option; `capture` verifies it.

### Profiles

- A fresh temporary profile per launch, under `<os-temp>/omnisnap-<pid>-<n>/`, never the user's profile (Chrome 136+ also refuses remote debugging on the default data dir).
- Snap Firefox: profile under `~/snap/firefox/common/omnisnap-<pid>-<n>/` (its `/tmp` is private).
- Branded browsers: a **copy** of the warmed template profile (`SPEC-branded.md`) per launch; under `--neutral`, a new profile with the browser's neutral preferences seeded, never a template.
- A `owner.lock` file with the owning pid in each temp dir.

### Cleanup (three layers)

1. **Normal exit:** close sessions, kill the process tree, delete the temp dir.
2. **Abnormal exit:** Windows Job Object kills every child when `omnisnap` dies; on Unix each browser runs in its own process group and a signal handler (SIGINT, SIGTERM, SIGHUP) kills the groups and deletes the dirs.
3. **Next start (sweeper):** delete `omnisnap-*` temp dirs whose `owner.lock` pid is not alive; kill leftover processes recorded there. This also covers SIGKILL.

### Resources

- What pages see on Linux (`align-browser-environment`): a mouse, English and a 1920x1200 screen in every engine, so that none lays a page out for a visitor the others do not have.
  - **Mouse:** Blink through its `--blink-settings` (hover 2, fine pointer 4), WebKitGTK through Weston's `--fake-seat`, which exists from Weston 15 on. Weston refuses an option it does not know, so `weston --help` is read once per process; without the option WebKitGTK reports a touch screen and the run warns once. WPE has no pointer (backlog B62).
  - **English:** every browser and driver starts with `LC_ALL=en_US.UTF-8`, `LANG=en_US.UTF-8` and `LANGUAGE=en_US`, whatever the system has. On macOS and Windows the browsers follow the system.
  - **Screen:** Weston's 1920x1200. Blink gets it with the viewport (`SPEC-drivers.md`), Firefox from `MOZ_HEADLESS_WIDTH` and `MOZ_HEADLESS_HEIGHT`. Brave needs its screen protection off for it (`--brave-screen`, on by default; `SPEC-branded.md`). WPE reports its viewport.
- Headless display: one private Weston per `omnisnap` process (`--socket=omnisnap-<pid>-<ts>`), started lazily, stopped with the process.
- Concurrency: at most one browser per engine per `omnisnap` process (lanes in `capture` run engines in parallel, not instances), and at most N live browsers per job: `--max-browsers N`, default 3, a flag and not a job field (how much memory a machine can spare belongs to the machine). A job with more engines than N captures in consecutive **groups**: a group launches engines in job order, baseline first, until N are live (a failed launch does not count), captures every page, and closes all its browsers before the next group launches. The baseline's run a in the first group decides reachability, once; later groups skip the pages it found unreachable. A job with N engines or fewer is one group and runs exactly as without the cap. Live pages can drift between groups; `--max-browsers` with the engine count restores the all-at-once order.
- Out-of-memory score (Linux): every process Omnisnap launches (browsers, drivers, the private Weston) and every descendant runs with `oom_score_adj` 1000, set right after start and re-applied to every launched tree each time a session is opened and after each page loads, before it is captured (renderers forked before the first write, Chrome lowering its renderers' scores, and content processes a page load forks or reprioritizes: backlog B30). Under memory pressure the kernel kills one of Omnisnap's browsers before any process the user started, and the crash policy retries or reports the engine as lost. Omnisnap's own process and processes it did not start are untouched; a failed write is ignored (reported once under `--verbose`). Windows and macOS have no such score, and Omnisnap changes no priority or memory setting there.
- No disk caches (above): a crawl would otherwise write hundreds of MB per session, and on WSL the virtual disk on C: never gives it back.

## Commands

```
go test ./internal/process/...                     # unit: config building, sweeper logic on fake dirs
go test -tags browsers ./internal/process/...      # launch, kill -9 the parent, assert no orphans
```

## Project structure

`internal/process/{launch.go, launch_linux.go, launch_unix.go, launch_windows.go, blink.go, blink_visible_linux.go, blink_visible_other.go, gecko.go, prefs.go, webkit.go, wpe.go, pointer_other.go, safari_darwin.go, driver.go, profile.go, template.go, sweep.go, job_windows.go, pgroup_unix.go, pgroup_windows.go, oom_other.go, wait_linux.go, wait_other.go}`. `webkit.go` also starts the private Weston display. There is no `testdata/process/`: the tests work in temporary directories (`t.TempDir()`).

## Code style

Per conventions. Every `Start` returns a handle whose `Close(ctx)` is idempotent and always called via `defer`; the sweeper is a pure function over a directory listing plus a "pid alive" func, so it's unit-testable.

## Testing strategy

- Unit: launch arguments and prefs per family (golden lists); sweeper decisions on fake temp trees (alive / dead / foreign dirs).
- Integration (`browsers` tag, the CI runners): launch each engine 20 times; kill the parent with SIGKILL / TerminateProcess mid-capture; next start leaves **zero** browser processes and **zero** `omnisnap-*` dirs. The CI matrices are Linux, Windows and macOS.
- WebKitGTK: no window appears (Weston headless); `WEBKIT_HEADLESS=0` debug switch shows windows. Without weston the lane runs visible on the desktop and the viewport cannot be set.
- WPE: no window ever appears; the viewport is fixed by `--size` at launch.
- Every browser gets `TMPDIR` (and `TMP`/`TEMP`) inside its own temp dir, so Chrome's singleton socket and Firefox's extension staging die with it; a path long enough to break Chrome's 108-byte singleton limit keeps the child's default instead.

## Boundaries

- **Always:** one temp root per run; delete it; record what was launched in `host.json`.
- **Ask first:** changing any launch flag or pref (they change what is measured); raising the live-browser cap.
- **Never:** touch the user's real profile or default data dirs; leave a process running after `omnisnap` exits; write outside the temp root and the job output.

## Success criteria

1. After 100 runs that end normally, 0 leftover processes and 0 leftover temp dirs on the CI runners (Linux, Windows and macOS).
2. After 20 runs killed with SIGKILL / TerminateProcess, the next start removes every leftover within 2 s; none survive.
3. A full planted-suite capture (31 pages × 3 engines × 2 runs) writes < 200 MB outside the job output directory at peak, and 0 bytes after exit.
4. Peak resident memory of all browsers together ≤ 3 GB for the planted suite with the default cap.
5. WebKitGTK and Safari integration tests pass headless (WebKitGTK) / unattended (Safari on macOS runners).

## Open questions

- Safari opens a visible window: acceptable on CI runners; on a developer Mac, warn before starting it?
- Should the sweeper also clean the spike-era leftovers (`/tmp/puppeteer_dev_*`)? Proposed: no; only `omnisnap-*`.
