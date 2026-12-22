# Design

## Context

The site is built by `tools/site/build.py`, using only the Python standard library, from the release tag:
- `page()` wraps every generated page in one header/footer template.
- `site/index.html` is the landing body, with `{{version}}`-style placeholders.
- The guides are GitHub's rendered HTML. The build extracts the article, rewrites links and strips the `user-content-` prefix from heading ids (`fix_anchors`), so each `h2`/`h3` already carries a plain id.
- `site/site.css` and the tab icons are copied as they are.
- The worker passes every non-schema path to the static assets, so new files need no worker change.

The deploy builds and publishes the site inside the release run (`deploy.yml`, called by `release.yml`), from the tag's own files. That is why the redesign has to ship in a candidate before the stable (proposal, "Release path").

What the site must do is in `specs/website/spec.md`. This document covers how.

## Goals / Non-Goals

**Goals:**
- One design system (tokens, type, motifs) shared by every generated page, in one stylesheet.
- No regressions to what the site already guarantees: versions match the tag, links resolve, schema URLs and headers are unchanged, and the demo is published the same way.
- Fast and accessible:
  - WCAG 2.2 AA contrast in both themes;
  - visible focus;
  - `prefers-reduced-motion` respected;
  - fonts, script and screenshot together under about 300 KB on first load, then cached.

**Non-Goals:**
- Restyling the report viewer or `/demo/`.
- Rewriting the guides' content. Their Markdown is the source of truth for both GitHub and the site.
- Site search, analytics, a blog or new pages.
- A static-site generator or any build dependency beyond the standard library.

## Decisions

### 1. The "Blueprint" design tokens

`site.css` defines every colour, size and spacing as a custom property on `:root`, with a dark set applied two ways: by `@media (prefers-color-scheme: dark)` when no choice is stored, and by `:root[data-theme="dark"]` / `[data-theme="light"]` when the visitor picked one.

| Token | Light | Dark | Use |
|---|---|---|---|
| `--ink` | `#0f1a2a` | `#e3ecf7` | text |
| `--paper` | `#f7f9fc` | `#0b1220` | background |
| `--primary` | `#0A5BB5` | `#4199F0` | links, buttons, the logo's main layer |
| `--secondary` | `#4199F0` | `#0A5BB5` | the logo's offset layer, accents |
| `--diff` | an amber, final value set by contrast check | lighter amber | what differs, in the hero and the "how it works" diagram |
| `--grid` | `--primary` at about 6% | `--secondary` at about 8% | the grid behind the hero and the closing band |

The motifs are drawn with CSS (borders and pseudo-elements, or a `linear-gradient` grid), not images:
- corner ticks on cards and code blocks;
- dimension lines (`|<-- label -->|`) as section dividers;
- the grid, only behind the hero and the closing band, so body text sits on plain paper.

**Alternatives:** the "dark dev-tool" and "clean technical" directions (owner chose Blueprint, 2026-11-28); a CSS framework (rejected: the spec forbids third-party CSS, and one hand-written stylesheet stays small).

### 2. Self-hosted IBM Plex, Latin subset, four files

- `site/fonts/` holds woff2 files for IBM Plex Sans 400 and 600, IBM Plex Sans 400 italic, and IBM Plex Mono 400, from IBM's release (`IBM/plex` on GitHub), with `OFL.txt` next to them.
- `@font-face` uses `font-display: swap`, with system fonts as fallback.
- Only the regular Sans weight is preloaded.
- If the four files exceed about 150 KB, the Latin subset of IBM's "split" distribution is used instead of the full files.

**Alternatives:**
- System fonts only (owner chose Plex);
- Inter with JetBrains Mono;
- Google Fonts (rejected: a third-party request, which the new "Nothing is loaded from third parties" requirement forbids).

### 3. `site/site.js`: progressive enhancement, no framework

One deferred script, under about 3 KB, that adds only conveniences:
- **Copy buttons.** On every `pre`, a button copies the code text. Lines starting with `$ ` lose the prompt. It uses `navigator.clipboard`, and the button says "Copied" for 2 s.
- **Install tabs.** The markup is a list of `<section>`s, each with its own heading, so without JS they read as stacked blocks. The script turns them into a WAI-ARIA tablist (arrow keys, Home/End) and remembers the chosen tab in `localStorage`.
- **TOC highlight.** An `IntersectionObserver` sets `aria-current="true"` on the table-of-contents link of the section in view.
- **Theme toggle.** A button in the header switches light/dark and stores the choice in `localStorage`.

To avoid a flash of the wrong theme, `page()` puts a one-line inline script at the top of `<head>` that copies a stored choice to `<html data-theme>` before the stylesheet paints. Without JS, the OS preference applies.

This is site code, not product code. The CONVENTIONS freeze on JavaScript between a candidate and its stable is met anyway, because the script ships in `v0.2.0-rc.5` and does not change before `v0.2.0`.

**Alternatives:** CSS-only tabs with radio inputs (weaker keyboard and screen-reader behaviour, and no copy button is possible without JS); no script at all (owner chose to add it).

### 4. The hero: an inline SVG drawn from a real finding

- `site/index.html` inlines an SVG of the demo finding "`article.card` wraps differently" (corrosion-vst.org, Chrome vs WebKitGTK): two panes, the card's text lines, the element outlined in `--primary` vs `--diff`, and dimension labels.
- The selector, line counts and widths are taken from that finding's capture data in a demo bundle at implementation time (the release run's `omnisnap-merged` artifact) and written into the SVG as text. They are not invented.
- The SVG uses `currentColor` and the CSS tokens, so it follows the theme, and it carries a `<title>` and a text description for screen readers.

