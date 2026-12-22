# page-reachability Specification

## Purpose
Defines when a page counts as unreachable instead of being compared across engines, including the bot-wall rule for small pages whose title is empty or names a challenge or an error, and the flag that turns it off, so that which pages a run compares stays the same through the `0.3.x` line.

## Requirements

### Requirement: A small page with a challenge or error title is a bot wall
In `omnisnap <url>` and `omnisnap run`, when the baseline's first run renders fewer than 50 elements and the page's title, trimmed, is empty or contains (case-insensitively) an entry of the challenge and error list, the page SHALL be marked unreachable as a bot wall: no other engine captures it, it is not compared, and the PR comment lists it as not checked.

#### Scenario: A challenge page
- **GIVEN** a live URL whose baseline capture renders 23 elements under the title "Just a moment..."
- **WHEN** the run reaches it
- **THEN** the page is marked unreachable with a reason that names the element count and the title, and no other engine captures it

#### Scenario: A blank page
- **GIVEN** a URL whose baseline capture renders 3 elements and has no title
- **WHEN** the run reaches it
- **THEN** the page is marked unreachable

### Requirement: The challenge and error list
The list SHALL include at least "just a moment", "attention required", "access denied", "forbidden", "403", "429", "too many requests", "503", "service unavailable", "captcha", "are you a robot", "confirm you are human", "client challenge", "request could not be satisfied", "has been blocked" and "temporarily unavailable". A `0.3.x` patch MAY add entries to the list; it SHALL NOT remove one.

#### Scenario: A Cloudflare block page
- **GIVEN** a baseline of 31 elements titled "Attention Required! | Cloudflare"
- **WHEN** the run reaches it
- **THEN** the page is marked unreachable

### Requirement: Other small pages are compared, with a warning
A page whose baseline renders fewer than 50 elements but whose title is neither empty nor on the list SHALL be captured by every engine and compared, and its results SHALL carry the warning `small page: N elements on the baseline`. Pages with 50 elements or more SHALL be compared without that warning.

#### Scenario: A small real page
- **GIVEN** a page whose baseline capture renders 30 elements under the title "Internet Speed Test | Fast.com"
- **WHEN** the run reaches it
- **THEN** every engine captures it, it is compared, and its results carry the small-page warning with 30

#### Scenario: A planted test page
- **GIVEN** the planted `01-card-width.html` (47 elements, titled "01-card-width") served over HTTP
- **WHEN** the run reaches it without `--allow-small-pages`
- **THEN** every engine captures it and it is compared

### Requirement: --allow-small-pages turns the size rule off
With `--allow-small-pages`, a page SHALL NOT be marked unreachable for its element count or title, and its results SHALL NOT carry the small-page warning. The timeout and navigation rules SHALL still apply.

#### Scenario: A challenge title with the flag
- **GIVEN** `--allow-small-pages` and a page of 20 elements titled "Just a moment..."
- **WHEN** the run reaches it
- **THEN** every engine captures it and it is compared

#### Scenario: A small page that does not load
- **GIVEN** `--allow-small-pages` and a URL whose baseline navigation times out
- **WHEN** the run reaches it
- **THEN** the page is marked unreachable for the timeout
