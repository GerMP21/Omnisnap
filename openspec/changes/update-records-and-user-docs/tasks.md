# Tasks

Groups follow design decision 1. Group 1 can land any time. Group 2 goes after `release-v0-3-0` tasks 5.2 and 5.3 are in the same files. Group 3 goes after every v0.3.0-rc.1 code change has merged. Each task quotes the text it replaces, because the audit's line numbers (at `44d8299`) will have moved. Each task first checks that its finding still stands; if it does not, it records "already fixed by `<change>`" and edits nothing. Each task also runs `grep -rl '<file>' docs/internals/` on the files it touches, and fixes any page that described the old text (rule 7). None did at `44d8299`.

## 1. Records and tooling docs

- [ ] 1.1 `tools/README.md` (audit `:15`): the Outputs list gains `testdata/model/parity.json`, written by default (`--parity`), committed with the model, and read by `go test ./internal/triage/ -run ModelParity`. Keep `parity.csv` in the dataset directory, which `train.py` still writes. Add a short "Other tools" section on `tools/release/`, `tools/site/` and `tools/smoke/`, each with one line and a link to its wiki page (Release process, Website, Testing and CI). Retitle the README from "Lab tools" if it now covers more. Verify: `grep -n 'default=' tools/train.py` shows the paths the README names, `ls tools` lists nothing the README leaves out, and every link resolves (`ls` on each relative path).
- [ ] 1.2 The `tools/train.py` module docstring (audit `:15`, a docstring, no code):
  - Data: `<data>/dataset.csv` from `omnisnap-lab dataset`;
  - Outputs: `--models` (default `assets/model`) gets `gbdt.txt`, `gbdt.json` (evaluated by `internal/triage`) and `gbdt-meta.json`; `--parity` (default `testdata/model/parity.json`) is the Go evaluator's fixture; `parity.csv` goes in the dataset directory;
  - drop `dataset.mjs`, `lib/gbdt.mjs`, "the JS evaluator's parity test" and `models/`.

  Verify: `python3 -c "import ast;print(ast.get_docstring(ast.parse(open('tools/train.py').read())))"` prints the new text, `python3 -m py_compile tools/train.py` passes, and `git diff tools/train.py` touches only the docstring.
- [ ] 1.3 `spikes/layout-diff/README.md` (audit `:7`, `:23`):
  - remove the links to `docs/SCIENTIFIC_GROUNDING.md` and `docs/prd.md` (at `:7`, `:18` and `:117`), keeping the names as plain text with "(removed 2026-11-20 in `286943a`)", as `tasks/plan.md` words them;
  - the fate table: `lib/features.mjs`, `lib/gbdt.mjs` are "Ported to Go: `internal/triage` evaluates `gbdt.json`" (no `leaves`); `models/` is "Kept as the spike's record; the shipped model is `assets/model/`"; "everything else" is "Kept as the spike's record (not built or shipped)", since `capture.mjs`, `diff.mjs`, `score.mjs`, `pixeldiff.mjs`, `lib/report.mjs` and `lib/engines.mjs` are still there.

  The spike's measured results and status text stay as recorded. Verify: `grep -n 'SCIENTIFIC_GROUNDING\|prd.md' spikes/layout-diff/README.md` finds no link, `grep -c leaves spikes/layout-diff/README.md` is 0, and `ls spikes/layout-diff/capture.mjs spikes/layout-diff/lib/report.mjs` exist as the table now says.
