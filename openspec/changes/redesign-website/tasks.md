# Tasks

## 1. Design system and shared shell

- [x] 1.1 Add IBM Plex Sans 400, 600 and 400 italic and IBM Plex Mono 400 as woff2 in `site/fonts/` from IBM's `IBM/plex` release, with `OFL.txt`. Use the Latin split files if the four full files exceed about 150 KB (design 2). Verify: `du -ch site/fonts/*.woff2` is at most about 150 KB, and `OFL.txt` is present.
- [x] 1.2 Rewrite `site/site.css` around the Blueprint tokens (design 1): light and dark sets on `:root`, `@media (prefers-color-scheme: dark)` when no choice is stored, `:root[data-theme]` overrides, `@font-face` with `font-display: swap`, visible focus rings, `prefers-reduced-motion`, and the corner-tick, dimension-line and grid motifs. Keep the `.markdown-body`, `markdown-accessiblity-table` and `.pl-*` rules working. Verify: the built pages render in both themes in headless Chrome, and `--diff` has its final value from an AA contrast check (recorded in the PR).
- [x] 1.3 Rewrite `page()` in `tools/site/build.py` with the new shell (design 8):
  - the inline theme script at the top of `<head>`;
  - a preload for the body font;
  - the header with the inlined logo mark, the nav and the theme toggle;
  - the footer columns with the deployed version;
  - `<script src="/site.js" defer>`.
  Verify: a new test checks the header, nav, footer version and theme toggle on every built page.
- [x] 1.4 Copy `site.js`, `site/fonts/` and `site/img/` into the output in `build_landing`, next to `site.css` and the tab icons. Verify: a new test asserts each asset exists in the built output and that the build fails if one is missing.
- [x] 1.5 Add a test that no page the build writes, other than `/demo/`, has a `src=`, stylesheet `href=`, `@import` or `url()` pointing at another origin (spec "Nothing is loaded from third parties"). Verify: `python3 -m unittest discover tools/site` passes, and the test fails when an external stylesheet link is added to `page()`.

## 2. Progressive-enhancement script

- [x] 2.1 Write `site/site.js` (design 3): copy buttons on `pre` (drops `$ ` prompts), the install tablist (ARIA roles, arrow/Home/End keys, remembered choice), the TOC highlight with `IntersectionObserver` and `aria-current`, and the theme toggle stored in `localStorage`. Every `localStorage` access is wrapped in try/catch. Verify: under about 3 KB (`wc -c`), and checked by hand in Chrome, Firefox and WebKit (GNOME Web): copying an install command puts only the command on the clipboard, the tabs work from the keyboard, and the theme carries from `/` to `/docs/`.
  - Note 2026-12-02: the owner accepted the task as it stands. `site/site.js` is 5,627 bytes, above the "about 3 KB" target. The hand check in Chrome, Firefox and GNOME Web was not recorded in this task.
- [x] 2.2 Check the site with JavaScript disabled (spec "Pages work without JavaScript"). Verify: a test asserts the binary, npm and PyPI install commands are all in the landing HTML as built, and a headless Chrome screenshot with scripts disabled shows all three.

## 3. Landing page

- [x] 3.1 Read the "`article.card` wraps differently" finding (corrosion-vst.org, Chrome vs WebKitGTK) from the `omnisnap-merged` artifact of release run 46175620749: its selector, line counts and widths. Verify: the values and their source path are noted in the PR description.
- [x] 3.2 Draw the hero SVG from those values, inline in `site/index.html` (design 4): two panes, the outlines in `--primary` vs `--diff`, dimension labels, the theme colours through `currentColor` and CSS variables, `<title>` and `<desc>`, and a caption naming corrosion-vst.org and the release. Verify: in a 1280x800 headless Chrome window the SVG and its selector are visible without scrolling (spec "The first screen shows the product").
- [x] 3.3 Take the viewer screenshot from the same bundle with headless Chrome at 1280 px CSS width, light theme. Save it as `site/img/report.webp`, or as a PNG only if WebP looks poor at the size limit (design 5). Verify: the file is under about 150 KB.
- [x] 3.4 Rewrite the rest of `site/index.html`: the hero copy and actions; the engine strip; feature cards with inline SVG icons; the four-step "how it works" diagram; the install section as headed `<section>`s for the binary, npm and pip; the CI snippet; the screenshot with `width`, `height`, `loading="lazy"` and `alt`, linking to `/demo/`; and the closing band. Keep the `{{version}}`, `{{npm_version}}` and `{{pypi_version}}` placeholders. Verify: the existing landing tests pass (install commands, Action snippet, links to `/demo/`, `/docs/`, `/schema/` and GitHub), and a new test checks for the screenshot's link to `/demo/`.

## 4. Docs, schema list and 404

