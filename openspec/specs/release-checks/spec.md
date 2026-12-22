# release-checks Specification

## Purpose
Defines what `tools/release --stage` checks before it builds a release, so a tag is never published while a file that should carry its version still names an earlier one.

## Requirements

### Requirement: Stage refuses a tag the package files were not bumped for
`tools/release --stage` SHALL fail before building anything when the version of any npm `package.json` (the main package and the five platform packages, with the main package's pins on them), `packages/pypi/pyproject.toml` or the Python `__version__` is not the tag's version. The error SHALL name every such file, the field and both values.

#### Scenario: A stale PyPI version
- **GIVEN** `packages/pypi/pyproject.toml` says `0.2.0rc5`
- **WHEN** the owner runs `go run ./tools/release --version v0.3.0-rc.1 --stage`
- **THEN** it exits non-zero before building, and the error names `pyproject.toml`, `0.2.0rc5` and `0.3.0rc1`

### Requirement: Stage refuses a tag the Action pins were not bumped for
`tools/release --stage` SHALL also fail when the `version` input's default in `action/action.yml`, the `version` input's default in `.github/workflows/report.yml`, or the `report-comment.yml@<ref>` pin in `.github/workflow-templates/omnisnap-fork-comment.yml` is not the tag itself. The error SHALL name each file and both values, together with any package file problems.

#### Scenario: A stale Action default
- **GIVEN** the package files say `0.3.0-rc.1` and `action/action.yml`'s `version` default is `v0.2.0-rc.5`
- **WHEN** the owner runs `go run ./tools/release --version v0.3.0-rc.1 --stage`
- **THEN** it exits non-zero before building, and the error names `action/action.yml`, `v0.2.0-rc.5` and `v0.3.0-rc.1`

#### Scenario: A stale fork template pin
- **GIVEN** every other file carries `v0.3.0`, and the fork template pins `report-comment.yml@v0.3.0-rc.1`
- **WHEN** the owner stages `v0.3.0`
- **THEN** it fails and names `.github/workflow-templates/omnisnap-fork-comment.yml`

#### Scenario: Everything bumped
- **GIVEN** every package file, both Action defaults and the fork template pin carry the tag
- **WHEN** the owner stages that tag
- **THEN** the check passes and the binaries are built and staged

#### Scenario: A pin that cannot be found
- **GIVEN** `action/action.yml` has no `version` input with a default
- **WHEN** the owner stages any tag
- **THEN** it fails and says that no version default was found in `action/action.yml`

### Requirement: A dry run without staging does not check versions
`tools/release` without `--stage` SHALL NOT run the version check, so a dry run can build binaries for a tag before the bump.

#### Scenario: Dry run before the bump
- **WHEN** the owner runs `go run ./tools/release --version v0.3.0 --dry-run` on a tree that still says v0.3.0-rc.1
- **THEN** the five binaries and `SHA256SUMS` are built, and no version error is reported
