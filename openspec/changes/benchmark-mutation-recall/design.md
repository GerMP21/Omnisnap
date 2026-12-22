# Design

## Context

- **The mutation machinery** (`SPEC-ground-truth.md` §2). It is unchanged here:
  - `omnisnap-lab mutate` injects one mutant per scheduled seed. The operator is `ops[seed % 19]`, with seed = FNV-1a of `slug|engine|i`, and `--per-engine` defaults to 4.
  - The mutant is injected after the page settles, in the compared engine.
  - It is labelled by a same-engine diff (clean against mutated) and the target's neighbourhood.
  - `labels.json` lists `causes`, the finding ids it marks positive.
  - `mutate.js` is pinned by `internal/groundtruth/inject/SHA256SUMS`.
- **The crawl's sites.**
  - `omnisnap-lab sites` builds the crawl list from Tranco, with its filters (infrastructure, adult content, gambling, one site per brand, homepage checks).
  - The crawl used for training is in the owner's git-ignored `crawl/` directory: `crawl-sites.json` and `crawl-out`.
  - It fed both the model (320 sites with positives) and the novelty table `assets/model/fingerprints.json` (457 pages).
- **What went wrong last time.** 673 mutants were skipped in the 2026-12-03 retraining because the sites had changed since their November baselines.

## Goals / Non-Goals

**Goals:**
- A recall figure on real pages that neither the model nor the novelty table has seen.
- WebKit measured as well as Firefox.
- A run that can be repeated: same site list, same seeds, same script, with dates recorded.

**Non-Goals:**
- New operators, or a change to the labelling rule or `--require-effective`. All three are "Ask first", and none is needed.
- Mutating the baseline's engine (Blink). The labelling compares a mutated compared engine with a clean baseline. Blink-side bugs are covered by `expand-planted-suite`.
- Precision on real sites. Clean pages' causes are unlabelled, and `measure-real-site-precision` labels them.
- Retraining the model on the new mutants. Benchmark mutants are never used for training: training on them would end the hold-out.

## Decisions

1. **The training site list holds every site the crawl touched, not only the 320 with positives.**
   - The novelty table is built from all 457 crawl pages, so any crawl site has influenced the shipped ranking.
   - `assets/model/training-sites.txt` is generated once, from `crawl/crawl-sites.json`, as registrable domains, sorted with one per line. It is committed next to the model it describes.
   - A later retraining updates it in the same change that ships the model.
   - Rejected: the 320 positive sites only. That would leave sites that shaped the novelty feature inside the benchmark.

2. **Brand exclusion reuses the crawl list's brand rule.** `sites` already keeps one site per brand. `--exclude <file>` seeds that brand set with the listed domains before choosing, so a different domain of a training brand is rejected with the reason `training`.

3. **Operator coverage comes from volume, not from a new schedule.**
   - The seed scheme decides the operator, and changing it would change every existing mutant's identity.
   - The run raises `--per-engine` instead, to 12 on 150 or more sites, about 1,800 mutants per engine. It then checks the per-operator effective counts against the quota of 50.
   - Operators under quota are reported as under quota, and a second pass with more seeds per page (`i` continues from where it stopped) tops them up.
   - Rejected: choosing seeds per operator. It needs a scheduling change in `internal/groundtruth`, and the "same page and seed, same bug" rule would hold only within a new scheme.

4. **One session per site, and the whole run twice.**
   - A new lab step, run per site, captures the clean pages in Chrome, Firefox and WebKit and then runs `mutate` on that site's fresh bundle before going to the next site. It reuses the existing `crawl` and `mutate` code paths in sequence.
   - Both runs use the same site list and seeds. Run 2 is the stability measure (capability `benchmark-harness`), and a site whose content changed between runs shows up as unstable instead of corrupting labels.

5. **The set manifest is written after the run.**
   - A mutant's expected elements are only known once it is labelled.
   - `bench mutation-set --bundles <dir>` writes one `bug` case per effective mutant, with its label's positive elements as expected elements, the operator as category and the engine as family. It writes one case per clean page as well.
   - Scoring a mutant case joins the scoring build's causes with its label's changed elements, by exactly the labelling rule in `SPEC-ground-truth.md` §2. Its `labels.json` `causes`, written at capture, are no longer read by the report (`reuse-benchmark-captures`, design decision 5, 2026-12-19): a later build that scores kept captures reports its own triage.

6. **Clean pages are reported, not judged.** Real pages have real engine differences, and without labels nobody knows which Report causes on a clean page are wrong. The report gives the count per page under a name that says it is unlabelled (spec requirement), and leaves the judgement to `measure-real-site-precision`.

7. **Stability is read next to detection agreement, and the report is compact** (2026-12-21, after the first measurement).
   - 49.2% of cases were stable, yet 92.4% of mutants had the same Report outcome in both runs. Of 223 clean pages compared, 151 had a different structure in run 2, and 153 already differed between the two captures of one run.
   - This shows that instability goes with page changes. It does not prove the cause of each case, nor how much Omnisnap amplifies a small change.
   - The first `report.json` was 27 MB and `report.md` 5.6 MB, mostly repeated expected elements and one line per changed cause.
   - Rejected: scoring again to change the format, which takes over 9 hours. `bench render` reads the scores already written.

## Risks / Trade-offs

- [The labeller and the comparison share machinery: the tree match decides both "what the mutant changed" and "where the cause is"] → This is the existing, tested rule (B15, B20). The report states it, and the planted and reference sets do not depend on it.
- [Operators are synthetic: the 19 are realistic edits, not real engine bugs] → The report gives recall per operator rather than one blended number, and `add-reference-benchmarks` adds real engine differences.
- [Sites block automation or change daily] → Unreachable and diverged sites are listed with reasons. The site list is versioned, and each report says which sites it actually scored.
- [Many hours of the maintainer's machine] → The run is resumable as `crawl` and `mutate` already are, and the disk guard of §5 applies.
- [Third-party content] → Only domains, seeds, labels and the report are committed. Captures stay on the maintainer's disk.

## Migration Plan

Nothing to migrate. The training list is created from the existing local crawl (task 1.1), before the first benchmark site is chosen.
