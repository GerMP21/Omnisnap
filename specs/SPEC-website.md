# Spec: website

Module id: `website` · Code: `tools/site/`, `site/`, `src/worker.js`, `wrangler.json`, `.github/workflows/deploy.yml` · Depends on: `bundle-schema`, `viewer`, `ci-action` · Milestone: M2 · Conventions: [CONVENTIONS.md](CONVENTIONS.md)

## Objective

`omnisnap.org` tells a visitor what Omnisnap is, how to install it, and what a report looks like, and it keeps serving the JSON Schemas at their `$id`s. Everything on it describes a version people can install: it is built from a release tag and deployed with that release. Planned in `openspec/changes/archive/2026-11-25-add-omnisnap-website/` and redesigned in `openspec/changes/archive/2026-12-22-redesign-website/` (main spec: `openspec/specs/website/spec.md`).

## Behaviour

### Pages

| Path | Content | Source |
|---|---|---|
| `/` | What Omnisnap does. The first screen shows a picture of one element measured in two engines (a real finding from a release run), with its selector and how it differs. Then: the engines, the features, how it works, a screenshot of the report viewer linking to `/demo/`, how Omnisnap is measured with one headline figure per benchmark set, install commands (release binary, npm, PyPI), the Action snippet, and links to `/demo/`, `/docs/`, `/schema/` and GitHub | `site/index.html`, with the release's version substituted |
| `/benchmarks/` | A summary table, then each benchmark set: how it is made, how its answers are known, what it does not measure, and everything its report holds | `site/benchmarks.html`, with every figure read from `bench/results/*/report.json` at the release tag |
| `/docs/` | The three guides as cards, each with one line on what it covers | generated |
| `/docs/quickstart/` | The quick start | `docs/quickstart.md` |
| `/docs/github-action/` | The GitHub Action setup guide | `docs/github-action-setup.md` |
| `/docs/fork-comments/` | Comments on pull requests from forks | `docs/github-action-fork-comments.md` |
| `/demo/` | A cross-engine report and its screenshots | captured during the deploy |
| `/schema/` | The schemas as cards: each one's title, its URL, and the first sentence of its `description` | generated |
| `/favicon.svg`, `/favicon.ico` | The tab icon (the logo's mark, bolder for 16 px); every generated page links the SVG, and the `.ico` serves pages without an icon link, such as the demo | `site/favicon.svg`, `site/favicon.ico` |
| `/site.css`, `/site.js` | The stylesheet and the script | `site/site.css`, `site/site.js` |
| `/fonts/*.woff2`, `/fonts/OFL.txt` | IBM Plex Sans (400, 400 italic, 600) and IBM Plex Mono (400), Latin-1 subsets, and their licence | `site/fonts/` |
| `/img/report.webp` | The report viewer screenshot on `/` | `site/img/report.webp` |
| `/schema/<name>/<major>.json` | Each schema at the path its `$id` names, with `Access-Control-Allow-Origin: *` and `X-Content-Type-Options: nosniff` | `schema/*.schema.json` |
| anything else | 404, with links to `/`, `/docs/` and `/demo/` | generated |

Every generated page shares one header (the logo, the nav to Demo, Docs, Benchmarks, Schemas and GitHub, and the theme switch) and one footer, which names the deployed release.

`www.omnisnap.org` redirects (301) to the same path on `omnisnap.org`.

### Versions

Every Omnisnap version string on `/` and in the docs names the release the site was deployed with: `v<x>` for the binary and the Action, `<x>` without the `v` for npm, and the PEP 440 form for PyPI (`0.1.0rc7`). The landing page substitutes them at build time; the docs carry them because the release process bumps them before the tag.

The one exception is the release a benchmark result was measured with ("Benchmarks"). It is always a release, and it is named as an earlier one when it is not the deployed one.

### Benchmarks

- Every measured figure on `/benchmarks/` and in the landing page's summary is read, when the site is built, from a report committed under `bench/results/` at the deployed tag. None is typed by hand, and nothing is computed from the reports beyond choosing one and formatting it.
- For each set, the newest report measured with a release tag is shown. A report measured with a development build is skipped.
- These stop the build, naming the file: a report that cannot be read or has an unknown format or field, one measured or captured from a modified tree, and one from a later release than the deployed one.
- Everything in a shown report is on the page, weak rows included. Each proportion has its count and its 95% interval, and each chart has the table it is drawn from.
- A result scored from kept captures names the builds that captured them by commit, never as a release.
- A set or metric without a result reads "not measured", with the reason. It is never 0 and never left out.
- The charts are inline SVG drawn by the build. The page shows no screenshot or crop of a third-party page; it links the list of real sites.

### Themes and script

- Pages follow the operating system's light or dark preference. The theme switch overrides it, and the choice (kept in `localStorage` as `omnisnap-theme`) applies on every page visited afterwards. An inline script in `<head>` applies a stored choice before the first paint.
- Every page shows all its content and links with JavaScript off. `site.js` only adds conveniences: copy buttons on code (the copied text has no `$ ` prompt), the install tabs (WAI-ARIA tabs: arrow keys, Home and End; the choice is kept), the current-section highlight in "On this page", and the theme switch. Without it, the install methods are three headed sections and the theme switch stays hidden.
- No page the build writes, other than `/demo/`, loads anything from another origin: no font service, CDN or analytics. The live site also carries Cloudflare Web Analytics' beacon (`static.cloudflareinsights.com`), which the hosting account injects into HTML responses at the edge; it is the one exception (owner, 2026-11-28, History ZANZIBAR-86).

### Docs

- The guides are rendered with GitHub Flavored Markdown (tables and fenced code included), as on github.com.
- Each guide page has a sidebar that links the three guides and marks the current one, and "On this page", which lists its `h2` and `h3` sections and links each to its heading. A guide with no `h2` fails the build.
- Every link resolves:
  - a link to one of the three guides points at its `/docs/` page;
  - a link to any other repository file points at that file on GitHub at the deployed tag;
  - a link to a heading reaches that heading.

### Demo

- Captured during every deploy, with the release being deployed, on Linux, Windows and macOS hosts, from four pages on the owner's own sites: `https://corrosion-vst.org/`, `https://corrosion-vst.org/wiki/`, `https://synaptech-solutions.com/` and `https://synaptech-solutions.com/es`.
- Only the report and the screenshots it references are published. Captures, probes and findings files are not.
- When the capture compared nothing at all, the deploy fails and the live site is unchanged. A partial capture is published, and its report lists what was not checked.

### Deploy

- The site deploys when a release is published (the release workflow runs it after the assets are verified) and when a maintainer starts it by hand. A push to `main` does not deploy.
- A stable release always deploys. A candidate deploys only while no stable release is published: once one is, a candidate's release run skips the deploy with a notice, and the site keeps naming the stable release that `npm i omnisnap` and `pip install omnisnap` install.
- A manual deploy without a tag uses the newest stable release, or the newest candidate while there is no stable release. A tag given by hand is deployed as given, candidate or not.
- Without the Cloudflare credentials, the deploy skips with a warning before the demo capture, and the release still succeeds.

## Commands

```
python3 -m unittest discover tools/site                     # build tests, no network
python3 tools/site/build.py --version <tag> --demo <merged-dir>   # needs GITHUB_TOKEN for the docs
gh workflow run deploy.yml [-f tag=<tag>]                   # manual redeploy
```

## Project structure

- `site/`: the hand-written landing page (`index.html`), the text of the benchmarks page (`benchmarks.html`), the stylesheet (`site.css`), the script (`site.js`), the tab icons, the fonts with their licence (`fonts/`) and the report screenshot (`img/report.webp`);
- `tools/site/build.py`: writes `_site/`;
- `tools/site/bench.py`: reads the benchmark reports and renders the measured results;
- `tools/site/test_build.py`, `tools/site/test_bench.py` and `tools/site/testdata/`: its tests and fixtures;
- `src/worker.js` and `wrangler.json`: the Worker;
- `.github/workflows/deploy.yml`, called by `release.yml`.

## Code style

- The build uses the Python standard library only. The docs are rendered by GitHub's API (the repository contents endpoint with `Accept: application/vnd.github.html`, at the deployed tag), not by a Markdown package.
- The site uses one stylesheet and one first-party script, `site/site.js`: plain JavaScript, no build step, no framework. Every page works without the script.
- Fonts are self-hosted WOFF2 files under the SIL Open Font License, with `font-display: swap`.
- The built pages load nothing from third parties: no font service, CDN, analytics or third-party CSS or JavaScript. The Cloudflare Web Analytics beacon is injected by the hosting account, not written by the build (see "Themes and script").
- The demo is the viewer's own `report.html`, unchanged.

## Testing strategy

- **Unit (`tools/site`, no network):**
  - link and anchor rewriting on a saved API response;
  - the docs pages and index, the landing page's version substitution, the schema list and the 404 page;
  - the shared header, footer and theme switch on every page;
  - the assets are copied, and a missing one fails the build;
  - no page other than `/demo/` references another origin (`src`, `<link href>`, or `url()` and `@import` in the stylesheet);
  - the install commands are in the landing HTML as built, with no panel hidden;
  - the hero figure and the screenshot's link to `/demo/`;
  - "On this page" on a saved API response ("Before you start" → `#before-you-start`), and a guide with no `h2` failing the build;
  - each guide linking the other two and marking itself;
  - each schema card holding its `description`'s first sentence;
  - demo trimming, including a path that escapes the bundle;
  - the "compared nothing" check;
  - the benchmarks page, on fixture reports: the report chosen, each case that stops the build, every figure and breakdown row, "not measured", the charts' geometry, and the landing page's figures;
  - every report committed under `bench/results/` rendering without an error.
- **Routing:** `wrangler dev` on a built site, checked with `curl` before the first deploy.
- **Before a redesign ships:** headless Chrome screenshots of `/`, one guide, `/schema/` and the 404 page at 1280 and 390 px in both themes, with no sideways scroll at 390 px; the same pages with JavaScript off; the copy, tab and theme behaviour in Chrome, Firefox and WebKitGTK; and axe-core (through `npx`, local only) with no WCAG 2.2 AA violations.
- **Live:** after each release, the deploy job is green and the pages in the table above answer as specified.

## Boundaries

- **Always:**
  - build from a release tag;
  - keep the schema URLs and headers;
  - publish only the report and its screenshots from the demo bundle.
- **Ask first:**
  - adding a demo page;
  - adding a page that is not generated from the repository;
  - any analytics or third-party script.
- **Never:**
  - capture or publish a site the owner does not own;
  - deploy from `main`;
  - upload anything a visitor provides.

## Success criteria

1. A release publishes the site with no manual step, and the landing page names that release.
2. The three guides render with their tables and code, and none of their links is broken.
3. `/demo/` shows results from more than one host, and every screenshot loads.
4. With both demo sites unreachable, the deploy fails and the previous site keeps serving.
5. `https://omnisnap.org/schema/summary/1.json` keeps its URL and headers.

## Open questions

- ~~The `e2e-action.yml` and `e2e-report.yml` release triggers never fire for releases the workflow token creates.~~ Answered 2026-11-25 (backlog B5, change `run-self-tests-on-release`): `release.yml` calls both with the tag, as it calls the deploy; npm and PyPI wait for them, the deploy does not.
