# Spec Delta

## MODIFIED Requirements

### Requirement: Deploy on release and on demand
The site SHALL be deployed when a release is published and when a maintainer starts the deploy by hand. It SHALL NOT be deployed by a push to `main`. Once a stable release has been published, a candidate's release SHALL NOT deploy the site, so the site keeps naming the stable release that plain `npm i omnisnap` and `pip install omnisnap` install.

#### Scenario: A release is published
- **WHEN** the release workflow has published release `v0.1.0-rc.7` and verified its assets
- **THEN** the site is deployed from tag `v0.1.0-rc.7`, without a manual step

#### Scenario: A stable release is published
- **WHEN** the release workflow has published release `v0.2.0` and verified its assets
- **THEN** the site is deployed from tag `v0.2.0`, without a manual step

#### Scenario: A candidate after a stable release
- **GIVEN** `v0.2.0` is published as a stable release
- **WHEN** the release workflow publishes candidate `v0.2.1-rc.1`
- **THEN** the release run succeeds, the deploy is skipped with a notice that says why, and `omnisnap.org` keeps naming `v0.2.0`

#### Scenario: A candidate before any stable release
- **GIVEN** every published release is a candidate
- **WHEN** the release workflow publishes candidate `v0.2.0-rc.6`
- **THEN** the site is deployed from tag `v0.2.0-rc.6`, as before

#### Scenario: A manual redeploy
- **WHEN** a maintainer starts the deploy workflow by hand without a tag
- **THEN** the site is deployed from the newest published stable release's tag, or, when no stable release exists, from the newest published release's tag, with a fresh demo

#### Scenario: A manual deploy of a given tag
- **WHEN** a maintainer starts the deploy workflow by hand with tag `v0.2.1-rc.1`
- **THEN** the site is deployed from `v0.2.1-rc.1`, whether or not a stable release exists

#### Scenario: A docs change merged to main
- **WHEN** a change to `docs/quickstart.md` is merged to `main`
- **THEN** `omnisnap.org` does not change until the next release or manual deploy
