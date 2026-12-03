# Tasks

## 1. Records

- [x] 1.1 Point backlog B31 at this change (in progress: measuring for the owner's decision, 2026-12-02). Verify: `grep -n 'retrain-model-on-fixed-labels' tasks/backlog.md` finds B31's Status line.
  - Note 2026-12-02: backlog Status lines point here.

## 2. Data

- [x] 2.1 Copy the crawl's clean captures to `~/omnisnap-data/retrain-b31/bundles` and run `omnisnap-lab mutate --bundles … --engines firefox` (design decisions 1 and 2). Verify: the run's summary line (pages, mutants, effective, labeled, failures) is recorded here.
  - Note 2026-12-02: Finished 2026-12-03: "mutate: 413 page/engine pairs, 1652 mutants, 1265 effective, 1265 labeled"; 44 pairs failed (sites changed: two runs disagree, mutation target not found, navigate timeouts) and were not retried.
- [x] 2.2 Once the triage changes of rc.2 are in the working tree (B28, B34), regenerate the clean pages' and mutants' `findings.json` with that code (design decision 3). Verify: every page directory's `findings.json` is newer than the code change; the command's counts are recorded.
  - Note 2026-12-02: 2026-12-03, lab rebuilt from the rc.2 tree: `omnisnap-lab diff --bundles bundles` rewrote the 457 clean pages (diff: 457 pages, 457 engine pairs). Mutants get their findings only from mutate, so a temporary helper re-ran the same compare and WriteFindings on all 1520 labelled mutants; 2,324 of their 2,340 positive cause ids still name a cause (16 no longer do and drop out). The planted golden pages were diffed in a copy (31 pages).
- [x] 2.3 Export the dataset (`omnisnap-lab dataset --group mut --label 1 --pair firefox` plus the clean and planted groups, as the shipped model's was built). Verify: the counts (`mutants`, `effective`, `pos`, `neg`, `skippedDiverged`, sites) are recorded, including whether positives reach 300.
  - Note 2026-12-02: As crawl/pipeline.py builds it (natural label 0, mut label 1 --pair firefox, planted -1, merged): 4,643 negatives (457 clean pairs), 1,273 positives from 847 mutants (694 effective), 29 planted rows; skippedDiverged 778 (673 mutants: the sites changed since the November baseline captures). Positives reach 300. The export names a mutant row's site after the mutant (as in November); a copy grouped by the base site (320 sites) was trained too.

## 3. Training and comparison

- [x] 3.1 Train with `tools/train.py --data … --models <scratch>` in a virtualenv with `tools/requirements.txt`. Verify: `gbdt-meta.json` in the scratch directory; training twice gives identical bytes.
  - Note 2026-12-02: Into ~/omnisnap-data/retrain-b31/model1 and model2 (venv, lightgbm 4.7.0, --parity in the scratch dir): identical gbdt.txt, gbdt.json and parity.json. assets/ and testdata/ untouched.
- [x] 3.2 Compare the new model with the shipped one on the same site folds and the planted pages (design decision 4): recall and false alarms at the rules' recall and at 90%, Report causes per clean page, ROC AUC, planted recall, control reports. Verify: the table is recorded here and in B31.
  - Note 2026-12-02: Same rows (base-site folds; the candidate out of fold, the shipped model as it is, which saw these sites' clean pages in training). ROC AUC shipped 0.870, candidate 0.966 (0.970 with mutant-slug folds). Caught / natural reported / per clean page: rules 866/1273 68.0%, 922/4643 19.9%, 2.02; shipped at the rules' recall 534 11.5% 1.17; candidate at the rules' recall 130 2.8% 0.28; shipped at 90% 1877 40.4% 4.11; candidate at 90% 356 7.7% 0.78. Planted (crawl/gate_planted.py on the re-diffed golden copy, its own taus): shipped 15/24 at the rules' recall, 22/24 at 90%; candidate 21/24 (misses 04-missing, 22-ellipsis, 28-table-layout) and 23/24 (misses 04-missing); 0 control leaks for both. The model still only ranks: no tier_tau.
- [ ] 3.3 The owner decides from 3.2 whether the new model ships, and in which release. Verify: the decision is recorded here and in B31 (History decision). If it ships: the four model files and the parity fixture are replaced, `go test ./internal/triage/` passes (`TestModelParity`), and the planted gates pass.
