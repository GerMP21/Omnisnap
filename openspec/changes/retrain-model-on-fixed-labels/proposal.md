# Proposal

## Why

Backlog B31. `fix-lab-labels` corrected two bugs in the lab's labels (B15's lab half, and mutants with no `causes` key). The shipped ranking model (`assets/model/gbdt.json`, trained 2026-11-19) learned from the old labels. On the old mutants the fix took the positives from 4693 to 232: most of the old positives were noise, and 232 is under SPEC-ground-truth's floor of 300. The owner decided to retrain (`fix-lab-labels` task 3.2). On 2026-12-02 the owner asked for the measurement before the stable: fresh mutants, a model trained on them, and its numbers next to the shipped model's. Whether the new model ships, and in which release, is the owner's call from those numbers (SPEC-ground-truth: shipping a model is "ask first").

## What Changes

- Fresh Firefox mutants of the 500 crawl pages are captured with the fixed labeller, in a copy of the crawl outside the repository (`~/omnisnap-data/retrain-b31/`), so the shipped model's data stays as it is.
- The clean pages' and the mutants' `findings.json` are regenerated with the code that ships in `v0.3.0-rc.2` (B28 and B34 change triage), so features and labels come from the shipped pipeline.
- The dataset is exported (`omnisnap-lab dataset`), a model is trained with `tools/train.py` in a scratch models directory, and it is compared with the shipped model on the same rows, cross-validated by site: recall at the rules' recall and at 90%, false alarms, Report causes per clean page, planted recall and control reports.
- The numbers go to the owner. Nothing in `assets/model/` changes unless the owner says so, in which case `gbdt.txt`, `gbdt.json`, `gbdt-meta.json`, the parity fixture and `omnisnap version`'s model line change together.

No spec requirement changes (`skip_specs`): the training procedure, the gate and the "ask first" rule are SPEC-ground-truth's as they stand.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None.

## Impact

- Data: `~/omnisnap-data/retrain-b31/` (a copy of `crawl/crawl-out`'s clean captures, 4.5 GB, plus the mutants). Live traffic to the 500 crawl sites while mutants are captured.
- Tooling: `tools/train.py` runs in a virtualenv with `tools/requirements.txt` (LightGBM 4.7.0, pinned).
- Code and `assets/model/`: only if the owner decides to ship the new model.
- Records: `tasks/backlog.md` (B31), SPEC-ground-truth's Decisions if the model ships.
