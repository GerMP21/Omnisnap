# Tasks

## 1. The training site list and the exclusion

- [ ] 1.1 Generate `assets/model/training-sites.txt` from the owner's `crawl/crawl-sites.json`: registrable domains, sorted, one per line (design decision 1). Check that it covers every base site in the dataset metadata the shipped model was trained on. Verify: the file has as many lines as the crawl list has sites, and every one of the 320 training base sites is in it. Record both counts in this task's line.
- [ ] 1.2 Add `omnisnap-lab sites --exclude <file>`, which seeds the brand rule with the listed domains and rejects matches with the reason `training` (design decision 2). Verify: unit tests reject a listed domain and a different domain of a listed brand, both with `training`, and keep an unrelated domain.
- [ ] 1.3 Document the list and the flag. In `specs/SPEC-ground-truth.md` §3 and Boundaries, add "Always: keep `training-sites.txt` current with the shipped model; never benchmark on a listed site". Add the same to the wiki pages `Ground-Truth-and-the-Model.md` and `Triage.md`, which describe the model's provenance. Verify: `go test ./test/internals/` passes.

## 2. The held-out site list

- [ ] 2.1 Build `bench/sets/mutation/sites.json` with `omnisnap-lab sites --n 300 --exclude assets/model/training-sites.txt`, and keep the first 150 or more accepted sites. Verify: the file is versioned with its rejection reasons, and a script finds no domain in common with `training-sites.txt`.

## 3. The run

- [ ] 3.1 Add the per-site session (design decision 4): clean captures in Chrome, Firefox and WebKitGTK, then `mutate --engines firefox,webkitgtk --per-engine 12` on that site's fresh bundle, resumable. Verify: an interrupted run on three sites resumes without recapturing finished sites, and each site's mutants carry the same session date as its clean captures.
- [ ] 3.2 Add `omnisnap-lab bench mutation-set --bundles <dir> --out bench/sets/mutation/set.json` (design decision 5). Verify: a unit test on a fixture bundle with one effective and one ineffective mutant writes one `bug` case with the label's positive elements, counts the ineffective one, and writes the clean page's case.
- [ ] 3.3 Score mutant cases from `labels.json` `causes` in `internal/bench`: Report-tier found, Report-or-Info found, ineffective excluded. Verify: unit tests cover the spec's scenarios (Info-only positive, ineffective mutant).
- [ ] 3.4 Run the whole set twice on the maintainer's machine, then top up any operator under quota (design decision 3). Verify: every operator has at least 50 effective mutants in each pair, or the report marks it under quota with its count. Record the hours, the machine and the counts in this task's line.

## 4. The report

- [ ] 4.1 Score and commit the report under `bench/results/`: recall per pair, per operator and overall with Wilson intervals; ineffective counts; Report causes per clean page (unlabelled); stability; times; the site-list version, the training-list hash and the `mutate.js` hash. Verify: the report's `mutate.js` hash equals the one in `internal/groundtruth/inject/SHA256SUMS`, and `report.md` shows no precision for the set.
- [ ] 4.2 Add README rows that cite the report: real-site mutant recall per engine pair, and Report causes per clean page (unlabelled). Keep the "Precision on real sites" row as not measured. Verify: the README test from `add-benchmark-harness` passes.
- [ ] 4.3 Describe the mutation benchmark in `docs/internals/Benchmarks.md` and `Ground-Truth-and-the-Model.md`, and update `SPEC-ground-truth.md` §2 and Commands. Name every new file in a page's `## Source files`. Verify: `go test ./test/internals/` passes.
