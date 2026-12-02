# Proposal

## Why

From `v0.3.0` on, a `0.3.x` patch must not rename, remove or change the meaning of anything on the public surface: the CLI's flags and exit codes, the bundle and job schemas, the `--json` progress events, the Action's and `report.yml`'s inputs, and the npm and PyPI APIs (`specs/CONVENTIONS.md`, "Versioning"). Backlog B7 lists eleven open spec questions whose answers would change one of these (two more are already struck through). An answer that is not additive and comes after `v0.3.0` costs a breaking minor, `0.4.0`.

B7 was retargeted to `0.3.0` on 2026-11-25. On 2026-11-29 the owner put every change from the documentation audit, this one included, into the next candidate, and on 2026-11-30 skipped the `v0.2.0` stable and made that candidate `v0.3.0-rc.1`. So every row decided "now" ships in `v0.3.0` itself, before the `0.3.x` promise starts, and is a change from `v0.2.0-rc.5` and from `0.1.x` that the `v0.3.0` release notes must name.

On 2026-11-30 the owner decided every row (task 1.1): seven rows "now", four answered elsewhere. The design had recommended "additive, later" for rows 1 to 3 and keeping today's behaviour for rows 5, 7 and 9; the owner chose to build them for `v0.3.0` instead, so the public surface `0.3.x` promises includes them from the start.

## What Changes

