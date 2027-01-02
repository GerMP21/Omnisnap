# neutral-profile Specification

## Purpose
Defines what `--neutral` (and a job file's `"neutral": true`) changes in how browsers are launched and recorded, so a neutral run shows the engines' own differences without the blocking that branded browsers ship with.

## Requirements

### Requirement: A neutral run starts every Blink browser from a fresh profile
With `--neutral` or `"neutral": true`, Omnisnap SHALL start every Blink browser from a new temporary profile, and SHALL NOT copy a warmed template, even when a fresh template exists for that browser.

#### Scenario: A warmed Brave under --neutral
- **GIVEN** a fresh warmed template for the installed Brave in the Omnisnap cache
- **WHEN** the user runs `omnisnap <url> --neutral`
- **THEN** Brave starts from a new empty profile, and the template is neither copied nor changed

#### Scenario: Without --neutral the template is still used
- **GIVEN** the same template
- **WHEN** the user runs `omnisnap <url>`
- **THEN** Brave starts from a copy of the template, as before

### Requirement: A neutral run does not warm
With `--neutral`, Omnisnap SHALL NOT build a warmed template on first use, and SHALL NOT reach the network to warm a browser.

#### Scenario: Brave with no template under --neutral
- **GIVEN** no template for the installed Brave
- **WHEN** the user runs `omnisnap <url> --neutral`
- **THEN** no warm runs, no warm progress message or event is emitted, and no template is written to the cache

### Requirement: Brave's Shields are off in a neutral run
With `--neutral`, Brave SHALL be started with its Shields' request blocking turned off for that run. Omnisnap SHALL turn it off with a per-profile setting or a launch switch only, never with a machine-wide policy or in the user's own profile.

#### Scenario: The tracker page under --neutral
- **GIVEN** a warmed Brave whose template refuses at least one request on `testdata/branded/trackers.html`
- **WHEN** the same Brave opens that page in a neutral launch
- **THEN** no request of the page fails with `ERR_BLOCKED_BY_CLIENT`

#### Scenario: Nothing outside the run changes
- **WHEN** a neutral run with Brave ends
- **THEN** Omnisnap has written no machine policy (registry key, managed-policy file or plist) and nothing in Brave's default user profile; its settings lived only in the run's temporary profile, which is removed with it

### Requirement: Edge's tracking prevention is off in a neutral run
With `--neutral`, Edge SHALL be started with tracking prevention turned off for that run, by the same rules as Brave: a per-profile setting or a launch switch, never a machine-wide policy or the user's own profile.

#### Scenario: Edge under --neutral
- **GIVEN** an Edge that refuses at least one request on `testdata/branded/trackers.html` when launched as shipped
- **WHEN** the same Edge opens that page in a neutral launch
- **THEN** no request of the page fails with `ERR_BLOCKED_BY_CLIENT`

#### Scenario: Edge that blocks nothing as shipped
- **GIVEN** an Edge that refuses no request on the tracker page as shipped (headless, or a platform where its lists did not load)
- **WHEN** the neutral check runs
- **THEN** the check reports that Edge cannot be judged on this machine, rather than passing or failing

### Requirement: host.json records the neutral launch per engine
`host.json`, and the host entries of `summary.json`, SHALL record `profile: neutral` for each engine that was launched neutral, and SHALL take that value from how the engine was launched, not from the job flag alone. An engine whose launch neutral mode did not change SHALL record the profile it actually ran with.

#### Scenario: Brave and Chrome under --neutral
- **WHEN** a neutral run captures with Chrome and Brave
- **THEN** `host.json` records `profile: neutral` for both

#### Scenario: Firefox under --neutral
- **WHEN** a neutral run captures with Chrome and Firefox
- **THEN** Chrome records `profile: neutral` and Firefox records `profile: fresh`

#### Scenario: A run without --neutral
- **WHEN** a run without `--neutral` uses a warmed Brave and a fresh Chrome
- **THEN** Brave records `profile: warm` and Chrome records `profile: fresh`

### Requirement: The flag and the job field mean the same
`--neutral` on the command line and `"neutral": true` in a job file SHALL give the same launch and the same record, and `--neutral` SHALL override a job file's `"neutral": false`, as other flags do.

#### Scenario: The wrapper's neutral option
- **WHEN** a test suite calls the npm wrapper's `run({ pages, neutral: true })`, which writes `"neutral": true` in the job file
- **THEN** Brave is launched neutral and recorded as `neutral`, exactly as with `omnisnap run job.json --neutral`
