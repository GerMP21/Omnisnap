# Omnisnap benchmark report

- Omnisnap: v0.3.1, commit `034f9a37f0121c81636ac51f38c3572322cc05bb`
- Date: 2027-01-01T19:12:11Z
- Command: `omnisnap-lab bench score --set bench/sets/planted-engines --bundles /home/german/omnisnap-data/mutation-2026-12-29/planted-engines/bundles --out /home/german/omnisnap-data/mutation-2026-12-29/report-planted-engines`
- Machine: linux/amd64, Intel(R) Core(TM) i5-8250U CPU @ 1.60GHz, 8 logical CPUs, 15740 MB, CI: no
- Engines: chrome (blink, 158.0.8127.36), firefox (gecko, 162.0.1), webkitgtk (webkit, 2.54.5)
- Runs per case: 2

## Set `planted-engines` (version 1)

Manifest SHA-256 `167a5ce584206f14b37c934f248e4ba47663d7110f129a8d0bc76f1eaa84da8e`. 196 cases, 0 missing.

| Metric | First run | Worst run |
|---|---|---|
| Recall, Report tier | 88/138 (63.8%, 95% CI 55.5–71.3%) | 88/138 (63.8%, 95% CI 55.5–71.3%) (run 1) |
| Recall, Report or Info | 118/138 (85.5%, 95% CI 78.7–90.4%) | |
| False alarms | 23 over 196 cases, 0.12 per page | 23 over 196 cases, 0.12 per page (run 1) |
| Budget breaks | 10 | |
| Intent violations found | 12/15 (80.0%, 95% CI 54.8–93.0%) | |
| Precision | not measured: no labels | |
| Stable cases | 196/196 (100.0%, 95% CI 98.1–100.0%) | |

### Recall by engine pair

| | Report tier | Report or Info |
|---|---|---|
| firefox | 60/92 (65.2%, 95% CI 55.0–74.2%) | 80/92 (87.0%, 95% CI 78.6–92.4%) |
| webkitgtk | 58/92 (63.0%, 95% CI 52.8–72.2%) | 78/92 (84.8%, 95% CI 76.1–90.7%) |

### Recall by category

| | Report tier | Report or Info |
|---|---|---|
| appearance | 3/9 (33.3%, 95% CI 12.1–64.6%) | 6/9 (66.7%, 95% CI 35.4–87.9%) |
| flex | 9/12 (75.0%, 95% CI 46.8–91.1%) | 12/12 (100.0%, 95% CI 75.8–100.0%) |
| forms | 0/9 (0.0%, 95% CI 0.0–29.9%) | 9/9 (100.0%, 95% CI 70.1–100.0%) |
| grid | 6/9 (66.7%, 95% CI 35.4–87.9%) | 6/9 (66.7%, 95% CI 35.4–87.9%) |
| images | 6/9 (66.7%, 95% CI 35.4–87.9%) | 9/9 (100.0%, 95% CI 70.1–100.0%) |
| intent | 6/12 (50.0%, 95% CI 25.4–74.6%) | 12/12 (100.0%, 95% CI 75.8–100.0%) |
| multicol | 9/9 (100.0%, 95% CI 70.1–100.0%) | 9/9 (100.0%, 95% CI 70.1–100.0%) |
| overflow | 6/9 (66.7%, 95% CI 35.4–87.9%) | 6/9 (66.7%, 95% CI 35.4–87.9%) |
| positioning | 6/9 (66.7%, 95% CI 35.4–87.9%) | 6/9 (66.7%, 95% CI 35.4–87.9%) |
| sizing | 9/9 (100.0%, 95% CI 70.1–100.0%) | 9/9 (100.0%, 95% CI 70.1–100.0%) |
| sticky | 6/6 (100.0%, 95% CI 61.0–100.0%) | 6/6 (100.0%, 95% CI 61.0–100.0%) |
| table | 5/9 (55.6%, 95% CI 26.7–81.1%) | 5/9 (55.6%, 95% CI 26.7–81.1%) |
| transforms | 9/9 (100.0%, 95% CI 70.1–100.0%) | 9/9 (100.0%, 95% CI 70.1–100.0%) |
| typography | 3/9 (33.3%, 95% CI 12.1–64.6%) | 6/9 (66.7%, 95% CI 35.4–87.9%) |
| writing-modes | 5/9 (55.6%, 95% CI 26.7–81.1%) | 8/9 (88.9%, 95% CI 56.5–98.0%) |

