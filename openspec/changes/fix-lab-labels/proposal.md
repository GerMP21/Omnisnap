# Proposal

## Why

Two bugs in the ground-truth lab make the training labels wrong. Neither touches the shipped binary.

- **B15, shadow trees.** Since the release review before `v0.2.0-rc.1`, every element inside an open shadow root is named by its outermost shadow host (`SPEC-layout-diff.md`, "Selectors"). The lab keys a cause by kinds plus selector (`CauseKey`, `internal/groundtruth/label.go`), and `PositiveCauses` drops a mutated cause whose key the clean diff already had. So inside one web component, a mutation's real effect is thrown away whenever the clean diff had any cause of the same kinds anywhere in that component.
- **B20, ineffective mutants.** A mutant with no positive cause should give the dataset no rows and still be counted (`SPEC-ground-truth.md` §2). `WriteLabels` (`internal/groundtruth/labels.go`) never writes an empty `causes` list (`omitempty` on a nil slice), and the exporter (`RowsFromBundleWithStats`, `internal/groundtruth/dataset.go`) reads a missing `causes` key as "not labelled". Every such mutant is then left out of the counts, and every cause in its `findings.json` is exported with the uniform `--label 1`, so its causes become false positives. `TestDatasetIneffectiveMutant` passes only because it writes `"causes": []` by hand.

The owner put both in `v0.2.0-rc.6` (2026-11-29). They are lab tooling only (`internal/groundtruth` and `cmd/omnisnap-lab`), so they carry no risk to the public surface, and fixing them before the next training run keeps those labels clean.

## What Changes

- **Lab labels key a cause by its node, not its selector, where the capture has one.** The "already in the clean diff" exclusion compares a cause's kinds, side and element identity, mapped into the clean capture the label already uses. Two elements of one shadow tree no longer collide. Bundles without node ids keep the selector key, as today.
- **A diffed mutant always records its positive causes, even when there are none.** `labels.json` carries `"causes": []` when the lab diffed the mutant and nothing was positive, and no `causes` key only when the lab could not diff it.
- **The exporter counts mutants the lab diffed and gives them only their positives.** That covers bundles already on disk: a mutant directory holds `findings.json` only when the lab diffed it, and the lab writes that file and `labels.json` together, so a missing `causes` key next to a mutant's `findings.json` means "diffed, nothing positive". The uniform `--label` is kept only for a mutant with no `labels.json`.
- **The dataset counts are measured before and after** on the existing mutant bundles, and recorded.
- No change to the shipped binary, the schemas, the CLI, or the shipped model. Whether the model is retrained on the corrected labels is the owner's call (SPEC-ground-truth "Ask first").

## Capabilities

### New Capabilities

- `mutant-labels`: how the ground-truth lab decides which causes of a mutated page are positive, what each mutant's `labels.json` records, and how the dataset exporter turns labels into rows and counts.

### Modified Capabilities

None. The only OpenSpec capability today is `website`. `specs/SPEC-ground-truth.md` (§2 and Decisions) is updated in this change.

## Impact

- **Code (lab only):**
  - `internal/groundtruth/label.go`: the clean-diff exclusion by identity, `CauseJoin` takes the clean diff's causes with their node ids.
  - `internal/groundtruth/labels.go`: `causes` written when diffed, even if empty.
  - `internal/groundtruth/dataset.go`: the mutant branch of `RowsFromBundleWithStats`.
  - `cmd/omnisnap-lab/mutate.go`: `mutantFindings` passes the clean diff's causes instead of keys.
  - Their tests: `label_test.go`, `labels_test.go`, `dataset_test.go`.
- **Public surface:** none. `labels.json`, `findings.json`'s `side` and `nodeId`, and the dataset CSV are lab artifacts. `labels.json` now has `"causes": []` where it had no key, which the exporter reads either way.
- **CI:** the unit jobs run the new tests. No browser test changes.
- **Docs:**
  - `specs/SPEC-ground-truth.md` (§2's B20 paragraph becomes the rule; Decisions gets a dated entry for both fixes).
  - `docs/internals/Ground-Truth-and-the-Model.md`, the only wiki page that names these files.
  - The five Go comments that still cite the deleted `SPEC-ground-truth-mutant-policy.md` (`release-v0-2-0`, Workflow follow-up) are repointed to `SPEC-ground-truth.md` §2. Four of them are in the files this change edits; the fifth is `internal/pipeline/findings.go:28`.
- **Records:** `tasks/backlog.md` B15 and B20 point their Status lines at this change.
- **Release:** ships in `v0.2.0-rc.6`, handed to `release-v0-2-0`; this change tags nothing.
- **Out of scope:** B15's second criterion, which deduplicates instances, the "Dynamic:" warning's selectors and the PR comment's rows inside one shadow tree. That is shipped output, not lab tooling (design, Open Questions). Also out: retraining or reshipping the model.
