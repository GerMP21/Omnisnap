# Spec Delta

## Purpose

Says what the browsers that Omnisnap starts tell a page about its visitor's pointer, language and screen, so that a page has no reason to lay itself out differently in each engine.

## ADDED Requirements

### Requirement: Every engine reports a mouse

Blink browsers, Firefox and, on Linux with a display server that can provide a pointer, WebKitGTK SHALL report to every page `pointer: fine`, `any-pointer: fine`, `hover: hover` and `any-hover: hover`. No element SHALL be in its `:hover` state because of it.

#### Scenario: A page with rules for touch screens
- **GIVEN** a page that hides a paragraph under `(hover: none)` and widens a link under `(pointer: coarse)`
- **WHEN** it is compared between Chrome, Firefox and WebKitGTK
- **THEN** no cause is reported on either element

#### Scenario: Nothing is hovered
- **GIVEN** a page whose every element turns red under `:hover`
- **WHEN** it is captured in any engine
- **THEN** no element is red

### Requirement: A missing pointer is a warning

When WebKitGTK runs on a display server that cannot provide a pointer, the run SHALL go on, and SHALL warn once that WebKitGTK reports a touch screen and which version of the server is needed.

#### Scenario: An older Weston
- **GIVEN** Weston 14, which has no option for it
- **WHEN** a job captures WebKitGTK
- **THEN** the captures are made, and the run has one warning that names WebKitGTK and Weston 15

### Requirement: Every engine asks for pages in English

On Linux, Blink browsers, Firefox, WebKitGTK and WPE SHALL report `en-US` as the first of `navigator.languages`, as the locale of `Intl`, and in the `Accept-Language` header, whatever the system's language is.

#### Scenario: A Spanish system
- **GIVEN** `LANG=es_UY.UTF-8`
- **WHEN** a page is captured in Chrome, Firefox and WebKitGTK
- **THEN** all three request it in `en-US`

#### Scenario: A container without a language
- **GIVEN** `LANG=C.UTF-8`
- **WHEN** a page is captured in WebKitGTK
- **THEN** its `navigator.language` is `en-US`, not `C`

### Requirement: Every engine has the same screen

On Linux, Blink browsers, Firefox and WebKitGTK SHALL report a screen of 1920x1200 CSS px, and the viewport SHALL still be the job's. Brave SHALL report it too, unless the run is started with `--brave-screen=false`, which SHALL leave Brave's protection against fingerprinting by the screen as shipped.

#### Scenario: The default viewport
- **WHEN** a page is captured with the 1280x800 viewport in Chrome, Firefox and WebKitGTK
- **THEN** `screen.width` is 1920, `screen.height` is 1200, `innerWidth` is 1280 and `innerHeight` is 800 in all three

#### Scenario: Brave keeps its own screen

- **WHEN** a run that includes Brave is started with `--brave-screen=false`
- **THEN** Brave starts without the switch that turns off its screen protection
