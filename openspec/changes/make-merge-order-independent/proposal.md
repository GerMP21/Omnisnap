# Proposal

## Why

Backlogs B32 and B33, found by `update-wiki-from-code` task 2.4.

- **B32:** `omnisnap merge` takes the merged summary's `schema`, `tool` and `job` from its first input. The job check leaves out `engines` and `output`, which may differ between hosts. So merging the same bundles in another order can give a different `summary.json`, although SPEC-merge promises a deterministic result.
- **B33:** with `--rename-hosts`, a renamed id is never recorded as used. Inputs with host ids `a`, `a` and `a-2` give two hosts named `a-2`, whose files overwrite each other.

The owner put both before the stable and chose the merged values on 2026-12-02: the union of the engines, the merge's own output, and the newest tool.

## What Changes

- The inputs are put in a canonical order (host id, then directory) before anything else, so renamed ids and every list follow from the inputs, not from their order.
- The merged job's `engines` is the union of the inputs' engines, in first-seen order over the canonical inputs. Its `output` is the merge's `--out` directory.
- The merged `tool` is the input tool with the highest version (semver order: a release after its candidates). `schema` is the highest `summary/1.x` among the inputs.
- `--rename-hosts` gives a repeated host the next suffix that no input and no earlier rename uses.
- `Apply` refuses to write a destination that another copy of the same plan already wrote.

Not **BREAKING**: a merge of inputs that agree on all of these writes the same `summary.json` as before, except `job.output`, which now names the merged bundle.

## Capabilities

### New Capabilities

- `merge-determinism`: what the merged summary's job, tool and host ids are, independent of input order.

### Modified Capabilities

None.

## Impact

- Code: `internal/merge/merge.go`.
- Tests: `internal/merge/merge_test.go` (`TestMergeOrderIndependent` with different engines, outputs and tool versions; a rename collision; `Apply` refusing a duplicate destination).
- Docs: `specs/SPEC-merge.md`, the wiki's `Merge-and-PR-Comment.md` (its "Where the code differs from the spec" entries for B32 and B33 go), `tasks/backlog.md`.
- Release: `v0.3.0-rc.2` (release-v0-3-0 task 3.12).
