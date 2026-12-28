# Design

## Context

- **What the spec says today.**
  - `SPEC-ground-truth.md`, Objective: "a known answer, produced without humans", and "Manual labels are not ground truth (withdrawn as unreliable, PRD 1.4.0)".
  - Its Boundaries: "**Never:** use human labels as ground truth".
  - `SPEC-triage.md`, Boundaries: "**Never:** … use human labels".
  - `CAPABILITY-MAP.md` lists "manual labels as ground truth" as out of scope.
- **What the spike found** (`spikes/layout-diff/README.md`, round 5).
  - Rounds 1 to 4 used one person's labels, with no guide and no agreement measure. The same labels were used to judge rule changes.
  - The labels, the labelling interface and every figure based on them were removed.
- **Where the causes come from.**
  - Each cause in `findings.json` has a finding id, kinds, explanation, `side` and `nodeId`, and the captures have screenshots. That is enough to crop each engine around the element.
  - The viewer (`internal/viewer`) renders reports for users. It is not a labelling tool and stays as it is.
- **The owner's decision (2026-12-15).** A multimodal model labels, and the owner checks and validates every label.
- **How many causes there are.** The mutation benchmark's clean pages have 4,713 Report causes over 227 pages: 1,361 in Firefox and 3,352 in WebKitGTK. The first plan assumed about 600. The owner chose a sample of about 600 (2026-12-22).

## Goals / Non-Goals

**Goals:**
- A precision figure for the Report tier on real, held-out pages, with its interval.
- A measure of how far the labels can be trusted, honest about anchoring.
- Labels that cannot leak into training or tuning.

