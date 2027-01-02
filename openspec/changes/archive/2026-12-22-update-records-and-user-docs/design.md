# Design

## Context

See proposal.md for why. What shapes the approach:

- **Other changes edit the same files first.** `release-v0-3-0` tasks 5.2 to 5.4 rewrite lines in `README.md`, `docs/quickstart.md`, `docs/github-action-setup.md`, `docs/github-action-fork-comments.md`, `action/README.md`, `site/index.html` and `tools/site/build.py`. The v0.3.0-rc.1 code changes update the user docs for what they change: `align-specs-with-code` covers auto-warm, the `webkit` alias, `omnisnap version`'s output and the filter-list versions in `host.json`, and `fix-audit-code-bugs` covers B24's `--help` and B26's wrapper options. So this change edits the lines nobody else owns, and comes after those edits in the same files.
- **Observed at `44d8299`:**
  - `train.py`:
    - `--parity` defaults to `testdata/model/parity.json`, and `--models` to `assets/model`;
    - it still writes `parity.csv` into the dataset directory and reads `<data>/dataset.csv`;
    - its docstring names `dataset.mjs`, `lib/gbdt.mjs` and `models/`.
  - `tools/` holds `release/`, `site/`, `smoke/`, `train.py` and `requirements.txt`, but `tools/README.md` documents only `train.py`.
  - `spikes/layout-diff/README.md`:
    - it links `../../docs/SCIENTIFIC_GROUNDING.md` and `../../docs/prd.md`, both deleted in `286943a`;
    - its fate table says that the model "loads through `leaves`" (not in `go.mod`), that `models/` is "Shipped", and that the other scripts were "Deleted after the spike", but `capture.mjs`, `diff.mjs`, `lib/report.mjs` and `lib/engines.mjs` are still there.
  - `testdata/planted/` holds 48 HTML pages, and `expectations.json` lists 31.
  - `du -cb site/fonts/*.woff2 site/img/*` is 207,698 bytes.
  - `bug_report.yml` asks for `bin/omnisnap …`.
  - `go.mod` says `go 1.27.4`, while `README.md:85` and `docs/quickstart.md:21` say "Go 1.27+".
  - `cmd/omnisnap-lab` dispatches `version`, `serve`, `sites`, `crawl`, `mutate`, `diff`, `dataset` and `fingerprints`, and `CONTRIBUTING.md` lists six of them.
  - `internal/capture/page.go` writes `<engine>-<run>.probes.json.gz`, which `readProbes` in `internal/cli/bundle.go` reads.
  - `OMNISNAP_WEBKIT` is read in `internal/discovery/discovery.go`, `OMNISNAP_NO_SANDBOX` in `internal/process/blink.go` and `webkit.go`, and `WEBKIT_HEADLESS` in `webkit.go`. None is in `README.md` or `docs/quickstart.md`.
  - `action/action.yml` adds `--max-browsers 4` when the binary's `--help` lists it.
  - `report.yml`'s `artifact-retention-days` only echoes, and the fork template calls `report-comment.yml` with the default `artifact: omnisnap-merged`.
  - `action/linux-engines.sh` installs no WPE.
  - `ci.yml` uses `actions/setup-node@v6`, and `docs/github-action-setup.md` pins `@v5`.
  - `site/index.html` lists Blink as "Chrome, Edge, Brave, Opera, Vivaldi", and its features card leaves Chromium out too.
  - `tools/site/build.py` prints "License: AGPL-3.0".
  - The npm `package.json` has no `keywords`, and `pyproject.toml` has no `keywords` or `classifiers`.
  - `_run.py`'s `resolve_binary` docstring gives the wheel before `OMNISNAP_BINARY`, while the code checks the override first.
  - `makePlan` (`internal/cli/run.go`) uses `chrome`, else the first Blink browser found. `action/action.yml`'s job step always writes `baseline = BASELINE or "chrome"`.
- **The site build is tested.** `tools/site/test_build.py` asserts the Binary tab's `curl` line, so a change there runs through `python3 -m unittest discover tools/site` (CI's test job, Linux).
- **No wiki page describes these lines.** `grep -rl` over `docs/internals/` for the touched files finds only general mentions: `Repository-Layout` names `.github/` and `tools/`, `Ground-Truth-and-the-Model` names `tools/train.py`'s flags, which stay, and `Wrappers` gives the resolution order, which is already right. Each task re-runs that grep.

## Goals / Non-Goals

**Goals:**
- Every command, path, flag, count and size in the touched lines can be run or checked as written.
- What the README and the Action docs say about the browser cap, the baseline, the environment variables and the artifacts is what the code does at the v0.3.0-rc.1 tag.

**Non-Goals:**
- Go, JavaScript or workflow logic. That includes `artifact-retention-days`' behaviour (see Open Questions) and the Action's baseline default.
- Rewriting historical records: published release notes, closed tasks and the spike's measured results stay as written. Only their broken links and the claims about the tree today are corrected.
- The lines owned by `release-v0-3-0` 5.1 to 5.4 and by the v0.3.0-rc.1 code changes (proposal: "Left out").

## Decisions

### 1. Three groups, in dependency order

