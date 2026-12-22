# Proposal

## Why

The documentation audit of 2026-11-29 (History ZANZIBAR-93) checked every document against the code at `44d8299` and found six places where the code does not do what its own docs, specs and tests say: backlog B22 to B27. Each one breaks a promise users or the release process rely on: `--retry-failed` does not retry failed captures, `<command> --help` fails, a candidate after a stable would point omnisnap.org at the candidate, `tools/release --stage` lets a stale Action default through, the wrappers cannot set the browser cap or neutral mode, and the wrapper types claim a generator that does not exist. The owner decided on 2026-11-29 that a new candidate, `v0.3.0-rc.1`, carries these fixes before the stable `v0.3.0`, so the freeze between a candidate and its stable does not apply to this work. Every fix keeps the CLI, the schemas, the progress events, the Action inputs and the wrapper APIs backward compatible.

## What Changes

- **`--resume --retry-failed` retries failed captures (B22).** A page whose bundle holds `<engine>-<run>.error.txt` files is no longer skipped as "already done" when `--retry-failed` is given. Only the failed captures, and the later runs their failure skipped, are taken again; finished captures are kept. Without `--retry-failed`, `--resume` behaves as today. The `--help` line and the README row stop saying "pages marked unreachable" only.
- **`omnisnap <command> --help` prints that command's usage (B24).** `--help` and `-h` on every subcommand (`run`, `report`, `merge`, `comment`, `browsers`, `check-fonts`, `warm`, `install`, `uninstall`, `version`) print the command's usage on stdout and exit 0, instead of an unrelated error. The top-level usage lists every flag, `comment --limit` included. `--help` no longer runs the leftover sweep.
- **A candidate's release run leaves omnisnap.org alone once a stable release exists (B23).** `release.yml` deploys the site for a stable tag, and for a candidate only while no stable release has been published. `deploy.yml` dispatched without a tag picks the newest stable release, or the newest candidate when there is no stable release. A tag given by hand is deployed as given. This is workflow logic, allowed now because v0.3.0-rc.1 is a new candidate.
- **`tools/release --stage` checks the Action's version pins (B25).** The check also fails when the `version` default in `action/action.yml`, the `version` default in `.github/workflows/report.yml` or the `report-comment.yml@<tag>` pin in `.github/workflow-templates/omnisnap-fork-comment.yml` is not the tag being staged.
- **The wrappers can set the browser cap and neutral mode (B26).** npm `run()` gains `maxBrowsers` and `neutral`; PyPI `run()` gains `max_browsers` and `neutral`. `maxBrowsers` passes `--max-browsers N`; `neutral` writes the job file's existing `neutral` field. Both are optional and off by default, so existing calls produce the same arguments and job file as today. The npm README documents `cwd`, which the API already accepts. A patch may add optional inputs (CONVENTIONS "Versioning").
- **The wrapper types say they are hand-written, and a test keeps them in step with the schema (B27).** The headers of `packages/npm/omnisnap/index.d.ts` and `packages/pypi/omnisnap/types.py` stop naming a generator and a drift check that never existed. A test in each wrapper compares the field names of `Summary`, `Result` and `Cause` with `schema/summary.schema.json`, and the two fields the types miss today (`blockedBy` in both, `kbDetail` in Python) are added. No generator is written (owner's decision, 2026-11-29).

## Capabilities

### New Capabilities

- `resume-retry`: what `--resume` skips and what `--retry-failed` takes again, for unreachable pages and for failed or skipped captures of a reachable page.
- `cli-help`: what `--help` and `-h` do on the top-level command and on every subcommand, and that the usage text lists every flag.
- `release-checks`: what `tools/release --stage` refuses before it builds: every file that carries the release's version, the Action defaults and the fork template pin included.
- `wrapper-options`: the options the npm and PyPI `run()` accept and how each maps to the binary's flags or job fields, and how the wrapper types are kept in step with `summary.schema.json`.

### Modified Capabilities

- `website`: the requirement "Deploy on release and on demand" changes. A candidate's release run deploys the site only while no stable release exists, and a manual deploy without a tag picks the newest stable release first.

## Impact

- **Code:**
  - `internal/capture/resume.go` (`ResumeState` reports failed captures) and `internal/cli/run.go` (the `--resume` skip in the page loop).
  - `internal/cli/root.go` (help before the sweep, the usage text), `internal/cli/options.go` (`--retry-failed` help line), and the argument handling of every subcommand: `merge.go`, `comment.go`, `install.go`, `warm.go`, `browsers.go`, `report.go`, `fonts.go`.
  - `tools/release/main.go` (`checkPackageVersions` and the files it reads).
  - `packages/npm/omnisnap/index.js`, `index.d.ts`, `README.md`; `packages/pypi/omnisnap/_run.py`, `types.py`, `packages/pypi/README.md`; the wrapper tests.
- **Workflows:** `.github/workflows/release.yml` (when the `deploy` job runs) and `.github/workflows/deploy.yml` (the tag a manual deploy picks).
- **Public surface:**
  - CLI: no flag, exit code or event changes. `<command> --help` now exits 0 instead of 1 or 2; nothing depended on the old error. `--retry-failed` now does what its spec says.
  - Wrappers: two new optional `run()` options in each; no existing option changes.
  - Schemas, progress events and Action inputs: unchanged.
- **CI:** the wrapper unit jobs in `ci.yml` run the new type tests; the release run's `deploy` job gains a condition.
- **Docs and specs:** `specs/SPEC-capture.md` (Resume), `specs/SPEC-cli.md` (help, usage), `specs/SPEC-website.md` (deploy), `specs/SPEC-wrappers.md` (options, Types, success criterion 3, project structure), `README.md` (`--retry-failed` row, the `comment` line), the wrapper READMEs, and the developer wiki pages that describe the touched files: `Capture-Pipeline`, `CLI-and-Orchestration`, `Merge-and-PR-Comment`, `Release-Process`, `Website`, `Testing-and-CI`, `Wrappers`, and any other page `grep -rl` finds. `openspec/specs/website/spec.md` takes the delta when the change is archived.
- **Records:** `tasks/backlog.md` B22 to B27 point their Status lines at this change.
- **Release:** ships in `v0.3.0-rc.1`, handed to `release-v0-3-0`; this change tags nothing.
- **Out of scope:** the `--neutral` launch (B21, change `implement-neutral-profile`, `0.3.0`), recording profile `warm` in `host.json` (change `align-specs-with-code`), a type generator under `packages/types/`, and a `cwd` option for the Python wrapper.