- **Every open row of B7 gets a recorded answer in its spec**, struck through with the answer and the date, as the specs already do:

  | Row | Owner's answer (2026-11-30) |
  |---|---|
  | 1. Warnings as a progress event | now: a `warning` event in `progress/1.json` |
  | 2. Full evidence in `findings.json` | now: perception and ink per cause, a published `findings/1.json` schema, and the file under the `0.3.x` promise |
  | 3. Host ids on merge | now: `--host-id` and the job field `hostId`, which name the machine |
  | 4. Merge deduplicates findings in the comment | answered by the code (since 1ea9ef4, 2026-11-24) |
  | 5. A config file | now: `omnisnap.config.json`, with `--config` and `--no-config` |
  | 6. Only Blink: exit 2 | answered by change `align-specs-with-code`: exit 0 with a hint |
  | 7. Small pages as bot walls | now: a small page is a bot wall only when its title is empty or names a challenge or an error |
  | 8. Discovery lists browsers it cannot drive | answered by the code: listed, with a note where discovery can tell |
  | 9. Viewports beyond 1280×800 | now: several viewports per job |
  | 10. WebKitGTK as "same-engine only" | answered by B19 (won't do): compared, with its viewport note |
  | 11. Interrupts exit 4 | now: interrupts exit 130 |

- **BREAKING (exit codes):** an interrupt (Ctrl-C, SIGTERM, SIGHUP) ends a command with exit code **130** instead of 4, so 4 means only "a bug, please report it". A caller that treats 4 as "interrupted" has to check for 130.
- **BREAKING (which pages are compared):** a baseline under 50 elements marks a page unreachable only when its title is empty or matches the challenge and error list (for example "Just a moment...", "Access Denied", "403 Forbidden", "Attention Required! | Cloudflare", a captcha). Any other small page is now compared, with a warning that names its element count. `--allow-small-pages` still turns the rule off.
- **BREAKING (settings):** `omnisnap <url>` and `omnisnap run` read `omnisnap.config.json` from the working directory when it exists, below flags and the job file and above the defaults. A project that has such a file sees its settings applied. `--config <path>` reads another file, `--no-config` reads none.
- **New: several viewports per job.** The job's `viewports` list (instead of `viewport`) or a repeated `--viewport` captures every page at each viewport. With more than one, each page's slug gets the viewport as a suffix (`example.com--390x844`), and each result says its `viewport`, so merge, the report and the comment treat each page and viewport as one page. One viewport keeps today's slugs. `report.yml` and the Action gain a `viewports` input, and the wrappers a `viewports` option.
- **New: `warning` progress events.** The four messages that are human-only today (the font check's warnings, skipped engines, the single-family hint and the `--resume` skips) are also `warning` events under `--json`. Consumers that follow the schema already ignore unknown types.
- **New: full evidence in `findings.json`.** Each cause gains optional `perception` (events and score) and `ink` (agreement, ink pixels, the page's noise floor, observable) where the pipeline computes them. `findings.json` gets a published schema, `findings/1.json`, and is under the `0.3.x` promise: it only gains optional fields.
- **New: host ids.** `--host-id <label>` and the job field `hostId` set `host.json`'s `machine.id` and every result's `host.id`, which merge already prefers to `<os>-<arch>`. The wrappers gain a `hostId` / `host_id` option.

## Capabilities

### New Capabilities

- `run-interruption`: how a command that is stopped by an interrupt ends: its exit code, what it leaves on disk, and how the job is resumed.
- `job-configuration`: where a job's settings come from (flags, the job file, `omnisnap.config.json`, built-in defaults), the viewports a job captures, and the host id it records.
- `page-reachability`: when a page counts as unreachable instead of being compared, including the narrowed bot-wall rule and its opt-out.
- `progress-warnings`: the `warning` progress event and which messages it carries.
- `findings-file`: what `findings.json` holds per cause, its published schema, and its compatibility promise.

### Modified Capabilities

None. No existing OpenSpec capability covers exit codes, job settings, page reachability, progress warnings or `findings.json`; `browser-concurrency`'s "Reachability is decided once, by the baseline" keeps its meaning, and `page-reachability` states the rule that decision applies. The normative project specs are updated in the same change: `specs/SPEC-cli.md`, `SPEC-merge.md`, `SPEC-capture.md`, `SPEC-discovery.md`, `SPEC-bundle-schema.md`, `SPEC-wrappers.md` and `SPEC-ci-action.md`.

## Impact

- **Code:**
  - interrupts: `internal/cli/exit.go`, `run.go` (the four interrupt returns) and the other commands that take the context (`browsers`, `install`, `uninstall`, `check-fonts`, `report`, `merge`, `warm`);
  - warnings: `internal/schema/progress.go`, the four `r.event(nil, ...)` calls (`internal/cli/fonts.go`, `run.go`);
  - evidence: `internal/pipeline/findings.go` and `diff.go`;
  - host id: `internal/cli/options.go`, `bundle.go`;
  - config file: `internal/cli/options.go` (load, precedence), a new `internal/cli/config.go`;
  - bot walls: `internal/capture/policy.go`, the reachability warning;
  - viewports: `internal/cli/options.go` (parse, validate, slugs), `run.go` (the page loop), `internal/schema/job.go` and `summary.go`, `internal/merge`, the report and the comment where they name a page;
  - their tests.
- **Schemas:** `progress.schema.json` (a known `warning` type); `job.schema.json` (`viewports`, `hostId`); `summary.schema.json` (`job.viewports`, each result's optional `viewport`); new `config.schema.json` (`config/1.json`) and `findings.schema.json` (`findings/1.json`). Every change at an existing URL adds optional properties only.
- **Public surface:** exit codes, page reachability and settings change as above (**BREAKING**, named in the release notes); the rest is additive: new flags (`--config`, `--no-config`, `--host-id`, a repeatable `--viewport`), new job fields, new schemas, a new progress event, new Action and `report.yml` input (`viewports`), new wrapper options (`viewports`, `hostId` / `host_id`, `config`).
- **CI:** `e2e-report.yml` needs a planted challenge page (`testdata/planted/bot-wall.html`, titled "Just a moment...") to keep the comment's "Not checked" path covered, since `01-card-width` (47 elements, a real title) is compared under the new rule. The unit jobs run the new tests on three OSes.
- **Docs and specs:** the specs above; `README.md` (exit codes, flags, the config file, viewports); `action/README.md` and `docs/github-action-setup.md` (the `viewports` input); the npm and PyPI READMEs (exit codes, new options); the developer wiki pages that describe the touched files (`grep -rl` for each path in `docs/internals/`); `docs/release-notes/v0.3.0.md` (three **BREAKING** entries and the new features); the site's schema list gains the two new schemas.
- **Records:** `tasks/backlog.md` B7 points at this change and closes when it is done.
- **Release:** ships in `v0.3.0-rc.1`, handed to `release-v0-3-0`; this change tags nothing. It is the largest change in the candidate (design, Risks).
- **Out of scope:** the questions B7 lists as changing no public surface (clock control, A/B variants, a move detector, iframes, the viewer's diff overlay, Playwright and pytest integrations), and backlog B29 (a rejected page's results say `failed`, not `unreachable`).