1. **Records and tooling docs.** No other change touches these files, so they can land any time before the tag.
2. **User-doc polish.** It goes after `release-v0-3-0` 5.2 and 5.3 have landed in the same files (or rebased on them). Each task quotes the text it replaces instead of citing the audit's line numbers.
3. **Wording that depends on v0.3.0-rc.1 code.** It goes after every v0.3.0-rc.1 code change has merged, and checks each line against the code then. It writes a line only if the code change's own docs update did not.

*Alternative:* one flat list. Rejected: the polish edits would conflict with 5.3's in `docs/github-action-setup.md` and `README.md`, and the `--baseline`, `webkit` and privacy wording would be written against code that is about to change.

### 2. Comments, docstrings, metadata and one test, no logic

`tools/train.py`, `_run.py` and the fork template change only comments or docstrings. `tools/site/build.py` changes one output string. The package files gain metadata fields. `tools/site/test_build.py` gains one assertion that the Binary tab carries the checksum lines. The site's install box is tested, and the new lines should stay there. The v0.3.0-rc.1 freeze does not apply (owner, 2026-11-29), but nothing here needs a logic change, and keeping it that way keeps v0.3.0-rc.1's risk in its code changes.

### 3. The checksum lines copy the README's, version for version

The quickstart's and the site's Binary instructions add `curl -fsSLO …/SHA256SUMS` and `sha256sum -c --ignore-missing SHA256SUMS`, the same two lines `README.md` uses. The quickstart pins the tag like its other lines, so `release-v0-3-0`'s bump moves it, and its verify grep (`0\.2\.0-rc\.N`) catches a miss. The site uses `{{version}}` like its other lines, so the build substitutes it. A macOS note (`shasum -a 256 -c`) goes next to it, because `sha256sum` is GNU coreutils and not on macOS by default.

### 4. Environment variables: one list in the README, linked from the quickstart

A short "Environment" list goes under "Browsers and platforms" in `README.md`:
- `OMNISNAP_WEBKIT=wpe|gtk` picks the Linux WebKit;
- `OMNISNAP_NO_SANDBOX=1` passes Chrome `--no-sandbox --disable-dev-shm-usage` and turns off WebKit's sandbox for containers and Ubuntu 24.04+, and weakens isolation, so it is for CI;
- `WEBKIT_HEADLESS=0` shows the WebKitGTK windows;
- `OMNISNAP_BINARY`, for the wrappers, as now.

The quickstart gets one troubleshooting line that links it. Test-only switches stay in the wiki (`Testing-and-CI`).

### 5. `actions/setup-node@v6` in the example, matching `ci.yml`

The custom-matrix example uses the major the repository itself runs (`ci.yml`) and SPEC-ci-action lists, not the newest upstream major (`v7`). A user copying it gets a version this project's CI has exercised. When the repository moves to `v7`, both move together.

### 6. The `--baseline` default is described from `makePlan` as it is at v0.3.0-rc.1

README's flag row becomes "`chrome`, else the first Blink browser found". The Action docs say that the Action always passes a baseline (`chrome` unless set), so a self-hosted runner without Chrome sets `baseline: edge`, or another Blink browser it has. Both are written in group 3, against `makePlan` and `action/action.yml` at the v0.3.0-rc.1 tag: B22 edits `run.go`, and `align-specs-with-code`'s `webkit` alias changes how engine ids resolve. So the default is described from the code that ships, not from today's.

## Risks / Trade-offs

- [Release 5.3 or an v0.3.0-rc.1 change rewrites a line this change also edits] → Tasks quote the text they replace, and each starts by checking that the finding still stands. A finding that is gone is recorded as "already fixed by `<change>`" in the task's line.
- [Registry metadata is public and sticks to the version] → Keywords and classifiers are additive, and the next release can change them. The one classifier that states something, Development Status, is the owner's call (Open Questions).
- [The redesign-website proposal is an in-flight change's record] → Only its two wrong statements change: the size and its Impact list. Its tasks and design are left as recorded. The edit is dated in the line, so the record stays honest.

## Migration Plan

It merges into `dev` before `v0.3.0-rc.1` is tagged. The site and the package metadata go live with v0.3.0-rc.1's release run, which redeploys omnisnap.org and publishes the packages. Rollback is a revert. The next release republishes the metadata.

## Open Questions

- **`artifact-retention-days` in `report.yml`:** this change documents it as "printed only; retention is a repository setting". Dropping the input would break callers that pass it. Passing it to `upload-artifact`'s `retention-days` changes workflow behaviour. Recommendation: after `v0.3.0`, pass it through, which is additive (a patch may add behaviour to an optional input) and matches what users expect. Track it as a backlog item, not in v0.3.0-rc.1. The GitHub-Action wiki page and SPEC-ci-action's open question already record the gap.
- **PyPI's Development Status classifier:** the audit proposes `Development Status :: 4 - Beta`. 0.3.0 is the first stable release under a 0.x promise. Recommendation: `4 - Beta`, with `5 - Production/Stable` left for whatever earns `v1`. Answered 2026-12-02: the owner chose `4 - Beta`. The rest of the metadata (keywords, OS classifiers, `Programming Language :: Python :: 3 :: Only`, `Topic :: Software Development :: Testing`) needs no decision.
