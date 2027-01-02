# Proposal

## Why

Precision on real sites has never been measured. The README says "**not measured yet**", and `SPEC-ground-truth.md` explains why: causes on real pages are unlabelled. The dataset treats them as positive-unlabelled, so "precision is never reported". Every other set gives recall, or a count of Report causes on clean pages, which cannot tell a real cross-engine bug from a false alarm.

The spec also rules out the obvious fix: "**Never:** use human labels as ground truth", because manual labels were "withdrawn as unreliable" (PRD 1.4.0). That withdrawal was about the layout-diff spike, rounds 1 to 4:
- one person labelled;
- there was no written guide and no agreement measure;
- the labels were also used to tune the rules they scored.

That is a reason to label carefully, not a reason never to measure precision.

The owner decided how labels are made (2026-12-15): **a multimodal model labels the causes, and the owner checks and validates each label.** On 2026-12-22 the owner chose to label a random sample of about 600 Report causes instead of all of them, once the first real-site measurement counted 4,713. This change builds that process and publishes precision from it. The labels are used only to measure: never to train, to tune thresholds or to set tiers.

## What Changes

- **A labelled real-site corpus.**
  - The clean pages of the held-out site list from `benchmark-mutation-recall` (`bench/sets/mutation/sites.json`, 150 or more sites, none used in training), captured in Chrome, Firefox and WebKit.
  - A random sample of 600 Report causes is labelled, 300 per engine pair: 240 from the held-out half of the sites and 60 from the development half (design decision 9).
  - A random sample of 200 Info causes is labelled too, to estimate the real bugs the Report tier misses.
- **Four label categories, with a written guide** (`bench/labelling/GUIDE.md`), each with worked examples:
  - `bug`: a visitor would see the page as broken or wrong in that engine;
  - `acceptable`: a real engine difference that is not a defect;
  - `capture`: an artefact of capturing, such as animation, lazy loading, rotating content or a consent banner;
  - `unclear`.
- **Model first, owner last.**
  - `omnisnap-lab label export` writes one packet per cause: crops of both engines around the element, the cause's kinds and explanation, and its geometry. It never includes the tier score or another label.
  - A multimodal model labels each packet following the guide and a committed prompt. The model's id and the prompt's hash are recorded with each label.
  - `omnisnap-lab label review` serves a local page where the owner sees the crops and the model's label with its reason, and accepts or changes it. The owner's label is final.
- **An honest agreement figure.** Before the review, a random 10% of the causes (at least 60) is labelled by the owner **without** seeing the model's label. Cohen's kappa between the model and the owner is computed on that blind sample. On the rest the owner sees the model's label, so agreement there is inflated by anchoring, and the report gives the share the owner changed instead.
- **A held-out half.**
  - Sites are split by a hash of the domain.
  - Triage work may look at the development half's labels only.
  - The headline precision is the held-out half's.
- **Published results** (format from `add-benchmark-harness`):
  - Report-tier precision per engine pair, with Wilson intervals;
  - the size of the sample and of the population it was drawn from;
  - estimated false alarms per page, split into `acceptable` and `capture`;
  - real bugs found in the Info sample;
  - the blind kappa and the share the owner changed;
  - per-category counts;
  - how many labels were carried over and how many were made for the report.
- **Labels carry over to the same captures.** When a release scores the kept captures again (`reuse-benchmark-captures`, backlog B45), a cause on the same element, page and pair with the same kinds keeps its labels. The sample is drawn so that a cause that did not change stays in it. Only new or changed causes go to the model and the owner, so a release does not need a whole labelling round.
- **The spec's rule changes from "never use human labels as ground truth" to "never train on, tune on or set tiers from labelled real-site causes: they measure precision only".**

## Capabilities

### New Capabilities

- `real-site-precision`: precision of the Report tier on real, held-out sites. This covers what is labelled and how the sample is drawn, the categories and the guide, the model-then-owner process, the blind agreement sample, the held-out half, the rule that labels never feed training or tuning, and the published report.

### Modified Capabilities

None among the OpenSpec capabilities. The normative project specs change in this change:
- `specs/SPEC-ground-truth.md`: Objective, a new section on labelled real-site precision, Boundaries, Commands, and a Decisions entry recording the owner's call and why the PRD 1.4.0 withdrawal does not apply;
- `specs/SPEC-triage.md`: Boundaries, "use human labels" becomes "train or tune on labelled real-site causes";
- `specs/CAPABILITY-MAP.md`: "manual labels as ground truth" in the out-of-scope list becomes "manual labels for training".

## Impact

- **Code:**
  - `cmd/omnisnap-lab`: `label export`, `label import` (the model's labels) and `label review` (a local page bound to 127.0.0.1);
  - `internal/bench`: scoring with labels, and Cohen's kappa.

  The lab calls no model service. Packets are files, and the model labels them outside the lab (design decision 2). The user binary does not change.
- **New files:**
  - `bench/labelling/GUIDE.md` and `bench/labelling/prompt.md`;
  - `bench/sets/real-sites/set.json` and `labels.json`, holding per cause the site, page, date, pair, finding id, selector, kinds, model label, model reason, model id, prompt hash, owner label, a blind flag and the date;
  - the report under `bench/results/`.

  No crops or captures are committed.
- **Owner time:** reviewing 600 Report causes and 200 Info causes, plus a blind pass over 10% of them. It can be stopped and resumed. The first plan was to review every Report cause, estimated at about 600 from 2.02 per clean page. The mutation benchmark's clean pages have 20.76 per page: 4,713 over 227 pages, 1,361 in Firefox and 3,352 in WebKitGTK (`bench/results/2026-12-21-v0.3.0-16-g0c1da82-mutation/report.md`).
- **Docs:**
  - the three specs above;
  - the wiki pages `Ground-Truth-and-the-Model.md`, `Benchmarks.md` and `Triage.md` (the boundary);
  - the README's "Precision on real sites" row, which finally cites a report.
- **Depends on:** `add-benchmark-harness`, and the held-out site list of `benchmark-mutation-recall` (its task 2.1). Its captures are reused when present.