- [ ] 1.4 `testdata/golden/README.md` (audit `:30`): "the 31 pages of `testdata/planted/expectations.json`" (the directory holds 48 HTML pages). List the tests that read these fixtures: `TestGoldenPlantedCoversTheSuite` (`internal/groundtruth`), `TestGoldenAlignParity` (`internal/layoutdiff`), `TestGoldenTriageParity` (`internal/triage`), and `TestGoldenGeometry` and `TestGoldenCauseParity` (`test/e2e`, `e2e` tag). Verify: `python3 -c "import json;print(len(json.load(open('testdata/planted/expectations.json'))['pages']))"` prints 31, and `grep -rn 'func TestGolden' --include='*_test.go' .` names every test the README lists.
- [ ] 1.5 `openspec/changes/redesign-website/proposal.md` (audit `:63`): Impact's size line gets the real sizes, measured with `du -cb site/fonts/*.woff2 site/img/*` (207,698 bytes at `44d8299`: 84.7 KB of fonts and the 123.0 KB `report.webp`), against the design goal and task 5.4's "under about 300 KB". Add `THIRD-PARTY-NOTICES.md` (the IBM Plex notice, `release-v0-3-0` 5.5) to its Impact list. Date the correction in the line. Verify: the numbers equal `du -cb`'s output, and `openspec validate redesign-website --strict` still passes.
- [ ] 1.6 `.github/ISSUE_TEMPLATE/bug_report.yml` (audit `:103`): the Environment placeholder asks for `omnisnap version`, `omnisnap browsers` and `omnisnap check-fonts`, with "(`bin/omnisnap` from a source build)". Verify: `grep -n 'omnisnap version' .github/ISSUE_TEMPLATE/bug_report.yml` matches, `git diff` touches only the placeholder lines, and the form renders on the pushed branch's "New issue" page.
- [ ] 1.7 `CONTRIBUTING.md` and the Go version (audit `CONTRIBUTING.md:143`, `:161`, and `AGENTS.md:30`):
  - `README.md`'s "From source (Go 1.27+)" and `docs/quickstart.md`'s "Requires Go 1.27+" become "Go 1.27.4+", as `go.mod` and CONTRIBUTING say. Release 5.3 rewrites the rest of that quickstart sentence, so edit on top of it;
  - CONTRIBUTING's "Ground-truth tooling" row lists every lab command: `version`, `serve`, `sites`, `crawl`, `fingerprints` (which writes the shipped `assets/model/fingerprints.json`), `mutate`, `diff` and `dataset`;
  - "the v1 plan" at CONTRIBUTING's `tasks/plan.md` bullet, its `tasks/todo.md` sentence and its commit-reference line, and in `README.md`'s file table (`tasks/` row): "the original plan (written as v1; its M2 shipped as 0.3.0)". `AGENTS.md` and `CAPABILITY-MAP.md` are `release-v0-3-0` 5.2's, and the wiki's Repository-Layout is `update-wiki-from-code`'s.

  Verify: `grep -n '^go ' go.mod` matches the docs' version, `go run ./cmd/omnisnap-lab 2>&1 | head` lists the same commands as the row, and `grep -n 'v1 plan' README.md CONTRIBUTING.md` finds nothing.

## 2. User-doc polish

- [ ] 2.1 `README.md`:
  - the bundle tree gains `<page>/<engine>-<run>.probes.json.gz   the re-measurements with each probe (mechanism evidence)`, and notes that the wrappers also write `omnisnap-job.json` there;
  - the "Environment" list under "Browsers and platforms" (design decision 4);
  - "In CI": one sentence saying the Action runs `--max-browsers 4`, so `macos-latest` captures Chrome, Edge, Firefox and Safari in one group;
  - the reusable-workflow input table gains `artifact-retention-days` (`7`), "printed in the log only; retention is a repository setting";
  - the `artifact-prefix` row: "with a custom prefix, pass `artifact: <prefix>-merged` to `report-comment.yml` in the fork follow-up".

  Verify: `grep -n 'probes.json.gz' internal/capture/page.go internal/cli/bundle.go` backs the tree line, `grep -rn 'OMNISNAP_WEBKIT"\|OMNISNAP_NO_SANDBOX"\|WEBKIT_HEADLESS"' internal/ --include='*.go' | grep -v _test` backs each variable, `grep -n 'max-browsers 4' action/action.yml` and `grep -n 'artifact-retention-days\|artifact-prefix' .github/workflows/report.yml` back the rest.
