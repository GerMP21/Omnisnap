# Tasks

## 1. The rule and the guide

- [ ] 1.1 Change the normative specs (design decision 1):
  - `SPEC-ground-truth.md`: in the Objective, labelled real-site causes measure precision only; add a "Labelled real-site precision" section; change the Boundaries "Never" line; add a Decisions entry with the owner's call of 2026-12-15 and why the PRD 1.4.0 withdrawal does not apply (one person, no guide, no agreement, labels used for tuning);
  - `SPEC-triage.md`, Boundaries;
  - `CAPABILITY-MAP.md`, the out-of-scope list.

  Verify: `grep -n 'human labels\|manual labels' specs/*.md` shows only the new wording, and `go test ./test/internals/` passes.
- [ ] 1.2 Write `bench/labelling/GUIDE.md` (the four categories, decision rules, and what to do when unsure) and `bench/labelling/prompt.md` (the model's instructions, the packet fields and the output line format). Verify: both files exist, and the prompt's output format is the one `label import` accepts (task 2.2's test uses the prompt's example line).

## 2. The sample, packets, model labels and review

- [ ] 2.1 Add `omnisnap-lab label export --set <dir> --bundles <dir> --out <dir>`. It draws the sample (design decision 9: 240 held-out and 60 development Report causes per pair, 100 held-out Info causes per pair, sizes as flags) and records the seed, and each stratum's sample and population sizes, in `labels.json`. It writes one packet per sampled cause: a JSON line with the finding id, pair, kinds, explanation and geometry deltas, plus two PNG crops with the element outlined. It writes no tier, score or other label. Verify: a unit test on a fixture bundle writes the expected packets, and asserts that no packet field contains the tier or the score. Unit tests of the draw: the same seed gives the same sample whatever the order of the findings; a small stratum is taken whole; removing or adding one cause changes at most one other place in the sample; a larger size keeps every cause of the smaller one.
- [ ] 2.2 Add `omnisnap-lab label import --labels <jsonl>`. It rejects an unknown finding id, an unknown category, a missing model id or a wrong prompt hash, naming the line, and merges the rest into `labels.json`. Verify: unit tests cover each rejection, and an import of the prompt's example line.
- [ ] 2.3 Add `omnisnap-lab label review [--blind]` (design decisions 3 and 4): a page served on 127.0.0.1; random order with a recorded seed; keys 1 to 4 and Enter; an immediate write per decision; resume after a restart. The blind mode selects 10% of the sampled causes (at least 60) and hides model labels. Verify:
  - a test of the server checks that it binds only to 127.0.0.1, that a decision is written at once, and that the blind mode's responses contain no model label;
  - a manual review of five fixture causes, recorded in this task's line.
- [ ] 2.4 Add the dataset guard: a test asserts that `omnisnap-lab dataset` reads nothing under `bench/sets/real-sites/`. Verify: the test passes, and fails when a temporary change makes the exporter open that path.
- [ ] 2.5 Document the label commands in `docs/internals/Benchmarks.md`, with the process diagram and the carry-over of task 2.6, and name every new file in `## Source files`. Verify: `go test ./test/internals/` passes.
- [ ] 2.6 Carry labels over (design decision 8): `label export --labels <labels.json>` skips the causes whose label carries over (same page, pair, `side`, `nodeId` and kinds) and lists them, and `label import` and the scoring count carried and new labels apart. Verify: unit tests on a fixture with labels: an unchanged cause is skipped, a cause with changed kinds is exported, a cause that is gone or left the sample is kept but not counted, and the counts are right.

## 3. Scoring with labels

- [ ] 3.1 Add precision from labels per pair and half, with no pooled figure, estimated false alarms per page split by category (design decision 9), the sample and population sizes, the sites covered and the most causes from one site, the Info-sample counts, and the development and held-out halves (by domain hash) to `internal/bench`. Verify: unit tests reproduce the spec's "Counting categories" and "Estimating false alarms per page" scenarios, and give no precision when a sampled Report cause has no final label, naming it.
- [ ] 3.2 Add Cohen's kappa (four categories and binary) with the confusion table (design decision 7). Verify: unit tests against hand-computed values for a 3×3 and a 2×2 table, and the "not measured" case when the blind sample is missing.

## 4. Labelling the corpus

- [ ] 4.1 Build `bench/sets/real-sites/set.json` from the held-out list (design decision 6), using `benchmark-mutation-recall`'s run-1 clean captures when present, otherwise a clean crawl in Chrome, Firefox and WebKitGTK. Verify: the set lists 150 or more sites, all absent from `assets/model/training-sites.txt`, and the halves' sizes are recorded in this task's line.
- [ ] 4.2 Draw the sample, export the packets, and have the model label them following the prompt. Record the model id, the date, the seed, and each stratum's sample and population sizes in this task's line. Verify: `label import` accepts every line, and every exported cause has a model label.
- [ ] 4.3 The owner's blind pass (`label review --blind`), then the full review, development half first. Verify: every sampled cause has a final label, and the blind sample has 10% of them (at least 60). Record the hours spent in this task's line.

## 5. The report

- [ ] 5.1 Score the corpus, and commit the report with `labels.json` under `bench/results/`: held-out precision per pair as the headline, the development half beside it, the sample and population sizes, estimated false alarms per page by category, Info-sample bugs, the blind kappa, the share changed, the labels carried over and made new, the model id and the prompt hash. No crop. Verify: a script recounts one pair's categories from `labels.json` and matches the report, and `git status` shows no PNG under `bench/`.
- [ ] 5.2 Replace the README's "Precision on real sites: not measured yet" row with rows that cite the report: held-out precision per pair and the blind kappa. Verify: the README test from `add-benchmark-harness` passes.
- [ ] 5.3 Describe the labelled corpus, the process and the boundary in `Ground-Truth-and-the-Model.md` and `Triage.md` (the boundary). In `Ground-Truth-and-the-Model.md`, the dataset's "so precision is never reported" stays true for the training dataset, and it gains a pointer to the labelled corpus as the place precision comes from. Verify: `go test ./test/internals/` passes, and `grep -n 'precision is never reported' docs/internals/Ground-Truth-and-the-Model.md` shows the line with that pointer.
