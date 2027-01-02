# Tasks

## 1. The rule and the guide

- [x] 1.1 Change the normative specs (design decision 1):
  - `SPEC-ground-truth.md`: in the Objective, labelled real-site causes measure precision only; add a "Labelled real-site precision" section; change the Boundaries "Never" line; add a Decisions entry with the owner's call of 2026-12-15 and why the PRD 1.4.0 withdrawal does not apply (one person, no guide, no agreement, labels used for tuning);
  - `SPEC-triage.md`, Boundaries;
  - `CAPABILITY-MAP.md`, the out-of-scope list.

  Verify: `grep -n 'human labels\|manual labels' specs/*.md` shows only the new wording, and `go test ./test/internals/` passes.
  Done 2026-12-22: the grep shows only the new Decisions entry (`SPEC-ground-truth.md`) and "manual labels for training" (`CAPABILITY-MAP.md`); the wiki tests pass.
- [x] 1.2 Write `bench/labelling/GUIDE.md` (the four categories, decision rules, and what to do when unsure) and `bench/labelling/prompt.md` (the model's instructions, the packet fields and the output line format). Verify: both files exist, and the prompt's output format is the one `label import` accepts (task 2.2's test uses the prompt's example line).
  Done 2026-12-22: the examples were chosen after viewing 78 development causes; the `bug` ones are planted pages (design decision 3's note). The labels in the examples are the agent's judgement, for the owner to correct.

## 2. The sample, packets, model labels and review

- [x] 2.1 Add `omnisnap-lab label export --set <dir> --bundles <dir> --out <dir>`. It draws the sample (design decision 9: 240 held-out and 60 development Report causes per pair, 100 held-out Info causes per pair, sizes as flags) and records the seed, and each stratum's sample and population sizes, in `labels.json`. It writes one packet per sampled cause: a JSON line with the finding id, pair, kinds, explanation and geometry deltas, plus two PNG crops with the element outlined. It writes no tier, score or other label. Verify: a unit test on a fixture bundle writes the expected packets, and asserts that no packet field contains the tier or the score. Unit tests of the draw: the same seed gives the same sample whatever the order of the findings; a small stratum is taken whole; removing or adding one cause changes at most one other place in the sample; a larger size keeps every cause of the smaller one.
  Done 2026-12-22: `TestExportWritesPacketsWithoutTheTier`, `TestTheSampleCanBeDrawnAgain`, `TestASmallGroupIsLabelledWhole`. Packets are keyed by a short id made from the cause's identity, and carry the finding id too. The two crops show the same columns at the same height.
- [x] 2.2 Add `omnisnap-lab label import --labels <jsonl>`. It rejects an unknown finding id, an unknown category, a missing model id or a wrong prompt hash, naming the line, and merges the rest into `labels.json`. Verify: unit tests cover each rejection, and an import of the prompt's example line.
  Done 2026-12-22: `TestImportModelLabels`, which takes the example line from `prompt.md`.
- [x] 2.3 Add `omnisnap-lab label review [--blind]` (design decisions 3 and 4): a page served on 127.0.0.1; random order with a recorded seed; keys 1 to 4 and Enter; an immediate write per decision; resume after a restart. The blind mode selects 10% of the sampled causes (at least 60) and hides model labels. Verify:
  - a test of the server checks that it binds only to 127.0.0.1, that a decision is written at once, and that the blind mode's responses contain no model label;
  - a manual review of five fixture causes, recorded in this task's line.
  Done 2026-12-22: `TestReviewIsLocalAndWritesAtOnce`. Manual review of five planted causes in a browser on a scratch copy: Enter does nothing in blind mode, the model's label is hidden, each key wrote to disk at once, the normal review refused to start before the blind sample was finished, and then showed the model's and the blind label.
- [x] 2.4 Add the dataset guard: a test asserts that `omnisnap-lab dataset` reads nothing under `bench/sets/real-sites/`. Verify: the test passes, and fails when a temporary change makes the exporter open that path.
  Done 2026-12-22: `TestDatasetIgnoresRealSiteLabels` in `cmd/omnisnap-lab` (a file in `internal/groundtruth` would block reusing captures); it failed with a temporary change that read `labels.json`.
- [x] 2.5 Document the label commands in `docs/internals/Benchmarks.md`, with the process diagram and the carry-over of task 2.6, and name every new file in `## Source files`. Verify: `go test ./test/internals/` passes.
  Done 2026-12-22.
- [x] 2.6 Carry labels over (design decision 8): `label export --labels <labels.json>` skips the causes whose label carries over (same page, pair, `side`, `nodeId` and kinds) and lists them, and `label import` and the scoring count carried and new labels apart. Verify: unit tests on a fixture with labels: an unchanged cause is skipped, a cause with changed kinds is exported, a cause that is gone or left the sample is kept but not counted, and the counts are right.
  Done 2026-12-22: `TestLabelsCarryOver`, and the second export in `TestExportWritesPacketsWithoutTheTier`.

## 3. Scoring with labels

- [x] 3.1 Add precision from labels per pair and half, with no pooled figure, estimated false alarms per page split by category (design decision 9), the sample and population sizes, the sites covered and the most causes from one site, the Info-sample counts, and the development and held-out halves (by domain hash) to `internal/bench`. Verify: unit tests reproduce the spec's "Counting categories" and "Estimating false alarms per page" scenarios, and give no precision when a sampled Report cause has no final label, naming it.
  Done 2026-12-22: `TestPrecisionCountsCategories` (40/95) and `TestEstimatedFalseAlarmsPerPage` (3.0 and 1.8).
- [x] 3.2 Add Cohen's kappa (four categories and binary) with the confusion table (design decision 7). Verify: unit tests against hand-computed values for a 3×3 and a 2×2 table, and the "not measured" case when the blind sample is missing.
  Done 2026-12-22: `TestCohenKappa` and `TestAgreementNeedsTheWholeBlindSample`.

## 4. Labelling the corpus

- [x] 4.1 Build `bench/sets/real-sites/set.json` from the held-out list (design decision 6), using `benchmark-mutation-recall`'s run-1 clean captures when present, otherwise a clean crawl in Chrome, Firefox and WebKitGTK. Verify: the set lists 150 or more sites, all absent from `assets/model/training-sites.txt`, and the halves' sizes are recorded in this task's line.
  Done 2026-12-22: 232 sites from run 1's clean captures, 110 in the development half and 122 in the held-out half; none is in the training list.
- [x] 4.2 Draw the sample, export the packets, and have the model label them following the prompt. Record the model id, the date, the seed, and each stratum's sample and population sizes in this task's line. Verify: `label import` accepts every line, and every exported cause has a model label.
  Done 2026-12-27: seed `real-sites-1`, model `claude-opus-5-6`, from run 1 of the recapture (241 sites). Sample and population: firefox held-out report 240 of 670; firefox development report 60 of 483; firefox held-out info 100 of 1084; webkitgtk held-out report 240 of 1316; webkitgtk development report 60 of 502; webkitgtk held-out info 100 of 1263. All 800 lines were accepted. A separate agent labelled them from the packets alone and reported nothing about the cases, so the session that works on triage has not seen the held-out half.
- [x] 4.3 The owner's blind pass (`label review --blind`), then the full review, development half first. Verify: every sampled cause has a final label, and the blind sample has 10% of them (at least 60). Record the hours spent in this task's line.
  Labelled 2026-12-27: 80 blind, then all 800. Checked again the same day, because the owner is not a frontend specialist: a model judged every cause from its crops before seeing any label (this session for the 120 development causes, a separate agent for the 680 held-out ones, so the triage session never saw them). The owner decided again on the 131 causes where its verdict differed, and changed 128, seeing the suggestion and its reason. The blind labels were not touched. Hours: about one in total, by the owner's estimate.

## 5. The report

- [x] 5.1 Score the corpus, and commit the report with `labels.json` under `bench/results/`: held-out precision per pair as the headline, the development half beside it, the sample and population sizes, estimated false alarms per page by category, Info-sample bugs, the blind kappa, the share changed, the labels carried over and made new, the model id and the prompt hash. No crop. Verify: a script recounts one pair's categories from `labels.json` and matches the report, and `git status` shows no PNG under `bench/`.
  The report must also say that there was this second look: how many labels it changed, and that the reviewer was the same model that labelled first, so the share of model labels the owner changed (162 of 800 before it, 50 after) is not evidence of agreement. Only the blind kappa is.
  Done 2027-01-02: `bench/results/2027-01-01-v0.3.1-real-sites/`, on the captures of 2026-12-29. 151 labels carried over and 649 were made new; the second look at those was by another model than the one that labelled first, and changed 28. `report.md` is generated, so the second look is told in the README, on the website's benchmarks page and in `Benchmarks.md`. The recount of the held-out Firefox pair matches.
- [x] 5.2 Replace the README's "Precision on real sites: not measured yet" row with rows that cite the report: held-out precision per pair and the blind kappa. Verify: the README test from `add-benchmark-harness` passes.
- [x] 5.3 Describe the labelled corpus, the process and the boundary in `Ground-Truth-and-the-Model.md` and `Triage.md` (the boundary). In `Ground-Truth-and-the-Model.md`, the dataset's "so precision is never reported" stays true for the training dataset, and it gains a pointer to the labelled corpus as the place precision comes from. Verify: `go test ./test/internals/` passes, and `grep -n 'precision is never reported' docs/internals/Ground-Truth-and-the-Model.md` shows the line with that pointer.
  Done 2026-12-22.
