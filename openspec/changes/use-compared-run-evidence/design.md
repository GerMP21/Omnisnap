# Design

## Context

`layoutdiff.PairRuns` picks the runs inside `pipeline.Run`. Its callers have loaded `<engine>-a.png` and `<engine>-a.probes.json.gz` before that, although `pipeline.Inputs` says they belong to "the two compared runs". The capture already writes both files for run b, in the CLI and in the lab.

On hostpoint.ch, ilmessaggero.it and proofpoint.com the runs differ by 24, 88 and 27 px in height, and the crops are off by about as much.

Measured on 2026-12-28 with a prototype outside the repository, development half, run 1:

| | Before | After |
|---|---|---|
| Report causes, Firefox | 483 | 460 |
| Report causes, WebKitGTK | 502 | 470 |
| "Drawn differently" alone | 299 | 244 |

59 causes go and 4 are new. Of the 120 labelled ones 10 go, all `capture`.

## Goals / Non-Goals

**Goals:**
- One choice of runs, used by everything that a comparison reads or shows.

**Non-Goals:**
- Changing how runs are chosen, or the dynamic masks.
- Pictures that do not match their own run's geometry (backlog B57).

## Decisions

### 1. The pipeline asks for the evidence after it chose the runs

`pipeline.Inputs` takes, per side, a function from a run (`a` or `b`) to its picture and probes, in place of the loaded values. `Run` calls it once, after `PairRuns`, and `Pair` carries the chosen runs. Only one picture per side is decoded, as today.

*Alternatives:*
- Export the choice and let each caller load the right files. There are two callers today, and a third could repeat the mistake.
- Load both runs. A full page can take 80 MB decoded, twice per side.

### 2. What else follows the chosen run

In the CLI: `shots` (path and size), the "page changed during capture" warning, the blocked hosts and the DOM audit. Capture time (`stats.ms`) stays run a's, because the benchmark's times are defined by it.

### 3. A missing file is no evidence

When the chosen run has no picture or probes, the comparison has none, as today for run a. It never falls back to the other run.

### 4. Labels made from a wrong picture are not carried over

The labelling flow gives the crops' runs in each packet and each label. A label with no recorded run is carried over only when the comparison uses run a on both sides. If the benchmark is captured again first, no label is carried over at all, and this rule only protects later releases.

## Risks / Trade-offs

- [A tool assumes that the picture is `<engine>-a.png`] → `shots.*.src` has always been the way to find it. The release notes say it.
- [Golden results change] → Two golden pairs choose run b (`python-org`/webkit, `stripe`/firefox). Their expected results are reviewed cause by cause, not regenerated blindly.
