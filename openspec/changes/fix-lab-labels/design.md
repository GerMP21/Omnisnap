# Design

## Context

See proposal.md for why, and `specs/mutant-labels/spec.md` for the required behaviour. How the lab labels a mutant today (`44d8299`):

- **`omnisnap-lab mutate`** (`cmd/omnisnap-lab/mutate.go`, `mutateOne`) captures each mutant and labels it against the clean run of the same engine (`groundtruth.LabelMutant`, which yields `PositiveUIDs` in the clean capture). It then calls `mutantFindings`, which:
  1. returns `nil` with a note when there is no baseline engine or no baseline run a (no diff, no `findings.json`);
  2. otherwise diffs baseline vs mutant (`compare`), writes the mutant's `findings.json` (`pipeline.WriteFindings`), and diffs baseline vs clean to build `cleanKeys` from `groundtruth.CauseKey`;
  3. calls `groundtruth.PositiveCauses` and returns the positive ids as a non-nil slice, empty when nothing is positive.

  `WriteLabels` comes next, in the same loop.
- **`CauseKey`** (`label.go:139`) is `kinds|selector`. `PositiveCauses` skips any cause whose `CauseKey` is in `CleanKeys`, before the node-identity join it uses for positives. The join already maps a side-B cause into the clean capture with `MatchTrees(clean, mutant).RevPair[nodeId]`. A side-A cause's `nodeId` is a uid in the baseline capture `bA`, which is the same capture in both diffs.
- **Shadow trees.** An element below a node marked `sr` is named by its outermost shadow host (`SPEC-layout-diff.md`, "Selectors"), so every element of one component has the same selector. `findings.json` causes carry `side` and `nodeId` (`pipeline.FindingsPair`), so identity is available for every bundle written since the node join (2026-11-18).
- **`labels.json`.** `LabelFile.Causes` is `[]string` with `omitempty`. `WriteLabels` builds it with `append(doc.Causes, causes...)`, which stays nil for an empty input, so an empty list is never written. The other lists (`positives`, `positiveUids`) are forced to `[]`.
- **The exporter.** `RowsFromBundleWithStats` (`dataset.go`) visits only directories with `findings.json`. For group `mut` it treats a mutant as labelled only when `readLabels` succeeds and `lab.Causes != nil`. Otherwise every cause gets the uniform `label`. A mutant's `findings.json` is written only by `mutantFindings`: `omnisnap-lab diff` skips mutants (`diff.go:45`, "mutants get their findings from mutate"). It was introduced in the same commit as the `causes` field (`545f049`, 2026-11-18).
- **Tests:** `TestPositiveCausesExcludesWhatTheCleanDiffAlreadyHad`, `TestPositiveCausesJoinsByNode` and `TestPositiveCausesFallsBackToSelectors` (`label_test.go`), the `labels.json` tests in `labels_test.go`, and `TestDatasetIneffectiveMutant` and `TestDatasetMutantWithoutLabels` (`dataset_test.go`). The ineffective test writes `"causes": []` by hand.

## Goals / Non-Goals

**Goals:**
- Labels that match `SPEC-ground-truth.md` §2 for components with shadow trees and for mutants with no positive cause.
- The mutant bundles already on disk export correctly without capturing them again.

**Non-Goals:**
- The shipped output's duplicates inside one shadow tree (B15's second criterion): instances, the "Dynamic:" warning's selectors, and the PR comment's rows (Open Questions).
- Changing the labelling neighbourhood, the operators, or the dataset's features (SPEC-ground-truth "Ask first").
- Retraining or shipping a new model.
- Adding `side` or `nodeId` to a published schema.

## Decisions

### 1. The clean-diff exclusion by identity, with the selector as fallback

`CauseJoin.CleanKeys map[string]bool` is replaced by `CleanCauses []CauseRef`: the clean diff's causes, with their side and node id. `mutantFindings` already has them (`cp.Causes`) and builds refs the same way it does for the mutant's causes. `PositiveCauses` builds two sets from them:

- an **identity set** of `kinds|side|uid` for clean refs that have a node. The uid is in the clean capture for side B and in the baseline capture for side A, which is the uid each clean ref already carries;
- the **selector set** of `CauseKey` for clean refs without one.

A mutated cause with a node is mapped the same way. Side B goes through `ms.RevPair[nodeId]` to a clean uid, and side A uses its node as is. The cause is excluded when that key is in the identity set. A cause whose node cannot be mapped (an element the mutation removed) is not excluded by identity, because it cannot have been in the clean diff. A cause without a node falls back to `CauseKey` against the selector set, which is today's rule, unchanged for old bundles.

`CauseKey` stays exported and unchanged for that fallback.

*Alternatives:*
- Make the selector unique inside shadow trees (a path through the shadow root). Rejected: the selector is a shipped, documented string chosen so `document.querySelector` finds the host (`SPEC-layout-diff.md`). The lab should not depend on a display string when the identity is on disk.
- Add `nodeId` to `CauseKey`. Rejected: a side-B node id is a uid in the mutant capture, while a clean cause's is a uid in the clean capture. They only compare after the match, which `CauseKey` cannot do alone.