**Alternatives:**
- A screenshot crop in the hero (one theme, about 150 KB, goes stale; used lower on the page instead);
- Cropping a fresh finding at every deploy (rejected: the standard-library build cannot crop images, and the hero would change unpredictably).

### 5. The report screenshot

- `site/img/report.webp` (with a PNG fallback only if WebP proves too heavy for a clean result) is one screenshot of the viewer on a demo finding, at 1280 px CSS width, light theme.
- It is taken with headless Chrome from the same demo bundle.
- It shows with explicit `width`/`height`, `loading="lazy"` and descriptive `alt`, and links to `/demo/`.
- The way to regenerate it is written in `docs/internals/Website.md`.

### 6. Docs layout: sidebar plus a TOC from the guide's own headings

- `build_docs` passes each guide through a new `toc(body)` step. It collects the `h2`/`h3` elements with their ids, which exist after `fix_anchors`, and their text without the anchor octicon.
- The guide page is a three-column grid at 1100 px and wider: the guide list on the left, the article in the middle, "On this page" on the right.
- Below that width, the guide list becomes a row above the article and the TOC becomes a `<details>` block, open on wide screens and closed on phones.
- **A guide with no `h2` fails the build** (`BuildError`), the same way an unresolved link does. A silently missing TOC would break the "A guide lists its sections" scenario without anyone noticing.
- The docs index becomes three cards (title plus one line), defined next to `GUIDES`.

**Alternatives:** a client-side TOC built by `site.js` (rejected: the TOC would vanish without JS, breaking "Pages work without JavaScript").

### 7. Schema cards

- `build_schemas` renders one card per schema: `title`, the URL in Plex Mono, and the first sentence of `description` (the text up to the first `. `, with the file-name parenthetical kept as it is).
- The schema files and their URLs are untouched.

### 8. Shared shell

- **Header:** the logo mark (the bold `site/favicon.svg` geometry, inlined), the "Omnisnap" wordmark, the nav (Demo, Docs, Schemas, GitHub) and the theme toggle.
- **Footer:** columns for Product (Demo, Docs, Schemas), Project (GitHub, Releases, License AGPL-3.0) and the deployed version.
- **404 page:** a short Blueprint "nothing measured here" message with links to Home, Docs and Demo.
- **One template:** all pages keep coming from `page()`, so the shell lives in one place.

### 9. Verifying the look, not just the HTML

The unit tests in `tools/site/test_build.py` check structure:
- the assets are copied;
- the TOC is extracted;
- the build fails on a guide with no `h2`;
- the schema cards are present;
- no `src=` or stylesheet `href=` points off-site;
- the install commands are present in the HTML without the script.

The look is checked by screenshots before the PR is opened:
- headless Chrome at 1280 and 390 px wide, light and dark, for the landing page, one guide, the schema list and the 404 page;
- an axe-core run (via `npx`, local only, not a dependency of the build) for AA contrast and landmarks.

The screenshots go in the PR description for the owner's review.

## Risks / Trade-offs

- [GitHub changes the HTML of its rendered Markdown, so `toc()` or the styling stops matching] → `toc()` reads only `h2`/`h3` ids, the most stable part, and the build fails loudly when a guide yields no sections. The rendered output of a saved API response stays in the test fixtures.
- [The hero's numbers go stale when corrosion-vst.org changes] → the SVG is labelled as an example from corrosion-vst.org, with the release it was taken from. It is an illustration of how findings look, not a live claim. Refreshing it is a listed step in `Website.md`.
- [Fonts add weight and a layout shift] → woff2, at most four files, `font-display: swap`, a preload for the body weight, and fallback metrics close to Plex's.
- [A bug found in the owner's final review after rc.5 can't be fixed in `v0.2.0`, because CONVENTIONS allows no site change between a candidate and its stable] → it needs a `v0.3.0-rc.1`. The screenshots and axe run before the rc.5 PR are there to catch it earlier.
- [`site.js` fails in some browser] → every page is complete without it (spec), so the cost is a missing convenience, not a broken page.
- [Contrast of `--diff` amber on paper] → its final value is chosen by the AA check, not by eye.

## Migration Plan

1. The redesign lands on `dev` through a PR. The PR's CI runs the `tools/site` tests, and the PR description carries the screenshots.
2. The same PR (or the next one) bumps every version string to `v0.2.0-rc.5` and adds `docs/release-notes/v0.2.0-rc.5.md`. `release-v0-3-0` gets the rc.5 task, and task 4.2's checks move to rc.5.
3. The owner tags `v0.2.0-rc.5`. Its release run builds and deploys the new site, and omnisnap.org shows it.
4. **Rollback:** tags never move. A broken site is fixed in `v0.3.0-rc.1`, and the previous site can be restored meanwhile by re-running the deploy workflow for `v0.2.0-rc.4` (`workflow_dispatch` with that tag).
5. After the owner's final review, `v0.2.0` is cut from rc.5 plus the version bump (`release-v0-3-0`, section 4).

## Open Questions

- Final wording of the landing page copy: kept to what the current page says, tightened in the PR, and settled in the owner's review.
- The exact amber value: chosen during the contrast check.
