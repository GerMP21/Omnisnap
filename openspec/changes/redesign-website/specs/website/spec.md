# Spec Delta

## MODIFIED Requirements

### Requirement: Landing page
The site SHALL serve a landing page at `https://omnisnap.org/` that says what Omnisnap does, shows how to install it (release binary, npm, PyPI) and how to add the GitHub Action, and links to the demo, the docs, the schema list and the GitHub repository. Its first screen SHALL show a picture of a cross-engine finding, and the page SHALL show a screenshot of the real report viewer that links to `/demo/`.

#### Scenario: A visitor opens the domain
- **WHEN** a browser requests `https://omnisnap.org/`
- **THEN** the response is an HTML page with status 200 that contains the install commands and the Action snippet
- **AND** it links to `/demo/`, `/docs/`, `/schema/` and `https://github.com/GerMP21/Omnisnap`

#### Scenario: The www host redirects
- **WHEN** a browser requests any path on `https://www.omnisnap.org/`
- **THEN** the response is a 301 redirect to the same path on `https://omnisnap.org/`

#### Scenario: The first screen shows the product
- **WHEN** a visitor opens `https://omnisnap.org/` in a 1280x800 window
- **THEN** a picture of one element measured in two engines, with its selector and how it differs, is visible without scrolling

#### Scenario: The real report is shown
- **WHEN** a visitor scrolls the landing page
- **THEN** they see a screenshot of the Omnisnap report viewer, and following it opens `/demo/`

### Requirement: User docs
The site SHALL serve the quickstart, the GitHub Action setup guide and the fork-comments guide as HTML pages under `/docs/`. They are rendered from `docs/quickstart.md`, `docs/github-action-setup.md` and `docs/github-action-fork-comments.md` at the deployed release, with GitHub Flavored Markdown (tables and fenced code included). Each guide page SHALL link to the other two guides and SHALL list its own sections, each linking to its heading.

#### Scenario: A guide is served
- **WHEN** a browser requests `https://omnisnap.org/docs/quickstart/`
- **THEN** the response is an HTML page with status 200 holding the rendered content of `docs/quickstart.md`, with its tables and code blocks intact

#### Scenario: The docs index lists the guides
- **WHEN** a browser requests `https://omnisnap.org/docs/`
- **THEN** the page links to each of the three guides

#### Scenario: Moving between guides
- **WHEN** a visitor is on any guide page
- **THEN** the page links to the other two guides and marks the current one

#### Scenario: A guide lists its sections
- **GIVEN** `docs/github-action-setup.md` has the section "Before you start"
- **WHEN** a visitor opens `https://omnisnap.org/docs/github-action/`
- **THEN** the page lists "Before you start" among its sections, linking to `#before-you-start`

### Requirement: Schema files and list
The site SHALL serve each JSON Schema at the path its `$id` names (`/schema/<name>/<major>.json`), with `Access-Control-Allow-Origin: *` and `X-Content-Type-Options: nosniff`, and SHALL serve a list of the schemas at `/schema/`. The list SHALL show each schema's title, its URL and what it describes, taken from the schema's own `description`.

#### Scenario: A schema keeps its URL
- **WHEN** a client requests `https://omnisnap.org/schema/summary/1.json`
- **THEN** the response is the summary schema with status 200 and both headers

#### Scenario: The schema list moved
- **WHEN** a browser requests `https://omnisnap.org/schema/`
- **THEN** the page links to every published schema

#### Scenario: The list says what each schema is for
- **WHEN** a browser requests `https://omnisnap.org/schema/`
- **THEN** each schema's entry shows text from that schema's `description`

## ADDED Requirements

### Requirement: The site's own pages load nothing from third parties
Every page the site builds SHALL load its styles, fonts, scripts and images from `omnisnap.org` only: no file the build writes, other than `/demo/`, SHALL reference another origin, including font services, CDNs and analytics. The one other origin a visitor's browser contacts is Cloudflare Web Analytics' beacon, which the hosting account injects into HTML responses at the edge; it is not in any file the build writes, and adding any other third-party script or asset needs the owner's approval.

#### Scenario: The built pages reference only first-party files
- **WHEN** the build writes the site
- **THEN** no page other than `/demo/` has a `src`, stylesheet, preload or icon `href`, `@import` or `url()` on another origin

#### Scenario: The live site adds only the analytics beacon
- **WHEN** a browser loads any page under `https://omnisnap.org/` other than `/demo/`
- **THEN** every subresource it requests is on `https://omnisnap.org/`, except Cloudflare Web Analytics' beacon from `static.cloudflareinsights.com`

### Requirement: Pages work without JavaScript
Every page the site builds SHALL show all of its content and links with JavaScript disabled. Script SHALL only add conveniences: copying code, switching install tabs, highlighting the current section and switching the theme.

#### Scenario: JavaScript is off
- **GIVEN** a browser with JavaScript disabled
- **WHEN** it opens the landing page
- **THEN** the binary, npm and PyPI install commands are all visible, and every link works

#### Scenario: Copying an install command
- **GIVEN** JavaScript is enabled
- **WHEN** a visitor presses the copy control on an install command
- **THEN** that command's text is on the clipboard, without the prompt or surrounding markup

### Requirement: Light and dark themes
The site SHALL follow the operating system's light or dark preference by default. A visitor SHALL be able to switch the theme, and their choice SHALL apply to the other pages of the site they visit afterwards.

#### Scenario: The OS prefers dark
- **GIVEN** an operating system set to dark mode and no earlier choice on the site
- **WHEN** a visitor opens any page
- **THEN** the page uses the dark theme

#### Scenario: A visitor picks a theme
- **GIVEN** an operating system set to dark mode
- **WHEN** a visitor switches to the light theme and then opens `/docs/`
- **THEN** `/docs/` uses the light theme