- [ ] 2.2 `docs/github-action-setup.md`:
  - the `start` guidance (audit `:98`, `:208`-`:210`): nvm is on the Ubuntu image and pyenv is not. For Python, use `uv` installed inside `start`, or the composite action with `actions/setup-python`. Keep the Windows sentence true for nvm;
  - the `engines` row (audit `:71`): `wpe` only on a self-hosted runner with WPE installed, because the Action installs only WebKitGTK (`action/linux-engines.sh`);
  - the `artifact-prefix` row (audit `:78`): the same fork follow-up note as 2.1;
  - the custom-matrix example (audit `:231`): `actions/setup-node@v6` (design decision 5);
  - the small-pages sentence (audit `:250`): "the composite action's `allow-small-pages` input (the CLI's `--allow-small-pages`) turns the rule off; `report.yml` has no such input".

  Verify: the runner-images software list for the current `ubuntu-latest` (linked from the page) lists nvm and no pyenv; `grep -n 'webkit=' action/linux-engines.sh` shows no WPE package; `grep -rn 'setup-node@' .github/workflows` matches; and `grep -n 'allow-small-pages' .github/workflows/report.yml` finds nothing.
- [ ] 2.3 `docs/github-action-fork-comments.md` and `.github/workflow-templates/omnisnap-fork-comment.yml`:
  - the chain sentence (audit `:83`) and the template's header comment: "The pull request workflow and the follow-up are two levels of the three; `report.yml` and `report-comment.yml` are called workflows inside those runs and do not count";
  - the troubleshooting row (audit `:248`): the symptom is "The comment says Nothing was compared", the cause is that every capture failed or no browser was available, and the check is the Not checked table and `summary.json` in `omnisnap-merged`.

  Verify: `grep -n 'Nothing was compared' internal/cli/comment.go` backs the row, and `git diff .github/workflow-templates/` changes comment lines only.
- [ ] 2.4 `action/README.md` (audit `:61`):
  - remove the leading space;
  - move the macOS sentence (`macos: every`, `labelled`, `never`) next to the reusable-workflow example;
  - drop the fork sentence that the "Pull requests from forks" section repeats;
  - add one line saying the Action runs `--max-browsers 4` (as in 2.1).

  Verify: `grep -n '^ ' action/README.md` finds no line outside code blocks that starts with a space, and the fork paragraph appears once.
- [ ] 2.5 Checksums in the quickstart and on the site (audit `docs/quickstart.md:5`; design decision 3):
  - `docs/quickstart.md`'s "From the release" block adds `curl -fsSLO …/<tag>/SHA256SUMS` and `sha256sum -c --ignore-missing SHA256SUMS` (with `shasum -a 256 -c` for macOS), pinned to the same tag as its other lines;
  - `site/index.html`'s Binary tab adds the same two lines with `{{version}}`;
  - `tools/site/test_build.py` asserts that the built page contains the `SHA256SUMS` download.

  Verify: `python3 -m unittest discover tools/site` passes. Run the quickstart's commands on Linux against the current release, which prints `OK` for the binary, and record that here.
- [ ] 2.6 omnisnap.org text:
  - `site/index.html`: the engine strip's Blink row reads "Chrome, Chromium, Edge, Brave, Opera, Vivaldi", and the features card names Chromium too;
  - `tools/site/build.py`'s footer: "License: AGPL-3.0-or-later".

  Verify: `grep -n 'chromium' internal/discovery/catalog.go` backs the id, `grep -n '"license"' packages/npm/omnisnap/package.json` and `grep -n license packages/pypi/pyproject.toml` say `AGPL-3.0-or-later`, and `python3 -m unittest discover tools/site` passes.
