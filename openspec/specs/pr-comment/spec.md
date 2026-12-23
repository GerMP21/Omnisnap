# pr-comment Specification

## Purpose
How `omnisnap comment` words a merged bundle for someone reviewing a pull request: what each issue is called, which browsers it names and how, what pages are called, and why a browser or page was not checked.

## Requirements

### Requirement: Cause titles are plain words

A cause without a knowledge-base entry SHALL be titled by its kinds in plain words joined by " + ". The kinds that end in an engine id SHALL name the browser as people write it: `only-in-chrome` is "Only in Chrome", `hidden-in-firefox` "Hidden in Firefox", `truncated-in-webkitgtk` "Truncated in WebKitGTK". `overflow-x` SHALL be "Overflows sideways" and `overflow-y` "Overflows downwards". A kind with no title SHALL keep its id with spaces for dashes.

#### Scenario: An element only the baseline has
- **WHEN** a cause has the kinds `["only-in-chrome"]`
- **THEN** its title is "Only in Chrome"

#### Scenario: A wider element that overflows
- **WHEN** a cause has the kinds `["width", "overflow-y"]`
- **THEN** its title is "Width differs + Overflows downwards"

### Requirement: One element is one issue

The comment SHALL fold the Report causes of one page that name the same selector, across browsers and hosts, into one issue, whatever title each has; the issue's title SHALL join the distinct parts of their titles in order. Two Report causes of one result on the same selector SHALL stay two issues.

#### Scenario: Browsers that title one element differently
- **WHEN** Safari's cause on `div.sidebar` is "Height differs" and Firefox's is "Width differs + Overflows downwards"
- **THEN** the comment lists `div.sidebar` once, titled "Height differs + Width differs + Overflows downwards", with each browser's delta

### Requirement: A missing element says where it is missing

When every browser of an issue lacks the element the baseline has (kind `only-in-<baseline>`), the comment SHALL list them under "Missing in" instead of "Seen in".

#### Scenario: An input only Chrome renders
- **WHEN** `body > input` is only in Chrome and the compared browser is Firefox on Linux
- **THEN** the issue says "Missing in: Firefox on Linux"

### Requirement: Skip reasons are one line

The Not checked table SHALL show each skipped engine's reason in one line. A browser that exited before DevTools was ready SHALL read "the browser exited before it was ready", followed by a hint that `OMNISNAP_NO_SANDBOX=1` turns the sandbox off when the browser's output mentions the sandbox. Another reason SHALL be cut at its first " | " and at 160 characters. `summary.json` SHALL keep the whole reason.

#### Scenario: Edge's sandbox helper is not set up
- **WHEN** Edge is skipped with "launch failed: process: browser exited before DevTools was ready: …The SUID sandbox helper binary was found, but is not configured correctly… | …crashpad…"
- **THEN** its row reads "skipped: launch failed: the browser exited before it was ready (its sandbox could not start; `OMNISNAP_NO_SANDBOX=1` turns the sandbox off)" and shows no crashpad line

### Requirement: Browsers are named in one order

The overview row of each page SHALL name the browsers with issues in the page's browser order, host first, then engine.

#### Scenario: Two pages with the same browsers
- **WHEN** two pages have issues in the same browsers, ranked differently
- **THEN** both rows name the browsers in the same order

### Requirement: The overflow line and the top of the page read as English

After a page's fifth issue the comment SHALL say "…and N more issues on this page" ("issue" when N is 1). An issue whose element starts at the top of the page SHALL say "at the top of the page".

#### Scenario: Twelve issues on a page
- **WHEN** a page has 12 issues
- **THEN** the comment lists 5 and says "…and 7 more issues on this page"

### Requirement: Local pages are named by their path

A page whose URL host is `localhost`, a `.localhost` name, a loopback address or an unspecified address SHALL be named by its path and query, with its URL in code and no link, in the overview, its section and the Not checked table. Two such pages that would share a name at one viewport SHALL keep their slugs. Other pages SHALL keep their slug, linked to their URL.

#### Scenario: A site served by the Action
- **WHEN** a page's URL is `http://127.0.0.1:8787/wiki/es/`
- **THEN** the comment calls it `/wiki/es/` and does not link to `127.0.0.1`

#### Scenario: Two local servers with one path
- **WHEN** `http://127.0.0.1:8000/` and `http://localhost:9000/` are both pages
- **THEN** each keeps its slug
