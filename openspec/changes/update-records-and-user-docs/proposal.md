# Proposal

## Why

The documentation audit of 2026-11-29 (History ZANZIBAR-93, at `44d8299`) found two groups of drift that no other change owns:

- **The records and tooling docs.** A tool README that leaves out the parity fixture its own next step reads, a spike README whose links point at files deleted in `286943a`, a training docstring that still describes the JavaScript pipeline, a golden-fixture README that miscounts the planted pages, a proposal whose size numbers contradict its own design, an issue template that asks for `bin/omnisnap` from users who installed `omnisnap`, and contributor docs that disagree on the Go version and leave out a lab command.
- **The "nice-to-have" polish of the user docs:**
  - `README.md` leaves out the probes file every bundle holds and the environment variables people need on restricted hosts;
  - the Action guides recommend `pyenv`, which the Ubuntu image doesn't have, and an input `report.yml` doesn't offer;
  - the quickstart says to check a checksum and then doesn't;
  - omnisnap.org leaves Chromium out of the engine list and shortens the license;
  - the npm and PyPI packages carry no keywords.

None of this blocks the stable, but it is what a user or contributor reads first. The owner wants it fixed in `v0.3.0-rc.1`, the candidate the stable `v0.3.0` is cut from.

## What Changes

Docs, comments and package metadata only. No Go, JavaScript or workflow logic changes.

