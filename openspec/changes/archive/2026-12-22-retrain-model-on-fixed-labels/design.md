# Design

## Context

- `omnisnap-lab mutate --bundles <dir> --engines firefox` reloads each clean page in Firefox, injects seeded mutants (4 per page), captures and labels them next to the clean captures, and skips a page that already has mutants. The crawl's mutants from November sit in `crawl/crawl-out`.
- `omnisnap-lab dataset` exports rows from `findings.json` and `labels.json`. `tools/train.py` trains LightGBM with GroupKFold by site and writes the model, its metadata and the parity fixture.
- The shipped model's metadata: 4693 positives and 4644 negatives over 458 sites. At the rules' recall (0.647) it has 1.50 Report causes per clean page against the rules' 2.12. At 90% recall it has 5.57.

## Goals / Non-Goals

**Goals:** a like-for-like comparison the owner can decide from. **Non-goals:** changing the features, the training parameters or the gate; shipping without the owner's decision.

## Decisions

1. **A fresh copy, not the crawl in place.** `rsync --exclude='*~*'` copies the clean captures to `~/omnisnap-data/retrain-b31/bundles`. `mutate` then writes fresh mutants there, and the November data stays reproducible.
2. **Firefox only.** The corpus pair is Blink → Firefox (SPEC-ground-truth §2), and `dataset --pair firefox` keeps only those rows.
3. **Regenerate findings after the triage fixes.** `omnisnap-lab diff` rewrites the clean pages' `findings.json`, and each mutant's comparison is re-run, with the rc.2 code. Then the features match what ships.
4. **Compare on the same folds.** Both models are scored on the new dataset's site folds. The shipped model is scored as it is; the new one is cross-validated. Planted recall and control reports come from the planted pages as `train.py` reports them.
5. **Report, don't ship.** The result is a table in this change's tasks and in B31. The owner decides.

## Risks / Trade-offs

- [Sites changed since November, or block the lab] → `mutate` skips and reports failing pages; the counts say how many pages gave mutants.
- [Positives stay under 300] → reported as is; the gate then says the model cannot set the tier (it only ranks today), and the owner decides whether ranking still improves.

## Migration Plan

Nothing ships without the owner's decision. If the model ships, rollback is restoring the four model files.

## Open Questions

- Does the new model replace `gbdt.json`, and in which release? The owner answers from task 3.2's numbers.