- [x] 4.1 Add `toc(body)` to `build.py` (design 6). It returns the `h2`/`h3` ids and text after `fix_anchors`, without the anchor octicon, and raises `BuildError` for a guide with no `h2`. Verify: tests with the saved fixtures check that the Action guide's TOC holds "Before you start" → `#before-you-start`, and that a guide with no `h2` fails the build.
- [x] 4.2 Lay out the guide pages (design 6): the guide sidebar from `GUIDES` with `aria-current="page"` on the current guide, the article, and "On this page" as a `<details>` block. Make the grid three columns from 1100 px. Turn the docs index into three cards with one line each. Verify: tests check that each guide links to the other two and marks itself (spec "Moving between guides"), plus screenshots of one guide at 1280 and 390 px.
- [x] 4.3 Render the schema list as cards (design 7): `title`, the URL in mono, and the first sentence of `description`. Verify: a test checks each card holds text from its schema's `description` (spec "The list says what each schema is for"), and the existing schema URL and header tests still pass.
- [x] 4.4 Redesign `build_404` with links to Home, Docs and Demo. Verify: the existing 404 test passes, and a test checks the three links.
- [x] 4.5 Update `specs/SPEC-website.md`:
  - "Code style": self-hosted fonts and the first-party script are allowed, every page works without the script, and nothing is loaded from third parties;
  - the page table;
  - "Project structure": `site.js`, `fonts/` and `img/`;
  - "Testing strategy": the new tests and the screenshot and axe checks.
  Verify: the text matches the delta spec's requirements.
- [x] 4.6 Update `docs/internals/Website.md` (the page table, the build steps, how to refresh the hero numbers and the screenshot, and every new file in `## Source files`) and `docs/internals/Repository-Layout.md`. Verify: `grep -rl 'site/' docs/internals/` lists no page left stale, and `TMPDIR=$HOME/.cache/omnisnap-gotmp go test ./test/internals/` passes.

## 5. Integration check before the PR

- [x] 5.1 Build the whole site locally with the real renderer and a demo: `python3 tools/site/build.py --version v0.2.0-rc.5 --demo <bundle>`. Verify: the build succeeds, every internal link resolves, and `/demo/` is the viewer's `report.html`, byte for byte.
- [x] 5.2 Take headless Chrome screenshots of the landing page, one guide, the schema list and the 404 page, at 1280 and 390 px, light and dark. Check that no page scrolls sideways at 390 px. Verify: the 16 screenshots are ready for the PR description.
- [x] 5.3 Run axe-core (`npx`, local only) on the same four pages in both themes. Verify: no WCAG 2.2 AA violations.
- [x] 5.4 Measure first-load weight. Verify: fonts, `site.js` and the screenshot together come to under about 300 KB (design goal).
- [x] 5.5 Run the whole suite. Verify: `python3 -m unittest discover tools/site` and `TMPDIR=$HOME/.cache/omnisnap-gotmp go test ./...` both pass.

## 6. Candidate v0.2.0-rc.5

- [x] 6.1 Bump every version string from `v0.2.0-rc.4` to `v0.2.0-rc.5` (Release-Process step 1) and write `docs/release-notes/v0.2.0-rc.5.md` describing the redesign. Verify: `git grep -n 'rc\.4'` shows only history (release notes, OpenSpec records), and the version tests pass.
- [x] 6.2 Update `openspec/changes/release-v0-3-0/tasks.md`: add the rc.5 candidate task, and move task 4.2's checks from rc.4 to rc.5. Verify: `openspec validate release-v0-3-0 --strict` passes.
- [x] 6.3 Give the owner the commit message, plus the PR title and body with the screenshots. After the owner merges and tags `v0.2.0-rc.5`, check the release run and the live site. Verify: the release run is green, omnisnap.org serves the new pages, and every check from 5.2 and 5.3 holds on the live site.
  - 2026-11-28 (History ZANZIBAR-84): PR #26 merged, `v0.2.0-rc.5` tagged; release run 46197887129 green; omnisnap.org serves the redesigned pages; the live pages checked with axe and screenshots, with no sideways scroll (`release-v0-3-0` task 3.9). Still open: the live HTML carries Cloudflare Web Analytics' beacon, injected by the account, so the 'Nothing is loaded from third parties' check from 5.3 fails on the live site. The owner keeps the beacon (2026-11-28, ZANZIBAR-86); the requirement gets reworded before this task closes.
  - 2026-11-30: reworded per ZANZIBAR-86. The delta's requirement is now "The site's own pages load nothing from third parties", with two scenarios (the built files reference no other origin; the live site adds only Cloudflare Web Analytics' beacon); `SPEC-website.md` ("Themes and script", "Code style"), wiki `Website.md` and the test's comment say the same. Checked live the same day: fetched with browser headers, `/` loads `/site.js` and `https://static.cloudflareinsights.com/beacon.min.js/…` and nothing else from another origin (the other off-site URLs on `/`, `/docs/`, `/docs/quickstart/`, `/schema/` and the 404 are `<a>` links to GitHub). The release-notes lines are `release-v0-3-0` tasks 5.2 and 5.4.

## Workflow follow-up

- Record each finished group in History (project ZANZIBAR) with `log_work`, linked to the redesign feature and decisions.
- No stable is cut from rc.5: the owner skipped `v0.2.0` (2026-11-30), and the next release is the candidate `v0.3.0-rc.1`, then `v0.3.0` (`release-v0-3-0`). Task 2.1 and a fix found in the owner's final review go into `v0.3.0-rc.1`.
- Archive this change once rc.5 is released and its spec deltas are synced to `openspec/specs/website/`.
