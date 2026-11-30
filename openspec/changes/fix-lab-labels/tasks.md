# Tasks

## 1. Before changing anything

- [ ] 1.1 Point backlog B15 and B20 at this change. Each **Status** line in `tasks/backlog.md` becomes "planned, OpenSpec change [`fix-lab-labels`](../openspec/changes/fix-lab-labels/tasks.md) for `v0.3.0-rc.1` (owner, 2026-11-29)". B15's line also says that its second success criterion (deduplicating the shipped output) is not in this change, with the owner's answer to design Open Question 1 once given. Verify: `grep -n 'fix-lab-labels' tasks/backlog.md` finds both lines, and `go test ./test/internals/` passes.
- [ ] 1.2 Record the "before" numbers for task 3.2: with the current exporter, run `go run ./cmd/omnisnap-lab dataset --bundles <the owner's mutant bundles> --group mut --label 1 --pair firefox --out <scratch>/before.csv --meta <scratch>/before-meta.json`, with the bundle list from the owner (design, Open Questions), in a scratch directory outside the repository. Count the mutant directories that have `findings.json` and no `labels.json`, and those whose `labels.json` has no `causes` key. Verify: the bundle list, the meta counts (`mutants`, `effective`, `pos`, `neg`) and the two directory counts are recorded in this task's line.

## 2. Shadow-tree causes keep their positives (B15)

- [ ] 2.1 Write the failing test first. `TestPositiveCausesInOneShadowTree` in `internal/groundtruth/label_test.go` builds a fixture with a host `my-card` whose `sr` children `div.a` and `div.b` have the host's selector. The clean diff's refs have a size cause on `div.a`, and a mutation changes `div.b`'s width. Assert that the size cause on `div.b` is positive, and that one on `div.a` in the mutant's diff is not. Verify: the test fails on today's code, which drops `div.b`'s cause as clean.
- [ ] 2.2 Implement design decision 1 in `internal/groundtruth/label.go`: `CauseJoin.CleanCauses []CauseRef` replaces `CleanKeys`; `PositiveCauses` builds the identity set (`kinds|side|uid`) and the selector set; a mutated cause is mapped (side B through `RevPair`, side A as is) and excluded by identity, else by `CauseKey` when it has no node. Update `mutantFindings` (`cmd/omnisnap-lab/mutate.go`) to pass the clean diff's causes as refs. Verify: `go test ./internal/groundtruth/ -count=1` passes, task 2.1's test included; `TestPositiveCausesExcludesWhatTheCleanDiffAlreadyHad` (now with refs without nodes) and `TestPositiveCausesFallsBackToSelectors` pass unchanged in what they assert; `go build ./cmd/omnisnap-lab` succeeds.
- [ ] 2.3 Add the identity cases: the same element in both diffs (excluded), a side-A cause on a baseline node the clean diff had (excluded), and a side-B cause whose element the mutation removed (not excluded by identity). Verify: the three cases pass, and changing the identity key back to `CauseKey` makes the shadow-tree case fail.

## 3. Ineffective mutants are counted, not labelled uniformly (B20)

- [ ] 3.1 Implement design decisions 2 and 3:
  - `LabelFile.Causes` becomes `*[]string`; `WriteLabels` writes `[]` for a non-nil empty `causes` and no key for nil;
  - `RowsFromBundleWithStats` treats a readable `labels.json` next to a mutant's `findings.json` as labelled (nil `Causes` reads as empty), with the invariant in a comment.

  Verify, with tests:
  - `TestWriteLabelsIneffective` asserts `"causes": []` when given an empty non-nil slice, and no `causes` key when given nil;
  - `TestWriteLabels` still writes identical bytes twice;
  - a new `TestDatasetIneffectiveMutantFromWriter` writes `labels.json` through `WriteLabels` (not by hand) for an ineffective mutant with two causes in its `findings.json`, and gets no rows, `mutants` 1 and `effective` 0;
  - a case with an old-style `labels.json` (no `causes` key) next to `findings.json` gives the same;
  - `TestDatasetMutantWithoutLabels` still exports with the uniform label;
  - `go test ./internal/groundtruth/ -count=1` passes, and the writer test fails on today's `labels.go`.
- [ ] 3.2 Measure the effect on the existing bundles: rerun task 1.2's command with the new exporter into `<scratch>/after-*`. Verify: the after counts are recorded next to task 1.2's, with the number of mutants whose rows changed, and the change in `pos`. If `pos` moves by more than 2%, the numbers go to the owner for design Open Question 2 (retraining), and this task records the answer.

## 4. Specs, wiki and comments

- [ ] 4.1 Update `specs/SPEC-ground-truth.md`:
  - §2: the B20 paragraph becomes the rule ("a diffed mutant always carries `causes`, empty when nothing is positive; the exporter counts every mutant with `labels.json` next to its `findings.json`");
  - the Labels bullet: the clean-diff exclusion compares the element by node identity, with selectors only for bundles without `nodeId`;
  - Decisions: a dated entry for both fixes, citing B15, B20 and task 3.2's counts.

  Verify: every requirement in `specs/mutant-labels/spec.md` has a counterpart in SPEC-ground-truth.md, and `grep -n 'B20' specs/SPEC-ground-truth.md` finds only the Decisions entry.
- [ ] 4.2 Update `docs/internals/Ground-Truth-and-the-Model.md`: how a mutant's causes are labelled (identity exclusion), what `labels.json` carries, the exporter's rule, and the new tests in its Tests section. Verify: `go test ./test/internals/` passes.
- [ ] 4.3 Repoint the five comments that cite `SPEC-ground-truth-mutant-policy.md` to `SPEC-ground-truth.md` §2 (design decision 4), unless another change already did. Verify: `git grep -n 'SPEC-ground-truth-mutant-policy' -- '*.go'` finds nothing, and `go vet ./internal/groundtruth/ ./internal/pipeline/` is clean.

## 5. Integration and hand-off

- [ ] 5.1 CI on the pull request that carries this change: the unit jobs on Linux, Windows and macOS (they run `internal/groundtruth`), and `openspec validate fix-lab-labels --strict`. Verify: the run IDs are recorded in this task's line.
- [ ] 5.2 Hand off to `release-v0-3-0`: this change ships in `v0.3.0-rc.1`, which that change tags. It is lab tooling only, so the v0.3.0-rc.1 notes need no user-facing line. Verify: the hand-off is recorded in `release-v0-3-0`'s v0.3.0-rc.1 task as one of the changes v0.3.0-rc.1 carries.

## Workflow follow-up

- If the owner splits B15's shipped-output half into its own backlog item (design Open Question 1), that item gets its own change.
- A retrain on the corrected labels, if the owner asks for one (design Open Question 2), goes with the next planned training run, not this change.
- Archive the change once `v0.3.0` is out. B15 (lab half) and B20 then close in `tasks/backlog.md`, pointing at the archived change.
