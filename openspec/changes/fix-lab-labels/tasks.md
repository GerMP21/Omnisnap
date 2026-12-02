# Tasks

## 1. Before changing anything

- [x] 1.1 Point backlog B15 and B20 at this change. Each **Status** line in `tasks/backlog.md` becomes "planned, OpenSpec change [`fix-lab-labels`](../openspec/changes/fix-lab-labels/tasks.md) for `v0.3.0-rc.1` (owner, 2026-11-29)". B15's line also says that its second success criterion (deduplicating the shipped output) is not in this change, with the owner's answer to design Open Question 1 once given. Verify: `grep -n 'fix-lab-labels' tasks/backlog.md` finds both lines, and `go test ./test/internals/` passes.
  Note 2026-11-30: done. B15's line says the change covers its criterion 1 and not criterion 2 (deduplicating the shipped output), pending the owner's answer to Open Question 1. `grep -n 'fix-lab-labels' tasks/backlog.md` finds `:701` and `:1001`; `go test ./test/internals/` passes.
- [x] 1.2 Record the "before" numbers for task 3.2: with the current exporter, run `go run ./cmd/omnisnap-lab dataset --bundles <the owner's mutant bundles> --group mut --label 1 --pair firefox --out <scratch>/before.csv --meta <scratch>/before-meta.json`, with the bundle list from the owner (design, Open Questions), in a scratch directory outside the repository. Count the mutant directories that have `findings.json` and no `labels.json`, and those whose `labels.json` has no `causes` key. Verify: the bundle list, the meta counts (`mutants`, `effective`, `pos`, `neg`) and the two directory counts are recorded in this task's line.
  Note 2026-11-30: the bundles are the 500 site directories of `crawl/crawl-out/` in the owner's working copy (git-ignored), passed one by one, since the exporter reads one level deep. They are the training set: with this exporter, `--group mut --label 1 --pair firefox` reproduces `crawl/ds/mut.csv` row for row (sorted `cmp`). Before: `mutants` 109, `effective` 109, `pos` 4693, `neg` 0 (`skippedDiverged` 68). Mutant directories: 272, of which 267 have `findings.json` and `labels.json`, 5 have neither (no baseline), 0 have `findings.json` without `labels.json`, and 113 have a `labels.json` with no `causes` key (68 effective, 45 ineffective). Every `findings.json` among those 113 has `nodeId`s and was written 0.3 to 47 s before its `labels.json`, the same `mutantFindings` call, so design decision 3's invariant holds for them.

## 2. Shadow-tree causes keep their positives (B15)

- [x] 2.1 Write the failing test first. `TestPositiveCausesInOneShadowTree` in `internal/groundtruth/label_test.go` builds a fixture with a host `my-card` whose `sr` children `div.a` and `div.b` have the host's selector. The clean diff's refs have a size cause on `div.a`, and a mutation changes `div.b`'s width. Assert that the size cause on `div.b` is positive, and that one on `div.a` in the mutant's diff is not. Verify: the test fails on today's code, which drops `div.b`'s cause as clean.
  Note 2026-11-30: `TestPositiveCausesInOneShadowTree` (host `my-card#host`, shadow children `div.a` and `div.b` with one selector). Run against today's rule (`CleanKeys` with the clean cause's `CauseKey`), it failed with "the mutated div.b's cause was dropped as already in the clean diff".
- [x] 2.2 Implement design decision 1 in `internal/groundtruth/label.go`: `CauseJoin.CleanCauses []CauseRef` replaces `CleanKeys`; `PositiveCauses` builds the identity set (`kinds|side|uid`) and the selector set; a mutated cause is mapped (side B through `RevPair`, side A as is) and excluded by identity, else by `CauseKey` when it has no node. Update `mutantFindings` (`cmd/omnisnap-lab/mutate.go`) to pass the clean diff's causes as refs. Verify: `go test ./internal/groundtruth/ -count=1` passes, task 2.1's test included; `TestPositiveCausesExcludesWhatTheCleanDiffAlreadyHad` (now with refs without nodes) and `TestPositiveCausesFallsBackToSelectors` pass unchanged in what they assert; `go build ./cmd/omnisnap-lab` succeeds.
  Note 2026-11-30: done. The exclusion is a `cleanSet` (`newCleanSet`, `has`) built from `CauseJoin.CleanCauses`; the same-engine match is now computed when there are clean causes too, not only when the label has positive uids. A side-B cause with a node but no captures to map it falls back to `CauseKey`. `mutantFindings` builds both ref lists with a new `causeRefs`. `go test ./internal/groundtruth/ -count=1` passes, with the two older tests asserting what they did (the first now passes its clean cause as a ref without a node); `go build ./cmd/omnisnap-lab` succeeds.
