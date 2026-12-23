# Proposal

## Why

The mutation benchmark says Omnisnap misses 7 of 10 reordered flex or grid items (backlog B48). Most of those are found. When an item is moved to the front, its siblings all move and none is resized, so Omnisnap reports one `children-moved` cause on the container, as `SPEC-layout-diff.md` asks. The benchmark's answer key only accepts causes on elements that changed themselves, and the container did not: it kept its size and place. The cause is there and is not counted.

Of 311 effective `order` mutants in the two kept mutation runs, 222 were scored as missed, and 181 of those have a `children-moved` cause on the target's container. In only 3 was that cause already there before the mutation.

## What Changes

- **The answer key accepts a cause that names a container for its children.** A `children-moved` or `children-differ` cause that the clean comparison did not have is positive when a direct child of its element changed in the mutation's neighbourhood.
- **Published recall changes.** The next mutation report is higher for `order` and possibly for other operators, with no change in what Omnisnap reports. The report's page in the wiki says so, so the two figures are not read as an improvement of the tool.

Nothing in the shipped `omnisnap` changes.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `mutant-labels`: which causes of a mutant count as found.

## Impact

- **Code:** `internal/groundtruth/label.go` and its tests.
- **Stored labels:** `labels.json` of kept mutants is recomputed by `bench score`, which already scores with its own build. The ranking model is not retrained here.
- **Docs:** `specs/SPEC-ground-truth.md` § 2, `docs/internals/Ground-Truth-and-the-Model.md`, `Benchmarks.md`.
