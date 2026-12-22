# Proposal

## Why

Mutation testing is the only source of known bugs on **real** pages that Omnisnap has. `omnisnap-lab mutate` injects one realistic bug (19 operators) into a settled real page in one engine, and labels the causes it should produce. Today it serves training only, and three things keep its results from being a benchmark:

- **The sites overlap with training.** The shipped model was trained on mutants of 320 of the crawl's sites (`assets/model/gbdt-meta.json`). A recall measured on those sites measures the training data. The training sites are not even recorded in the repository: the crawl lives in the git-ignored `crawl/` directory.
- **Mutants are injected in Firefox only**, because the training corpus is one Blink-to-Firefox pair per page (`SPEC-ground-truth.md` §2). Recall on WebKit has never been measured on real pages.
- **The numbers exist but are not published.** The rules' recall on mutants (68.0% at the shipped tier) and the Report causes per clean page (2.02) are in the spec's Decisions as training evidence, with no report, no per-operator breakdown and no interval.

The README's "Precision on real sites: not measured yet: needs a crawl with injected bugs" names this gap.

## What Changes

- **A held-out set of real sites.**
  - At least 150 sites, chosen with `omnisnap-lab sites`' filters from the Tranco list.
  - No registrable domain or brand is shared with the training crawl.
  - The training crawl's domains are committed (`assets/model/training-sites.txt`), so the check can be repeated by anyone.
- **Mutants in both compared engines.** Firefox and WebKit, with the same 19 operators, the same seeded scheduling and the same pinned `mutate.js`. Enough mutants per page that every operator has at least 50 effective mutants in each engine pair.
- **Clean and mutated captures taken together.** Each site is captured clean and mutated in the same session, twice, so a site that changed between a baseline and its mutant cannot be miscounted. The 2026-12-03 retraining lost 673 mutants that way.
- **A benchmark set built from the run.** `omnisnap-lab bench mutation-set` writes the set's manifest from the bundles. Each effective mutant becomes a `bug` case, whose expected elements are its label's positive elements. Each clean page becomes a case whose Report causes are counted as "Report causes per clean page".
  - That count is not called a false-alarm rate: natural causes on real pages are unlabelled.
  - Ineffective mutants are counted and left out of recall.
- **Published results**, in a committed report (format from `add-benchmark-harness`):
  - Report-tier recall and Report-or-Info recall per engine pair, per operator and overall, with Wilson intervals;
  - Report causes per clean page;
  - stability over the two runs;
  - time per page.

## Capabilities

### New Capabilities

- `mutation-benchmark`: recall on bugs injected into real, held-out sites. This covers how sites are chosen apart from training, which engines are mutated, operator coverage, how a mutant counts as found, what is reported for clean pages, and the published report.

### Modified Capabilities

None. The `benchmark-harness` capability (change `add-benchmark-harness`) is used as it stands. The normative spec `specs/SPEC-ground-truth.md` §2 and §3 are updated in this change: benchmark mutants, held-out sites, and the training site list.

## Impact

- **Code:**
  - `cmd/omnisnap-lab`: `bench mutation-set`, and `sites --exclude <file>` to drop listed domains and their brands;
  - `internal/groundtruth`: brand matching reused for the exclusion.

  No change to `mutate.js`, to the operators or to the labelling rule. All three are "Ask first" in `SPEC-ground-truth.md`, and none is needed.
- **New files:**
  - `assets/model/training-sites.txt`: the training crawl's domains, from the owner's local `crawl/crawl-sites.json` and the dataset metadata;
  - `bench/sets/mutation/sites.json`: the held-out list, versioned with the rejection reasons, as `sites` writes it;
  - `bench/sets/mutation/set.json`, generated after the run;
  - the report under `bench/results/`.

  No captures are committed.
- **Machine time:** the run is long. It covers 150 or more sites × 3 engines × 2 runs, plus mutants, and needs the maintainer's machine for many hours, resumable as `mutate` already is. It does not run in CI.
- **Docs:**
  - `specs/SPEC-ground-truth.md` §2, §3, Boundaries and Commands;
  - the wiki pages `Ground-Truth-and-the-Model.md` and `Benchmarks.md`;
  - the README's "Measured results", which gains rows that cite the report.
- **Depends on:** `add-benchmark-harness`.