- [x] 2.3 Add the identity cases: the same element in both diffs (excluded), a side-A cause on a baseline node the clean diff had (excluded), and a side-B cause whose element the mutation removed (not excluded by identity). Verify: the three cases pass, and changing the identity key back to `CauseKey` makes the shadow-tree case fail.
  Note 2026-11-30: `TestPositiveCausesExcludesTheSameElement` (side B and side A on the same element are excluded; a clean cause on the other side or of other kinds is not), `TestCleanSetUnmatchedNode` (an added `div.c` with no clean match is not excluded by its host's selector; a ref without a node still is). With `identityKey` replaced by `CauseKey`, `TestPositiveCausesInOneShadowTree` fails.

## 3. Ineffective mutants are counted, not labelled uniformly (B20)

- [x] 3.1 Implement design decisions 2 and 3:
  - `LabelFile.Causes` becomes `*[]string`; `WriteLabels` writes `[]` for a non-nil empty `causes` and no key for nil;
  - `RowsFromBundleWithStats` treats a readable `labels.json` next to a mutant's `findings.json` as labelled (nil `Causes` reads as empty), with the invariant in a comment.

  Verify, with tests:
  - `TestWriteLabelsIneffective` asserts `"causes": []` when given an empty non-nil slice, and no `causes` key when given nil;
  - `TestWriteLabels` still writes identical bytes twice;
  - a new `TestDatasetIneffectiveMutantFromWriter` writes `labels.json` through `WriteLabels` (not by hand) for an ineffective mutant with two causes in its `findings.json`, and gets no rows, `mutants` 1 and `effective` 0;
  - a case with an old-style `labels.json` (no `causes` key) next to `findings.json` gives the same;
  - `TestDatasetMutantWithoutLabels` still exports with the uniform label;
  - `go test ./internal/groundtruth/ -count=1` passes, and the writer test fails on today's `labels.go`.
  Note 2026-11-30: done. On today's `labels.go` and `dataset.go`, `TestWriteLabelsIneffective/diffed` (`causes = "", want "[]"`), `TestDatasetIneffectiveMutantFromWriter` and `TestDatasetMutantWithOldLabels` (2 rows with label 1, `mutants` 0) failed; with the fix they pass. `TestWriteLabels` now also writes twice and compares the bytes; `TestDatasetMutantWithoutLabels` also asserts `mutants` 0. `go test ./internal/groundtruth/ -count=1` passes.
- [x] 3.2 Measure the effect on the existing bundles: rerun task 1.2's command with the new exporter into `<scratch>/after-*`. Verify: the after counts are recorded next to task 1.2's, with the number of mutants whose rows changed, and the change in `pos`. If `pos` moves by more than 2%, the numbers go to the owner for design Open Question 2 (retraining), and this task records the answer.
  Note 2026-11-30: after, on the same 500 directories and flags: `mutants` 199, `effective` 164, `pos` 232, `neg` 0 (`skippedDiverged` 68). 73 mutants lost all their rows (the firefox-pair mutants with no `causes` key), no other mutant's rows changed, and `pos` fell by 4461 (95%). That is over 2%, so the numbers went to the owner for Open Question 2; open until the answer is recorded here. Two facts for that answer: 232 positives is under success criterion 5's "≥ 300 positives", and the 68 effective mutants without a positive cause were labelled with the selector exclusion, so relabelling them with B15's fix (a rerun of `mutate` on fresh directories) could give some of them positives.
  Note 2026-12-02: **the owner's answer to design Open Question 2: retrain on the corrected labels.** The retrain is outside this change, which keeps the shipped model as it is (proposal, "Out of scope"; Workflow follow-up), and outside `v0.3.0-rc.1`. It is backlog B31, with these numbers: 232 positives against success criterion 5's 300, and the 68 effective mutants that need relabelling with a fresh `mutate`.

## 4. Specs, wiki and comments

- [x] 4.1 Update `specs/SPEC-ground-truth.md`:
  - §2: the B20 paragraph becomes the rule ("a diffed mutant always carries `causes`, empty when nothing is positive; the exporter counts every mutant with `labels.json` next to its `findings.json`");
  - the Labels bullet: the clean-diff exclusion compares the element by node identity, with selectors only for bundles without `nodeId`;
  - Decisions: a dated entry for both fixes, citing B15, B20 and task 3.2's counts.

  Verify: every requirement in `specs/mutant-labels/spec.md` has a counterpart in SPEC-ground-truth.md, and `grep -n 'B20' specs/SPEC-ground-truth.md` finds only the Decisions entry.
  Note 2026-11-30: §2's B20 paragraph is now the rule, the Labels bullet says how "already a cause" compares elements, the testing strategy names the new cases, the 2026-11-18 entry no longer calls B20 open, and Decisions has a 2026-11-30 entry with both fixes, the rejected alternatives and task 1.2/3.2's counts. `grep -n 'B20' specs/SPEC-ground-truth.md` finds only that entry (`:115`, `:117`).
- [x] 4.2 Update `docs/internals/Ground-Truth-and-the-Model.md`: how a mutant's causes are labelled (identity exclusion), what `labels.json` carries, the exporter's rule, and the new tests in its Tests section. Verify: `go test ./test/internals/` passes.
  Note 2026-11-30: the Labels paragraph explains the identity exclusion and B15; a new `labels.json` paragraph gives what it carries and the exporter's rule; "Why the model only ranks" says 4,461 of the 4,693 positives came from mutants with no positive cause; the Tests section names the five new tests. `go test ./test/internals/` passes. `internal/pipeline/findings.go` is also named by `CLI-and-Orchestration.md` and `Data-Contracts.md`, but its edit is a comment only, so neither changes.
- [x] 4.3 Repoint the five comments that cite `SPEC-ground-truth-mutant-policy.md` to `SPEC-ground-truth.md` §2 (design decision 4), unless another change already did. Verify: `git grep -n 'SPEC-ground-truth-mutant-policy' -- '*.go'` finds nothing, and `go vet ./internal/groundtruth/ ./internal/pipeline/` is clean.
  Note 2026-11-30: four were left (`labels.go:18` was repointed with task 3.1's edit): `label_test.go:271`, `internal/groundtruth/mutate.go:102`, `mutate_browsers_test.go:40`, `internal/pipeline/findings.go:28`. `git grep -n 'SPEC-ground-truth-mutant-policy' -- '*.go'` finds nothing; `go vet ./internal/groundtruth/ ./internal/pipeline/` (and with `-tags browsers`) is clean. `docs/status-2026-11-19.md:458` still links the old file; it is a dated status report, left as written.

## 5. Integration and hand-off

- [x] 5.1 CI on the pull request that carries this change: the unit jobs on Linux, Windows and macOS (they run `internal/groundtruth`), and `openspec validate fix-lab-labels --strict`. Verify: the run IDs are recorded in this task's line.
  Note 2026-12-02: CI 46888053326 on 2adff95 (PR #27) is green. `internal/groundtruth` passed in the unit jobs on Linux, Windows and macOS. `openspec validate fix-lab-labels --strict` passes.
- [x] 5.2 Hand off to `release-v0-3-0`: this change ships in `v0.3.0-rc.1`, which that change tags. It is lab tooling only, so the v0.3.0-rc.1 notes need no user-facing line. Verify: the hand-off is recorded in `release-v0-3-0`'s v0.3.0-rc.1 task as one of the changes v0.3.0-rc.1 carries.
  Note 2026-12-02: the hand-off is written under `release-v0-3-0` task 3.10: this change ships in `v0.3.0-rc.1`, it is lab tooling with no release-note line, and the retrain is B31.

## Workflow follow-up

- If the owner splits B15's shipped-output half into its own backlog item (design Open Question 1), that item gets its own change.
- A retrain on the corrected labels, if the owner asks for one (design Open Question 2), goes with the next planned training run, not this change.
- Archive the change once `v0.3.0` is out. B15 (lab half) and B20 then close in `tasks/backlog.md`, pointing at the archived change.