### 2. `causes` is written whenever the lab diffed the mutant

`LabelFile.Causes` becomes `*[]string` with `omitempty`:
- `WriteLabels` sets it when `causes` is non-nil, so an empty list is written as `[]`;
- it leaves it nil when `causes` is nil (no diff), so no key is written;
- the list is sorted as today, so two runs still write identical bytes.

`mutantFindings` keeps its contract: `nil` means not diffed, and a non-nil slice, possibly empty, means diffed. A comment on `WriteLabels` states it.

*Alternative:* drop `omitempty` and keep `[]string`. Rejected: a nil slice would then be written as `"causes": null`, a third state the reader has to handle.

### 3. The exporter reads "labels.json next to a mutant's findings.json" as labelled

In group `mut`, a directory with `findings.json` and a readable `labels.json` is labelled. It is counted in `mutants` and, when `effective`, in `effective`, and only its listed causes become rows with label 1. A nil `Causes` reads as empty. A directory without `labels.json` keeps the uniform label and is not counted, as `TestDatasetMutantWithoutLabels` requires.

This rests on one invariant, stated in a comment and in SPEC-ground-truth §2: only `mutantFindings` writes a mutant's `findings.json`, and it writes it only when it diffs, just before `WriteLabels`. So a mutant `labels.json` without `causes` next to a `findings.json` comes from the old writer's empty list. With this rule, the bundles on disk export correctly with no re-label pass. Task 3.2 measures the effect.

*Alternatives:*
- Backlog approach 2 alone: read `effective: false` as "no rows, counted". Rejected as incomplete: an effective mutant whose diff marks nothing would still export every cause with label 1.
- A re-label command that rewrites old `labels.json` files. Rejected: more code and a write pass over data whose answer the exporter can already read.

### 4. Repoint the comments that cite the deleted mutant-policy spec

`labels.go:18`, `mutate.go:102`, `label_test.go:271`, `mutate_browsers_test.go:40` (all `internal/groundtruth`) and `internal/pipeline/findings.go:28` cite `specs/SPEC-ground-truth-mutant-policy.md`. That spec was merged into `SPEC-ground-truth.md` §2 and Decisions on 2026-11-28. They are repointed to `SPEC-ground-truth.md` §2 here, because this change edits three of those files. `findings.go` is a comment-only edit in a shipped package. If `update-wiki-from-code` or another v0.3.0-rc.1 change repoints them first, the task checks and skips.

## Risks / Trade-offs

- [A mutate run killed between `WriteFindings` and `WriteLabels` leaves a mutant with `findings.json` and no `labels.json`, which keeps the uniform label] → This is today's behaviour, and the resume skips existing mutant directories. Task 3.2's count of mutant directories without `labels.json` shows how many there are. Removing those directories and rerunning `mutate` captures them again.
- [The corrected labels shift the dataset (fewer positives, more counted mutants), so the shipped model was trained on the old labels] → The model is not retrained here. Task 3.2 records the before-and-after counts, and the owner decides on a retrain (Open Questions).
- [The identity key misses a clean cause whose element the mutation moved to another place in the tree, so the clean-vs-mutant match pairs it with a different node] → The match is the same one the positive join already trusts. A wrong pair would mislabel the positive itself, with or without this change.
- [Changing `Causes` to a pointer changes the Go type of an exported field] → `LabelFile` is used only by `internal/groundtruth` and `cmd/omnisnap-lab` (lab tooling, no public API). `go build ./...` finds every use.

## Migration Plan

- Lands on `dev` and ships with `v0.3.0-rc.1`. Only `omnisnap-lab` behaves differently, and the `omnisnap` binary is unchanged.
- No re-capture is needed. Existing bundles export correctly with the new exporter (decision 3), and new mutants get `"causes": []`.
- Rollback: revert the change. Old and new `labels.json` files both read under either exporter. The old exporter reads `[]` as labelled with no positives, which is the intended rule.

## Open Questions

- **B15's shipped-output half.** Duplicate instances, the "Dynamic:" warning's repeated host selectors, and the PR comment merging two Report causes with one title inside one component touch `internal/layoutdiff`, `internal/triage` and the comment renderer, not the lab. Recommendation: split it into its own backlog item, with B15's Status line saying the lab half is done here. It needs a planted or fixture page with a shadow tree to show it, and it changes what users see.
- **Retraining on the corrected labels.** If task 3.2 shows the label counts move materially (say more than 2% of positive rows), the shipped model was trained on noisy positives. Recommendation: record the numbers, and retrain only with the next planned training run (SPEC-ground-truth "Ask first: shipping a retrained model"). Not in v0.3.0-rc.1.
- **Where the existing mutant bundles are.** Task 3.2 needs the owner's lab data directory (the bundles `omnisnap-lab dataset --group mut` was run on for the shipped model). Recommendation: the same list `tools/train.py`'s last run used, recorded in that task.
