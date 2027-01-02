# Design

## Context

See proposal.md for what each browser says today. What was tried on 2026-12-28, in a copy of the launch code outside the repository:

| Fix | Result |
|---|---|
| Chrome `--blink-settings=primaryHoverType=2,availableHoverTypes=2,primaryPointerType=4,availablePointerTypes=4` | mouse and hover in Chrome, Chromium, Edge and Brave |
| Weston `--fake-seat` | mouse and hover in WebKitGTK, with Weston 15.0.1 |
| `LC_ALL=en_US.UTF-8 LANGUAGE=en_US` on a Spanish system | `en-US` in Chrome, Firefox and WebKitGTK |
| `Emulation.setUserAgentOverride` on the frame's session | the frame reads the regular user agent |

Not tried: Windows or macOS. The screen size and a missing `en_US.UTF-8` locale were tried later (decisions 4 and Risks). WPE reports no pointer, and no way to give it one was found.

`--fake-seat` is not in the sources of Weston 12, 13 and 14, and Weston refuses an option it does not know. Continuous integration installs Weston from Ubuntu.

## Goals / Non-Goals

**Goals:**
- The engines answer the same, with the answers of an ordinary desktop.

**Non-Goals:**
- Emulating a phone, or letting a job choose the pointer, the language or the screen.
- The `system-ui` font (backlog B60), and WPE's pointer (backlog B62).

## Decisions

### 1. A mouse, not "none"

The viewport is a desktop's, and Firefox and a real visitor have a mouse there.

*Alternative:* make every engine report no pointer: it would show pages in a state that almost no visitor sees.

### 2. Ask Weston what it knows

`StartDisplay` reads `weston --help` once per process and adds `--fake-seat` only when it is listed. Reading the option is safer than comparing versions, which distributions patch. Without it, the run warns through the existing `warning` progress event and the human output.

### 3. English through the environment, plus Firefox's preference

Every browser on Linux is started with `LC_ALL=en_US.UTF-8`, `LANG=en_US.UTF-8` and `LANGUAGE=en_US`. Firefox's own build can be in another language, so `intl.accept_languages` is set to `en-US, en` as well. It is what the benchmark has always run with, so it adds no change of its own to its results.

*Alternatives:*
- Follow the system in every engine: nearer to the person running it, but the same job would give other results on another machine, and `C` would need a rule anyway.
- A job setting: possible later without changing this default.

### 4. The screen is Weston's

1920x1200 is what WebKitGTK already has. Chrome gets it through `screenWidth` and `screenHeight` of the viewport override that is already sent; Firefox through `MOZ_HEADLESS_WIDTH` and `MOZ_HEADLESS_HEIGHT`. Task 1.1 tried both: they work in Chrome, Chromium, Edge and Firefox.

Brave ignores the override and shows pages a screen near the window's size (1440x900 for a 1280x800 window), as part of its protection against fingerprinting. `--disable-features=BraveBlockScreenFingerprinting` makes it 1920x1200. The owner decided on 2026-12-28 to use it by default, with a flag: `--brave-screen`, true unless given as false. The alternative was to accept the exception, since Brave otherwise runs as shipped; then every page that reads `screen.width` would differ in Brave. It is a flag only, not a job field, and has an effect on Linux only, where Omnisnap sets a screen.

### 5. The user agent goes to frames only

`attachChild` sends the page's override to a child of type `iframe` before it lets it run. Workers of other kinds keep the documented exception: on a service worker the call answers without an error and `navigator.userAgent` stays the same.

*Alternative:* the `--user-agent` switch. It reaches shared and service workers too, but empties three client hints (`send-regular-chrome-user-agent`, design).

### Planted pages, before and after (2026-12-28)

The 55 planted pages in Chrome, Firefox and WebKitGTK, with the build before the four changes of that day and the one after: the geometry of the 165 captures is identical. 17 pictures differ, all in WebKitGTK, and none because of this change: with the drivers of the old build they are the old pictures again. They come from `mark-uncaptured-picture-areas`, where the rows that two frames share are now the first frame's; WebKitGTK draws the top left pixel of a frame gray.

## Risks / Trade-offs

- [A person who tests a page in their language gets it in English] → It is the breaking change of the proposal. The documentation and the release notes say it first.
- [`--blink-settings` is not a stable interface: a later Chrome can drop or renumber it] → The conformance suite reads the media features in every engine, so it fails when that happens.
- [The locale is not installed] → With `LANG=es_ES.UTF-8`, not installed here, WebKitGTK reported `en-US`. Tried on 2026-12-28 with `en_US.UTF-8` itself hidden from the C library (`LOCPATH` at an empty directory, instead of a container): `TestConformanceEnvironment` passes in Chrome, Firefox, WebKitGTK and WPE.
- [A fake seat puts a pointer over the page] → The specification asks that nothing is hovered, and a test checks it.
- [Continuous integration keeps testing WebKitGTK with a touch screen until its Weston is 15] → The test asks for the mouse only when Weston has the option, and for the warning otherwise.
