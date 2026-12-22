# Proposal

## Why

A release is measured on a local tag of the release before it is published (`publish-benchmarks-on-website`, design decision 7). As written, every set is then captured again. For the mutation set that is two whole runs: run 2 of the first measurement took from 2026-12-17 19:22 to 2026-12-19 04:04, and run 1 needed a 6.5-hour redo. New captures also give new causes, which `measure-real-site-precision` has to label. The fixes made between a measurement and a release are usually in the comparison and the triage, and `bench score` already re-runs those on bundles on disk. The owner decided on 2026-12-19 that a release scores the kept captures again when it changed nothing on the capture side, and captures again only what it did change (backlog B45, History ZANZIBAR-284).

That needs to know which build captured each bundle, and today nothing records it: a report names only the build that scored it (`internal/bench/report.go`, `omnisnap`). The recording has to exist before the next captures are taken: the precision corpus, the WPT runs and any recapture of the mutation set. So it is its own change, applied now, and not part of the website change that is applied last.

## What Changes

- **Captures record the build that made them.**
  - The mutation sessions write the lab's build (version, commit, modified tree) into each site's `session.json`.
  - `bench run` writes it to `capture.json` inside its `bundles/`, where `bench score` reads it.
- **Reports name their capture builds.** `report.json` gains an optional `capture` list: each capture build with the number of cases it captured. It is left out when the scoring build captured everything, so the reports already committed stay valid `bench-report/1`. `report.md` names the capture builds under its version line.
- **`omnisnap-lab bench reuse-check --bundles <dir>`** decides whether kept bundles may be scored again by the current build. It passes only when, for every capture build the bundles name:
  - the build was clean;
  - the diff from its commit to `HEAD` touches no path listed in `bench/capture-paths.txt` (new);
  - each engine's version on this machine equals the one the bundles recorded.

  On failure it names each capture build and what blocked it. A test fails when the capture code imports a package the path list does not cover.
- **Scoring re-runs Omnisnap on every kept capture, mutants included.** Today `bench score` compares clean pages again, but reads a mutant's cross-engine diff and its positive causes from the `findings.json` and `labels.json` the lab wrote during the session, with that session's triage. A release that fixed triage would then report the old build's mutant recall under its own name. So `bench score` computes each mutant's diff and its positive causes with the scoring build, from the captures. The answer key stays as it was captured: which elements the mutation changed, and whether it was effective (`labels.json` `positives`, `positiveUids` and `effective`), which the set manifest is already built from.
- **Scoring runs sites in parallel on request.** Recomputing every mutant makes scoring a mutation run take 10 to 20 hours on one core. `bench score` and `bench run` take `--workers <n>` (1 by default, so published times stay comparable); the report is the same for any `n` apart from the times, and records `n` when it is more than 1.
- **`omnisnap-lab bench stamp --bundles <dir> --binary <path> [--sites <file>]`** records the capture build of bundles taken before this change, read from the lab binary's own build information. It refuses a binary built from a modified tree, and marks the record as stamped, not recorded at capture. This is how run 2 of the first mutation measurement and run 1's 55 redone sites can be reused: the lab built from `e202b5f` that captured them is kept read-only as `~/omnisnap-data/mutation/bin/omnisnap-lab-e202b5f`.
- **Out of scope**, in other changes:
  - the publishing process's reuse step and the page naming the capture build (`publish-benchmarks-on-website`);
  - labels carrying over to the same captures (`measure-real-site-precision`, design decision 8).

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `benchmark-harness`: captures record their build; a report names the builds that captured its bundles; kept captures are scored again only when the reuse check passes; older bundles can be stamped from the binary that captured them. The capability's main spec comes from `add-benchmark-harness`, which is archived first.

## Impact

- **Code:**
  - `internal/groundtruth/session.go`: `SessionRecord` gains the capture build;
  - `internal/bench`: `report.go` (the `capture` field), `markdown.go`, `scorebundles.go` (reading capture builds and engine versions), `mutation.go` (scoring a mutant from its captures), a new `reuse.go`;
  - `bench/report.schema.json`: the optional `capture` field;
  - `cmd/omnisnap-lab`: `session.go` and `bench.go` (recording the build, `bench reuse-check`, `bench stamp`), and `mutate.go`, which shares the mutant scoring with `bench score` instead of keeping its own copy;
  - `bench/capture-paths.txt` (new) and its coverage test.

  No new dependency. `git` is already required by `BuildInfo`.
- **Docs:**
  - `specs/SPEC-ground-truth.md`: the `capture` field, the reuse check and stamping;
  - the wiki: `Benchmarks.md` (the commands, the path list, the report field) and `Repository-Layout.md` (`bench/capture-paths.txt`), with new files in `## Source files`.
- **Other changes:**
  - `benchmark-mutation-recall`: its rule "a mutant counts as found by its label" now joins the scoring build's causes with the label's positive elements, instead of reading the causes the session wrote;
  - `publish-benchmarks-on-website` depends on this change and keeps only the process step and the page;
  - `measure-real-site-precision` carries labels over when the reuse check passes.