- [ ] 2.7 Package metadata and the PyPI docstring:
  - `packages/npm/omnisnap/package.json` gains `keywords`: cross-browser, visual-testing, layout, browser-testing, webkit, firefox, safari, chrome, regression, ci;
  - `packages/pypi/pyproject.toml`'s `[project]` gains the same `keywords`, plus `classifiers`: the Development Status the owner picks (Open Questions; proposed `4 - Beta`), `Topic :: Software Development :: Testing`, `Operating System :: POSIX :: Linux`, `Operating System :: MacOS`, `Operating System :: Microsoft :: Windows`, `Programming Language :: Python :: 3 :: Only`. No `License ::` classifier: the file already has the PEP 639 expression `license = "AGPL-3.0-or-later"`, and PEP 639 forbids both together;
  - the `resolve_binary` docstring in `packages/pypi/omnisnap/_run.py`: "`OMNISNAP_BINARY`, then the binary inside the wheel for this platform, then `PATH`". If `fix-audit-code-bugs` (B26) edits `run()` in the same file, rebase on it.

  Verify: `node -e "require('./packages/npm/omnisnap/package.json')"` and `python3 -c "import tomllib;tomllib.load(open('packages/pypi/pyproject.toml','rb'))"` parse; `python3 -m build --sdist packages/pypi` (or `pip wheel --no-deps packages/pypi -w /tmp/x`) accepts the classifiers; the npm and PyPI wrapper tests in `ci.yml`'s packages job pass; and `go run ./tools/release --version <tag> --dry-run --stage` still passes, since it reads these files.

## 3. Wording that depends on v0.3.0-rc.1 code

- [ ] 3.1 The `--baseline` default (audit `README.md:163`; design decision 6): read `makePlan` in `internal/cli/run.go` and the job step in `action/action.yml` as merged for v0.3.0-rc.1. Then:
  - README's flag row, and the `omnisnap --help` wording if `align-specs-with-code` or B24 left it, says "`chrome`, else the first Blink browser found";
  - `docs/github-action-setup.md`'s `baseline` row (and `action/README.md`'s inputs table from release 5.3) says the Action passes `chrome` unless set, so a self-hosted runner without Chrome sets `baseline` to a Blink browser it has.

  Verify: a `run_test.go` case shows a run without Chrome picking the first Blink browser (name the test here; `TestNoBaselineIsExit2` covers only the explicit-baseline exit), and `grep -n 'baseline' action/action.yml` shows the default the docs state.
- [ ] 3.2 Re-check the user-doc lines that v0.3.0-rc.1 code changed, and fix only what that change's own docs update missed:
  - the engine-id lists (`README.md`, `docs/github-action-setup.md`'s `engines` row, `docs/quickstart.md`) against the `webkit` alias;
  - the privacy and network lines (`README.md`'s "No Firefox?" and "Branded browsers" bullets, `docs/quickstart.md`'s Privacy section) against automatic warming on first use, which visits the warm pages;
  - the description of `omnisnap version` against its new output;
  - the README's command list and `comment` line against B24's `--help` and `--limit`;
  - the wrapper option lists (`README.md`, `packages/*/README.md`) against B26's `maxBrowsers`/`max_browsers`, `neutral` and `cwd`;
  - the bundle tree and `host.json` line against the new filter-list and component versions field.

  Verify: for each item, the line and the code it describes are recorded here with "matches", "fixed here" or "fixed by `<change>`", and `python3 -m unittest discover tools/site` passes.

## 4. Hand-off

- [ ] 4.1 Hand off to `release-v0-3-0`: record in its `v0.3.0-rc.1` candidate task that `update-records-and-user-docs` is merged into `dev`, with the commit, and that the pinned tags this change added (2.5) are in that task's version bump. This change tags nothing. Verify: `openspec validate update-records-and-user-docs --strict` passes, the bump's grep (`git grep -n -e '0\.2\.0-rc\.<N>'`) finds the new quickstart lines, and the `release-v0-3-0` task names this change.

## Workflow follow-up

- If the owner takes the recommendation on `artifact-retention-days` (design: Open Questions), add it to `tasks/backlog.md` as its own item after the tag.
- Archive this change after `v0.3.0-rc.1` is tagged. It has no delta specs.