### Recall by source

| | Report tier | Report or Info |
|---|---|---|
| planted | 88/138 (63.8%, 95% CI 55.5–71.3%) | 118/138 (85.5%, 95% CI 78.7–90.4%) |

### Recall by the engine the bug lives in

| | Report tier | Report or Info |
|---|---|---|
| blink | 29/46 (63.0%, 95% CI 48.6–75.5%) | 39/46 (84.8%, 95% CI 71.8–92.4%) |
| gecko | 30/46 (65.2%, 95% CI 50.8–77.3%) | 40/46 (87.0%, 95% CI 74.3–93.9%) |
| webkit | 29/46 (63.0%, 95% CI 48.6–75.5%) | 39/46 (84.8%, 95% CI 71.8–92.4%) |

### Recall by half

| | Report tier | Report or Info |
|---|---|---|
| development | 42/51 (82.3%, 95% CI 69.8–90.4%) | 48/51 (94.1%, 95% CI 84.1–98.0%) |
| held-out | 46/87 (52.9%, 95% CI 42.5–63.0%) | 70/87 (80.5%, 95% CI 70.9–87.4%) |

### False alarms by engine pair

| Pair | False alarms | Per page |
|---|---|---|
| firefox | 8 over 196 cases | 0.04 |
| webkitgtk | 15 over 196 cases | 0.08 |

### False alarms by half

| Half | False alarms | Per page |
|---|---|---|
| development | 19 over 74 cases | 0.26 |
| held-out | 4 over 122 cases | 0.03 |

### Time per page

The diff-and-triage time includes reading the bundle from disk.

| Engine | Capture median | Capture p95 | Diff and triage median | Diff and triage p95 |
|---|---|---|---|---|
| chrome | 999 ms | 5913 ms | - | - |
| firefox | 936 ms | 4169 ms | 88 ms | 251 ms |
| webkitgtk | 9166 ms | 12542 ms | 87 ms | 247 ms |
| all | 1169 ms | 10007 ms | 87 ms | 247 ms |

### Bugs missed in the first run

`pe-appearance-pixelated-gk`, `pe-appearance-pixelated-wk`, `pe-appearance-pixelated-bl`, `pe-appearance-svg-fill-gk`, `pe-appearance-svg-fill-wk`, `pe-appearance-svg-fill-bl`, `pe-flex-auto-margin-column-gk`, `pe-flex-auto-margin-column-wk`, `pe-flex-auto-margin-column-bl`, `pe-forms-button-padding-gk`, `pe-forms-button-padding-wk`, `pe-forms-button-padding-bl`, `pe-forms-input-width-gk`, `pe-forms-input-width-wk`, `pe-forms-input-width-bl`, `pe-forms-textarea-height-gk`, `pe-forms-textarea-height-wk`, `pe-forms-textarea-height-bl`, `pe-grid-track-sizing-gk`, `pe-grid-track-sizing-wk`, `pe-grid-track-sizing-bl`, `pe-img-object-fit-gk`, `pe-img-object-fit-wk`, `pe-img-object-fit-bl`, `pe-intent-form-edge-gk`, `pe-intent-form-edge-wk`, `pe-intent-form-edge-bl`, `pe-intent-icon-size-gk`, `pe-intent-icon-size-wk`, `pe-intent-icon-size-bl`, `pe-overflow-clip-gk`, `pe-overflow-clip-wk`, `pe-overflow-clip-bl`, `pe-pos-abspos-flex-gk`, `pe-pos-abspos-flex-wk`, `pe-pos-abspos-flex-bl`, `pe-table-border-collapse-wk`, `pe-table-colspan-gk`, `pe-table-colspan-wk`, `pe-table-colspan-bl`, `pe-type-balance-gk`, `pe-type-balance-wk`, `pe-type-balance-bl`, `pe-type-small-caps-gk`, `pe-type-small-caps-wk`, `pe-type-small-caps-bl`, `pe-wm-rtl-logical-gk`, `pe-wm-rtl-logical-wk`, `pe-wm-rtl-logical-bl`, `pe-wm-text-orientation-bl`