**Non-Goals:**
- Recall on natural real-site bugs. Nobody knows every bug on a real page, so the Info sample only estimates what the Report tier leaves out. Recall comes from the mutation, planted and reference sets.
- A second human labeller (the owner's decision).
- Labelling causes for training. The ranking model keeps training on mutation positives only.

## Decisions

1. **Labels measure, and never train or tune.** The spec boundary changes to say exactly that. The mechanics keep it true:
   - labels live in `bench/sets/real-sites/labels.json`, never in a bundle, so `omnisnap-lab dataset` cannot meet them;
   - a test asserts that the dataset code does not read that path;
   - the held-out half's precision is the headline, and triage work may look only at the development half (the split is a hash of the domain, as in `expand-planted-suite`).

   This answers the spike's actual failure, labels used to judge the rules they had shaped, without giving up precision altogether.

2. **The lab never calls a model.**
   - `label export` writes packets: a JSON line per cause, plus two PNG crops (baseline and engine) around the element with a margin, the element outlined, the kinds, the explanation and the geometry deltas. It leaves out the tier, the score and any other label.
   - The model labels the packets outside the lab, following `bench/labelling/prompt.md` and the guide. It writes one JSON line per cause: label, reason, model id.
   - `label import` checks every line (a known cause, a known category, a model id, the prompt hash) and merges it.
   - Rejected: an API client in `omnisnap-lab`. It would add a dependency and a secret, and tie the process to one provider. Files work with any multimodal model, and the model id is recorded either way.

3. **The owner reviews on a local page.**
   - `label review` serves a page on 127.0.0.1. It shows both crops side by side and the cause's explanation, and, outside blind mode, the model's label and reason.
   - Keys 1 to 4 choose a category, and Enter accepts. Every decision is written to `labels.json` at once, so a review can stop and resume.
   - Order is random, with a recorded seed, so fatigue does not fall on one site.
   - Rejected: building this into the user viewer. The viewer is shipped to users, and labelling is lab material.

4. **Blind sample first, then review.**
   - `label review --blind` presents a random 10% of the sampled causes, and at least 60, with no model label shown. The owner labels them.
   - The normal review then covers every sampled cause. For the blind-sample causes it shows the owner's own blind label as well, and the owner's final label is the one that counts.
   - Kappa is computed between the model's label and the owner's blind label.
   - This is the one place the owner's judgement is not anchored by the model. The share changed in the normal review is reported, but it is not called agreement.

5. **Four categories, decided by what a site's visitor would see.**
   - `bug` means the page looks broken or wrong in that engine.
   - `acceptable` means a real engine difference a visitor would not call wrong: font rasterisation, native control styling, sub-pixel wrapping that changes nothing visible.
   - `capture` means the difference comes from capturing, not from the engine: animation, lazy loading, rotating or personalised content, consent banners, ads.
   - `unclear` is allowed, and is reported apart rather than forced.

   The guide gives at least three worked examples of each, taken from the development half, except those for `bug`: none of the 78 development causes looked at on 2026-12-22 was a clear bug, so they come from the planted suite until the review finds real ones.

6. **The corpus reuses the held-out sites.** It uses the site list from `benchmark-mutation-recall` task 2.1. When that change's run 1 exists, its clean captures are used, so no second crawl hits the same sites. Otherwise a clean crawl of the same list is taken in Chrome, Firefox and WebKitGTK.

7. **Cohen's kappa is computed in Go**, in `internal/bench`, over the four categories and over `bug` against the rest, with the confusion table in the report. It needs no dependency.

8. **Labels carry over when the same captures are scored again.** A release scores kept captures again with its own build when `bench reuse-check` shows it changed nothing on the capture side (`reuse-benchmark-captures`; the process in `publish-benchmarks-on-website`, design decision 9; the owner's call, 2026-12-19, backlog B45). The crops are then the same pixels, so a label still describes them.
   - A label carries over when the new scoring has a cause on the same page and engine pair, for the same element (`side` and `nodeId` in those captures), with the same kinds. It keeps its model label, model id, prompt hash and the owner's final label.
   - Any other cause that the sample takes is new: it is exported, labelled by the model and reviewed by the owner as in decisions 2 and 3. A label whose cause is gone, or is no longer in the sample, is kept in `labels.json` but not counted.
   - The blind sample and its kappa are carried over too. They are redone only when the guide or the prompt changes, since a new prompt hash means a new labelling run (Risks).
   - The report gives how many labels were carried over and how many were made for it.
   - Rejected: matching by finding id alone. The id comes from the scoring code, which is exactly what a release changes; the element in the captures does not.

9. **A stratified random sample of 600 Report causes, weighted to the held-out half.**
   - There are four strata: two engine pairs by two halves. Each pair gives 240 causes from the held-out half and 60 from the development half. A stratum with fewer causes is labelled whole.
   - The headline is the held-out half's precision per pair. At 240 causes its 95% interval is at most about ±6 points. An even split, 150 per stratum, would give about ±8 for the same work. The development half needs only enough causes for the guide's examples and for triage work.
   - Each half and each pair is reported apart, with no pooled figure. The strata are sampled at different rates, so adding their counts would give a wrong precision.
   - Causes are drawn, not sites, so a page with many causes weighs as much as it does in the population. Causes of one page resemble each other, and the Wilson interval treats them as independent, so the real uncertainty is somewhat larger. The report says so, and gives how many sites the sample covers and the most causes one site has in it.
   - The draw sorts a stratum's causes by the SHA-256 of the recorded seed, page, pair, `side`, `nodeId` and kinds, and takes the first ones. It does not depend on the order of the findings. After a rescoring, a cause that did not change keeps its place, so most labels carry over (decision 8). The 200 Info causes are drawn the same way, 100 per pair, from the held-out half.
   - False alarms per page are an estimate: the stratum's Report causes per page, times the share of its sample labelled `acceptable` or `capture`. The population is counted, not sampled.
   - Rejected: labelling all 4,713, about eight times the work, mostly to narrow the interval. Rejected: a cap of causes per page, which would leave out exactly the pages that raise the most causes and bias the precision.

## Risks / Trade-offs

- [One validator: the owner's judgement is the truth] → The guide fixes the categories. The blind kappa shows how far a different labeller (the model) agrees. Every label, with the model's reason, is committed, so anyone can disagree in public.
- [Anchoring on the model's label] → The blind sample measures agreement without it. The share the owner changed is reported as what it is.
- [The owner is not a frontend specialist] → A model judged every cause again from its crops, before seeing the labels, and the owner decided again where it differed (131 of 800; 128 changed). It is the same model that labelled first, so it can repeat its own mistakes and it pulls the final labels towards the model's. The report says so, and the blind labels and their kappa stay as they were.
- [Model labels drift with the model version] → The model id and the prompt hash are on every label. A new model means a new labelling run, recorded as such.
- [Crops of third-party pages] → Crops are not committed, only selectors, URLs, dates and labels. The owner keeps the packets locally.
- [A sample misses rare kinds of false alarm] → The report gives the sample and population sizes. If the interval is too wide to decide something, the sample grows by taking the next causes of the same order, and every label already made still counts.
- [Hours of owner review] → The review resumes after an interruption. The development half can be reviewed first, so the guide's examples come from it before the held-out half is touched.

## Migration Plan

Nothing to migrate. The spec boundaries change in the same change that builds the process (task 1.1), before any label exists.
