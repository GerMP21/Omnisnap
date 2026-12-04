# Shared conventions (all module specs)

Every `SPEC-<id>.md` covers the six core areas for its module and inherits everything here. A module spec only overrides this file where it says so.

## Tech stack

| Concern | Choice |
|---|---|
| Language | Go 1.27.4 or newer: `go.mod` says `go 1.27.4`, and CI reads the version from it (`go-version-file: go.mod`) |
| Binary | One static binary, `omnisnap`, for linux/amd64, linux/arm64, darwin/arm64, darwin/amd64, windows/amd64. `CGO_ENABLED=0` |
| Injected JavaScript | The spike's `stabilize.js`, `extract.js`, `probes.js` (and `mutate.js` for test tooling), embedded with `go:embed`, **unchanged** except through their own reviewed changes (see [Ground rules](#ground-rules)) |
| Dependencies | Standard library first; the allow-list and the license rule are in [Dependencies](#dependencies) |
| Training tooling | Python 3.12 + LightGBM, outside the binary (`tools/`), see `SPEC-ground-truth.md` |

## Dependencies

- **Standard library first.** Allowed without asking: `golang.org/x/sys` (Windows Job Objects, registry), `github.com/coder/websocket` (CDP/BiDi transport), `github.com/santhosh-tekuri/jsonschema/v6` (schema validation in tests and the contributor validator only, never linked into `cmd/omnisnap`).
- **Anything else: ask first.** It is a discussion before it is a dependency.
- **The license must be compatible with the AGPL v3.** Apache-2.0, MIT, BSD and ISC are; GPL-2.0-only is not. A dependency that is vendored or shipped is listed in `THIRD-PARTY-NOTICES.md`.

How to propose one (what the pull request must show) is in `CONTRIBUTING.md`, "Dependencies".

## Project structure

```
cmd/omnisnap/            the shipped binary (main only: flag parsing hands off to internal/cli)
cmd/omnisnap-lab/        NOT shipped: ground-truth tooling (mutation capture, dataset export)
internal/<module>/       one package per module id (bundle-schema -> internal/schema, layout-diff -> internal/layoutdiff, ...)
internal/drivers/{cdp,bidi,classic}/
assets/inject/           embedded JS (from spikes/layout-diff/inject/)
assets/kb/               knowledge base entries, one JSON file each (data plus a rule name, versioned)
assets/model/            trained tree model: gbdt.json (evaluated), gbdt.txt (provenance),
                         gbdt-meta.json, fingerprints.json
schema/                  JSON Schemas (job, config, capture, findings, summary, progress, host), published at
                         omnisnap.org/schema/ by the website Worker, deployed with each release
                         (.github/workflows/deploy.yml, SPEC-website.md)
testdata/                planted pages, golden captures and findings (shared fixtures)
test/e2e/                end-to-end tests through the binary
test/internals/          checks of the developer wiki (docs/internals/), required to pass (AGENTS.md)
test/wrappers/           the wrappers' tests against the real binary
tools/                   train.py (model training, Python); release/ (the release check, Go, and wheels.py);
                         site/ (the website build, Python); smoke/safari/ (the Safari smoke test, Go).
                         The crawl list is `omnisnap-lab sites` (Go)
action/                  GitHub Action (SPEC-ci-action)
.github/                 workflows/ (CI, release, self-tests), workflow-templates/ (the fork comment
                         template), ISSUE_TEMPLATE/
site/, src/worker.js, wrangler.json   the website omnisnap.org and its Cloudflare Worker (SPEC-website)
scripts/                 publish-wiki.sh (docs/internals/ to the GitHub Wiki, wiki.yml)
packages/npm/, packages/pypi/   wrappers (SPEC-wrappers)
specs/                   this folder
openspec/                planned work: one OpenSpec change per piece of work (changes/), archived when done
tasks/                   backlog.md (unplanned problems); plan.md and todo.md (the v1 plan and its closed task record)
docs/                    user guides (quickstart.md, github-action-*.md), the developer wiki (internals/),
                         release notes (release-notes/), the logo, and the status report of 2026-11-19 (frozen)
spikes/                  throwaway spike code (reference only, never imported)
.agents/, .claude/, skills-lock.json   coding agents' skills and settings (not part of the product)
<root files>             README, CONTRIBUTING, AGENTS.md and CLAUDE.md (agent rules), CODE_OF_CONDUCT,
                         LICENSE.txt, THIRD-PARTY-NOTICES.md, go.mod, go.sum, .golangci.yml, .gitattributes,
                         .gitignore
```

## Commands

The build, test, lint and lab commands, with what each needs, are in one table: [`CONTRIBUTING.md`, "Build and test"](../CONTRIBUTING.md#build-and-test). The lint configuration is `.golangci.yml`: golangci-lint v2's standard linters (errcheck, govet, ineffassign, staticcheck, unused) plus revive, and the gofmt and goimports formatters. `go test -race ./...` is required before every commit that touches concurrency.

## Code style

```go
// Package discovery finds installed browsers without launching them.
package discovery

// Browser is one installed browser on this machine.
type Browser struct {
	ID         string `json:"id"`         // stable id: "chrome", "firefox-esr", "brave"
	Family     Family `json:"family"`     // blink | gecko | webkit
	Executable string `json:"executable"` // absolute path
	Version    string `json:"version"`    // "" when it can't be read without launching
}

// Find returns every launchable browser, cheapest sources first.
// It never starts a browser to read a version: that alone costs seconds.
func Find(ctx context.Context, opts Options) ([]Browser, error) {
	found, err := platformSources(opts).scan(ctx)
	if err != nil {
		return nil, fmt.Errorf("discovery: %w", err)
	}
	return dedupe(found), nil
}
```

- `gofmt` + `goimports` (CI checks both); lowercase package names matching the module id without dashes.
- `context.Context` first on anything that does I/O or can block; no package-level mutable state.
- Errors wrap with `%w` and name the module (`"capture: navigate %s: %w"`); typed errors where callers branch (`drivers.ErrTimeout`).
- Comments explain **why** (the spike lesson, the engine quirk), not what.
- Numbers that came from the spike (tolerances, thresholds) are named constants with a comment pointing at the evidence.
- JSON field names are the schema's (`SPEC-bundle-schema.md`), never ad hoc.
- Follow the existing style of the code you change, and don't reformat code unrelated to the change: it hides the real change in the diff and makes review slower.

## Testing strategy

| Level | What | Where | Runs |
|---|---|---|---|
| Unit | Pure logic: matching, triage, schema, parsing, merge | `*_test.go` next to the code, table-driven, fixtures in `testdata/` | every commit, all OSes |
| Golden parity | Go ports reproduce the spike's outputs on the same captures | `testdata/golden/` (captures + spike findings) | every commit |
| Integration | Real engines through drivers and capture | build tag `browsers` | CI on every PR and on `main` (`ci.yml`: discovery, driver conformance, the viewer render, process and branded tests; the `browsers` tests in capture, cli and groundtruth run only locally): Linux (Blink, Gecko, WebKitGTK), Windows (Blink, Gecko) and macOS (Blink, Gecko, Safari), with the browsers each runner image ships. macOS joined the matrix on 2026-11-19; before that Safari ran only in the manual `safari-smoke.yml` workflow, which stays as a separate smoke test |
| End-to-end | The planted suite through the binary; the pass criteria of `SPEC-ground-truth.md` | `test/e2e/`, build tag `e2e` | Required on every PR touching capture, layout-diff, triage; CI runs the planted gates on every PR (`ci.yml`, planted gates, Linux) |

Coverage: ≥ 80% statements on pure-logic packages (`schema`, `layoutdiff`, `triage`, `merge`); integration packages are judged by their integration tests, not line coverage.

## Versioning

How a release is numbered and what its number promises. The steps to cut one are in `docs/internals/Release-Process.md`.

- **Tags.** A stable release is tagged `vX.Y.Z` and a candidate `vX.Y.Z-rc.N`. Each channel spells the same release its own way:

  | Channel | Stable | Candidate |
  |---|---|---|
  | binary assets (`omnisnap_<tag>_<os>_<arch>`), `omnisnap version`, the Action, `report.yml` | `v0.3.0` | `v0.3.0-rc.1` |
  | npm | `0.3.0` | `0.3.0-rc.1` |
  | PyPI | `0.3.0` | `0.3.0rc1` |

- **A stable release is the default everywhere.** `pip install omnisnap` and `npm i omnisnap` install it with no flag. Its GitHub release is not a pre-release and is the repository's "Latest". On npm, `latest` names the newest stable release. A candidate cut after a stable release is published under `next`, so it never becomes the default; before the first stable there is nothing to protect, and a candidate is `latest` (`release.yml` decides by whether the package's npm `latest` is a stable version; `omnisnap@0.0.0`, the deprecated name reservation, does not count, since `latest` names a later candidate). A `next` left behind by an older candidate can only be removed by hand, with the owner's login.
- **A candidate is a pre-release.** Its GitHub release is marked pre-release (`release.yml` does this for any tag with a dash), and pip installs it only with `--pre`.
- **Patches keep the public surface.** Within a `0.Y` line, a patch (`0.Y.Z`, Z > 0) never renames, removes or changes the meaning of anything on the public surface:
  - the CLI's flags and exit codes;
  - the bundle and job schemas;
  - the `--json` progress events;
  - the Action's and `report.yml`'s inputs;
  - the npm and PyPI APIs.

  A patch may fix bugs and may add optional fields, flags or inputs. A change that would rename or remove any of these waits for the next minor (`0.Y+1.0`): within `0.3.x` the surface holds, and `0.4.0` may change it.
- **A minor that changes the surface says how to move.** Its release notes name each change and what a user of the previous minor has to do. The notes are written in `docs/release-notes/<tag>.md`, which `release.yml` puts ahead of GitHub's generated notes.
- **Schema majors are never edited.** A breaking change to a bundle or job schema is published at a new major URL, `https://omnisnap.org/schema/<name>/<major+1>.json`. The file at an existing major URL only ever gains optional properties, so every bundle that validated against it still does (`SPEC-bundle-schema.md`, "Versioning").
- **Tags are never moved or reused.** A pushed tag is never moved, deleted and pushed again, or pointed at different content. A broken release is replaced by a new tag with the fix, and the broken tag is retracted in `go.mod`. It still names its original commit.
- **A stable release was first a candidate.** A stable tag goes on a commit whose code is a released candidate's code. That candidate's release run (its release self-tests included) and the "Install (network)" run on Linux and Windows have passed. Between the two tags only version strings, the release notes, and the docs, specs and templates that pin the tag or describe the release status may differ. No Go, JavaScript or workflow logic changes. A candidate that fails is never fixed in place: the fix goes to `main` and becomes the next candidate.

## Ground rules

- **The injected JavaScript is pinned.** `assets/inject/stabilize.js`, `extract.js` and `probes.js` are byte-identical to the spike's copies in `spikes/layout-diff/inject/`, and a test compares their hashes against a manifest (`assets/inject/SHA256SUMS`). Change them only through a reviewed change that updates the spike too. `mutate.js` (`internal/groundtruth/inject/`) is lab-only and must never be reachable from `cmd/omnisnap`.
- **The schema is the contract.** The JSON Schemas in `schema/` are the source of truth, Go types are checked against them, and their `$id`s are published at `https://omnisnap.org/schema/`. Changes are additive; a breaking change needs a new major version, not an edit to `1.json` (see [Versioning](#versioning)).
- **Every threshold has evidence.** Numbers that came from the spike (tolerances, limits, costs) are named constants with a comment pointing at the measurement. Don't tune a threshold to make one page pass: say which pages it was checked against and what the false-positive and false-negative effect is.
- **Report, don't block.** The GitHub Action is report-only: it must not fail a build (`SPEC-ci-action.md`). A pass/fail mode is deferred until report mode has produced noise data on real projects; a contribution doesn't enable it.
- **Nothing leaves the machine.** Captures, bundles and reports stay in the output directory and the OS temp directory. See **Never** below for profiles, downloads and third-party content. The one automatic network access is the warm of Brave or Edge (`SPEC-branded.md`): it visits two fixed public pages so the browser fetches its blocking lists, at most once per browser every 7 days or after a major version change, and sends no page content or result anywhere. `--no-warm` and `--neutral` turn it off.
- **Clean up.** Every process and temporary profile a test starts must be gone when it finishes; `go test -race ./...` is required before committing anything that touches concurrency.

## Boundaries

- **Always:** run unit tests and lint before committing; keep the planted suite green; record every threshold's evidence; write captures and reports only under the job's output directory and the OS temp directory; clean up every process and temp profile.
- **Ask first:** adding a dependency; changing a schema (needs a version bump); changing an injected script; changing a tolerance or threshold; anything that downloads; changing the Report/Info tier rule.
- **Never:** use the user's real browser profile; download browsers or models without an explicit command (a branded browser's warm fetches its own blocking lists, nothing else); send page content or results anywhere; fail a CI build in report-only mode; label findings by hand as ground truth; commit captured third-party page content outside `testdata/` fixtures we own.

## Evidence

Spike: `spikes/layout-diff/` (README rounds 1–5, round 6 in progress). Decisions: the PRD's changelog, versions 1.1.0–1.4.0 (2026-11-06 to 2026-11-07: idea refinement, the layout-diff spike and precision research, scientific grounding, automated ground truth and design intent), and the scientific-grounding note on combining what the DOM knows with what the pixels show. Both files (`docs/prd.md`, `docs/SCIENTIFIC_GROUNDING.md`) were removed on 2026-11-20 (commit `286943a`) and are in the git history; the module specs, `tasks/plan.md` and the spike README carry their decisions.
