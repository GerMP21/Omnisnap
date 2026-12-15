# Contributing to Omnisnap

Thank you for your interest in Omnisnap! This guide covers where to post, how
to build and test, the rules the codebase lives by, and how to send a pull
request. Issues, pull requests, discussions, code, comments and documentation
are in English.

By participating, you agree to follow the [Code of Conduct](CODE_OF_CONDUCT.md).

## Where to post

| You have… | Post it as… |
|---|---|
| A confirmed, reproducible bug | A [Bug report](https://github.com/GerMP21/Omnisnap/issues/new?template=bug_report.yml) |
| A concrete feature or improvement to propose | A [Feature proposal](https://github.com/GerMP21/Omnisnap/issues/new?template=feature_proposal.yml) |
| A question, a measurement or threshold discussion, a false positive or negative on a real page, a triage explanation that is wrong, or any change that isn't small | A post in [Discussions](https://github.com/GerMP21/Omnisnap/discussions) |

When you post, say which kind of feedback it is: a capture or driver failure
(with the engine and version), a diff problem (two elements matched that aren't
the same element, or a finding reported at the wrong element), a tier problem
(a real difference listed as Info, or an expected engine difference listed as
Report), a wrong or missing cause, an appearance or ink measurement issue, or a
proposal.

Measured claims beat opinions here. A job file, the bundle it produced and the
page (or a reduced copy of it) turn "Safari looks off" into something that can
be verified and fixed.

## Before you start

- Search existing issues, pull requests and Discussions to avoid duplicates.
- Check the known problems and the planned work. What you have in mind may
  already be there:
  - [`tasks/backlog.md`](tasks/backlog.md) lists the problems nobody has
    planned yet, each with its evidence and success criteria. An item's
    **Status** line says whether it was picked up and by which change.
  - [`openspec/changes/`](openspec/changes/) holds the planned work: one
    OpenSpec change per piece of work, with its proposal, design and task
    list. Finished changes move to `openspec/changes/archive/`.
  - [`specs/`](specs/CAPABILITY-MAP.md) holds the 18 module specs
    (`SPEC-<id>.md`), the capability map that lists them, and the shared
    [conventions](specs/CONVENTIONS.md). Anything that contradicts a spec needs
    that spec changed in the same contribution.
  - The **Status** note at the top of the [README](README.md) says what is
    verified now and where the open items are.
  - [`tasks/plan.md`](tasks/plan.md) (the original plan, written as v1, whose
    M2 ships as 0.3.0; with the 2026-11-08 one-pager) and
    [`tasks/todo.md`](tasks/todo.md) (its closed task record) are history:
    they explain why things are the way they are, but new work is not added
    to them.
  - [`docs/status-2026-11-19.md`](docs/status-2026-11-19.md) is a dated
    implementation report, frozen as written on 2026-11-19. It is not updated;
    for what is verified today, use the README's Status note.

  If it's already covered, there's no need to post. If it's related but not
  fully covered, mention the backlog item, change or spec by name.
- [`docs/quickstart.md`](docs/quickstart.md) covers building, running against a
  local site, and the job file. Some surprises are documented behaviour.
- For any change that isn't small, start a discussion first, so your effort
  fits the project's direction before you invest time in it.

## Basic requirements

Every contribution, whether AI-assisted or not, must meet these requirements.
Pull requests that don't meet them may be sent back for changes or closed.

1. **Bug reports include the relevant information.** The bug report form asks
   for it. A bug that can't be reproduced can't be fixed.
2. **Pull requests explain why the change exists.** Describe the problem it
   solves or the need it addresses, not just what changed. The diff already
   shows *what*; only you can explain *why*. Link the related issue, discussion
   or task.
3. **Code is commented where it matters.** Explain the reasoning behind
   non-obvious decisions, engine workarounds and edge cases, and document
   exported items with Go doc comments. Avoid comments that only restate what
   the code does.
4. **Code has been double-checked.** Review your own diff before requesting a
   review: remove debug output, commented-out code and unrelated changes, and
   make sure the checks in [Build and test](#build-and-test) pass locally.
5. **Changes include tests.** New features need tests covering the expected
   behaviour and relevant edge cases. Bug fixes need a test that fails without
   the fix and passes with it. When the fix comes from a real page that can't be
   committed, add a planted fixture that reproduces the same geometry. If a
   change can't reasonably be tested (for example, documentation only), explain
   why in the pull request.
6. **Documentation is updated.** Update the README when users see the change,
   `docs/quickstart.md` when the commands or the job file change, the module
   spec when the design changes, and the README's Status note when what is
   verified changes. All in the same pull request. `docs/status-2026-11-19.md`
   is a frozen, dated report: don't edit it.
7. **The developer wiki follows the code.** The pages in
   [`docs/internals/`](docs/internals/Home.md) explain how every part works.
   A change updates, in the same pull request, every page that describes what
   it touched: code, build, tests, CI, scripts and tooling. To find them, search
   for each path you changed (`grep -rl 'internal/merge/merge.go'
   docs/internals/`) and for the functions and types you renamed. A new file is
   named in some page's `## Source files` list; a removed one is taken out. A new
   page is `docs/internals/<Page-Name>.md`, starts with `# Page Name`, ends with
   `## Source files`, and gets a line in `_Sidebar.md`. Links between pages are
   relative (`[text](Page-Name)`); code links go to `main`, without line
   anchors. `go test ./test/internals/` checks the links, the source lists and
   the sidebar; it can't check that the prose is still true, so reviewers do.
   [`.github/workflows/wiki.yml`](.github/workflows/wiki.yml) publishes the
   pages to the GitHub Wiki when `main` changes: never edit the wiki on GitHub,
   the next publish overwrites it.

## Rules the codebase lives by

The engineering rules are written once, in
[`specs/CONVENTIONS.md`](specs/CONVENTIONS.md), and every module spec inherits
them. In short:

- **Standard library first.** Three modules are allowed without asking;
  anything else is a discussion first and needs an AGPL-compatible license
  ([Dependencies](specs/CONVENTIONS.md#dependencies)).
- **The injected JavaScript is pinned** to the spike's copies by hash
  ([Ground rules](specs/CONVENTIONS.md#ground-rules)).
- **The schema is the contract**, and changes to it are additive
  ([Ground rules](specs/CONVENTIONS.md#ground-rules),
  [Versioning](specs/CONVENTIONS.md#versioning)).
- **Every threshold has evidence**: a named constant pointing at the
  measurement ([Ground rules](specs/CONVENTIONS.md#ground-rules)).
- **Report, don't block.** The GitHub Action never fails a build
  ([Ground rules](specs/CONVENTIONS.md#ground-rules)).
- **Nothing leaves the machine**: no real profiles, no unasked downloads, no
  third-party content outside owned fixtures
  ([Ground rules](specs/CONVENTIONS.md#ground-rules),
  [Boundaries](specs/CONVENTIONS.md#boundaries)).
- **Clean up** every process and temporary profile; run the race detector on
  concurrency changes ([Ground rules](specs/CONVENTIONS.md#ground-rules)).
- **The vendored skills are tooling, not code.** The agent skills are
  third-party development aids, kept once in `.agents/skills/`; each entry in
  `.claude/skills/` is a symlink to its copy there. `skills-lock.json` pins
  the addyosmani/agent-skills set (source commit and hash); the `openspec-*`
  skills are installed by the OpenSpec CLI. Their licenses are in
  [THIRD-PARTY-NOTICES.md](THIRD-PARTY-NOTICES.md). Don't edit them by hand,
  and don't let them override the rules above. The rules agents follow in this
  repository are in [`AGENTS.md`](AGENTS.md); `CLAUDE.md` imports it.

## Build and test

You need:

- **Go 1.27.4 or newer**, the version in `go.mod`.
- **`golangci-lint` v2.15.0**, the version CI pins
  (`golangci-lint run ./...` must report 0 issues).
- **At least one installed browser** for anything beyond the unit tests: Chrome,
  Chromium, Edge, Brave, Opera, Vivaldi, Firefox, WebKitGTK, or Safari on macOS.
- **Node.js 20+** only for the planted-fixture check and the prototype in
  `spikes/`. It is not needed to build or run Omnisnap.

| Check | Command |
|---|---|
| Build | `go build -o bin/omnisnap ./cmd/omnisnap` |
| Unit tests (no browsers, no network) | `go test ./...` |
| Race detector (before every commit that touches concurrency) | `go test -race ./...` |
| Lint (`.golangci.yml`: errcheck, govet, ineffassign, staticcheck, unused, revive; gofmt and goimports) | `golangci-lint run ./...` |
| Planted fixtures match the spike | `node spikes/layout-diff/tools/export-planted.mjs --check` |
| Driver conformance (one suite, every installed engine family) | `go test -tags browsers ./internal/drivers/... -run Conformance -count=1` |
| Integration (real engines) | `go test -tags browsers ./internal/...` |
| End-to-end (the planted suite through the binary) | `go test -tags e2e ./test/e2e/...` |
| Ground-truth tooling | `go run ./cmd/omnisnap-lab` (`version`, `serve`, `sites`, `crawl`, `fingerprints`, which writes the shipped `assets/model/fingerprints.json`, `mutate`, `diff`, `dataset`) |
| Lane costs and wall time | `OMNISNAP_COST=1` on the capture tests that measure them |

Notes on the environment-specific lanes:

- **Linux WebKitGTK** needs the driver and MiniBrowser
  (`webkitgtk-webdriver` + `libwebkitgtk-6.0-4`, previously
  `webkit2gtk-driver`), and the conformance lane runs them under a private
  Weston display. The WPE port (`OMNISNAP_WEBKIT=wpe`) is the cheaper headless
  alternative. Without a private display WebKitGTK may get a smaller window;
  it is captured at that size with a note and still compared (item B19 in
  [`tasks/backlog.md`](tasks/backlog.md), closed as won't do on 2026-11-29).
- **`OMNISNAP_NO_SANDBOX=1`** exists because Ubuntu 24.04+ denies unprivileged
  user namespaces. Chrome's sandbox crashes before DevTools opens, and
  WebKitGTK's bubblewrap sandbox fails with `bwrap: Creating new namespace
  failed`, which the driver reports only as a session that ended without a
  reply. The switch adds `--no-sandbox` and `--disable-dev-shm-usage` to every
Blink browser's flags and sets
  `WEBKIT_DISABLE_SANDBOX_THIS_IS_DANGEROUS=1` for the WebKit lanes. CI sets it
  on Linux; the product never sets it.
- **Golden geometry** for Blink and Gecko is asserted to 0.1 px for boxes and
  2 px for inline vertical metrics. WebKit's goldens predate the local font
  stack and reflow by 6–27 px, so its leg is opt-in with
  `OMNISNAP_GOLDEN_WEBKIT=1`.
- **Font parity matters.** Different Liberation/Noto installs move line boxes;
  `bin/omnisnap check-fonts` reports what the machine has before you conclude
  that a diff is an engine difference.

CI (`ci.yml`) runs on every pull request and on pushes to `main`:

| Job | Runners | What |
|---|---|---|
| `test` | Ubuntu, Windows, macOS | build, `omnisnap version`, `go test ./...`, planted-fixture check (Linux), website build tests (`python3 -m unittest discover tools/site`, Linux), lint (golangci-lint v2.15.0) |
| `planted gates` | Ubuntu | `go test -tags e2e ./test/e2e/... -run Planted`: the ground-truth gates through Chrome and Firefox |
| `driver conformance` | Ubuntu, Windows, macOS | discovery on the runner, then `go test -tags browsers ./internal/drivers/... -run Conformance` (Blink, Gecko and WebKitGTK on Linux; Blink and Gecko on Windows; Blink, Gecko and Safari on macOS); the viewer render and the out-of-memory score on Linux; process cleanup (Job Objects), install fixtures and Edge's tracker blocking on Windows |
| `packages` | Ubuntu, Windows, macOS | the npm and PyPI wrappers in a fresh project, tarball and wheel size (under 15 MB), and each wrapper as published running the planted suite |

Other workflows that can run on a pull request:

| Workflow | Runners | When |
|---|---|---|
| `walkthrough.yml` | Ubuntu, Windows, macOS | every pull request and push to `main`, or by hand: the README's commands from a fresh build to a report |
| `install.yml` (Install (network)) | Ubuntu, Windows | pull requests that touch `internal/install/`, `internal/discovery/` or the workflow, Mondays at 04:17 UTC, or by hand: downloads Mozilla's real Firefox ESR |
| `e2e-report.yml` | Ubuntu, Windows, macOS (through `report.yml`) | pull requests that touch `report.yml`, `e2e-report.yml` or `action/`; it uses a published release's binary |
| `contributions.yml` | Ubuntu | every pull request, and comments that sign the CLA or ask for a `recheck`: the [DCO](#signing-off-your-commits-dco) and [CLA](#contributor-license-agreement-cla) checks, which set the `Omnisnap DCO` and `Omnisnap CLA` statuses |

The rest run on a tag, on `main`, or by hand. `release.yml` runs on a `v*`
tag: it calls `e2e-action.yml` (the composite action on Ubuntu, Windows and
macOS) and `e2e-report.yml`, and npm and PyPI publish only after both pass; it
also calls `deploy.yml` (omnisnap.org and the schemas), which the packages do
not wait for. `safari-smoke.yml` is manual only, on macOS. `wiki.yml`
publishes `docs/internals/` when it changes on `main`. `report.yml` and
`report-comment.yml` are reusable workflows for projects that use Omnisnap;
they run only when another workflow calls them (`deploy.yml` and
`e2e-report.yml` call `report.yml`).

macOS has been in the CI matrix since 2026-11-19, when the account got the
runners. Before that it was left out because hosted macOS runners are billed at
roughly ten times the Linux rate, and Safari was covered only by the manual
`safari-smoke.yml`. `install.yml` still runs on Linux and Windows only. A pull
request from a fork may wait for the maintainer's approval before CI starts.
The website and schema deploy (`deploy.yml`) never runs on a pull request or a
push to `main`: only a release run or a manual run deploys.

## Planning significant changes

Omnisnap is built spec-first: the design comes before the code, and the
specification is a reviewed artifact, not a comment in a pull request.

Planned work lives in one place: its OpenSpec change under
[`openspec/changes/`](openspec/changes/). A problem that nobody has planned yet
is an item in [`tasks/backlog.md`](tasks/backlog.md). `tasks/plan.md` and
`tasks/todo.md` are the record of the original plan (written as v1; its M2
ships as 0.3.0) and don't take new work.

1. **Discuss first.** Describe the problem, who it affects, what already exists
   in the codebase, and the alternatives you considered. A feature proposal can
   follow once the idea has a shape.
2. **Record the problem.** If it isn't planned yet, it becomes a backlog item:
   the problem, its evidence and the success criteria it has to meet, not a
   design.
3. **Propose a change.** Create `openspec/changes/<change-id>/` with the
   `openspec-propose` skill or the `openspec` CLI (`openspec new change
   <change-id>`, then `openspec validate <change-id>`). It holds
   `proposal.md` (why, and what changes), `design.md` (the decisions, the
   alternatives and their consequences) and `tasks.md` (the tasks, each with
   acceptance criteria and a verification step). The change also amends the
   design of record: the module spec in `specs/SPEC-<id>.md` (or a new one,
   registered in [`specs/CAPABILITY-MAP.md`](specs/CAPABILITY-MAP.md)). When it
   starts from a backlog item, that item's **Status** line points at the
   change.
4. **Get feedback on the plan before implementing it**, as a draft pull request
   that contains only the planning artifacts. Reviewing a plan takes minutes;
   discovering after weeks of work that an implementation went in the wrong
   direction costs everyone far more.
5. **Implement against the approved plan**, with the `openspec-apply-change`
   skill or by hand. Tick a task in the change's `tasks.md` only when it is
   verified, record the before and after numbers where the task asks for
   them, and note in the spec wherever the implementation differs from the
   design.
6. **Archive the change** when every task is done (`openspec-archive-change`
   skill, or `openspec archive <change-id>`). It moves to
   `openspec/changes/archive/<date>-<change-id>/`, and the backlog item's
   Status line says it is done.

A design decision, including one that changes the architecture or the risk
order, is written in the change's `design.md`, and the maintainer records it as
a decision in the project's work journal (History).

Small fixes, such as typos, documentation tweaks or contained bug fixes, don't
need a planning artifact.

## Submitting a pull request

`main` is the maintainer's branch: contributions arrive through pull requests
from your fork, and the maintainer merges.

1. Fork the repository, and create a branch in your fork from `main`.
2. Open your pull request against `main`.
3. Keep each pull request focused on a single logical change. Don't mix
   refactoring or formatting changes with behaviour changes.
4. Follow the [commit message convention](#commit-messages), and
   [sign off every commit](#signing-off-your-commits-dco).
5. On your first pull request, [sign the CLA](#contributor-license-agreement-cla).
   Both are checked on every pull request, and neither can be waived.
6. Make sure your change meets the [basic requirements](#basic-requirements).
7. Fill in the [pull request template](.github/pull_request_template.md), and
   write the description in your own words: why the change is needed, what
   changed, how users will notice it, the exact commands you ran and what they
   reported, what's out of scope, and whether AI tools were used.

To keep your branch up to date with `main`:

```bash
git remote add upstream https://github.com/GerMP21/Omnisnap.git
git fetch upstream
git rebase upstream/main
```

### Commit messages

Write the subject line in the imperative mood ("Add", "Fix", not "Added" or
"Fixes"), in sentence case, without a trailing period, and under 72
characters. If the commit implements a task, name it: an OpenSpec task by its
change and number, a task of the original plan in `tasks/todo.md` by its number:

```
release-v0-2-0 3.9: record PR #26's CI result
Fix the ink crop on clipped overflow boxes (Task 49)
Warm Brave and Edge profiles before capture (Task 65)
```

Use the body to explain what was wrong and what the commit changes, so the
history makes sense without opening the pull request. Add measurements when
they matter. If the commit breaks existing behaviour, say so explicitly in the
body.

### Signing off your commits (DCO)

Every commit in a pull request must be signed off. A sign-off certifies,
under the [Developer Certificate of Origin](DCO.txt) (DCO) 1.1, that you wrote
the contribution or otherwise have the right to submit it under the
project's license, and that you understand the record of it is public. For
AI-assisted work, it is also your recorded statement that you take
responsibility for the code's origin.

Sign off with the `-s` flag:

```
git commit -s -m "Fix the ink crop on clipped overflow boxes (Task 49)"
```

This adds a `Signed-off-by: Your Name <your.email@example.com>` line using your
Git configuration. To sign off your last commit after the fact, run
`git commit --amend --no-edit --signoff`; to sign off every commit of your
branch, run `git rebase --signoff upstream/main` and then
`git push --force-with-lease`.

The rules, which the `Omnisnap DCO` check applies to every commit of a pull
request, merge commits included:

- **The author signs off.** The commit has a `Signed-off-by:` line in the form
  `Name <email>` whose email is the commit author's email (case doesn't
  matter). A line with the key but in another form fails, so a mistyped
  sign-off is reported instead of being ignored.
- **Everyone who handles the commit signs off.** If the committer is not the
  author, for example because you applied someone else's patch, the committer
  adds their own sign-off too. Commits made in GitHub's web interface are
  exempt from this, because GitHub records itself as the committer.
- **Only a person signs off.** A sign-off, author or committer that is a bot or
  an AI tool's identity fails (`noreply@anthropic.com`, any
  `…[bot]@users.noreply.github.com`, GitHub Copilot's and Cursor's agent
  identities, among others). A tool cannot make the certificate.
- **Use your real identity.** Sign off with your real name, or the name you
  are commonly known by, and an email that reaches you. Anonymous
  contributions aren't accepted.

The check reports each failing commit and the reason in its run's summary.
It is not run on pull requests opened by the repository owner, who licenses
the project rather than contributing to it, or by bots.

**Commits made by AI tools.** Some tools commit under their own identity. A
sign-off must come from the commit's author, so re-author those commits under
your name and sign them off in one pass, then update your branch:

```
git rebase --exec "git commit --amend --no-edit --reset-author --signoff" upstream/main
git push --force-with-lease
```

Only rewrite your own branch this way. The tool's `Co-Authored-By:` trailer is
kept, so it remains credited. Do this before writing the pull request
description, because rewriting changes the commit hashes. A sign-off added by an
AI tool in its own name doesn't count: the certificate is a statement only a
person can make.

### Contributor License Agreement (CLA)

Everyone who contributes to a pull request must have signed the
[Omnisnap Individual Contributor License Agreement](CLA.md) before it can be
merged: whoever opens the pull request, the author of every commit, and every
person a `Co-authored-by:` trailer credits. You sign once, and it covers all
your contributions, past and future, until a new version of the agreement is
published. You keep the copyright in your work: the agreement grants the
licenses its sections 2 and 3 describe, and its section 6 commits that every
contribution included in a release is also available under the GNU Affero
General Public License v3 or later, or another license the Open Source
Initiative approves.

The DCO and the CLA do different jobs, and both are required: the DCO is a
per-commit statement of where the code came from; the CLA is the license
under which the project receives it.

**How to sign.** Read the agreement, then post a comment on your pull request,
from your own GitHub account, whose entire text is:

```
I have read the Omnisnap Individual CLA 1.0 and I hereby sign it.
```

The `Omnisnap CLA` check records your signature (your GitHub account name and
numeric ID, the agreement's version and fingerprint, the time and a link to
your comment) in the public `cla-signatures` branch, then passes. Its comment
on the pull request lists who still has to sign. Post `recheck` to run it
again.

**If you contribute for an employer or a client.** If they could own what you
create, read section 5.2 of the agreement before you sign: you need their
written permission, or they sign the [Entity Contributor License
Agreement](CLA-ENTITY.md). A person authorized to bind the organization signs
it by opening an issue with the
[Entity CLA](https://github.com/GerMP21/Omnisnap/issues/new?template=entity_cla.yml)
form, listing who may contribute on its behalf. Each of those people still
signs the individual agreement.

**What the check needs from your commits.** Each contributor must be matched
to a GitHub account, or they could never sign:

- Commit with an email that is [added to your GitHub
  account](https://github.com/settings/emails), or with your GitHub noreply
  address (`ID+login@users.noreply.github.com`).
- Credit a human co-author with an email of theirs that already authors a
  commit of the pull request, or with their GitHub noreply address.
- Re-author commits that an AI tool made under its own identity, as the DCO
  section above explains. A tool's `Co-Authored-By:` credit is fine, and
  needs no signature.

Like the DCO check, the CLA check is not run on pull requests opened by the
repository owner or by bots.

### Code style

`gofmt` and `goimports`, errors wrapped with `%w` and naming the module, JSON
field names from the schema, and no reformatting of code your change doesn't
touch. The full rules, with an example, are in
[`specs/CONVENTIONS.md`, "Code style"](specs/CONVENTIONS.md#code-style).

### Dependencies

Add new dependencies only when they're genuinely needed. For each one:

- Explain in the pull request why it's needed and why the standard library or
  the three approved modules aren't enough.
- Verify that it's the real, actively maintained package from the expected
  publisher by checking its registry page and source repository, not just its
  name. AI tools sometimes suggest packages that don't exist, and malicious
  packages are sometimes published under those names.
- Confirm that its license is compatible with the GNU Affero General Public
  License v3 (Apache-2.0, MIT, BSD and ISC are; GPL-2.0-only is not; see
  [`specs/CONVENTIONS.md`, "Dependencies"](specs/CONVENTIONS.md#dependencies)),
  and add it to [THIRD-PARTY-NOTICES.md](THIRD-PARTY-NOTICES.md) if it is
  vendored or shipped.
- Commit the lockfile changes along with it (`go.sum`; if you add a JavaScript
  dependency to a wrapper, commit its `package-lock.json` too).

### Breaking changes

The schemas, the CLI flags and the job file are contracts. If your change
breaks any of them, or changes an existing report's meaning:

- Discuss it before implementing it, and read the versioning rules in
  `specs/SPEC-bundle-schema.md` and
  [`specs/CONVENTIONS.md`, "Versioning"](specs/CONVENTIONS.md#versioning).
- Bump the schema major version rather than editing a published `1.json`.
- Say so explicitly in the commit body and in the pull request, explaining who
  is affected and how to migrate.

## Review times

Omnisnap is maintained in limited time, so reviews and replies may take a while,
sometimes several weeks. A slow response doesn't mean your contribution was
ignored or is unwelcome.

- If 30 days pass without a response, one polite follow-up on the pull request
  or discussion is welcome.
- Reviews may go through several rounds of requested changes.
- Pull requests waiting on changes from the contributor may be closed after 30
  days without activity. You're welcome to reopen them when you're ready to
  continue.
- Pull requests waiting on the maintainer are never closed for inactivity.

## AI-assisted contributions

Contributions made with the help of AI tools (code assistants, chat models,
agents, and similar) are welcome, provided the conditions below are met. The
project ships agent skills for exactly this work; using them doesn't lower the
bar.

### Due diligence

In addition to the basic requirements, by submitting an AI-assisted
contribution, you confirm that:

- **You understand the problem.** You know what you're trying to achieve and
  why, and you could describe it without the tool's help.
- **You understand the solution.** You have read all of the generated content
  and can explain, at least conceptually, how it works and why it solves the
  problem.
- **You have verified it.** You have run the tests, looked at a report where
  the change affects capture or triage, considered edge cases, and confirmed
  that every API, dependency and reference it uses actually exists.
- **You have checked licensing.** To the best of your knowledge, the
  contribution does not reproduce code under a license incompatible with the
  GNU Affero General Public License v3.
- **You take responsibility.** You are the author of record, whatever name the
  commit metadata shows, and are accountable for the contribution as if you had
  written every line yourself. "The AI wrote it" is not an acceptable answer
  during review.

A simple test: if the maintainer asks "why does this work?" or "why this
approach?", you should be able to answer in your own words.

### Disclosure

AI use must be disclosed in the pull request description, including:

- The tool or tools used, by name (for example "Claude Code"), without model
  names or versions.
- What they were used for (for example: implementation, tests, refactoring,
  documentation).
- How you reviewed and verified the output, with the commands and their
  results.

Minor assistance, such as single-line autocompletion or spelling and grammar
fixes, does not need to be disclosed.

Commits made with an AI tool must also credit it with a `Co-Authored-By:`
trailer that names the tool, **not a model or its version**:

```
Co-Authored-By: Claude <noreply@anthropic.com>
```

Some tools add a trailer with a model name automatically; change it to the form
above before you push. A trailer or a "Generated with" footer shows that a tool
was involved, but it doesn't replace the disclosure in the pull request
description, which also covers what the tool was used for and how you verified
its output.

### Maintainer discretion

The maintainer may decline any AI-assisted contribution at their sole
discretion, without any obligation to justify the decision. This is not a
judgment of you as a contributor: reviewing generated code takes significant
time, and the maintainer needs to be able to protect it.

Contributions found to contain undisclosed AI-generated content may be closed
without review.

## License

Omnisnap is released under the
[GNU Affero General Public License v3](LICENSE.txt), or (at your option) any
later version. Contributions are received under the
[Contributor License Agreement](#contributor-license-agreement-cla) and
certified with the [DCO](#signing-off-your-commits-dco); the agreement
commits that every contribution in a release is also available under the
AGPL v3 or later, or another license the Open Source Initiative approves.
The Go modules linked into the binary, the
website's fonts and the vendored agent skills keep their own licenses, listed in
[THIRD-PARTY-NOTICES.md](THIRD-PARTY-NOTICES.md).

Running Omnisnap, auditing a site with it, or using the GitHub Action does not
change the license of your project or of the pages it captures: the AGPL covers
Omnisnap and modified versions of it, not the sites it renders or the reports
it writes. The network clause (§13) matters if you offer a modified Omnisnap to
other people as a service.

## Questions

If something isn't covered here, ask in
[Discussions](https://github.com/GerMP21/Omnisnap/discussions).
