# Design

## Context

Measured on 2026-12-22 on a Linux desktop with `color-scheme` set to `prefer-dark`, using a page that shows what `matchMedia` reports:

| Engine | Today | What makes it light |
|---|---|---|
| Chrome (headless) | light | `Emulation.setEmulatedMedia` with the feature `prefers-color-scheme`; it survives navigations and reaches a cross-origin iframe |
| Firefox (headless) | light | preference `layout.css.prefers-color-scheme.content-override`: 1 is light, 0 is dark; both worked |
| WebKitGTK | **dark** | `GSETTINGS_BACKEND=memory` in the driver's environment |
| WPE | not measured | to be measured (task 1.1) |
| Safari | not measured | a web search found no safaridriver capability for it |

For WebKitGTK, these did not work: `GTK_THEME=Adwaita`, `GTK_THEME=Adwaita:light`, a light `settings.ini`, an empty `XDG_CONFIG_HOME`. Changing `XDG_CONFIG_HOME` also changed the size of form controls. With the memory backend, a button and a select kept the sizes they have today.

## Goals / Non-Goals

**Goals:**
- The same theme in every engine Omnisnap can control, on any desktop.
- A run that could not get it says so.

**Non-Goals:**
- Capturing in dark, or in both themes.
- Hiding or lowering findings when themes differ.

## Decisions

### 1. Light, always

Light is what Chrome, the baseline, and Firefox already use when headless, so their captures do not change, and it is what a page gets when a user states no preference.

*Alternative:* follow the desktop in every engine. Findings would depend on the machine, and CI and a laptop would disagree.

### 2. Set it from outside the page

Each engine gets the theme by its own mechanism from the table, before the first navigation, so the page's CSS and scripts both see it. For Blink the call goes in `cdp.NewSession`, which also covers the branded browsers.

*Alternative:* inject CSS or override `matchMedia`. A script cannot change which `@media` rules apply, and WebDriver Classic has no script that runs before the page's own.

### 3. `GSETTINGS_BACKEND=memory` for WebKitGTK

GTK then uses its built-in defaults instead of the user's settings. Besides the theme, that covers the desktop's font name, text scaling and hinting, so text could be drawn differently from today. Task 1.2 compares captures before and after. If anything but the theme moves, stop and take it to the owner.

### 4. Record what the page saw

After settling, capture evaluates `matchMedia('(prefers-color-scheme: dark)').matches` in its own call and writes `meta.colorScheme` as `light` or `dark`. `extract.js` is pinned and stays as it is. The property is optional, so bundles written before stay valid and simply have no value.

### 5. Warn when they differ

The comparison adds a warning when both captures have a value and the values differ. Findings are not filtered: the warning tells the reader why there are so many.

## Risks / Trade-offs

- [The memory backend changes text rendering] → Task 1.2 checks it before anything else is built on it.
- [WPE ignores the variable] → Its captures record the theme and the warning covers it. The spec requires light only of engines that can be set.
- [A site chooses its theme by a cookie or the clock, not by the media query] → Not covered. The recorded value says what the browser reported, not what the site drew.

## Open Questions

- Whether Safari follows the macOS appearance under safaridriver. It needs a Mac; until then the warning covers it.
