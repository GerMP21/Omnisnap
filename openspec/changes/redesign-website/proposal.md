# Proposal

## Why

omnisnap.org reads like a README with a stylesheet:
- One narrow column of headings and code blocks.
- No logo on the page.
- The product's best evidence, a cross-engine report, appears only as a link.
- Docs that are long scrolls with headings as the only landmarks (the Action guide has 7 sections, 11 subsections and 7 tables).
- A schema list of five bullets on an empty page.

The stable `v0.2.0` is the release people will be sent to. The owner wants the site to look professional before it ships (2026-11-28), and has chosen to hold `v0.2.0` until the redesign is out.

## What Changes

- **A full redesign of every page the site builds**: the landing page, the docs index, the three guides, the schema list, the 404 page, and the shared header and footer. `/demo/` stays the viewer's own `report.html`, unchanged.
- **One visual direction, "Blueprint"**, chosen by the owner:
  - colours from `docs/logo.svg` (`#0A5BB5`, `#4199F0`) plus an amber for differences;
  - a faint grid behind the hero and the closing band only;
  - corner ticks and dimension lines as recurring motifs;
  - light and dark themes.
- **Self-hosted IBM Plex Sans and IBM Plex Mono** (SIL Open Font License) in `site/fonts/`, with their license file. No font CDN and no request to a third party.
- **A first-party script, `site/site.js`**, as progressive enhancement:
  - copy buttons on code blocks;
  - accessible install tabs (binary / npm / pip);
  - the docs table of contents highlighting the section being read;
  - a light/dark toggle that defaults to the OS setting.
  Every page stays complete and readable without JavaScript. Third-party CSS and JavaScript stay forbidden.
- **The landing page leads with a picture of the product.** The hero is an inline SVG drawn from a real demo finding (`article.card` wraps differently, Chrome vs WebKitGTK), with the real selector and measurements. Lower down, a committed screenshot of the real report viewer links to `/demo/`. New sections:
  - an engine strip (Blink, Gecko, WebKit);
  - feature cards with inline SVG icons;
  - a four-step "how it works" diagram;
  - install tabs;
  - the CI snippet;
  - a closing call to action;
  - a footer in columns.
- **Docs pages get navigation.** A sidebar lists the three guides, and a table of contents is built from each guide's own `h2`/`h3` headings, which `tools/site/build.py` already processes. Tables and code blocks get the site's styling.
- **The schema list becomes cards**, each with the schema's `title`, its URL and the first sentence of its `description`.
- **Release path:** the redesign ships as the candidate `v0.2.0-rc.5`, so the new site build is proven by a real release run and deploy before the stable. `v0.2.0` is then rc.5 plus the version bump, after the owner's final review. CONVENTIONS allows no site changes between a candidate and its stable (only version strings, release notes and docs), so a fix found in that review needs a `v0.3.0-rc.1`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `website`:
  - The site's code-style rule changes from "one stylesheet and no third-party CSS or JavaScript" to also allow self-hosted fonts and a first-party script, with every page usable without that script.
  - The landing page shows a picture of the product, not only a link to the demo.
  - Docs pages gain navigation between the guides and a table of contents within each guide.
  - The schema list shows each schema's description.

## Impact

- **Files:**
  - `site/index.html` (rewritten);
  - `site/site.css` (rewritten);
  - new `site/site.js`, `site/fonts/` (Plex woff2 files and `OFL.txt`) and `site/img/` (the report screenshot);
  - `tools/site/build.py`: the page template, the docs layout with sidebar and table of contents, the schema cards, the 404 page, and copying the new assets;
  - `tools/site/test_build.py`;
  - `THIRD-PARTY-NOTICES.md`: the IBM Plex fonts' SIL Open Font License notice (`release-v0-3-0` task 5.5; added to this list 2026-12-02).
- **Size** (corrected 2026-12-02, `update-records-and-user-docs` 1.5; measured with `du -cb site/fonts/*.woff2 site/img/*`): 84.7 KB of fonts and the 123.0 KB `report.webp`, 207.7 KB together (213.3 KB with the 5.6 KB `site.js`), against the design goal and task 5.4's "under about 300 KB" for fonts, script and screenshot on first load, all cached. This line first said "about 120 KB of fonts and one screenshot (target under 150 KB)", and `site.js` "under about 3 KB", which contradicted the design and the files.
- **Dependencies:** no new build dependency (still the Python standard library) and no new runtime service. The worker and `wrangler.json` serve the new static files unchanged.
- **Docs:**
  - `specs/SPEC-website.md` ("Code style", the page table, "Testing strategy");
  - the wiki pages `docs/internals/Website.md` and `docs/internals/Repository-Layout.md`;
  - the OpenSpec change `release-v0-3-0`: a new task for `v0.2.0-rc.5`, and task 4.2's checks move from rc.4 to rc.5.
- **Release:** `v0.2.0` waits for `v0.2.0-rc.5`. Every version string moves from rc.4 to rc.5 (Release-Process step 1).
- **Unchanged:** the CLI, the viewer and `/demo/`, the Action, the schemas and their URLs, the deploy triggers.
