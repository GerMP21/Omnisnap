# findings-file Specification

## Purpose
Defines what each page's `findings.json` holds per cause, the schema it is published under, and the promise it keeps through the `0.3.x` line, so that tools other than the viewer and the lab can read the evidence behind each cause.

## Requirements

### Requirement: Each cause carries its perception and ink evidence
Each cause in `<slug>/findings.json` SHALL carry `perception` (its perception events, each with `type` and optional `edge`, `axis`, `from` and `to`, and a `score` that may be null) when the pipeline computed perception for it, and `ink` (`agreement`, `ink`, `floor`, `observable`) when the pipeline compared the ink of its element in both screenshots. A cause without such evidence SHALL omit the field.

#### Scenario: A layout cause
- **GIVEN** a page whose comparison finds a wrapping difference on `article.card`
- **WHEN** the pipeline writes `findings.json`
- **THEN** that cause carries `perception` with at least one event

#### Scenario: A cause with no ink comparison
- **GIVEN** a cause whose element has no box in one of the screenshots
- **WHEN** the pipeline writes `findings.json`
- **THEN** that cause has no `ink` field

### Requirement: findings.json has a published schema
`findings.json` SHALL name its schema in `$schema` as `https://omnisnap.org/schema/findings/1.json`, the repository SHALL hold that schema as `schema/findings.schema.json`, and every `findings.json` the pipeline writes SHALL validate against it. omnisnap.org SHALL serve it at that URL with the other schemas.

#### Scenario: A planted bundle
- **GIVEN** a bundle of the planted pages
- **WHEN** each page's `findings.json` is validated against `schema/findings.schema.json`
- **THEN** every file is valid

### Requirement: findings.json only gains optional fields within its schema major
Within `findings/1.json`, a later version SHALL only add optional fields to `findings.json`; it SHALL NOT remove, rename or change the meaning of a field. A change that does SHALL use a new schema major.

#### Scenario: A reader written for v0.3.0
- **GIVEN** a tool that reads `findings.json` files written by `v0.3.0`
- **WHEN** it reads one written by a later `0.3.x` release
- **THEN** every field it reads is present with the same meaning
