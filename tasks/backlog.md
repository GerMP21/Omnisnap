# Omnisnap: backlog

Improvements that are worth doing but are not planned yet. An item here is a
problem with its evidence and the success criteria it would have to meet, not
a design. When an item is picked up, it gets an OpenSpec change under
[openspec/changes/](../openspec/changes/), whose tasks carry the acceptance
criteria, the verification and the record. The item's **Status** line then
gives the current state and points at that change and task instead of
repeating them. Planned work is tracked only in its change;
[todo.md](todo.md) is the closed record of the first plan (owner's call, History
ZANZIBAR-88, 2026-11-28). Items B1 to B6 were picked up before that rule, and
B1's record is still todo.md's Task 90. Item numbers are never reused or
changed. A closed item (done and shipped, or won't do) keeps its text, and its
heading is struck through.

Plan: [plan.md](plan.md) · Changes: [openspec/changes/](../openspec/changes/) · Tasks (closed record): [todo.md](todo.md) · Specs: [specs/](../specs/CAPABILITY-MAP.md)

---

## ~~B1: Stop downloading the Linux engines on every run, so the Action runs faster on Ubuntu~~

**Status:** done, Task 90 in [todo.md](todo.md) (2026-11-25). Raised in priority on 2026-11-20: a slow mirror cancelled a consumer's Linux job (below). Done: approaches 1 and 3 and the time bound (`action/linux-engines.sh`). Not taken: approaches 2 and 4.

### Problem

On `ubuntu-latest` the composite action spends about half its time setting up
engines, and most of that is downloading them. Its Linux step runs
`apt-get update` and then downloads and installs Weston, the parity fonts and
the WebKitGTK driver with their dependencies, from the network, on every run
(`action/action.yml`, "Prepare engines (Linux)"). Every consumer pays this on
every pull request, in wall time and in billed runner minutes.

Evidence: Report workflow self-test, run 44764175911 (2026-11-20; two planted
pages, `runs: 1`):

| | Ubuntu | Windows | macOS |
|---|---|---|---|
| Whole action step | 3 min 13 s | 43 s | 2 min 4 s |
| Prepare engines (Linux) | **92.9 s** | n/a | n/a |
| Capture and compare | 97.4 s | | |

The download is the bulk of it. CI installs the same packages in 18 s when the
`.deb` files come from its cache (below), so about 75 s of the 92.9 s is
fetching packages and the rest is unpacking and configuring them. The install
also downloads recommended packages that capture may not need: the log shows
`xdg-desktop-portal`, `xdg-desktop-portal-gtk` and GStreamer plugins being set
up.

It can also cost the whole Linux report. On the first real consumer
(synaptech-site, PR 20, run 44777766699, 2026-11-20, twelve pages), the
Ubuntu mirror served packages at about 40-50 KB/s: `gstreamer1.0-plugins-good`
(2.3 MB) took 48 s, and the download was still on `libjavascriptcoregtk`
(8 MB) when the job hit GitHub's 30-minute limit. The step ran for 1808 s and
was cancelled before any capture started, so that PR's report had no Linux
host. The step has no time bound of its own, so a slow mirror always runs into
the job limit rather than failing fast.

### What already exists

CI's driver conformance job installs the same packages, plus
`libwebkitgtk-6.0-4`, in **18 s** (CI run 44764175896, the same day), because
it caches the downloaded `.deb` files with `actions/cache`, keyed on the runner
image (`.github/workflows/ci.yml`, "Cache the Linux engine packages"). The
action does not cache anything.

### Candidate approaches (to evaluate, not decided)

Each one cuts what is downloaded per run.

1. **Cache the `.deb` files in the action**, as CI does: `actions/cache` keyed
   on `ImageOS` and `ImageVersion`. It is the proven option here. The cache
   belongs to the consumer's repository, so the first run in each repository
   still pays the full download.
2. **Download less:** `--no-install-recommends`, after checking what WebKitGTK
   needs to capture with the same fonts and media as today.
3. **Skip the step when WebKitGTK is not requested.** The step runs even when
   `engines` leaves `webkitgtk` out, so a consumer who drops it still pays for
   the install.
4. **A prebuilt container image with the engines installed.** The image is
   still pulled, but in one layer download from a registry instead of dozens of
   packages from the Ubuntu mirror. This is the largest change: a composite
   action cannot choose the job's container, so it would only apply to the
   reusable workflow.

### Success criteria (proposed)

- On `ubuntu-latest`, a run with a cache hit downloads no engine package: the
  apt log shows no `Get:` line for them.
- "Prepare engines (Linux)" takes 20 s or less on a cache hit (92.9 s today),
  measured in the Report workflow self-test.
- A cache miss is no slower than today plus the cache save (10 s or less).
- The same engines are discovered, and the self-test's assertions still pass,
  including the planted finding `table#target`. The Linux planted gates hold
  (font parity).
- With `engines` set without `webkitgtk`, no `apt-get install` runs.
- Report-only still holds: a cache restore or save failure warns and never
  fails the job.
- The step has its own time bound, well under the job limit (proposed: 5
  minutes). Past it, the action warns, skips the engines it could not
  install, and still captures with the engines the image already has (Chrome
  and Firefox), so a slow mirror loses WebKitGTK, not the whole Linux host.

### Boundaries

- **Always:** measure before and after in the self-test, with the run IDs in
  the commit; keep packages from the runner's own Ubuntu archive.
- **Ask first:** dropping an engine from the default Linux set; building or
  publishing a container image.
- **Never:** install from third-party PPAs or unpinned download URLs; let the
  cache change which engine versions are captured without a test noticing.

### Not in this item

The same run's capture step has two Linux costs that are not downloads. They
can become their own items:

- Chromium and Edge are discovered but never start on the hosted image.
  Chromium crashes before DevTools is ready, and Edge's SUID sandbox helper is
  misconfigured. That costs about 14 s per run, and both show up as noise in the
  PR comment.
- The first page started 29 s after WebKitGTK reported it had launched.

### Open questions

- `apt-get update` downloads the package indexes on every run too. Is it needed
  on a cache hit? Skipping it saves that download, but a stale index can name
  package versions the mirror no longer has.
- How long do the 75 s split between `apt-get update` and the package
  downloads? The run log's `Fetched … in …` lines would say; measure it before
  choosing between the approaches.

---

## ~~B2: Selectors count only captured siblings, so they can name the wrong element~~

**Status:** done (2026-11-26), OpenSpec change [`fix-selector-sibling-index`](../openspec/changes/archive/2026-11-29-fix-selector-sibling-index/tasks.md) (the record: tasks 2.3, 2.5, 5.1 and 5.2); shipped since `v0.2.0-rc.1`, and in `v0.3.0-rc.1` (tagged 2026-12-02, release run 46965047819).

### Problem

A cause's selector uses `:nth-of-type(N)` to tell same-tag siblings apart, and
`segment()` in `internal/layoutdiff/match.go` computes N among the parent's
**captured** children. `extract.js` drops `display: none` elements
(`if (cs.display === 'none') return null;`), so a hidden sibling before the
element is not counted. The selector then reads as valid CSS but points at a
different element: run in the page, it matches the hidden sibling, or a
neighbour, instead of the element that differs.

`Selector()` says it is "not a guaranteed querySelector", but `nth-of-type`
reads as CSS, and people paste it into devtools.

Evidence: synaptech-site's first report (PR 20, run 44777766699, 2026-11-20).
`/work` renders its first project card with `hidden` (it repeats the featured
project), and the comment reported:

- `overflow x` on `div#projects-list > div.project-card:nth-of-type(1) > …`.
  In the page, that selector matches the hidden card (0×0, `display: none`),
  which looked like a false positive on an invisible element. The element that
  overflowed was the first *visible* card, the DOM's second: the site really
  had that overflow (fixed in synaptech-site PR 21).
- `Width differs` on `div.project-card:nth-of-type(6)`, which is the DOM's
  seventh card.

### Candidate approaches (to evaluate, not decided)

1. Record each node's position among its same-tag DOM siblings in
   `extract.js`, hidden ones included, and use that in `segment()`. This
   changes the capture format: `schema/capture.schema.json` and the spec.
2. Keep counting captured siblings, but stop writing it as `nth-of-type`
   (for example `div.project-card[2nd shown]`), so it does not read as CSS.

### Success criteria (proposed)

- For every cause on the planted suite and on a page with hidden siblings,
  `document.querySelector(selector)` in the captured page returns the element
  the cause is about.
- A planted page with a `display: none` sibling before a planted difference
  reports a selector that matches the planted element.
- Matching between engines does not change: the same causes are found on the
  planted suite (the planted gates hold).

### Open questions

- ~~Does the matcher pair nodes across engines by the same captured index? If
  one engine hides an element that another shows, the indices of the siblings
  after it shift, and the pairing could be off as well as the label.~~
  No (2026-11-25): `alignChildren` pairs by identity tokens (LCS anchors), then
  in order by `tag.class` and by tag, never by a position number. An element
  one engine hides becomes unpaired and its siblings still pair, so B2 is a
  labelling bug only (the change's design.md, "Pairing").
- ~~`visibility: hidden` and `opacity: 0` nodes are captured (with `hid`), so they
  already count. Is `display: none` the only case that shifts the index?~~
  In practice yes: `extract.js` also skips `SKIP` tags, nodes past
  `MAX_NODES` and everything below an `<svg>`, but only `display: none` is
  commonly the same tag as a rendered sibling. The fix counts every element
  child, so all of them are covered.

---

## ~~B3: Leave the release candidates with `v0.3.0`, not `v0.1.0`, `v0.2.0` or `v1`~~

**Status:** done: `v0.3.0` was released on 2026-12-07 (release run 47746489118), OpenSpec change [`release-v0-3-0`](../openspec/changes/archive/2026-12-22-release-v0-3-0/tasks.md) (tasks 4.3 to 4.5). Before: in progress since 2026-11-25. The owner's call that day: the release that leaves the candidates is the stable `v0.2.0`, not `v0.1.0` and not `v1`. It was planned through one candidate, `v0.2.0-rc.1`; it took five, and `v0.2.0-rc.5` was released on 2026-11-28 (change tasks 3.3 to 3.9). The owner's call on 2026-11-30: **no `v0.2.0` stable**; the documentation audit's changes go into `v0.3.0-rc.1`, and the stable is **`v0.3.0`**, cut from that candidate (or from `v0.3.0-rc.2` if rc.1 needs a fix). The change was renamed from `release-v0-2-0`. Left: the candidate (tasks 3.10 and 3.11) and the stable (tasks 4.1 to 4.5). B2, B4, B5 and B6 close with the `v0.3.0` tag. The owner's call on 2026-12-04, after `v0.3.0-rc.2` was tagged: a third candidate, `v0.3.0-rc.3`, carries the PR comment fixes (B38 to B44, task 3.13), and the stable is cut from it.

### Problem

Every release until then was a candidate (`v0.1.0-rc.1` to `v0.1.0-rc.7`),
and a candidate costs users something on each channel: `pip install
omnisnap` skips pre-releases, so the README and the PyPI README have to say
`--pre`; `npm i omnisnap` saves the exact pre-release range, and a stale
`next` dist-tag pointed at `0.1.0-rc.6`; consumers pin
`report.yml@v0.1.0-rc.7`, a tag the project has said it will supersede.

### Where the rest is

- Why `v0.3.0` and not `v0.1.0`, `v0.2.0` or `v1`, what blocked the first
  candidate (B2, B4, B5, B6) and why, what goes into `v0.3.0-rc.1`, the wording at the stable release, the
  housekeeping, the boundaries and the open questions (what earns `v1`, a
  moving `@v0.3` tag): the change's
  [proposal](../openspec/changes/archive/2026-12-22-release-v0-3-0/proposal.md) and
  [design](../openspec/changes/archive/2026-12-22-release-v0-3-0/design.md).
- The success criteria: the change's
  [spec](../openspec/changes/archive/2026-12-22-release-v0-3-0/specs/release-versioning/spec.md),
  checked by its tasks 4.3 and 4.4.
- The 0.x promise: [`specs/CONVENTIONS.md`, "Versioning"](../specs/CONVENTIONS.md#versioning).
- B7, the spec questions that would change a public surface, is answered in
  `v0.3.0-rc.1` (change `settle-public-surface-questions`).

---

## ~~B4: `omnisnap install firefox` fails on Windows~~

**Status:** done (2026-11-26), OpenSpec change [`fix-windows-firefox-install`](../openspec/changes/archive/2026-11-29-fix-windows-firefox-install/tasks.md) (the record: tasks 3.5, 6.1 and 6.2); green on the `v0.2.0-rc.2` tag (`release-v0-3-0` task 3.4) and on `v0.3.0-rc.1`'s Install (network) run 46965061179.

### Problem

`omnisnap install firefox` downloads Mozilla's Firefox, verifies it and
unpacks it into the cache without running an installer
(`specs/SPEC-install.md`). On Windows the unpack step leaves no `firefox.exe`,
so the command fails after the download and the signature check have
succeeded.

Evidence: the weekly network job's first scheduled run, "Install (network)",
run 45198060633 (2026-11-23, `main` at 595b146):

- `install ESR (ubuntu-latest)`: green.
- `install ESR (windows-latest)`: `TestInstallESRFromMozilla` fails after
  4.17 s with
  `network_test.go:27: install: the unpacked archive has no firefox.exe`.

The error comes from `findFile` in `internal/install/install.go`, called by
`finalize` after `unpackArchive` (`internal/install/unpack_windows.go`) ran
`msiexec /a <msi> /qn TARGETDIR=<dest>` without an error.

This is the only unticked box in [todo.md](todo.md) (Task 37, "Weekly network
job"), and the README's milestone table still says the job "first runs on
2026-11-23".

### Why the tests did not catch it

- The unit test builds its own MSI with WiX, with `firefox.exe` in an
  embedded cabinet (`internal/install/fixture_windows_test.go`), so it proves
  that `msiexec /a` extracts *that* MSI. It says nothing about the shape of
  Mozilla's.
- The only earlier run against Mozilla's real MSI (by hand, 2026-11-18)
  failed earlier, at the signature, and the fixes since then (the pinned key,
  `checksumFor` splitting names on spaces) were each found one step at a
  time. 2026-11-23 is the first run that got as far as unpacking.

### Likely cause (to confirm)

Mozilla's Windows MSI is understood to be a wrapper around the regular
`Firefox Setup <v>.exe` installer, which it runs as a custom action, rather
than an MSI whose file table holds Firefox's files. An administrative install
copies the file table, so it would leave the setup `.exe` (or nothing usable)
in `TARGETDIR`, never `firefox.exe`. This is a hypothesis: confirm it by
listing what `msiexec /a` left in the destination on `windows-latest` before
choosing a fix.

### Candidate approaches (to evaluate, not decided)

1. **Download the `.exe` installer and extract it** instead of the MSI. The
   `.exe` is a 7-Zip self-extracting archive; its `core/` folder is the
   browser. Needs a 7z reader: the runner images ship `7z`, user machines
   may not; a pure-Go 7z reader is a new dependency (CONVENTIONS: standard
   library first).
2. **Run the installer with an install directory and no shortcuts or
   registry**, e.g. its `/ExtractDir=<dir>` option if Mozilla's setup still
   supports it, which only extracts. Must be checked against
   SPEC-install.md's "without running an installer"; it would need a spec
   change if it counts as running one.
3. **Keep the MSI, extract the embedded setup with `msiexec /a`, then apply 1
   or 2 to that `.exe`.** Same tools as 1 or 2 with an extra step; only worth
   it if the MSI carries something the `.exe` download does not (it should
   not).
4. **Use the `.zip` builds** if Mozilla publishes one for the channel (it does
   for some nightly and unsigned builds, not for release or ESR as far as
   known). Simplest if it exists; check `archive.mozilla.org` first.

Whatever is chosen also settles the open question in
`docs/status-2026-11-19.md` ("`omnisnap install` on Windows relies on
`msiexec /a`: accept it, or download the `.exe` and extract with 7-Zip when
present?").

### Success criteria (proposed)

- "Install (network)" is green on `windows-latest` and `ubuntu-latest`:
  install ESR, discover it through the cache source, launch it through
  `process`, capture a planted page, uninstall leaving nothing.
- The Windows unit fixture is in the same format as Mozilla's download, so
  the unit test would have caught this.
- `omnisnap install firefox` (release channel, not only ESR) works on a
  Windows machine without admin rights, and leaves no registry key, Start
  menu entry or uninstaller entry (check `HKCU\Software\Mozilla` and
  "Apps & features").
- The signature check still covers exactly the file that is unpacked.
- Task 37's last box is ticked with the run ID; the README's milestone row is
  updated.

### Boundaries

- **Always:** verify the download against Mozilla's signed `SHA512SUMS`
  before unpacking; dispatch "Install (network)" by hand on the fix's branch
  rather than waiting for Monday.
- **Ask first:** adding a dependency (a 7z reader); a spec change to
  "without running an installer".
- **Never:** run an installer that writes to the registry or Program Files;
  download from anywhere but Mozilla's archive.

### Open questions

- Is the hypothesis right? (Check the extracted tree first.)
- Should the weekly job also run on a pull request that touches
  `internal/install/`? It is the only test of the real download.
- macOS is not in the network job's matrix (cost). Is one manual macOS run
  per release enough for the `.dmg` path?

---

## ~~B5: The release self-tests never run on a release~~

**Status:** done (2026-11-27), OpenSpec change [`run-self-tests-on-release`](../openspec/changes/archive/2026-11-29-run-self-tests-on-release/tasks.md): every task done (5.3 and 5.4 on the `v0.2.0-rc.1` and `rc.2` release runs); archived 2026-11-29. Every release since runs both self-tests before npm and PyPI, `v0.3.0-rc.1` included (run 46965047819).

### Problem

`e2e-report.yml` (calls `report.yml` like a consumer, with a published
release binary) and `e2e-action.yml` (runs the composite action on the planted
suite) are meant to run on every release candidate. Both listen for
`on: release` (`types: [published, prereleased, created]`). `release.yml`
creates the release with the workflow's `GITHUB_TOKEN`, and GitHub starts no
workflow from events that token causes, so neither ever fires on a release.

Evidence:

- `v0.1.0-rc.1` fired no self-test run at all; it was dispatched by hand
  (comment in `e2e-action.yml`, 2026-11-19).
- The website deploy hit the same rule and was fixed by calling `deploy.yml`
  from `release.yml` as a reusable workflow (#15, rc.7 deployed that way on
  2026-11-25).

Why it matters: `v0.1.0-rc.2` shipped with two bugs that broke every consumer
(`./omnisnap-action` instead of `./omnisnap-action/action`, and the merge job
saving the binary under a name `SHA256SUMS` does not list), and `v0.1.0-rc.4`
and rc.6 shipped with `version` defaults that pointed at an older release.
`e2e-report.yml` exists to catch exactly that class, but only runs on pull
requests that touch `report.yml` or `action/`, never on the tag itself.

### Candidate approaches (to evaluate, not decided)

1. **Call both from `release.yml`**, as the deploy is: give them
   `workflow_call` with a `tag` input, and add jobs `needs: release`.
   `e2e-report.yml` must run after the assets are published (it downloads
   the binary); `e2e-action.yml` builds its own binary, so it can run in
   parallel with `release`.
2. **Dispatch them from `release.yml` with a PAT or a GitHub App token**, so
   the events count. Adds a secret to manage; rejected for the deploy for the
   same reason.
3. **Gate the release on them:** run the self-tests on the tag *before* the
   release job publishes, and publish only if they pass. Stronger, but
   `e2e-report.yml` tests the published binary, so it would need the
   `binary` input or a draft release.

Also drop the dead `release:` triggers once they are called, so the files do
not promise something that never happens.

### Success criteria (proposed)

- A tag push runs both self-tests without a manual step, against that tag's
  `report.yml` and that tag's binary; the release run's graph shows them.
- A self-test failure makes the release run red (the release itself is
  already published at that point under approach 1; the red run is the
  signal to cut the next rc instead of announcing).
- The packages job (npm and PyPI) runs only after the self-tests pass, so a
  consumer-breaking tag is not published to the registries. (Decide whether
  this ordering is wanted: it delays the registries by the self-test's
  10-20 minutes.)
- `docs/internals/GitHub-Action.md`, `Testing-and-CI.md`, `Release-Process.md`
  and `specs/SPEC-ci-action.md` describe the new trigger.

### Boundaries

- **Always:** keep `workflow_dispatch` on both, for a manual re-check.
- **Ask first:** adding a token secret (approach 2); holding the registries
  back on the self-tests.
- **Never:** let a self-test failure delete or move a published tag.

### Open questions

- Should the deploy wait for the self-tests too, so `omnisnap.org` never
  advertises a release that fails its own consumer test?
- `e2e-report.yml` runs macOS only when asked; is a release the place to
  always include it?

---

## ~~B6: Every browser stays open for the whole job, and the memory adds up~~

**Status:** done in OpenSpec change [`cap-live-browsers`](../openspec/changes/archive/2026-11-29-cap-live-browsers/tasks.md) (`--max-browsers`, default 3, and the Linux out-of-memory score; shipped since `v0.2.0-rc.1`, and in `v0.3.0-rc.1`, tagged 2026-12-02, release run 46965047819). Its two deferred checks are in OpenSpec change [`harden-release-self-tests`](../openspec/changes/archive/2026-12-22-harden-release-self-tests/tasks.md): task 2.2, the out-of-memory test on a 4 GB VM, dropped by the owner on 2026-12-02 (no such VM will be set up), and task 2.3, the planted gates with all eight engines live, recorded 2026-12-03 on the owner's PC with the `v0.3.0-rc.1` binary: with three groups and with one, Firefox and Firefox ESR 24/24, no Report cause outside Firefox or on the controls, the same run pairing on all 217 page and engine pairs; one group took 664 s and 4,827 MB against three groups' 1,034 s and 3,780 MB.

### Problem

`specs/SPEC-process.md` asks for a configurable cap on concurrently live
browsers (default 3). It is not implemented: every engine's browser is
launched once and stays open until the job ends, so a job with every
discovered engine keeps all of them in memory at once.

Evidence: on the owner's Arch Linux machine (2026-11-25), running
`omnisnap <url>` with every discovered engine (Brave, Chrome, Chromium, Edge,
Firefox, Firefox ESR, WebKitGTK, WPE: eight) closed the owner's own Firefox,
without session restore. The code rules out a direct kill (process groups,
`--no-remote`, temporary profiles), and the same URL with
`--engines chrome,firefox` did not reproduce it, so the likely cause is the
kernel's out-of-memory killer choosing the largest process: the user's
Firefox. Since then `README.md` and `docs/quickstart.md` carry a note about
memory and point at `--engines`, and `SPEC-process.md` marks the cap as not
implemented.

### Candidate approaches (to evaluate, not decided)

1. **The spec's cap:** at most N live browsers; an engine's browser is closed
   when its captures for the job are done, and the next one starts. Changes
   the order captures run in (lanes, interleaving: `SPEC-capture.md`), which
   matters for run pairing; check the planted gates.
2. **Raise omnisnap's browsers' `oom_score_adj`** on Linux (write
   `/proc/<pid>/oom_score_adj` for each launched browser), so the kernel kills
   a browser Omnisnap started, which is restarted or reported, instead of the
   user's. Cheap, Linux only, does not reduce the memory.
3. **A memory check before launch:** warn (or lower the cap) when free memory
   is below an estimate per engine.

1 and 2 are complementary.

### Success criteria (proposed)

- With every engine on a machine with 8 GB, the peak resident memory of
  Omnisnap's browsers stays below a stated bound (measure today's first).
- The planted gates hold with the cap on (24 of 24, no false report on the
  controls), and the run pairing is unchanged.
- On Linux, under memory pressure, the OOM killer picks one of Omnisnap's
  browsers before the user's (approach 2), and the crash policy reports it.
- `SPEC-process.md`'s "Not implemented yet" line goes; the README note says
  what the cap does.

### Boundaries

- **Ask first:** changing the default engine set or the cap's default.
- **Never:** touch processes Omnisnap did not start.

### Open questions

- Is the cap a flag (`--max-browsers`), a job field, or both? Adding either is
  additive, so it fits a patch release. (Answered by the change: a flag.)
- Does a closed-and-relaunched browser change captures (cache, fonts warm-up)
  enough to matter for the comparison?

---

## ~~B7: Spec questions that would change a public surface~~

**Status:** done (2026-12-01), OpenSpec change [`settle-public-surface-questions`](../openspec/changes/archive/2026-12-22-settle-public-surface-questions/tasks.md); every row below is answered (owner, 2026-11-30); CI green on its pull request (task 10.3); shipped in `v0.3.0-rc.1` (tagged 2026-12-02, release run 46965047819). (Before: proposed 2026-11-25, retargeted to `0.3.0` the same day, B3.)

### Problem

After `v0.3.0` (since 2026-11-30; `v0.2.0` before), a `0.3.x` patch must not change the CLI, the schemas, the
progress events, the Action's inputs or the wrappers' APIs (B3's promise).
Several open questions in the specs would change one of them, so each one
answered late costs a breaking minor. Collected 2026-11-25 from the specs'
Open questions and `docs/status-2026-11-19.md`:

| Question | Where | Surface it changes |
|---|---|---|
| ~~Warnings as a first-class progress event, so `--json` consumers see them~~ answered: now, a `warning` event (progress/1.json), [`settle-public-surface-questions`](../openspec/changes/archive/2026-12-22-settle-public-surface-questions/tasks.md) group 4 | status report | progress schema |
| ~~`findings.json` gains the full evidence (perception events, ink)~~ answered: now, perception and ink per cause, with a published `findings/1.json` schema, group 6 | status report | findings schema |
| ~~Host ids on merge: runner OS name, or `--host-id`~~ answered: now, `--host-id` and the job field `hostId`, group 5 | `SPEC-merge.md` | CLI flag, summary hosts |
| ~~Merge deduplicates the same finding across hosts in the PR comment~~ answered: yes, in code since 1ea9ef4 (2026-11-24): each Report cause once per page, with every browser and host | `SPEC-merge.md` | comment format |
| ~~A config file (`omnisnap.json`) or job files only~~ answered: now, `omnisnap.config.json` in the working directory, with `--config` and `--no-config` and schema `config/1.json` (**breaking**: it is read), group 8 | `SPEC-cli.md` | CLI |
| ~~With only Blink browsers, suggest `omnisnap install firefox` with exit code 2~~ answered: the hint, with exit code 0; exit 2 means no usable baseline (align-specs-with-code task 9.1, 2026-11-29) | `SPEC-cli.md` | exit codes |
| ~~Pages under 50 elements count as bot walls, or only with blocked requests or a challenge title~~ answered: now, by title: under 50 elements and an empty or challenge title; any other small page is compared with a `small page` warning (**breaking**), group 7 | status report, `SPEC-capture.md` | which pages are compared; the comment's Not checked table |
| ~~Discovery lists browsers it cannot drive (Safari without `--enable`) with a note~~ answered: in code: listed with a note where discovery can tell; a Safari without its driver enabled is listed without one and its launch fails as a skipped engine | `SPEC-discovery.md` | `browsers --json` output |
| ~~Viewports beyond 1280×800~~ answered: now, several per job (`viewports`, `--viewport` repeated), a slug per (page, viewport), group 9 | `SPEC-capture.md` | job schema, summary |
| ~~WebKitGTK as a "same-engine only" engine, or a CLI change~~ answered: no, it is compared, with the viewport note (B19, won't do, 2026-11-29) | B19 (was `SPEC-capture-webkit-viewport.md`) | CLI, summary |
| ~~Selectors that count hidden siblings (B2)~~ answered: in `0.2.0` (B2) | backlog B2 | capture schema or selector text |
| ~~An interrupt (Ctrl-C) exits 4, the code for "a bug, please report it": give interrupts their own code (130, as shells do)? Found 2026-11-26~~ answered: now, 130 (**breaking**), group 3 | `SPEC-cli.md` | exit codes |
| ~~`labels.json` carries cause ids~~ answered: it writes `causes` (finding ids) since 545f049 (2026-11-18) | `SPEC-ground-truth.md`, Open questions (was `SPEC-ground-truth-mutant-policy.md`) | lab output (not public: can wait) |

### What to do

For each row: decide now, or decide that it will be added in a backward-
compatible way later (a new optional field, a new flag), and record which in
the spec's Open questions (struck through with the answer, as the specs do
today). The ones decided "now" become tasks for `0.3.0`.

### Success criteria (proposed)

- Every row has a recorded answer in its spec.
- The rows answered "breaking" ship together in `0.3.0`, with release notes
  that say how to move from `0.2.x`.

### Not in this item

Questions that change no public surface (clock control, A/B variants, a move
detector, iframes, the viewer's diff overlay, Playwright and pytest
integrations): they can be answered any time, additively.

---

## ~~B8: The report self-test passes when Windows captures nothing~~

**Status:** done (2026-11-30), OpenSpec change [`harden-release-self-tests`](../openspec/changes/archive/2026-12-22-harden-release-self-tests/tasks.md), tasks 1.1 to 1.4 (green on PR #27's run 46523821459); shipped in `v0.3.0-rc.1` (tagged 2026-12-02, release run 46965047819), the first release gated by it: its report self-test captured `03-overflow` on all three hosts (that change's task 3.2). Proposed 2026-11-26, from the pre-release review of PR #20.

### Problem

`.github/workflows/e2e-report.yml`'s assert job checks that the merged report
has three hosts and that the planted finding `table#target` reached the
comment. That finding can come from the Linux or the macOS bundle alone, and
`e2e-action.yml` injects a fault on Windows on purpose. So a release binary
that fails every capture on Windows still passes both self-tests, and npm and
PyPI publish it (B5 made them wait for exactly these gates).

### Success criteria (proposed)

- The assert job fails unless the Windows host contributed a successful
  capture of `03-overflow` (from its bundle's `summary.json`).
- A dispatched run with a binary that cannot capture on Windows is red.

---

## ~~B9: Windows Defender can make the Firefox install's last rename fail~~

**Status:** done (2026-12-02), OpenSpec change [`harden-install`](../openspec/changes/archive/2026-12-22-harden-install/tasks.md) (tasks 1.1 and 1.2): `finalize` retries the rename while a file is held. Its Windows tests passed on `windows-latest`, named in CI 46888053326 (`TestFinalizeWaitsForAHeldFile`, whose own guard shows the plain rename fails, and `TestFinalizeGivesUpOnAFileStillHeld`). Shipped in `v0.3.0-rc.1` (tagged 2026-12-02, release run 46965047819). It was to be checked during `fix-windows-firefox-install` task 6.2, but that task was replaced by CI checks on a hosted runner with no real-time scanning (run 45874593211, 2026-11-26), and nothing recorded it being checked.

### Problem

`internal/install/install.go` moves the freshly extracted `core\` folder into
the cache with one `os.Rename`. On real Windows machines an antivirus scan of
the new files commonly holds them open for a moment, and the rename then fails
with "Access is denied". The hosted runners did not hit it. Cleanup is right
(the temp directory and the download are removed); the user just gets a failed
install and has to run the command again.

### Success criteria (proposed)

- The rename retries for a short, bounded time on `ERROR_ACCESS_DENIED` and
  `ERROR_SHARING_VIOLATION`, and then fails with the original error.
- A unit test simulates a rename that fails twice and then succeeds.

---

## ~~B10: The install's free-space check is skipped on a first install~~

**Status:** done (2026-11-30), OpenSpec change [`harden-install`](../openspec/changes/archive/2026-12-22-harden-install/tasks.md) (tasks 2.1 and 2.2); shipped in `v0.3.0-rc.1` (tagged 2026-12-02, release run 46965047819).

### Problem

`install.Firefox` checks free space with `freeDisk(cache)` before the cache
directory exists. On a first install, `statfs` (or `GetDiskFreeSpaceExW`)
fails on the missing path, the error is ignored, and the "needs about N times
the download" check never runs: on a nearly full disk the install fails
part-way through unpacking instead of up front. The test replaces `freeDisk`,
so it does not see this.

### Success criteria (proposed)

- The check measures the nearest existing parent of the cache directory.
- A test with a cache path whose parents do not exist yet still gets a
  free-space reading.

---

## ~~B11: A kill between unpacking and the marker leaves an install nothing can see or remove~~

**Status:** done (2026-11-30), OpenSpec change [`harden-install`](../openspec/changes/archive/2026-12-22-harden-install/tasks.md) (tasks 3.1 to 3.4); shipped in `v0.3.0-rc.1` (tagged 2026-12-02, release run 46965047819).

### Problem

The install writes `omnisnap-source.json` last, so discovery never lists a
half install (right). But if the process is killed after the browser is moved
into `firefox/<version>/` and before the marker is written:

- `omnisnap install firefox` says "already installed";
- discovery never lists it, because it has no marker;
- `omnisnap uninstall firefox` says no Firefox is installed and removes
  nothing.

Leftover `install-*` temp directories also survive `uninstall`, which removes
only `firefox/` and `downloads/`. The window is short.

### Success criteria (proposed)

- "Already installed" requires the marker; a version directory without one is
  removed and installed again.
- `uninstall` also removes `install-*` leftovers.

---

## ~~B12: A class value with a non-breaking space becomes two classes in the selector~~

**Status:** done (2026-12-02), OpenSpec change [`fix-selector-and-triage-noise`](../openspec/changes/archive/2026-12-22-fix-selector-and-triage-noise/tasks.md) group 1; shipped in `v0.3.0-rc.1` (tagged 2026-12-02, release run 46965047819).

### Problem

HTML splits `class` on ASCII whitespace only, so `class="btn primary"`
is one class. `extract.js`'s `norm()` (JavaScript `\s`) and
`internal/selector`'s `strings.Fields` both split on Unicode spaces too, so
the selector says `.btn.primary`, which matches nothing.

### Success criteria (proposed)

- Both sides split classes on ASCII whitespace only (an `extract.js` change:
  ask first), and the selector escapes the non-breaking space.
- A selector test and a conformance case with such a class.

---

## ~~B13: With many engines, the design-intent check floods a planted page with Report causes~~

**Status:** done (2026-12-02), OpenSpec change [`fix-selector-and-triage-noise`](../openspec/changes/archive/2026-12-22-fix-selector-and-triage-noise/tasks.md) group 2; shipped in `v0.3.0-rc.1` (tagged 2026-12-02, release run 46965047819). The open questions below are answered by the change's design Decision 3.

### Problem

The design-intent check (`SPEC-layout-diff.md`, step 6) uses the captures of
a third engine family. On the owner's machine (2026-11-25), an eight-engine
job on the planted suite (Brave, Chrome, Chromium, Edge, Firefox, Firefox ESR,
WebKitGTK, WPE; `--max-browsers 3`) gave every engine **24 `intent-size`
Report causes** on `28-table-layout`, whose Report budget is 3. The same page
in the three-engine run (Chrome, Firefox, WebKitGTK) has one `columns` cause.
The captures themselves are the same geometry within 0.5 px in both runs, so
the extra causes come from the check seeing more third-family captures, not
from the pages or the grouping.

Both the CLI and the Action capture every discovered engine by default, so a
developer with many browsers installed gets this on a table layout. On the
hosted runners the default stays at three working engines (Chromium and Edge
fail to launch on Ubuntu, backlog B1), which is why CI does not show it.

Evidence: change `cap-live-browsers`, task 3.7's first run.

### Success criteria (proposed)

- An eight-engine run of the planted suite keeps every planted page within
  its Report budget, with recall unchanged (24/24).
- The three-engine planted gates and golden parity are unchanged.

### Open questions

- Should the intent check use one capture per third family (the first, or a
  consensus) instead of all of them? **Answered (design Decision 3):** one per
  family, the engine whose capture matches the baseline's best, ties broken by
  the lower id; not the first, which could let a broken capture speak for the
  family, and not a family consensus, which has no answer for a tie of two.
- Should several engines of the same family count once in the consensus?
  **Answered:** yes. Consensus uses the same picked thirds as design intent.

## ~~B14: A UNC path on PATH is read from the current drive on Windows~~

**Status:** done (2026-11-30), OpenSpec change [`harden-install`](../openspec/changes/archive/2026-12-22-harden-install/tasks.md) (tasks 4.1 to 4.3): discovery reads a UNC path from its share, within a time budget (the owner chose support, open question below). Its real-share test, `TestFindReadsUNCPaths`, passed on `windows-latest` in CI 46888053326. Shipped in `v0.3.0-rc.1` (tagged 2026-12-02, release run 46965047819).

### Problem

Discovery's Windows paths go through `driveFS` (`internal/discovery/drivefs_windows.go`).
`isAbsWindows` accepts a `\\server\share\...` entry on `PATH`. `rel()` then
cleans it to `server/share/...`, and `driveFS.local` puts a `\` in front with
no drive. So the result is `\server\share\...` on the current drive, and a
browser on a network share listed in `PATH` is never found.

### Success criteria (proposed)

- A `PATH` entry `\\server\share\bin` holding `chrome.exe` is discovered, or
  is skipped on purpose, with a unit case in `drivefs_windows_test.go` either
  way.

### Open questions

- Should discovery look at network shares at all? Reading `PATH` entries on an
  unreachable share can block for the SMB timeout.
  **Answered (owner, 2026-11-30): yes, support them.** Discovery reads a UNC
  path from its share, with a time budget on share lookups so a dead share
  cannot block it (OpenSpec change `harden-install`, task 4.1 and design
  decision 4).

## ~~B15: Lab labels key shadow-tree causes by their host's selector~~

**Status:** done. Criterion 2 shipped in `v0.3.0-rc.2` (tagged 2026-12-04, release run 47338885980), OpenSpec change [`dedupe-shadow-tree-output`](../openspec/changes/archive/2026-12-22-dedupe-shadow-tree-output/tasks.md). Before: in progress. Success criterion 1 (lab labels key shadow-tree causes by node identity) is done in OpenSpec change [`fix-lab-labels`](../openspec/changes/archive/2026-12-22-fix-lab-labels/tasks.md) (group 2) and shipped in `v0.3.0-rc.1` (tagged 2026-12-02, release run 46965047819). Criterion 2, deduplicating the shipped output inside one shadow tree, is in progress in OpenSpec change [`dedupe-shadow-tree-output`](../openspec/changes/archive/2026-12-22-dedupe-shadow-tree-output/tasks.md), for `v0.3.0-rc.2` (owner, 2026-12-02: kept in B15, not split; two causes inside one component stay two rows in the PR comment). Found in the release review before `v0.2.0-rc.1`.

### Problem

Since the release review, every element inside an open shadow root is named
by its outermost shadow host (`sr`, `SPEC-layout-diff.md`, "Selectors").
`internal/groundtruth`'s `CauseKey` is kinds plus selector, and
`PositiveCauses` drops a mutated cause whose key is in the clean diff's
`CleanKeys` (`label.go`). So inside one component, a mutation's cause is
dropped as already clean whenever the clean diff had any cause of the same
kinds anywhere in that component. The planted suite has no shadow DOM, so no
gate shows it. Cosmetic effects in the shipped output: layoutdiff symptoms,
the "Dynamic:" warning's selectors and triage instances can repeat the host's
string, and the PR comment merges two Report causes with one title inside one
component into one row.

### Success criteria (proposed)

- Lab labels key causes by node identity where the capture has one, and a
  planted shadow-DOM page keeps its positives.
- Instances and the warning's selector list are deduplicated.

## ~~B16: The Windows install test is flaky: another Firefox's registry keys, and an uninstall right after the browser closes~~

**Status:** done (2026-11-27), fixed in `v0.2.0-rc.2` under OpenSpec change [`release-v0-3-0`](../openspec/changes/archive/2026-12-22-release-v0-3-0/tasks.md): found on rc.1 (task 3.4), fixed and green on PR #23 and on the rc.2 tag (tasks 3.6 and 3.4).

### Problem

`TestInstallESRFromMozilla` (`internal/install/network_test.go`) snapshots
the Mozilla and Uninstall registry keys before and after the install and
fails on any difference. The Windows runner image ships its own Firefox in
`C:\Program Files\Mozilla Firefox`, and on that run its `HKCU\Software\Mozilla\Firefox\Launcher`
and `PreXULSkeletonUISettings` keys appeared during the 22 s between the
snapshots: the keys `firefox.exe` writes when it starts, named after the
runner's executable, not Omnisnap's cache. The install only downloads,
verifies and unpacks (tar or 7-Zip) and starts nothing. The likely trigger is
the image Firefox's scheduled background-update task (`firefox.exe
--backgroundtask backgroundupdate`), whose install hash, `308046B0AF4A39CB`,
is in the runner's `TaskBarIDs` key; not confirmed on the runner. The run before
(45874593211, same image `20261123.321.1`, same ESR 153.8.0esr, same code)
passed the check.

### Success criteria

- The check fails on a change under HKLM or the Uninstall keys, or on a Mozilla key
  or value that names the test's cache directory; other changes are logged as
  another Firefox's.
- A unit test of the comparison covers the rc.1 diff (passes) and a key
  naming the cache (fails): `TestRegistryChanges`, on every OS; with the
  full rc.1 snapshots from the log it blames 0 lines and ignores 9.

### Second failure: the uninstall straight after the browser closes

The re-run (attempt 2, same run) passed the registry check and then failed at
`Uninstall`: `unlinkat …\firefox\153.8.0esr\firefox\firefox.exe: Access is
denied`. `Handle.Close` closes the Job Object, which kills the tree, but it waits
only for the main process. The killed content processes can still hold
`firefox.exe` mapped for a moment, and `install.Uninstall` calls
`os.RemoveAll` once, with no retry. The profile removal in
`internal/process/profile.go` already retries for 1 s for the same reason.
`omnisnap uninstall firefox` is a separate command, run after the job's
process has exited, so the race needs the test's same-process close and then
uninstall.

- `Uninstall` retries its removals for about a second, as the profile
  removal does: `TestUninstallWaitsForAHeldFile` and
  `TestUninstallGivesUpOnAFileStillHeld` (Windows; a file Go holds open
  cannot be deleted there).

### Third flake, found on the fix's own pull request

PR #23's first CI run (46011265973) failed `TestTerminatingOmnisnapKillsEveryBrowser`
(driver conformance, windows-latest) on its last check: an `msedge.exe` whose
parent id was one of the killed tree's, after every process of that tree had
exited. That check matched parent ids without the creation-time guard the
tree walk has. The re-run passed. The check now counts a process only if it
was created before the tree had exited, and it logs any later one with its
start time as a reused id (`internal/process/terminate_windows_test.go`).

## ~~B17: A browser that paints nothing is compared as if it had captured the page~~

**Status:** done (2026-11-28), OpenSpec change [`release-v0-3-0`](../openspec/changes/archive/2026-12-22-release-v0-3-0/tasks.md): the painted check in `v0.2.0-rc.3` (task 3.7), the retake through element screenshots in `v0.2.0-rc.4` (task 3.8).

### Problem

`v0.2.0-rc.2`'s release re-run (run 46015577224, attempt 2) landed its macOS
jobs on runner image 20261117.0516.1 instead of 20261123.0526.1. There
Safari 27.2 laid every page out (79 to 564 nodes, with boxes) but its
screenshots held no text and no images, only box shadows and scrollbars.
Omnisnap marked the captures `ok` and compared them: omnisnap.org's demo
showed black Safari panes with false "Drawn differently" causes, and the
Action self-test passed with the same blank capture of a planted page.

### Fix

The painted check (`internal/capture/painted.go`, run by `Evidence` right
after the screenshot). A visible text box (own text, not hidden, at least
4×4 px, wholly inside the screenshot) has ink when its pixels span more than
24 levels in some channel. A capture with at least 10 such boxes, fewer than
10% of them inked, fails with "the browser painted none of the page's text":
it lists as `capture failed`, makes no causes and counts toward exit 3. The
rule and its numbers are the owner's (ZANZIBAR-56). `e2e-action.yml` and
`e2e-report.yml` fail when a bundle holds such a capture.

Measured on the rc.1 and rc.2 bundles: good captures have ink in 77–100% of
their visible text boxes (the wiki's collapsed sidebar is the low end); the
five blank Safari captures in 0%. All 31 good captures pass the Go check and
all 5 blank ones fail.

### Cause and the retake (rc.4)

The owner first chose re-running over investigating (ZANZIBAR-61). Then
rc.3's release run 46070636019 found Safari blank in all three attempts, on
both images, including 20261123.0526.1, which had painted the day before.
So the owner reversed the call and asked for a workaround (ZANZIBAR-64).

A public project hit the same symptom on the same runners
(CharlExMachina/liquid-glass-electron PR #13) and got Safari painting by
turning off GPU drawing with `defaults`. The diagnosis run 46165615017
(branch `diagnose-safari-paint`) had 6 jobs, 1 on 20261117.0516.1 and 5 on
20261123.0526.1, all with Safari 27.2 (21625.2.8.18.4). The plain capture
was blank (0 of 60) in every job, and so was a screen capture of the real
display: Safari's window really holds no text.

Two changes painted 60 of 60 in every job:
- `WebKitDebugAcceleratedDrawingEnabled = NO`, in Safari's domain or the
  global one, written before Safari starts.
- An element screenshot of `<html>`, with no setting changed. The web
  process paints it, not the window. It differs from the first fix by up to
  12 levels on 2.7% of the pixels.

Nothing else helped: waiting, focus, activation, reload, resize, a window
smaller or larger than the screen, killing WebKit's GPU process, a
relaunch, other browsers, restarting coreaudiod, and the GPU-process,
display-list, compositing and canvas keys. The system WebKit in a plain
WKWebView painted. The fault is in Safari's accelerated (IOSurface) layer
drawing on the VM's paravirtual GPU.

The owner chose the element screenshot (ZANZIBAR-67), because it changes
nothing on the user's Mac. When the painted check fails and the session
has element screenshots (the Classic driver: Safari, WebKitGTK), `Evidence`
takes the screenshot again through element screenshots of `<html>`,
stitched like the window ones, and checks it again. A painted retake is
kept, with `shotNote` "the window screenshot held none of the page's text:
taken with element screenshots of `<html>`", which the report lists among
its notes. An unpainted retake fails the capture as before.

Not addressed:
- canvas and WebGL stay blank in a retake on a machine with the fault (the
  diagnosis's `mini` page);
- why the VM's GPU path fails, which is Apple's and GitHub's to fix.

## ~~B18: The report viewer prints "null" in each screenshot pane~~

**Status:** done (2026-11-28). Fixed in `v0.2.0-rc.3` (ZANZIBAR-57); the omnisnap.org demo, deployed by rc.4's release run, renders with no `null`.

`internal/viewer/app.js` handed `renderDynamicOverlay(...)` and
`renderBox(...)` to the native `Element.append`, which turns a `null` (no
dynamic regions, or a cause without a box on that side) into the text
"null", drawn in each pane's top-left corner. The summary did the same when
no engine was skipped. Present since the M0 viewer (80d4c03); seen on
omnisnap.org's demo. Both now go through the `h` helper, which skips nulls;
`TestRenderInChrome` and `TestCauseClickScrollsPanes` fail on the old code.

## ~~B19: A WebKitGTK lane that cannot be sized is still compared with the other engines~~

**Status:** won't do (owner, 2026-11-29): a lane that cannot be sized keeps being compared, with its viewport note; recorded in OpenSpec change [`align-specs-with-code`](../openspec/changes/archive/2026-12-22-align-specs-with-code/tasks.md) task 8.2. (Before: proposed, on hold, not approved 2026-11-18, option C in code; moved here on 2026-11-28 from the delta spec `specs/SPEC-capture-webkit-viewport.md`, now deleted, and merged with B7's row "WebKitGTK as a 'same-engine only' engine, or a CLI change".)

### Problem

`SPEC-capture.md` §1 "Normalize" and its success criterion 2 ask that every
engine report exactly 1280×800 CSS px, and `SPEC-drivers.md` says the same
("viewport is exactly 1280×800 … (WebKit via the correction loop)"). A
WebKitGTK lane without a private display cannot be resized, so its captures
come out at another viewport and are still compared with the other engines'
as if they were the same width. The item is to stop that, and to decide what
to do about a driver that cannot be resized.

### Evidence (2026-11-18)

Measured on the machine the delta was written on, WebKitGTK MiniBrowser
2.54.2 "with its private headless Weston" (the delta's words; weston was not
installed there, see below):

- `POST /session/{id}/window/rect` is accepted and ignored. A session reports
  `innerWidth×innerHeight` of **671×680** (outer 1024×768), and the
  measure-and-correct loop in `classic.SetViewport` cannot converge.
- MiniBrowser has no window-size option at launch: `--help` lists
  `-g, --geometry=GEOMETRY` as *"Unused. Kept for backwards-compatibility
  only"* and has no `--window-size`.
- Passing `--window-size=1280,800` (or `--width=1280 --height=800`) prevents
  the browser from starting, so `POST /session` times out. Passing
  `--geometry=1280x800` is accepted and has no effect.
- `POST /window/rect` resizes the window's outer geometry (it reports
  1200x700) but the web view stays at 671x680. `POST /window/maximize` does
  move it: 1366x696 on that 1366x768 desktop. So the window manager's
  maximize is honoured while a client-side resize is not, and the desktop is
  too short for a 1280x800 viewport anyway (768 minus window chrome).
- A private display was not available on that machine: weston was not
  installed, Xvfb was not installed, and sudo needed a password. The headless
  display that `SPEC-process.md` assumes for WebKitGTK was absent, and the
  lane ran visible on the session's desktop.
- The CLI therefore wrote `meta.vw = 671` for WebKitGTK while Chromium and
  Firefox captured at 1280, and the cross-engine diff compared the two
  layouts as if they were the same width.
- The compositor route could not be tested there: with no weston and no Xvfb,
  `StartWebKit` falls back to the session desktop, so a private 1280x800
  output never existed and `--full-screen` was never passed. The driver-side
  result is the one above: rect is cosmetic, maximize is honoured. A machine
  with weston was named as the next place to measure.

Option B from the review ("pass a window-size argument at launch") is
therefore not possible on this build. Option C (drop WebKitGTK from the
gate) is what the code did.

### Current behavior (checked against the code, 2026-11-28)

Superseded: the delta said that the WebKit subtests of `TestConformance` and
`TestViewportAcrossEngines` are gated behind `OMNISNAP_WEBKIT_CONFORMANCE=1` /
`OMNISNAP_WEBKIT_VIEWPORT=1`. The code today:

- With weston on `PATH`, WebKitGTK runs on a private Weston headless display
  (`internal/process/webkit.go`, a 1920×1200 output), and the correction loop
  reaches 1280×800 (Task 24: Chrome, Firefox and WebKitGTK report `vw=1280`,
  `vh=800` on the planted suite; "WebKit needs the private display"). Both
  tests then take WebKitGTK:
  `internal/drivers/conformance_webkit_linux_test.go:24-25` and
  `internal/capture/viewport_browsers_test.go:93` run it whenever weston is
  on `PATH`, and skip it only with `OMNISNAP_WEBKIT_CONFORMANCE=0` or
  `OMNISNAP_WEBKIT_VIEWPORT=0`. CI installs weston and runs WebKitGTK
  conformance on Linux (`ci.yml`, "Conformance"); the Action installs Weston
  with WebKitGTK (B1).
- Without weston, the lane runs visible on the desktop and the viewport
  cannot be set (`SPEC-process.md`). The capture keeps the size it got in
  `meta.vw`/`meta.vh` and adds the note "viewport could only be sized to
  WxH" to `shotNote` (`internal/capture/evidence.go:56-60`), and layout-diff
  warns "layout viewport differs" when the layout widths differ
  (`internal/layoutdiff/warnings.go`). The engine is still compared for
  cross-engine causes: nothing skips it.

So the problem now remains only on a machine without weston.

### Proposed behavior (from the delta, not approved)

1. **The capture records the mismatch and refuses the comparison.** When
   `SetViewport` returns a viewport other than the requested one, the capture
   carries `meta.viewportMismatch: true` plus a warning, and the engine is
   skipped for cross-engine causes in that job: the summary lists it as
   skipped with the reason ("viewport 671×680, requested 1280×800"). No two
   engines are compared at different widths without that note.
2. **WebKitGTK is outside the 1280×800 guarantee** until a mechanism exists.
   The two env gates stay and cite this item (superseded since: they now run
   by default when weston is installed, above). Mutation capture and
   same-engine diffs are unaffected: they compare one engine with itself, at
   whatever size it renders.
3. Until a machine with weston is measured, option C (WebKitGTK outside the
   viewport guarantee, tests gated) is the state of the code. (Resolved since:
   with weston the viewport is 1280×800, Task 24 and CI's conformance job.)

### Success criteria (proposed)

1. A WebKitGTK capture at 671×680 through the CLI produces
   `meta.viewportMismatch: true`, a capture warning naming both sizes, and an
   engine entry in `summary.json` marked skipped with that reason.
2. A Chromium-only or Chromium+Firefox job is unchanged: no new warnings, no
   skipped engines, `GoldenGeometry` parity as today.
3. `go test -tags browsers ./internal/capture/` and `./internal/drivers/` stay
   green with WebKitGTK installed; the gated runs reproduce the defect above
   with the env var set. (Superseded since: the env vars now only turn the
   runs off, `=0`; with weston on `PATH` the viewport is 1280x800, so the
   defect reproduces only on a machine without weston.)
4. `go test -tags e2e ./test/e2e/` still passes (WebKit is not used there).

### Boundaries

- **Always:** report the viewport actually obtained in `meta.vw`/`meta.vh`.
- **Ask first:** changing the default viewport, the correction loop's
  attempts, or Weston's launch arguments (they change what is measured).
- **Never:** compare two engines at different viewport widths without a
  warning and a skipped-engine note.

### Not in this item

- Making `/window/rect` work (it is the driver's or the compositor's bug; it
  cannot be patched in WebKitGTK from here).
- Safari on macOS, which already honors `SetWindowRect`.
- Replacing the gated tests with a screenshot-based width check.

### Open questions

- Should a viewport mismatch fail the *engine's* captures instead of skipping
  it? Report-only is the plan's rule, so the delta proposed warning + skip;
  confirm.
- Accept WebKitGTK as a "same-engine only" engine for v1, or make the CLI
  report it as skipped on every cross-engine job (the delta's rule, still not
  approved)? This is B7's row: either answer changes the CLI and the summary,
  so it lands in `0.3.0` or is recorded as "additive, later".

## ~~B20: A mutant with no positive cause is exported with the uniform label~~

**Status:** done (2026-11-30), OpenSpec change [`fix-lab-labels`](../openspec/changes/archive/2026-12-22-fix-lab-labels/tasks.md) (group 3); shipped in `v0.3.0-rc.1` (tagged 2026-12-02, release run 46965047819). Found while merging `SPEC-ground-truth-mutant-policy.md` into `SPEC-ground-truth.md`. Retraining on the corrected labels is B31.

`SPEC-ground-truth.md` § 2 says a mutant that moves nothing gives the dataset
no rows and is counted (`mutants` minus `effective`). The exporter does that
only when the mutant's `labels.json` has a `causes` key:
`RowsFromBundleWithStats` (`internal/groundtruth/dataset.go`) checks
`lab.Causes != nil`. `WriteLabels` (`internal/groundtruth/labels.go`) builds
`Causes` with `append` on a nil slice and the field is `omitempty`, so a
mutant with no positive cause (every ineffective mutant, and an effective one
whose diff marks nothing) writes no `causes` key. The exporter then treats it
like a bundle the lab could not diff: the mutant is not counted, and every
cause in its `findings.json` is exported with the uniform `--label` (1 with
`--group mut --label 1`), so its causes become false positives.
`TestDatasetIneffectiveMutant` passes because it writes `"causes": []` by
hand, which the real writer never produces.

### Approaches

1. Write `causes: []` whenever the lab diffed the mutant (initialize the slice,
   or drop `omitempty`), and keep "no key" for "not diffed".
2. Have the exporter read `effective: false` as "no rows, counted" whatever
   `causes` holds.

### Success criteria (proposed)

1. A test that writes `labels.json` through `WriteLabels` for an ineffective
   mutant and exports it gets no rows, `mutants` 1 and `effective` 0.
2. A bundle with no `causes` key because it was never diffed keeps today's
   behaviour.
3. Existing mutant bundles are re-labeled or re-exported, and the dataset
   counts are compared before and after.

---

## ~~B21: `--neutral` only changes the label, not the launch~~

**Status:** done (2026-12-02), OpenSpec change [`implement-neutral-profile`](../openspec/changes/archive/2026-12-22-implement-neutral-profile/tasks.md); shipped in `v0.3.0-rc.1` (tagged 2026-12-02, release run 46965047819) (a **BREAKING** line in its notes). The `warm` label moved to `align-specs-with-code`. Raised by the documentation audit, 2026-11-29 (History ZANZIBAR-93).

Criterion 2's `warm` half shipped in `align-specs-with-code` (task 3.4, 2026-11-29): an engine that ran from a copied template records `warm`, with its components, also under `--neutral`; the others record `neutral` under `--neutral`, else `fresh`. The neutral launch (criteria 1 and 3) is still open.

### Problem

`SPEC-branded.md` ("`--neutral`"), `README.md:173` and `:239`, and
`omnisnap --help` promise a fresh profile with Brave's Shields and Edge's
tracking prevention turned off. The only code that reads the job's
`neutral` field is `writeBundle` (`internal/cli/bundle.go:39-40`), which
sets each engine's `profile` in `host.json` to `neutral`. The launch ignores
it: `startBlink` (`internal/cli/env.go:89-96`) still copies a fresh warmed
template for a branded browser when one exists, and nothing changes a Brave
or Edge pref or switch. `internal/branded/neutral.go`, which the spec lists,
does not exist. So a warmed Brave is labelled `neutral`.

The other side of the same label: `host.json` says `fresh` for every engine
without `--neutral`, even when a warmed template was used. `ProfileWarm`
(`internal/schema/host.go:19`) is never set.

### Success criteria (proposed)

1. With `--neutral`, branded browsers start from a fresh profile, never a
   warmed template, with Brave's Shields and Edge's tracking prevention off
   (switches or prefs, as `SPEC-branded.md` says).
2. `host.json` records the profile each engine actually ran with: `warm`
   when a template was copied, `neutral` under `--neutral`, `fresh`
   otherwise.
3. A browsers-tagged test on the branded test page (`testdata/branded/`)
   shows the blocked hosts load under `--neutral` and stay blocked when warm.
4. The owner decides whether this ships in a `0.2.x` patch (the documented
   meaning, implemented) or in `0.3.0` (the v0.2.0 docs say "label only").
   Answered: `0.3.0` (owner, 2026-11-29); with no `0.2.0` stable since the
   2026-11-30 replan, that is `v0.3.0-rc.1`.

---

## ~~B22: `--resume --retry-failed` does not retry failed captures of a reachable page~~

**Status:** done, OpenSpec change [`fix-audit-code-bugs`](../openspec/changes/archive/2026-12-22-fix-audit-code-bugs/tasks.md) (tasks 2.1 to 2.4); shipped in `v0.3.0-rc.1` (tagged 2026-12-02, release run 46965047819). Proposed 2026-11-29 (documentation audit, History ZANZIBAR-93).

### Problem

`SPEC-capture.md:33` and the wiki's Capture-Pipeline page say
`--retry-failed` takes failed captures again, and `capture.Plan.done`
(`internal/capture/lanes.go:215-228`) is written for that: under
`RetryFailed` an error file no longer counts as done. It is never reached for
a page that loaded. `ResumeState` (`internal/capture/resume.go`) marks a page
`Done` when every engine has a capture or an error file, and the page loop
(`internal/cli/run.go:195`) skips a page when
`st.Done && (!st.Unreachable || !o.retryFailed)`, which is true for any
reachable page with failed captures. So the flag only retries pages marked
unreachable, as its `--help` line says, and failed captures stay failed.

### Success criteria (proposed)

1. With `--resume --retry-failed`, a page whose bundle holds
   `<engine>-<run>.error.txt` is captured again for those engines. Its
   finished captures are kept.
2. Without `--retry-failed`, `--resume` still skips it.
3. A unit test with a fake session covers both cases, and the `--help` line,
   the README row and the spec say the same thing.

---

## ~~B23: After a stable release, a candidate's release run redeploys omnisnap.org~~

**Status:** done, OpenSpec change [`fix-audit-code-bugs`](../openspec/changes/archive/2026-12-22-fix-audit-code-bugs/tasks.md) (tasks 3.1 to 3.4); shipped in `v0.3.0-rc.1` (tagged 2026-12-02, release run 46965047819), whose release run logged "omnisnap.org follows v0.3.0-rc.1: no stable release is published yet" (that change's task 7.2). Proposed 2026-11-29 (documentation audit, History ZANZIBAR-93).

### Problem

`release.yml`'s `deploy` job calls `deploy.yml` for every tag it releases, with
no prerelease condition, and the site's install commands come from the tag
(`site/index.html` uses `{{version}}`, `{{npm_version}}` and
`{{pypi_version}}`). Once a stable such as `v0.3.0` is out, the next candidate, for example
`v0.3.1-rc.1`, would switch omnisnap.org to that candidate's install commands,
which plain `npm i omnisnap` and `pip install omnisnap` don't install. A
manual dispatch of `deploy.yml` with no tag does the same: it picks the newest
release with a `SHA256SUMS` asset, prereleases included (its comment says so
because every release so far was one).

### Success criteria (proposed)

1. A candidate's release run does not deploy the site once a stable release
   exists. Before any stable release it still does, as now.
2. `deploy.yml` dispatched without a tag deploys the newest stable release,
   or the newest candidate when there is no stable release.
3. `docs/internals/Release-Process.md`, `Website.md` and `SPEC-website.md` say
   so.

---

## ~~B24: `omnisnap <command> --help` fails with an unrelated error~~

**Status:** done, OpenSpec change [`fix-audit-code-bugs`](../openspec/changes/archive/2026-12-22-fix-audit-code-bugs/tasks.md) (tasks 4.1 to 4.4); shipped in `v0.3.0-rc.1` (tagged 2026-12-02, release run 46965047819). Proposed 2026-11-29 (documentation audit, History ZANZIBAR-93).

### Problem

Only the top-level `omnisnap --help` prints usage and exits 0. On the
`v0.2.0-rc.5` code, each subcommand answers `--help` with an error:

| Command | Output | Exit |
|---|---|---|
| `run --help` | `flag: help requested` | 1 |
| `merge --help` | `merge needs bundle directories and -o <merged-dir>` | 1 |
| `comment --help` | Go's default flag usage | 1 |
| `browsers --help` | `unexpected argument "--help"` | 1 |
| `install --help` | `install takes one browser: firefox` | 1 |
| `uninstall --help` | `uninstall takes one browser: firefox` | 1 |
| `warm --help` | `--help is not installed` (reads `--help` as a browser) | 2 |

The top-level usage also leaves out `comment --limit`.

### Success criteria (proposed)

1. `omnisnap <command> --help` and `-h` print that command's usage and exit 0,
   for every command.
2. A table test in `internal/cli` runs each command with `--help`.
3. The usage lists every flag, `comment --limit` included.

---

## ~~B25: The release tool does not check the Action's version defaults~~

**Status:** done, OpenSpec change [`fix-audit-code-bugs`](../openspec/changes/archive/2026-12-22-fix-audit-code-bugs/tasks.md) (tasks 5.1 to 5.3); shipped in `v0.3.0-rc.1` (tagged 2026-12-02, release run 46965047819), whose `tools/release --stage` checked the three pins (that change's task 7.2). Proposed 2026-11-29 (documentation audit, History ZANZIBAR-93).

### Problem

`docs/internals/Release-Process.md:16` says `tools/release --stage` refuses a
tag the package files were not bumped for, so that rc.6's mistake (rc.5's
versions in the packages and the Action default) fails the build.
`checkPackageVersions` (`tools/release/main.go:268`) reads only the six npm
`package.json` files and the two PyPI version files. The `version` default in
`action/action.yml`, the default in `.github/workflows/report.yml` and the
fork template's pin are not checked. Only the grep in the bump checklist
catches them.

### Success criteria (proposed)

1. `--stage` also fails when `action/action.yml`'s `version` default,
   `report.yml`'s `version` default or the fork template's
   `report-comment.yml@` pin is not the tag.
2. A test in `tools/release` covers a stale Action default.
3. `Release-Process.md` lists what the check covers.

---

## ~~B26: The npm and PyPI wrappers cannot set the browser cap or neutral mode~~

**Status:** done, OpenSpec change [`fix-audit-code-bugs`](../openspec/changes/archive/2026-12-22-fix-audit-code-bugs/tasks.md) (tasks 6.1 to 6.3); shipped in `v0.3.0-rc.1` (tagged 2026-12-02, release run 46965047819). Proposed 2026-11-29 (documentation audit, History ZANZIBAR-93).

### Problem

v0.2.0 adds `--max-browsers` (default 3), and the job file has `neutral`.
Neither `run()` in `packages/npm/omnisnap/index.js` nor `run()` in
`packages/pypi/omnisnap/_run.py` can pass them, so a test suite that calls
the wrapper always runs with three live browsers and a normal profile. npm's
`cwd` option exists but is not in its README.

### Success criteria (proposed)

1. Both wrappers accept `maxBrowsers` / `max_browsers` and `neutral`, pass
   them to the CLI, and document them, with `cwd`.
2. The wrapper tests assert the arguments each option produces.
3. A patch release may add these options (CONVENTIONS "Versioning": a patch
   may add optional inputs).

---

## ~~B27: The wrapper types say they are generated, and nothing generates them~~

**Status:** done, OpenSpec change [`fix-audit-code-bugs`](../openspec/changes/archive/2026-12-22-fix-audit-code-bugs/tasks.md) (tasks 6.4 and 6.5): hand-written types checked by a field-name test against `summary.schema.json`, no generator (owner's choice); shipped in `v0.3.0-rc.1` (tagged 2026-12-02, release run 46965047819). Proposed 2026-11-29 (documentation audit, History ZANZIBAR-93).

### Problem

`packages/npm/omnisnap/index.d.ts:1-2` and
`packages/pypi/omnisnap/types.py:1-3` say they are "generated from
schema/*.schema.json by packages/types/generate.*" with "a drift check in CI".
`packages/types/` has never existed (`git log --all -- packages/types` is
empty), no workflow runs a drift check, and `SPEC-wrappers.md` (lines 45, 63
and 73, and success criterion 3) describes both. The types are hand-written,
so a schema field added in a patch can be missing from them without anything
failing.

### Success criteria (proposed)

1. Either a generator under `packages/types/` writes both files from the
   schemas and CI fails when they drift, or the headers and `SPEC-wrappers.md`
   say the types are hand-written and a test compares their field names with
   `summary.schema.json`.
2. The owner picks which.

---

## ~~B28: A live run demotes a real image swap to Info~~

**Status:** done in OpenSpec change [`keep-image-swaps-in-report`](../openspec/changes/archive/2026-12-22-keep-image-swaps-in-report/tasks.md), shipped in `v0.3.0-rc.2` (tagged 2026-12-04, release run 47338885980) (owner, 2026-12-02: B28 to B37 before the stable). Proposed 2026-11-29 (found by `align-specs-with-code` task 4.6's live planted run; History ZANZIBAR-121).

### Problem

On a live `omnisnap run`, the four planted appearance bugs on media elements
(`appearance-image-swap`, `appearance-svg-fill`, `appearance-canvas`,
`appearance-filter`) each give one `appearance` cause at `#target`, in the
**Info** tier. The media-strut exception (`SPEC-triage.md` §3,
`lineHeightOnMedia` in `internal/triage/tier.go`) demotes a cause whose only
kind and consequence are `appearance`, on a media tag, when the `lh` probe
removes it. A pure appearance cause has no geometry difference, so the first
probe already shows none and the mechanism is `lh` even when the pixels
changed for another reason. HEAD (`4684d57`) does the same: the swap page
gives `img#target` Info with mechanism `lh`.

`TestPlantedAppearanceBugs` does not catch it: it calls `pipeline.Run`
without probes, so no mechanism is set and the cause stays in Report. The
planted gates count only the layout bugs (24/24), not the appearance pages.
The new `appearance-background-swap` (a `div`, not a media tag) is Report.

### Success criteria (proposed)

1. The `lh` mechanism is only given to a cause the line-height probe changes,
   so a cause with no geometry difference does not get it. Or the media-strut
   exception asks for a geometry kind next to `appearance`.
2. A live planted run reports the four swaps in the Report tier, and the
   crawl's media-strut causes stay Info (the 457-site numbers in §3).
3. The e2e appearance test runs with probes, as a live run does.

---

## ~~B29: An unreachable page is reported as `failed`, never `unreachable`~~

**Status:** done in OpenSpec change [`report-unreachable-pages`](../openspec/changes/archive/2026-12-22-report-unreachable-pages/tasks.md), shipped in `v0.3.0-rc.2` (tagged 2026-12-04, release run 47338885980) (owner, 2026-12-02: the code changes, not the schema). Proposed 2026-11-29 (History ZANZIBAR-122).

### Problem

When the baseline's run a hits a bot wall (fewer than 50 elements), a timeout
or a navigation error, the capture marks the page unreachable and writes
`<slug>/failed.json` (`internal/capture/policy.go`, `unreachable`). The bundle
never reads that file. `writeBundle` (`internal/cli/bundle.go`, the
`baseErr != nil` case) gives every result of the page status `failed` and the
warning "baseline capture missing: not captured". The progress `page_done`
event does the same (`pageStatus`, `internal/cli/run.go`). Nothing in the code
sets `schema.StatusUnreachable`.

The specs and schema promise `unreachable` for this case:
`summary.schema.json` ("unreachable: the baseline failed or a bot wall"),
`SPEC-bundle-schema.md` (`status` and `failed.json`), and `SPEC-capture.md`'s
failure policy. The v0.2.0-rc.5 release run's merged report (run
46197887129, `01-card-width.html` on all three hosts) shows `failed` with
"capture missing: not captured". The PR comment's "page could not be loaded
(unreachable, or a bot check)" line (`internal/cli/comment.go`) never shows on
a real run, and the reader loses the reason `failed.json` holds.

`--resume` does read `failed.json` (`capture.ResumeState`), so the resume
behaviour itself is right.

### Success criteria (proposed)

1. A page with `failed.json` gets status `unreachable` in every result and in
   its `page_done` event, with the `failed.json` reason as the warning.
2. A missing capture of a reachable page stays `failed`.
3. A fake-machine test covers a bot wall and a baseline timeout, and its
   `summary.json` validates against the schema.
4. The status is part of the `0.2.x` public surface, so the fix is either in
   `v0.2.0` or the schema's description is changed to match the code. The
   owner picks which.

---

## ~~B30: A Firefox content process sometimes keeps `oom_score_adj` 0 after the re-apply~~

**Status:** done in OpenSpec change [`reapply-oom-score`](../openspec/changes/archive/2026-12-22-reapply-oom-score/tasks.md): the fix shipped in `v0.3.0-rc.2` (tagged 2026-12-04, release run 47338885980), and its task 4.2 recorded 20 green CI runs in a row on PR #29 (2026-12-04; the cause was not reproduced) (owner, 2026-12-02). Local probes did not reproduce it: with Firefox 161 the Linux priority writer never logged and no process went below 1000. The change re-applies the score after each page loads and makes CI name the writer; it is done when 20 CI runs pass (its task 4.2). Proposed 2026-12-02.

### Problem

`TestOOMScoreOnRealBrowsers` (`internal/process/oom_browsers_test.go`, the
"Out-of-memory score (Linux)" step of `ci.yml`'s driver conformance job)
opens Chrome, Firefox and WebKitGTK, calls `ApplyOOMScore`, then reads
`oom_score_adj` on every process of every launched tree. On `e30ca3d`
(CI run 46799737348, `ubuntu-latest`) it failed once:

```
oom_browsers_test.go:125: Web Content (pid 8961, tree of firefox): oom_score_adj 0; want 1000
oom_browsers_test.go:130: chrome, firefox, webkitgtk open: 36 processes checked
```

The same step passed before and after with no change to `internal/process`
or the drivers: on `78c3616` and on `2adff95` (CI 46888053326). So it is
intermittent, and the rate is unknown.

A child inherits its parent's `oom_score_adj`, and Firefox's parent process
gets 1000 right after start (`afterStart`, `internal/process/launch_linux.go`).
A content process at 0 therefore means either:

- something lowered its score after the parent was set. Firefox may do this
  itself, as Chrome does for its renderers.
- or it was forked from a process that was never set.

`applyOOMScore` scans `/proc` once and writes only to processes that read
less than 1000 at that moment. A process that appears or is lowered after the
scan keeps its score until the next session opens, which is when the CLI
calls `ApplyOOMScore` again. SPEC-process.md's "Resources" bullet promises
1000 on "every descendant", re-applied at each session. If Firefox lowers its
content processes' scores during a page, then during a real run a Firefox
content process can sit at 0 while memory runs short. The kernel would then
pick it after the user's own processes, not before them.

### Success criteria (proposed)

1. The cause is known and recorded: Firefox writes the score itself, or a late
   fork, or something else. To find it, log `oom_score_adj` and the parent of
   each Firefox process over time on a Linux machine, or run the test 50 times
   on `ubuntu-latest` and record the failures.
2. If Firefox lowers the score during a page, Omnisnap re-applies the score
   where it matters, for example before each capture or on a timer while a
   browser is live. The other option is to have Firefox stop lowering it,
   through a pref. Either way, SPEC-process.md's bullet says what is promised.
3. The test reads the score in a way that cannot race a fork that is legitimately
   late. It still fails when a process stays below 1000 after the re-apply the
   product relies on.
4. The step passes 20 runs in a row on `ubuntu-latest`. Record the run IDs.

---

## ~~B31: Retrain the ranking model on the corrected lab labels~~

**Status:** done in OpenSpec change [`retrain-model-on-fixed-labels`](../openspec/changes/archive/2026-12-22-retrain-model-on-fixed-labels/tasks.md), shipped in `v0.3.0-rc.2` (tagged 2026-12-04, release run 47338885980) (owner, 2026-12-02: measure first; 2026-12-03, from the numbers below: "The new model is better, switch it", so `assets/model` carries the model trained 2026-12-03). The owner decided to retrain (`fix-lab-labels` task 3.2, design Open Question 2). Not in `v0.3.0-rc.1`.

### Problem

`fix-lab-labels` fixed two bugs in the lab's labels (B15's lab half, and
mutants with no `causes` key). The shipped model (`assets/model/gbdt.json`)
was trained on the old labels. On the training set (the 500 site directories
of `crawl/crawl-out/`, `dataset --group mut --label 1 --pair firefox`), the
fix changed the counts as follows:

| | before | after |
|---|---|---|
| `mutants` | 109 | 199 |
| `effective` | 109 | 164 |
| `pos` | 4693 | 232 |
| `neg` | 0 | 0 |

`skippedDiverged` was 68 both times. 73 mutants lost all their rows. Most of the
old positives were noise, and 232 positives is below SPEC-ground-truth's success
criterion 5, which asks for at least 300. The 68 effective mutants with no
positive cause were labelled with the old selector exclusion, so a fresh
`omnisnap-lab mutate` run with B15's fix may give some of them positives.

### Success criteria (proposed)

1. Fresh mutant bundles are labelled with the fixed exporter. Record the
   counts, including whether the positives reach 300.
2. A model trained on them with `tools/train.py` keeps planted recall ≥ 90%
   with 0 control reports. It is compared with the shipped model on the same
   held-out sites, cross-validated by site.
3. Shipping it is "ask first" (SPEC-ground-truth). The owner decides from the
   numbers whether the new model replaces `gbdt.json`, and in which release.
   `omnisnap version`'s model line then changes.

### Measured (2026-12-03, `retrain-model-on-fixed-labels` tasks 2.1 to 3.2)

Fresh Firefox mutants over a copy of the crawl's clean pages, findings from
the rc.2 code, the dataset built as `crawl/pipeline.py` builds it, the
candidate trained into a scratch directory (`~/omnisnap-data/retrain-b31`).
1,273 positives from 847 mutants (criterion 1: above 300), 4,643 natural
causes on 457 clean pages. Both models on the same rows, folds by site:

| | ROC AUC | caught at the rules' recall: natural causes reported | per clean page | at 90% recall: per clean page | planted at the rules' recall / at 90% |
|---|---|---|---|---|---|
| rules | | 922/4643 (19.9%) | 2.02 | | 24/24 |
| shipped model | 0.870 | 534/4643 (11.5%) | 1.17 | 4.11 | 15/24 / 22/24 |
| candidate | 0.966 | 130/4643 (2.8%) | 0.28 | 0.78 | 21/24 / 23/24 |

No control page leaks for either model. The candidate meets criterion 2 at
its 90% threshold (23/24) but not at the rules' recall (21/24). The model
only ranks (no `tier_tau`), so shipping it changes the order of causes
within a tier, not which are reported. Criterion 3: the owner replaced the
shipped model with the candidate on 2026-12-03, for `v0.3.0-rc.2`.

## ~~B32: `omnisnap merge` takes the tool and the job from its first input, so the result depends on input order~~

**Status:** done in OpenSpec change [`make-merge-order-independent`](../openspec/changes/archive/2026-12-22-make-merge-order-independent/tasks.md), shipped in `v0.3.0-rc.2` (tagged 2026-12-04, release run 47338885980) (owner, 2026-12-02: the union of the engines, the merge's own output, the newest tool). Proposed 2026-12-02.

### Problem

`Merge` (`internal/merge/merge.go:93-98`) builds the merged summary's
`schema`, `tool` and `job` from `bundles[0]`. The job comparison
(`canonicalJob`, `:231-232`) leaves out `engines` and `output`, because those
may differ between hosts, so the merged job's engine list and output are
simply the first input's. The tool version can differ too. Merging the same
bundles in a different order can therefore give a different `summary.json`,
while SPEC-merge and the wiki promised a deterministic result.
`TestMergeOrderIndependent` (`merge_test.go:97-114`) misses it: its fixture
gives every bundle the same job with no `engines` or `output`, and the same
`generated` time.

### Success criteria (proposed)

1. Merging the same bundles in any order gives a byte-identical
   `summary.json`, including when the inputs list different engines, outputs
   and tool versions. `TestMergeOrderIndependent` covers that case.
2. SPEC-merge says what the merged job's `engines` and the merged `tool` are
   (for example, the union of engines in a fixed order, and the tool of the
   newest input), and the wiki's Merge page says the same.

---

## ~~B33: `--rename-hosts` can give two hosts the same id~~

**Status:** done in OpenSpec change [`make-merge-order-independent`](../openspec/changes/archive/2026-12-22-make-merge-order-independent/tasks.md), shipped in `v0.3.0-rc.2` (tagged 2026-12-04, release run 47338885980) (owner, 2026-12-02). Proposed 2026-12-02.

### Problem

With `--rename-hosts`, `Merge` (`internal/merge/merge.go:85-86`) names a
repeated host `<id>-2`, `<id>-3` and so on, but never records the new id in
`used`. Inputs whose host ids are `a`, `a` and `a-2` therefore give two hosts
named `a-2`. Both copy their page directories to `<out>/a-2/…`, and `Apply`'s
fallback copy (`os.Create`, `:187-192`, `:206`) silently overwrites one with
the other. The merged report then points two hosts at the same files.

### Success criteria (proposed)

1. A renamed id is checked against every id already used, and gets the next
   free suffix. A test with `a`, `a`, `a-2` gives three distinct hosts.
2. `Apply` refuses to write a file that another copy in the same plan already
   wrote, instead of overwriting it.

---

## ~~B34: The `structural` consequence counts inline elements, which SPEC-triage excludes~~

**Status:** done in OpenSpec change [`align-triage-and-viewer-with-specs`](../openspec/changes/archive/2026-12-22-align-triage-and-viewer-with-specs/tasks.md), shipped in `v0.3.0-rc.2` (tagged 2026-12-04, release run 47338885980) (owner, 2026-12-02: B28 to B37 before the stable; decided by the owner, 2026-12-02, History ZANZIBAR-161: the code follows the spec).
- The code changes to match the spec: the element's own check skips `display: inline`.
- SPEC-triage gains the 10%-of-width-or-height note.
- It goes in one change after `v0.3.0`, with B35 and B37.

Found by `update-wiki-from-code` task 2.7.

### Problem

SPEC-triage.md's consequences list (`:37`) gives `structural` as
"≥ max(8 px, 10%), non-inline". In `internal/triage/consequences.go`, only the
children of a `children-moved` parent skip inline elements (`:170`). The
element's own check (`:164`) has no inline test, so an inline element that
moves or resizes by `max(8 px, 10%)` gets `structural`, a hard consequence
that can promote it to Report. The 10% is of the width for x and width
changes and of the height for y and height changes, which the spec does not
say.

### Success criteria (proposed)

1. The owner decides whether the code or the spec is right. Either the
   element's own check skips inline elements, or SPEC-triage drops
   "non-inline" for the element itself.
2. A test covers an inline element that moves by more than 8 px. The planted
   gates still pass, and the lab's recall is re-measured if the code changes.

---

## ~~B35: K8 (form control default size) matches controls that have an explicit size~~

**Status:** done in OpenSpec change [`align-triage-and-viewer-with-specs`](../openspec/changes/archive/2026-12-22-align-triage-and-viewer-with-specs/tasks.md), shipped in `v0.3.0-rc.2` (tagged 2026-12-04, release run 47338885980) (owner, 2026-12-02: B28 to B37 before the stable; decided by the owner, 2026-12-02, History ZANZIBAR-162: the spec follows the code).
- The spec changes, not the code: K8 becomes "native form control whose width or height differs (engine defaults for padding, border and size)".
- It goes in one change after `v0.3.0`, with B34 and B37.

Found by `update-wiki-from-code` task 2.7.

### Problem

SPEC-triage.md's KB table (`:31`) defines K8 as "native control, no explicit
size". The rule (`form-control-size`, `internal/triage/kbrules.go:125-133`)
matches any `input`, `select`, `textarea` or `button` whose width or height
differs (`formControls`, `kb.go:23`). It does not check whether the page set
the control's size. A control with an explicit `width` and `height` that still
renders differently is then explained away as an engine default, and its fix
("explicit control size and `box-sizing`") is one the page already applied.

### Success criteria (proposed)

1. The owner decides whether the code or the spec is right. If the code: the
   capture records whether a control's size is explicit, and K8 skips the
   ones that are.
2. A test covers a control with an explicit size that differs between engines.

---

## ~~B36: The viewer's `j`/`k`/Home/End keys act while the host selector or a pane has focus~~

**Status:** done in OpenSpec change [`align-triage-and-viewer-with-specs`](../openspec/changes/archive/2026-12-22-align-triage-and-viewer-with-specs/tasks.md), shipped in `v0.3.0-rc.2` (tagged 2026-12-04, release run 47338885980) (owner, 2026-12-02: B28 to B37 before the stable; proposed 2026-12-02).

### Problem

The viewer's `keydown` handler (`internal/viewer/app.js:425-438`) ignores the
keys only when the focus is in an `INPUT`, a `TEXTAREA` or editable content.
With the host `<select>` focused, `j`, `k`, Home and End jump between results,
and `preventDefault` stops the select's own Home and End. Home and End in a
focused screenshot pane (`tabindex=0`) jump to the first or last result
instead of scrolling the pane. The handler also ignores modifier keys, so
Ctrl+Home and Ctrl+End jump too.

### Success criteria (proposed)

1. The keys do nothing when a `SELECT` or a pane has focus, or when Ctrl, Meta
   or Alt is held.
2. `TestRenderInChrome` (`render_browsers_test.go`), or a new test beside it, covers a focused select.

---

## ~~B37: The viewer lacks what SPEC-viewer promises for boxes and evidence~~

**Status:** done in OpenSpec change [`align-triage-and-viewer-with-specs`](../openspec/changes/archive/2026-12-22-align-triage-and-viewer-with-specs/tasks.md), shipped in `v0.3.0-rc.2` (tagged 2026-12-04, release run 47338885980) (owner, 2026-12-02: B28 to B37 before the stable; decided by the owner, 2026-12-02, History ZANZIBAR-163: numbered boxes; the other-instance boxes, the verified fix and the noise floor leave the spec).
- The viewer numbers its boxes.
- SPEC-viewer drops boxes for other instances, the verified fix and the noise floor, since the summary carries none of them.
- It goes in one change after `v0.3.0`, with B34 and B35.

Found by `update-wiki-from-code` task 2.5.

### Problem

SPEC-viewer.md (`:15-16`) asks for boxes on both screenshots for every cause
**and its other instances, numbered**, and for evidence that includes the
mechanism's **verified fix** and **ink against the noise floor**. The viewer
(`internal/viewer/app.js`) draws one unnumbered box per side where the cause
has one (`renderBox`, `:186-207`; the cause's title is its tooltip), no boxes
for other instances, and evidence chips for mechanism, consensus, perception,
ink and intent (`renderEvidence`, `:155-163`). The summary's `Evidence`
(`internal/schema/summary.go:201-208`) carries no verified fix or noise floor,
so the viewer has nothing to draw for them.

### Success criteria (proposed)

1. The owner decides, item by item, whether the spec or the viewer changes:
   numbered boxes, boxes for other instances, the verified fix, the noise
   floor.
2. What stays in the spec is in the viewer, with a test, and what leaves the
   spec is gone from it and from the wiki's Viewer page.

---

## ~~B38: Cause titles show raw kind ids: "only in chrome", "hidden in firefox", "overflow y"~~

**Status:** done in OpenSpec change [`fix-pr-comment-wording`](../openspec/changes/archive/2026-12-22-fix-pr-comment-wording/tasks.md), shipped in `v0.3.0-rc.3` (tagged 2026-12-04, release run 47459298295) (owner, 2026-12-04: fix every problem of that comment before the stable). Found on a consumer's pull request comment (Corrosion-VST, run 47356638015, `v0.3.0-rc.1`), still in `v0.3.0-rc.2`.

### Problem

`titleOf` (`internal/triage/group.go`) has titles for most kinds, but not for
the kinds that end in an engine id (`only-in-<engine>`, `hidden-in-<engine>`,
`truncated-in-<engine>`) or for `overflow-x` and `overflow-y`. It falls back to
the id with spaces for dashes, so the report and the PR comment say "only in
chrome", "hidden in firefox" and "Width differs + overflow y".

### Success criteria (proposed)

1. Every kind the diff produces has a title in plain words, and the engine
   kinds name the browser as people write it ("Only in Chrome").
2. A test covers every kind and the fallback.

---

## ~~B39: The PR comment lists one element as several issues when browsers title it differently~~

**Status:** done in OpenSpec change [`fix-pr-comment-wording`](../openspec/changes/archive/2026-12-22-fix-pr-comment-wording/tasks.md), shipped in `v0.3.0-rc.3` (tagged 2026-12-04, release run 47459298295) (owner, 2026-12-04). Found on Corrosion-VST run 47356638015.

### Problem

`gatherPages` (`internal/cli/comment.go`) keys an issue by title and selector.
The same element gets another title in each browser when the kinds differ (a
sidebar that is shorter in Safari, "Height differs + overflow y", and also
wider in Firefox, "Width differs + overflow y", and wider without overflowing
in WebKitGTK, "Width differs"), so one element took three of a page's five
issue slots.

### Success criteria (proposed)

1. One element on one page is one issue, whatever title each browser's cause
   has; the issue's title joins their title parts.
2. Two causes of one result on one selector still stay two rows (B15).

---

## ~~B40: "Seen in" names the browsers an element is missing from~~

**Status:** done in OpenSpec change [`fix-pr-comment-wording`](../openspec/changes/archive/2026-12-22-fix-pr-comment-wording/tasks.md), shipped in `v0.3.0-rc.3` (tagged 2026-12-04, release run 47459298295) (owner, 2026-12-04). Found on Corrosion-VST run 47356638015.

### Problem

For an element only the baseline has ("only in chrome"), the comment says
"Seen in: Firefox on Linux": Firefox is where it is missing, so the line reads
as the opposite.

### Success criteria (proposed)

1. When the element is only in the baseline, the line says "Missing in".

---

## ~~B41: The comment's Not checked table shows a dead browser's raw output~~

**Status:** done in OpenSpec change [`fix-pr-comment-wording`](../openspec/changes/archive/2026-12-22-fix-pr-comment-wording/tasks.md), shipped in `v0.3.0-rc.3` (tagged 2026-12-04, release run 47459298295) (owner, 2026-12-04). Found on Corrosion-VST run 47356638015.

### Problem

A browser that dies on launch leaves its last lines of output in the skip
reason (`process: browser exited before DevTools was ready: …`), and the
comment prints all of it: a register dump for Chromium, crashpad noise after
Edge's SUID sandbox message. Chromium and Edge never start on GitHub's Ubuntu
runners (B1), so every Linux consumer's comment carries it.

### Success criteria (proposed)

1. The comment shows one line per skipped engine; a launch failure reads "the
   browser exited before it was ready", with a hint about
   `OMNISNAP_NO_SANDBOX=1` when the output names the sandbox.
2. `summary.json` and the report keep the whole reason.

---

## ~~B42: The overview names a page's browsers in a different order on each row~~

**Status:** done in OpenSpec change [`fix-pr-comment-wording`](../openspec/changes/archive/2026-12-22-fix-pr-comment-wording/tasks.md), shipped in `v0.3.0-rc.3` (tagged 2026-12-04, release run 47459298295) (owner, 2026-12-04). Found on Corrosion-VST run 47356638015.

### Problem

`pageResult` lists the browsers with issues in the order the ranked issues
first name them, so one row says "Firefox on macOS, Firefox on Linux, …" and
the next "Firefox on macOS, WebKitGTK on Linux, …".

### Success criteria (proposed)

1. Every row names its browsers in one order: host, then engine.

---

## ~~B43: "…and 7 issues more" and "about 0 px from the top"~~

**Status:** done in OpenSpec change [`fix-pr-comment-wording`](../openspec/changes/archive/2026-12-22-fix-pr-comment-wording/tasks.md), shipped in `v0.3.0-rc.3` (tagged 2026-12-04, release run 47459298295) (owner, 2026-12-04). Found on Corrosion-VST run 47356638015.

### Problem

The line after a page's fifth issue reads "…and 7 issues more on this page",
and an element at the very top reads "about 0 px from the top of the page".

### Success criteria (proposed)

1. "…and 7 more issues on this page"; "at the top of the page".

---

## ~~B44: The comment names local pages by slug and links them to 127.0.0.1~~

**Status:** done in OpenSpec change [`fix-pr-comment-wording`](../openspec/changes/archive/2026-12-22-fix-pr-comment-wording/tasks.md), shipped in `v0.3.0-rc.3` (tagged 2026-12-04, release run 47459298295) (owner, 2026-12-04). Found on Corrosion-VST run 47356638015.

### Problem

The Action usually captures a site it serves on `127.0.0.1`, so every page is
called by a slug like `127.0.0.1-8787-wiki-es` and linked to
`http://127.0.0.1:8787/wiki/es/`, a link nobody reading the pull request can
open.

### Success criteria (proposed)

1. A page on this machine (`127.0.0.1`, `localhost`, `::1`) is named by its
   path, with its URL in code and no link; two that would share a name keep
   their slugs.
2. The self-test that greps the Not checked table for the bot-wall page
   (`e2e-report.yml`) accepts the new name.

## B45: A release's benchmark run recaptures every set, even when the release changed nothing on the capture side

**Status:** implemented (2026-12-20, not released yet) in OpenSpec change [`reuse-benchmark-captures`](../openspec/changes/archive/2026-12-22-reuse-benchmark-captures/tasks.md) (capture builds, the reuse check, stamping, mutants scored from their captures, `--workers`); still planned: the publishing step and the page in [`publish-benchmarks-on-website`](../openspec/changes/publish-benchmarks-on-website/tasks.md), design decision 9 and tasks 5.1 and 6.1; the label carry-over in [`measure-real-site-precision`](../openspec/changes/measure-real-site-precision/tasks.md), design decision 8 and task 2.6. The owner's call (2026-12-19): reuse the captures when the release did not change how pages are captured. It changes History decision ZANZIBAR-280 (ZANZIBAR-284).

### Problem

The publishing process measures a release on a local tag before it is
published (`publish-benchmarks-on-website`, design decision 7). Every set is
run and scored with the release's own code, so every report names that release.
For the real-site sets this means capturing everything again:

- `benchmark-mutation-recall` runs its whole set twice, with one session per
  site. Run 2 of the first measurement took from 2026-12-17 19:22 to
  2026-12-19 04:04, about 33 hours including a reboot. Run 1 took about a day,
  and 55 of its sites needed a redo of about 6.5 hours.
- `measure-real-site-precision` labels a sample of Report causes, with a model first
  and the owner last. New captures can give new causes, which need new labels.

The fixes made between a measurement and the release are usually in the
comparison and the triage, not in the capture. Then the captures of the
development build and the release's would be the same, and the only part
that has to run again is the scoring. Pages also change over time, so a
recapture measures different content as well as different code.

A report today records only one build (`internal/bench/report.go`: `omnisnap`
version and commit), the one that scored it. A report built from older
captures would hide which build captured them.

### Success criteria (proposed)

1. A report records the build that captured its bundles (version, commit,
   modified tree) separately from the build that scored them. If the bundles
   do not record their capture build yet, they start to.
2. A check, not a judgement, decides whether captures can be reused: it fails
   when the diff between the capture commit and the release commit touches the
   capture side. That covers the capture pipeline, the probe and injected
   scripts, `mutate.js`, the drivers, the lab's session code and the engine
   versions. The list of paths lives next to the check, with a test.
3. When the check passes, the release's step 2 rescores the existing bundles
   with the tagged build, and no set is recaptured. When it fails, only the
   sets whose capture it affects are recaptured.
4. Labels carry over: a cause whose finding id is unchanged keeps its final
   label, and only new or changed causes go to the model and the owner's
   review. The blind agreement sample is not redone unless the labelling
   guide or the prompt changed.
5. The benchmarks page and the README rows say when a set's pages were
   captured with an earlier build than the one that scored them, and name
   both builds.
6. Design decision 7 and task 5.1 of `publish-benchmarks-on-website`, and the
   wiki page that describes the process, describe the reuse rule.
   ZANZIBAR-280 is superseded or amended by the owner.

## B46: The macOS install test sometimes fails while it builds its disk image

**Status:** a retry was added on 2026-12-23; not checked on macOS.

`internal/install` builds a small `.dmg` with `hdiutil create` as its test
fixture, and on a macOS runner that command failed now and then. The run's
message was not kept, so the reason is not known. The fixture now tries three
times. The installer's own `hdiutil attach` is unchanged: a failure there must
still be seen. If the test fails again, write the message here.

## B47: The same captures can give a cause a different id on each run

**Status:** implemented (2026-12-20, not released yet) in OpenSpec change [`make-findings-deterministic`](../openspec/changes/archive/2026-12-22-make-findings-deterministic/tasks.md); two recomputations of the first mutation run's 5,114 mutants now agree byte for byte. Found by `reuse-benchmark-captures` task 3.3. (B46 is kept for the macOS `hdiutil` flake in `internal/install/install_test.go`, not written yet.)

### Problem

`internal/layoutdiff/analyze.go` builds the "only in one engine" and "children
differ" causes by ranging over a Go map (`byParent`), and Go randomises map
order on every run. Triage names a group of similar causes after its head
instance; when instances tie on weight, visibility and height, the head is the
first one, so the group's id follows the map order.

Evidence (2026-12-19): scoring the mutants of the first mutation measurement's
run 2 again with the capture build's code, 4 mutants differed from their stored
`causes`, each in one id (altervista.org: `div#testimonial-carousel-slides-item-5`
instead of `-item-3`). Scoring altervista.org three times with one binary gave
the stored ids once and the others twice.

Three other loops pick from map order: the table "columns" causes
(`layoutdiff/tables.go`), and the dominant line height (`triage/kb.go`) and font
(`triage/evidence/calibration.go`) on ties.

### Success criteria (proposed)

1. The same captures give the same causes on every run: ids, order, tiers,
   instances.
2. Ties are broken by document order.
3. A test fails on a new `range` over a map in the findings code that is not
   marked order-free with a reason.
4. Two scorings of the same benchmark bundles give the same report apart from
   the date and the times.

## B48: A reordered flex or grid item is missed 7 times out of 10

**Status:** done on 2026-12-23 in OpenSpec change [`count-container-causes-as-found`](../openspec/changes/archive/2026-12-24-count-container-causes-as-found/tasks.md). Most of these
mutants are found; the answer key did not count the cause, which is on the
container. Found by the first mutation measurement (`benchmark-mutation-recall` task 4.1).

### Problem

The `order` mutant moves one flex or grid item to the front (`order: -1`). On
real sites Omnisnap finds 43 of 146 (29%), against 83% over all operators, and
counting Info adds nothing: a missed one has no cause at all on an element that
moved. It is the lowest of the 19 operators; the next lowest, `ellipsis-clip`
and `nudge`, reach 73% and 75% in Report or Info.

Evidence: [`report.md`](../bench/results/2026-12-21-v0.3.0-16-g0c1da82-mutation/report.md),
"Recall by category". The 103 missed mutants have a non-empty answer key, and
all of their pages have causes on other elements.

A guess, not checked: in `internal/layoutdiff/analyze.go`, an item that moved
because a sibling moved or was resized counts as an effect. When items swap
places, each one's move may be explained by another's, leaving no cause.

### Success criteria (proposed)

1. The reason is confirmed on several of the 103 missed mutants.
2. Items that changed visual order give one cause on their container or on the
   item that moved, not one per item.
3. `order` recall in Report or Info is at least the average of the other
   operators, on the same captures.
4. Report causes per clean page and the planted gates do not get worse.

## B49: Most Report causes seen on real pages come from the capture, not from the browsers

**Status:** done on 2026-12-23 in three OpenSpec changes, one per part below:
[`pin-capture-color-scheme`](../openspec/changes/archive/2026-12-24-pin-capture-color-scheme/tasks.md), [`fix-joined-screenshots`](../openspec/changes/archive/2026-12-24-fix-joined-screenshots/tasks.md) and
[`settle-scroll-revealed-content`](../openspec/changes/archive/2026-12-24-settle-scroll-revealed-content/tasks.md). Found while writing the labelling guide
(`measure-real-site-precision` task 1.2). The live-web part is B50.

### Problem

Of 78 Report causes looked at in the development half of `bench/sets/real-sites`,
none was a clear bug, and about 55 differ because the two captures do not show
the same thing. The 78 were picked for variety, not at random, and judged by an
agent, so this is not a precision figure. Some of it is the live web (adverts,
cookie notices, carousels). Three parts are Omnisnap's own:

1. **Theme.** Nothing sets `prefers-color-scheme`. In 6 of the 110 development
   sites WebKitGTK's page is dark and Chrome's is light (git-scm.com,
   nodejs.org, shodan.io, sharethis.com, hatena.ne.jp, dondominio.com), and
   Firefox's in none. Every element on such a page can be "Drawn differently".
2. **Joined screenshots.** `ScrollAndStitch` (`internal/drivers/stitch.go`)
   takes its pictures out of place on pages with smooth scrolling, and repeats
   headers that become fixed after scrolling (larazon.es, protothema.gr).
   Confirmed, with a prototype that fixes both.
3. **Content that appears on scroll.** Headings and cards are blank in Chrome and
   visible in the other engine (akismet.com, sonobi.com). `stabilize.js` scrolls
   with the page's own smooth scrolling, so it may never pass over the lower
   parts. Confirmed; freezing the timers too early was not the main reason.

Fixing any of them changes what a capture holds, so the mutation runs would have
to be captured again to measure the gain.

### Success criteria (proposed)

1. Every engine captures the same theme.
2. A header that becomes fixed on scroll appears once in a joined screenshot,
   and an element's box matches its pixels all the way down the page.
3. Content that appears on scroll is visible in every engine's capture, or the
   cause says that it was not.
4. On the same sites, Report causes per clean page go down, and mutant recall
   and the planted gates do not get worse.

The three changes check their own sites. Once all three are in, capture about 20
development sites with the build before and after them to check criterion 4, then
decide whether to capture the benchmark sets again.

### Result on 2026-12-22

30 development sites (22 picked because they had the problem, 8 at random), each
captured with the build before the three changes and the build after them. Report
causes, on the engine pairs that finished with both builds:

| Sites | Firefox | WebKitGTK |
|---|---|---|
| Picked | 213 to 84 | 305 to 115 |
| Random | 30 to 12 | 59 to 35 |

One capture per build, so a site's own changes between visits are inside these
figures. With `demote-invisible-vertical-overflow`, 187 of the 246 remain.

## B50: Adverts, cookie notices and carousels differ between two captures of the same page

**Status:** done on 2026-12-23 in OpenSpec change
[`ignore-self-moving-content`](../openspec/changes/archive/2026-12-24-ignore-self-moving-content/tasks.md). Split from B49 on 2026-12-22.

### Problem

Some causes in B49's 78 come from content the site itself changes between two
visits: a different advert, a cookie notice in one engine only, a carousel on
another slide (acronis.com). Omnisnap already ignores regions that change
between two runs of the same engine, but not those that happen to match in both
runs and differ between engines.

This is not planned as a change because the size of the problem is not known,
and the known remedies are deferred or have a cost: `specs/SPEC-capture.md`
defers clock control, which WebDriver Classic cannot do, and seeded cookies.
Blocking adverts would change the page being tested.

### Count on 2026-12-22

Of the 187 Report causes left on 30 development sites (see B49's result), about
92 are of this kind, on about 14 sites. Classified by selector and box, with few
images checked, so approximate:

| Type | Causes | Sites |
|---|---|---|
| Animated demos and texts | 41 | cloudx (28), sharethis, eskimi, grafana, akismet, hostinger |
| Carousels | 31 | garena, trustarc, protothema, acronis, lector-mangas |
| Lists, adverts and messages that change between visits | 17 | hatena (16), egnyte |
| Google sign-in box | 3 | hostinger, larazon |

No cookie notice was seen among them. The first two types share one cause: each
engine is captured at another moment of the movement.

### Prototype, 2026-12-23: run b waits 4 seconds more

The idea: moving parts then differ between an engine's two runs and are ignored.
Seven sites with movement, three rounds, today's build against the prototype.
Report causes, without the pairs that failed or were ignored whole:

| Round | Firefox | WebKitGTK |
|---|---|---|
| 1 | 37 to 50 | 57 to 19 |
| 2 | 31 to 15 | 29 to 7 |
| 3 | 32 to 31 | 36 to 34 |

It helps on average (222 to 156), almost only in WebKitGTK, and not reliably: a
fixed wait can land on the same slide again, and the third round gained nothing.
It costs 4 s for each engine and page, and hides real differences inside the
ignored parts (not measured).

### Next step

The owner chose the alternative: record which elements move by themselves while
the page settles, and ignore those, instead of hoping that two moments differ.
The other types are too few to plan for.

Measured on ten sites (seven with movement, three still), two rounds: 194 to 117
Report causes, no failed capture, and the still sites unchanged. cloudx.ai stays
as it was. Its cause was not movement but Chrome's screenshot (B53).

## B51: A network change while a page loads leaves holes in the capture

**Status:** picked up on 2026-12-23 in the OpenSpec change
`keep-captures-through-network-changes`.

Chrome aborts every request in flight with `ERR_NETWORK_CHANGED` when a network
interface appears or goes, for example when a container starts. On the night of
2026-12-22, 53 of 366 Chrome captures lost at least one resource. The kept
mutation runs were barely affected: 2 of 579 files in run 1, 11 of 580 in run 2.

## B52: A call that runs out of time closes the whole browser connection

**Status:** picked up on 2026-12-23 in the OpenSpec change
`keep-captures-through-network-changes`.

The WebSocket library closes the connection when a write's context ends, so one
late call took every page of the browser with it, and was reported as a crash
("use of closed network connection"). A unit test reproduces it. On
hostinger.com, where Chrome was lost in about 3 of 5 captures, 10 of 10 finished
after the fix, but on a quieter machine, so that is not proof by itself.

## B53: Chrome tells the page that its window is 1x1 px during a full-page image

**Status:** done on 2026-12-23 in OpenSpec change
[`keep-window-size-during-screenshot`](../openspec/changes/archive/2026-12-24-keep-window-size-during-screenshot/tasks.md).

Found on cloudx.ai: 2,812 elements when measured, 1,548 after the image. Its
page takes its demos out when the window is narrow. Any page that builds its
content by window size can be affected, and Chrome is the baseline.

## B54: A load limit above 30 s has no effect in WebKitGTK, WPE and Safari

**Status:** picked up on 2026-12-23 in the OpenSpec change
`keep-captures-through-network-changes`.

The WebDriver session had a fixed page-load limit of 30 s. Found on egnyte.com:
its content is ready after 3 to 9 s, but a chain of advert trackers holds the
load event back until 15 to 22 s, and past 30 s on a busy machine.

## B55: When the second run is compared, its geometry is checked against the first run's picture

**Status:** planned in OpenSpec change [`use-compared-run-evidence`](../openspec/changes/use-compared-run-evidence/tasks.md).
Found on 2026-12-28 while looking into the development half's
false alarms (`measure-real-site-precision`).

### Problem

Every engine is captured twice, and `layoutdiff.PairRuns` compares the two runs
whose page states match best. The geometry follows that choice; the pictures and
the probes do not. `internal/cli/bundle.go` and `internal/bench/bundle.go` always
load `<engine>-a.png` and `<engine>-a.probes.json.gz`, and
`pipeline.Inputs` says they belong to "the two compared runs". So when run b is
chosen, elements are cropped out of the wrong picture, the report shows boxes on
the wrong picture, and the probes describe another load of the page.

On hostpoint.ch, ilmessaggero.it and proofpoint.com the two runs differ by 24, 88
and 27 px in height, and the crops were off by about that much.

It happens in 42 of the 236 development pairs. With a prototype that loads the
chosen run's files, Report causes on the development half go from 985 to 930: 59
go and 4 are new. 10 of the 120 labelled ones go, all `capture`.

The labelling crops (`cropSource` in `internal/bench/packets.go`) have the same
fault, so 251 of the 800 labels are on pairs whose crops came from a wrong picture.

### Success criteria (proposed)

1. Pictures, probes, the report's screenshots and the labelling crops come from
   the runs that were compared.
2. A test with two runs of different height fails without the fix.
3. The captures of both runs are kept already, so nothing is captured again.

## B56: Chrome says it is "HeadlessChrome", and some sites answer with another page

**Status:** planned in OpenSpec change [`send-regular-chrome-user-agent`](../openspec/changes/send-regular-chrome-user-agent/tasks.md).
Found on 2026-12-28, as B55. It changes the capture; the owner asked for Chrome's
regular name on 2026-12-28.

### Problem

Headless Chrome puts `HeadlessChrome` in its user agent, and Omnisnap leaves it.
Firefox and WebKitGTK send the same user agent as with a window. Two development
sites treat Chrome differently for it, checked with a real Chrome, twice for each
user agent:

| Site | As `HeadlessChrome` | As `Chrome` |
|---|---|---|
| douban.com | styles refused (HTTP 418), page 15,266 px tall | styled, 5,957 px |
| xfinity.com | 22 requests fail, 5,527 px | 2 fail, 5,214 and 5,833 px (Firefox and WebKitGTK: 5,833) |

These two sites give 179 of the 985 development Report causes (18%). The baseline
is the broken side, so both engines are blamed. On crowdstrike.com and
moengage.com the user agent made no difference. Other sites were not checked.

### Success criteria (proposed)

1. Chrome's captures of both sites match the other engines' page.
2. The user agent client hints agree with the user agent.
3. The documentation says what Chrome sends. A site that wants to know that it is
   visited by a tool has less to go on, so this is the owner's call.

## B57: Causes whose own data shows that the difference is not a layout difference

**Status:** planned in OpenSpec change [`demote-differences-in-content`](../openspec/changes/demote-differences-in-content/tasks.md),
which leaves causes with a hard consequence and elements below the picture's end in
Report, so about 162 causes qualify instead of 282. Found on 2026-12-28, as B55. Counts are development Report
causes left after B55's prototype, each counted once, in this order.

| Signal | Causes | Labelled ones |
|---|---|---|
| The same drawing is there, more than 3 px higher or lower (Chrome's picture is out of place on dpbossx.net, bunny.net) | 35 | 2 `capture` |
| The element holds other text in each engine (`th` differs) | 114 | 13 `capture`, 2 `acceptable`, 1 `unclear` |
| The element is hidden, or beyond the picture, in both | 133 | 9 `acceptable`, 5 `capture`, 2 `unclear` |

No labelled `bug` is among them, but there are only 6. Rules for the three, with
B55, would take the 985 to about 644 without capturing again. The page's height
also changed between the measure and the picture in 15 of 708 captures (gandi.net,
engadget.com by 4,800 px); taking such a capture again would need a capture change.

Two signals looked good and are not proposed. Other images or links in the
element, and a page that moved, each hold one labelled `bug`. Asking that a
cause comes back in an independent run would drop 379 of the 985, among the
labelled ones 33 of 78 `capture`, 5 of 32 `acceptable` and 1 of 6 `bug`, but it
doubles the capture time.

### Success criteria (proposed)

1. Mutant recall and the planted gates do not get worse. This was not measured: an
   element beyond the picture can still hold an injected bug.
2. The thresholds come from the planted suite and the mutants, not from the labels.

## B58: Service workers never start in a page captured with Chrome

**Status:** in OpenSpec change [`start-service-workers`](../openspec/changes/start-service-workers/tasks.md),
approved by the owner. Found on 2026-12-28 while trying the user agent on workers
(`send-regular-chrome-user-agent`, task 1.1).

### Problem

The CDP driver asks Chrome to pause each new child target until it is set up
(`attachChild` in `internal/drivers/cdp/targets.go`). It waits for the answer to
`Network.enable` before it sends `Runtime.runIfWaitingForDebugger`, and a paused
service worker answers only after that call. Both run out of time, and the worker
stays paused.

Checked with the drivers on a page that registers a service worker:
`navigator.serviceWorker.ready` had not resolved in Chrome after 13 s. It took
101 ms in Firefox, 26 ms in WebKitGTK and 40 ms in WPE. In a script, sending the
calls without waiting for each answer started the worker in Chrome.

A page that waits for its service worker is then incomplete in Chrome only, which
is the baseline. How many real pages do that was not measured.

### Success criteria (proposed)

1. A service worker starts in every engine, checked by the conformance suite.
2. Its requests are followed like those of other child targets.

## B59: A mutant's answer key looks up causes in the first run when the second was compared

**Status:** done in OpenSpec change [`settle-mutants-like-captures`](../openspec/changes/settle-mutants-like-captures/tasks.md).
Found on 2026-12-28 while building `use-compared-run-evidence`.

### Problem

`MutantScorer.Score` (`internal/bench/mutantscore.go`) hands the answer key the
baseline's and the engine's run a. The causes' node numbers belong to the runs that
were compared, which can be run b. When the two runs number their nodes differently,
a cause is looked up on another element, so it can be counted as found or missed by
mistake.

### Success criteria (proposed)

1. The answer key looks each cause up on the element it is about, whichever run was
   compared.
2. The change in recall on the kept mutation runs is reported.

### Result

Measured on part of the kept runs, by the owner's decision: 737 mutants of run 1
that were compared with a run b. Firefox went from 229 to 261 found of 374, WebKitGTK
from 233 to 264 of 363. Mutants compared with run a are not affected, so the change
over the whole set is smaller.

## B60: `system-ui` text is about 6% narrower in WebKitGTK

**Status:** open. Found on 2026-12-28 in the review of the capture path.

### Problem

The generic families `serif`, `sans-serif` and `monospace` are pinned to the same
fonts in every engine, but `system-ui` is not. On this machine Chrome and Firefox
draw it with Noto Sans and WebKitGTK with another font. In the kept mutation run, 6
sites have single-line texts in `system-ui` that match between Chrome and WebKitGTK:
all 6 differ, in 189 of 206 texts, and WebKitGTK's are 6% narrower in total.
`ui-sans-serif` differs too, in 8 of 12 texts on 3 of 4 sites. Firefox matches Chrome
in both.

A visitor with GNOME may see the same difference, because WebKitGTK takes the font
from the desktop's settings. No fix was tried. `webkitEnv` in
`internal/process/webkit.go` gives WebKitGTK the default settings on purpose.

### Success criteria (proposed)

1. It is known which font WebKitGTK uses, and whether a GNOME visitor gets it too.
2. If it comes from how Omnisnap starts the browser, `system-ui` is the same font in
   every engine. If not, the report says that the font is the cause.

## B61: Cookies and storage stay between runs in some engines

**Status:** open. Found on 2026-12-28 in the review of the capture path.

### Problem

In the product, Chrome and Firefox keep cookies and local storage from run a to run b,
and from one page of a job to the next. WebKitGTK starts each one clean. So run b is a
returning visitor's in two engines and a new one's in the third: a cookie notice can
show in one and not in the others. The lab uses one tab for both runs in every engine,
so there WebKitGTK keeps them too.

A separate context per capture works in Chrome (`Target.createBrowserContext`). It was
not tried in Brave and Edge, where it can change what they block, nor with the warmed
profiles of the branded browsers. How many real pages change was not measured.

### Success criteria (proposed)

1. Every capture starts with the same state in every engine, in the product and in the
   lab.
2. What Brave and Edge block, and the warmed profiles, stay as they are, or the owner
   decides otherwise.

## B62: Two answers to the page still differ: Chrome's name in some workers, and WPE's pointer

**Status:** open. Found on 2026-12-28; what is left over from `send-regular-chrome-user-agent`
and [`align-browser-environment`](../openspec/changes/align-browser-environment/design.md).

### Problem

- In shared and service workers of Blink browsers, `navigator.userAgent` still says
  `HeadlessChrome`. The protocol override does not reach it. The `--user-agent` switch
  does, but it empties three client hints (full version list, architecture, bitness).
  Using both, the switch for the workers and the override for the page's hints, was
  not tried.
- WPE reports no pointer and no hover, where the other engines report a mouse. No way
  to give it one was found.

How many real pages are affected by either was not measured.

### Success criteria (proposed)

1. A shared and a service worker read the same user agent as the page, and the page's
   client hints stay the browser's own.
2. WPE reports a mouse, or its results say that it does not.
