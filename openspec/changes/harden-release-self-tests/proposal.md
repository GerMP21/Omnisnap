# Proposal

## Why

Two checks on a release are weaker than the record says.

- **The report self-test passes when Windows captures nothing (backlog B8).** `.github/workflows/e2e-report.yml`'s assert job checks that the merged report has three hosts and that the planted finding `table#target` reached the comment. That finding can come from the Linux or the macOS bundle alone, and the other self-test, `e2e-action.yml`, makes every Windows capture fail on purpose (it serves no pages there). So a release binary that cannot capture anything on Windows passes both self-tests, and npm and PyPI publish it: since B5 they wait for exactly these two gates.
- **Two checks of the live-browser cap were deferred and are about to lose their tracking (backlog B6).** Change `cap-live-browsers` shipped the cap and the Linux out-of-memory score in `v0.2.0-rc.1`. The owner deferred two checks to after `v0.2.0` (2026-11-26): the out-of-memory test on a 4 GB Linux VM (its task 2.5) and the planted gates with all eight engines live at once (the second run of its task 3.7). Both are plain bullets without checkboxes, so that change reports itself complete, and once it is archived nothing tracks them (documentation audit, 2026-11-29, History ZANZIBAR-93).

The owner put this work into `v0.2.0-rc.6` (2026-11-29). The B8 assertion ships with that candidate, so its own release run is the first to be gated by it.

## What Changes

- **The report self-test requires a real capture from every host.** The assert job fails unless each of the three hosts in the merged report (Linux, Windows and macOS) has at least one result for the planted page `03-overflow.html` with status `ok` or `diverged`, which means both the baseline's and the engine's captures exist. B8 asks for Windows; the same check covers all three at no cost. The error names each host that has none.
- **The B6 checks move here, with checkboxes.** The 4 GB out-of-memory test and the eight-engines-at-once run of the planted gates become tracked tasks of this change, and `cap-live-browsers` tasks 2.5 and 3.7 point here instead. Both need the owner's machine or a VM: they are manual, and their outcome and the binary they ran are recorded in the task.
- **No product change.** The CLI, the schemas, the progress events, the Action, `report.yml` and the wrappers are untouched. Only `e2e-report.yml`, which consumers never call, gains a step.

## Capabilities

### New Capabilities

- `self-test-host-coverage`: what the reusable-workflow self-test proves about each host before a release reaches npm and PyPI: that every operating system in the merged report contributed a successful capture, not only a bundle.

### Modified Capabilities

None. The `release-verification` capability (change `run-self-tests-on-release`) keeps its requirements: the registries still wait for both self-tests, and `self-test-host-coverage` adds what the reusable-workflow self-test must prove. The B6 checks verify requirements that already exist in the `browser-concurrency` capability (change `cap-live-browsers`: "Omnisnap's browsers are killed first under memory pressure on Linux", "At most N live browsers per job"), so they add no requirement. The normative project specs are updated in the same change: `specs/SPEC-ci-action.md` (the reusable-workflow self-test's assertions).

## Impact

- **Workflows:** `.github/workflows/e2e-report.yml` (the assert job gains a step that reads `merged/summary.json`). `release.yml` and `e2e-action.yml` are unchanged.
- **Code:** none.
- **Public surface:** none. `e2e-report.yml` is internal: consumers call `report.yml`.
- **CI:** the change's pull request runs `e2e-report.yml` itself (its `pull_request` paths include the file), with the newest release binary, `v0.2.0-rc.5`. From `v0.2.0-rc.6` on, every release run's `e2e-report` job, and so the npm and PyPI publish, waits for the new assertion.
- **Machines:** the B6 checks need a Linux VM with 4 GB of memory and no swap, and a Linux machine with enough free memory for eight browsers at once (about 3.8 GB measured, so 8 GB free is the target): the owner's machine or a VM. No CI runner is used for them.
- **Docs and specs:** `specs/SPEC-ci-action.md` (Testing strategy: the reusable-workflow self-test), `docs/internals/Testing-and-CI.md` (the `e2e-report.yml` row), `docs/internals/GitHub-Action.md` (the `e2e-report.yml` bullet), and `docs/internals/Release-Process.md` where it says what the self-tests prove; any other page `grep -rl 'e2e-report' docs/internals/` finds.
- **Records:** `tasks/backlog.md` B8 and B6 point their Status lines at this change; the archived `cap-live-browsers` change (`openspec/changes/archive/2026-11-29-cap-live-browsers/tasks.md`, archived 2026-11-29) stays as it is: its tasks 2.5 and 3.7 are history, and this change takes them over.
- **Release:** the assertion ships with `v0.2.0-rc.6`, handed to `release-v0-2-0`; this change tags nothing. Whether the two B6 checks must pass before the stable `v0.2.0` is an open question for the owner (design.md).
- **Out of scope:** checking the planted finding per host, changing which pages the self-test captures, and making `e2e-action.yml`'s Windows job capture (it stays the fault-injection runner).
