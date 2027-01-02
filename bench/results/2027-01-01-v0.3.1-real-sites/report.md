# Omnisnap benchmark report

- Omnisnap: v0.3.1, commit `034f9a37f0121c81636ac51f38c3572322cc05bb`
- Date: 2027-01-01T22:15:48Z
- Command: `omnisnap-lab bench score --set /home/german/omnisnap-data/mutation-2026-12-29/set/real-sites --bundles /home/german/omnisnap-data/mutation-2026-12-29/run-1 --out /home/german/omnisnap-data/mutation-2026-12-29/report-real-sites --workers 1`
- Machine: linux/amd64, Intel(R) Core(TM) i5-8250U CPU @ 1.60GHz, 8 logical CPUs, 15740 MB, CI: no
- Engines: chrome (blink, 158.0.8127.36), firefox (gecko, 162.0.1), webkitgtk (webkit, 2.54.5)
- Runs per case: 1

## Set `real-sites` (version 1)

Manifest SHA-256 `231435c9bf4b55d819d40f71546acb0909110182da82969646fe1879bd8580e8`. 269 cases, 0 missing.

| Metric | First run | Worst run |
|---|---|---|
| Recall, Report tier | 0/0 | - |
| Recall, Report or Info | 0/0 | |
| False alarms | not measured: no control pages | |
| Report causes per page | 2303 over 269 pages, 8.56 per page | |
| Budget breaks | 0 | |
| Precision | per pair and half, below | |
| Stable cases | not measured: one run | |

### Precision on labelled causes

A random sample of the causes was labelled by a model, and the owner confirmed or changed every label. Precision is `bug` over `bug`, `acceptable` and `capture`; `unclear` is counted apart. The held-out half is the headline: triage work may look only at the development half. Pairs and halves are sampled at different rates, so there is no figure for them together. The intervals treat causes as independent, but causes of one page resemble each other, so the real uncertainty is somewhat larger.

| Half | Pair | Precision | Labelled | Sites (most from one) | bug | acceptable | capture | unclear |
|---|---|---|---|---|---|---|---|---|
| held-out | firefox | 16/215 (7.4%, 95% CI 4.6–11.8%) | 240 of 359 | 61 (20) | 16 | 119 | 80 | 25 |
| held-out | webkitgtk | 4/198 (2.0%, 95% CI 0.8–5.1%) | 240 of 1219 | 36 (83) | 4 | 168 | 26 | 42 |
| development | firefox | 0/56 (0.0%, 95% CI 0.0–6.4%) | 60 of 371 | 32 (10) | 0 | 24 | 32 | 4 |
| development | webkitgtk | 3/55 (5.5%, 95% CI 1.9–14.8%) | 60 of 354 | 42 (4) | 3 | 27 | 25 | 5 |

Estimated false alarms per page: the Report causes per page, times the share of the sample with that label.

| Half | Pair | Report causes per page | acceptable | capture |
|---|---|---|---|---|
| held-out | firefox | 2.72 | 1.35 | 0.91 |
| held-out | webkitgtk | 9.23 | 6.46 | 1.00 |
| development | firefox | 2.71 | 1.08 | 1.44 |
| development | webkitgtk | 2.58 | 1.16 | 1.08 |

**Real bugs the Report tier leaves out**, from a sample of the Info causes on held-out pages:

| Pair | Labelled | bug | acceptable | capture | unclear |
|---|---|---|---|---|---|
| firefox | 100 of 919 | 1 | 26 | 67 | 6 |
| webkitgtk | 100 of 1014 | 1 | 58 | 30 | 11 |

**How far the labels can be trusted**

- Cohen's kappa between the model and the owner, on 80 causes the owner labelled without seeing the model's label: 0.30 over the four categories, 0.09 over `bug` against the rest.
- Outside that sample the owner saw the model's label and changed 35/775 (4.5%, 95% CI 3.3–6.2%). This is not an agreement figure.
- Labels carried over from an earlier report: 151; made for this one: 649.
- Labelling model: claude-opus-5-6. Prompt and guide SHA-256: `3b91b79bf487368c98023336779777f8c16ff9a2a7df6a3e89803b9f58cee69c`.
- Sample seed: `real-sites-1`. `labels.json` SHA-256: `8c92695418a15c04595351270cfcd08f72fa52c7ff8d3dea0553a369f421b6f6`.

The blind sample, by the model's label (rows) and the owner's (columns):

| | bug | acceptable | capture | unclear |
|---|---|---|---|---|
| bug | 1 | 1 | 1 | 0 |
| acceptable | 2 | 29 | 3 | 0 |
| capture | 7 | 13 | 15 | 0 |
| unclear | 1 | 4 | 3 | 0 |

### Time per page

The diff-and-triage time includes reading the bundle from disk.

| Engine | Capture median | Capture p95 | Diff and triage median | Diff and triage p95 |
|---|---|---|---|---|
| chrome | 18270 ms | 39626 ms | - | - |
| firefox | 13882 ms | 28485 ms | 8242 ms | 31910 ms |
| webkitgtk | 18887 ms | 42842 ms | 8080 ms | 38567 ms |
| all | 16791 ms | 37696 ms | 8082 ms | 35305 ms |
