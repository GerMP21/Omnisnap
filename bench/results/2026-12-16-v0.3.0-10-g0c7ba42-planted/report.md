# Omnisnap benchmark report

- Omnisnap: v0.3.0-10-g0c7ba42, commit `0c7ba422dd17b77686f9638f96efda46f12a9a5c`
- Date: 2026-12-16T09:46:16Z
- Command: `omnisnap-lab bench run --set bench/sets/planted --runs 2 --out /tmp/claude-1000/s/463594757008/scratchpad/clean/planted`
- Machine: linux/amd64, Intel(R) Core(TM) i5-8250U CPU @ 1.60GHz, 8 logical CPUs, 15740 MB, CI: no
- Engines: chrome (blink, 158.0.8127.36), firefox (gecko, 161.0.1), webkitgtk (webkit, 2.54.4)
- Runs per case: 2

## Set `planted` (version 1)

Manifest SHA-256 `51dfb5c137007eb88a17d6e83fafcd369b079a71f8ecaf85961fb1e29cafdad0`. 31 cases, 0 missing.

| Metric | First run | Worst run |
|---|---|---|
| Recall, Report tier | 24/24 (100.0%, 95% CI 86.2–100.0%) | 24/24 (100.0%, 95% CI 86.2–100.0%) (run 1) |
| Recall, Report or Info | 24/24 (100.0%, 95% CI 86.2–100.0%) | |
| False alarms | 1 over 31 cases, 0.03 per page | 1 over 31 cases, 0.03 per page (run 1) |
| Budget breaks | 0 | |
| Intent violations found | 6/6 (100.0%, 95% CI 61.0–100.0%) | |
| Precision | not measured: no labels | |
| Stable cases | 31/31 (100.0%, 95% CI 89.0–100.0%) | |

### Recall by engine pair

| | Report tier | Report or Info |
|---|---|---|
| firefox | 24/24 (100.0%, 95% CI 86.2–100.0%) | 24/24 (100.0%, 95% CI 86.2–100.0%) |

### Recall by category

| | Report tier | Report or Info |
|---|---|---|
| alignment | 2/2 (100.0%, 95% CI 34.2–100.0%) | 2/2 (100.0%, 95% CI 34.2–100.0%) |
| flex | 1/1 (100.0%, 95% CI 20.6–100.0%) | 1/1 (100.0%, 95% CI 20.6–100.0%) |
| grid | 1/1 (100.0%, 95% CI 20.6–100.0%) | 1/1 (100.0%, 95% CI 20.6–100.0%) |
| images | 2/2 (100.0%, 95% CI 34.2–100.0%) | 2/2 (100.0%, 95% CI 34.2–100.0%) |
| order | 1/1 (100.0%, 95% CI 20.6–100.0%) | 1/1 (100.0%, 95% CI 20.6–100.0%) |
| overflow | 3/3 (100.0%, 95% CI 43.9–100.0%) | 3/3 (100.0%, 95% CI 43.9–100.0%) |
| positioning | 1/1 (100.0%, 95% CI 20.6–100.0%) | 1/1 (100.0%, 95% CI 20.6–100.0%) |
| sizing | 2/2 (100.0%, 95% CI 34.2–100.0%) | 2/2 (100.0%, 95% CI 34.2–100.0%) |
| spacing | 3/3 (100.0%, 95% CI 43.9–100.0%) | 3/3 (100.0%, 95% CI 43.9–100.0%) |
| table | 1/1 (100.0%, 95% CI 20.6–100.0%) | 1/1 (100.0%, 95% CI 20.6–100.0%) |
| typography | 3/3 (100.0%, 95% CI 43.9–100.0%) | 3/3 (100.0%, 95% CI 43.9–100.0%) |
| visibility | 2/2 (100.0%, 95% CI 34.2–100.0%) | 2/2 (100.0%, 95% CI 34.2–100.0%) |
| wrapping | 2/2 (100.0%, 95% CI 34.2–100.0%) | 2/2 (100.0%, 95% CI 34.2–100.0%) |

### Recall by source

| | Report tier | Report or Info |
|---|---|---|
| planted | 24/24 (100.0%, 95% CI 86.2–100.0%) | 24/24 (100.0%, 95% CI 86.2–100.0%) |

### Recall by the engine the bug lives in

| | Report tier | Report or Info |
|---|---|---|
| gecko | 24/24 (100.0%, 95% CI 86.2–100.0%) | 24/24 (100.0%, 95% CI 86.2–100.0%) |

### False alarms by engine pair

| Pair | False alarms | Per page |
|---|---|---|
| firefox | 0 over 31 cases | 0.00 |
| webkitgtk | 1 over 31 cases | 0.03 |

### Time per page

The diff-and-triage time includes reading the bundle from disk.

| Engine | Capture median | Capture p95 | Diff and triage median | Diff and triage p95 |
|---|---|---|---|---|
| chrome | 1224 ms | 1548 ms | - | - |
| firefox | 1414 ms | 1882 ms | 240 ms | 411 ms |
| webkitgtk | 5184 ms | 5813 ms | 243 ms | 510 ms |
| all | 1449 ms | 5528 ms | 242 ms | 419 ms |