- **Records and tooling docs:**
  - `tools/README.md` lists `testdata/model/parity.json` among the outputs, and adds a short section on `tools/release`, `tools/site` and `tools/smoke` that links their wiki pages.
  - The `tools/train.py` docstring's Data and Outputs lines describe today's pipeline: `omnisnap-lab dataset`, `assets/model`, `parity.json` for the Go evaluator.
  - `spikes/layout-diff/README.md` drops its links to the deleted `docs/SCIENTIFIC_GROUNDING.md` and `docs/prd.md`, noting the removal. Its fate table says that `internal/triage` evaluates `gbdt.json`, that the shipped model is `assets/model/`, and that the other scripts are kept as the spike's record.
  - `testdata/golden/README.md` says "the 31 pages of `testdata/planted/expectations.json`" and lists the tests that read the fixtures.
  - `openspec/changes/redesign-website/proposal.md` gets the real sizes (84.7 KB of fonts and a 123.0 KB screenshot, 207.7 KB, against the design's target of about 300 KB), and `THIRD-PARTY-NOTICES.md` in its Impact list.
  - `.github/ISSUE_TEMPLATE/bug_report.yml` asks for `omnisnap version`, `omnisnap browsers` and `omnisnap check-fonts`, with `bin/omnisnap` noted for source builds.
  - `README.md` and `docs/quickstart.md` say "Go 1.27.4+", as `go.mod` and `CONTRIBUTING.md` do.
  - `CONTRIBUTING.md`'s lab commands include `fingerprints` and `version`.
  - "The v1 plan" in `CONTRIBUTING.md` and the README's file table is worded as the original plan, whose M2 shipped as 0.3.0.
- **User docs:**
  - `README.md`:
    - the bundle tree lists `<engine>-<run>.probes.json.gz`;
    - an "Environment" list: `OMNISNAP_WEBKIT`, `OMNISNAP_NO_SANDBOX=1` (with its isolation caveat) and `WEBKIT_HEADLESS=0`;
    - the "In CI" section says the Action runs four live browsers;
    - the reusable-workflow table lists `artifact-retention-days` as printed only;
    - the `artifact-prefix` row says the fork follow-up then needs `artifact: <prefix>-merged`.
  - `docs/github-action-setup.md`:
    - nvm only (no `pyenv`) on the Ubuntu image, with `uv` or `actions/setup-python` for Python;
    - `wpe` only on self-hosted runners;
    - the same `artifact-prefix` note;
    - `actions/setup-node@v6`, as `ci.yml` uses;
    - `allow-small-pages` is a composite-action input that `report.yml` doesn't have.
  - `docs/github-action-fork-comments.md` and the fork template's header: the chain is two workflow levels. `report.yml` and `report-comment.yml` are called workflows and don't count. The troubleshooting row for an empty comment becomes "The comment says Nothing was compared".
  - `action/README.md`: the stray space and the duplicated fork paragraph go, and a line says the Action runs `--max-browsers 4`.
  - `docs/quickstart.md` and the Binary tab of `site/index.html` download `SHA256SUMS` and run `sha256sum -c --ignore-missing`, as the README does.
  - `site/index.html` lists Chromium with the Blink browsers and in the features card. `tools/site/build.py`'s footer says "AGPL-3.0-or-later".
  - The npm `package.json` and PyPI `pyproject.toml` get keywords, and PyPI gets classifiers. The `resolve_binary` docstring in `packages/pypi/omnisnap/_run.py` states the real order (`OMNISNAP_BINARY`, the wheel's binary, `PATH`).
- **After the v0.3.0-rc.1 code changes, a re-check of the wording that depends on them:**
  - the `--baseline` default (README and the Action docs);
  - the engines rows, once `webkit` is an alias;
  - the network and privacy lines, once Brave and Edge warm on first use;
  - what `omnisnap version` prints;
  - the `--help` and `comment --limit` lines after B24;
  - the wrapper options after B26.

  Each is fixed here only if its own change did not.

Left out, and why:

- **`release-v0-3-0` task 5.2:** the candidate wording (`docs/quickstart.md`'s first heading, `README.md`'s Roadmap line, the `version` input's description, `docs/github-action-setup.md:16`), the "Slow Linux setup" callout, `CAPABILITY-MAP.md` and `AGENTS.md:30`, and the rc.5 notes' analytics line.
- **Task 5.3:** jobs and artifacts, the setup timeout, the runner image, the composite action's inputs table, `permissions:` and `name:` in the examples (including `site/index.html`'s snippet), fork-PR skips, the `binary` input, `start` on macOS, the binary lookup order in the package READMEs, the `/schema/` page, the browsers a run needs (the same `docs/quickstart.md:21` line this change touches for the Go version), the network line for `warm`, the WebKitGTK packages, the quickstart summary, the sandbox switch in `CONTRIBUTING.md:176`, the `webkit` engine id in examples, and `--neutral`.
- **Task 5.4:** the `docs/release-notes/v0.3.0.md` lines (`:3`, `:22`, `:34`). The same macOS sentence in the published rc.3, rc.4 and rc.5 notes stays as published history.
- **Task 5.1:** `release-v0-3-0`'s own `design.md:103` and `tasks.md:59`.
- **Code changes:** `README.md:142`/`:151` (`<command> --help`, `comment --limit`) is B24, and `README.md:292` (wrapper options) is B26, both in `fix-audit-code-bugs`. The wrapper type headers are B27. They are only re-checked in the last group.
- **Already done:** backlog B9's Status line (`tasks/backlog.md:547`) was reworded with the audit's backlog items.
- **Elsewhere:** `CONTRIBUTING.md`'s "three modules" count goes with the CONVENTIONS dependency list in `align-specs-with-code`. Wiki pages are `update-wiki-from-code`'s, and specs are `polish-specs`' and `align-specs-with-code`'s.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. These are documentation, comment and metadata edits. The website's landing page still meets `openspec/specs/website/spec.md` (install commands for the release binary, npm and PyPI), so the change has no OpenSpec delta (`skip_specs: true`).

## Impact

- **Code:** comments and docstrings only, in `tools/train.py`, `packages/pypi/omnisnap/_run.py` and the header of `.github/workflow-templates/omnisnap-fork-comment.yml`. There is also one string in `tools/site/build.py` (the footer), and one assertion in `tools/site/test_build.py`, so the Binary tab keeps its checksum lines. No logic changes.
- **Public surface:**
  - no CLI, schema, progress event, Action input or wrapper API changes;
  - the npm and PyPI packages gain registry metadata (keywords, classifiers), which is additive and shows on the registry pages from v0.3.0-rc.1;
  - omnisnap.org's landing page and footer change text, deployed by v0.3.0-rc.1's release run.
- **CI:** `python3 -m unittest discover tools/site` (the site build tests) must pass. The npm and PyPI wrapper tests (`ci.yml`, packages job) must still pass with the new metadata. `go test ./test/internals/` is unaffected, because no wiki page changes.
- **Docs:**
  - `README.md`, `CONTRIBUTING.md`, `docs/quickstart.md`, `docs/github-action-setup.md`, `docs/github-action-fork-comments.md`, `action/README.md`;
  - `site/index.html`, `tools/README.md`, `spikes/layout-diff/README.md`, `testdata/golden/README.md`;
  - `openspec/changes/redesign-website/proposal.md`, `.github/ISSUE_TEMPLATE/bug_report.yml`;
  - `packages/npm/omnisnap/package.json`, `packages/pypi/pyproject.toml`.

  No spec, wiki page or backlog item changes.
- **Release:** ships in `v0.3.0-rc.1` (`release-v0-3-0`). The version strings that the new checksum lines pin are bumped by `release-v0-3-0`'s bump task like every other pinned tag.
