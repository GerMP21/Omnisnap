# Proposal

## Why

`omnisnap.org` is the first thing someone evaluating Omnisnap reads, and it says nothing about how accurate Omnisnap is. The measured results live only in committed reports under `bench/results/` and in the README's "Measured results" table, which has one line per figure.

Once the five benchmark changes are done, there will be a lot to explain:

- recall on planted bugs in every engine family, with a held-out half (`add-benchmark-harness`, `expand-planted-suite`);
- recall on bugs injected into held-out real sites, per engine and per operator (`benchmark-mutation-recall`);
- recall and false alarms on confirmed Web Platform Tests and any published dataset that passes its licence check (`add-reference-benchmarks`, left for after the next release by the owner on 2026-12-27);
- precision on labelled real-site causes, with a blind agreement figure (`measure-real-site-precision`).

A table row cannot say how each answer is known, what a set does not measure, or where Omnisnap is weak. The website should explain all of it, with every number traceable to a committed report and never typed by hand.

The figures must also describe the release people install. Today's reports were measured on a development build between releases (`v0.3.0-10-g0c7ba42`). The site's rule is that every version it shows names a release, and the owner plans to fix what the benchmarks find before the next release. So the results are measured on the release's own code: the benchmarks run on a local tag of the release before it is published.

Capturing again at every release would cost about two days of machine time for the mutation set alone, plus a labelling round for any new causes. The fixes between a measurement and a release are usually in the comparison and the triage, which scoring re-runs on bundles already on disk. So the release rescores the kept captures with its own build when it changed nothing on the capture side, and captures again only what it did change (the owner's call, 2026-12-19, backlog B45).

## What Changes

- **A benchmarks page at `/benchmarks/`** that shows **everything** the reports hold. It is built by `tools/site/build.py` from the reports committed at the deployed release's tag, using the newest report for each set. It has:
  - a summary table: every set, what it measures, its headline figure with a 95% interval, and the release it was measured with;
  - one section per set:
    - hand-written: how its cases are made, how their answers are known, and what it does **not** measure;
    - generated: every figure and every breakdown in the report, weak rows included. That covers:
      - recall at the Report tier and at Report or Info;
      - recall per engine pair, per category, operator or WPT area, per family and per half;
      - false alarms per page, or the unlabelled Report causes per clean page;
      - stability, time per page, the inputs block and the missed cases;
  - a precision section:
    - held-out Report-tier precision per engine pair, as the headline;
    - false alarms split into `acceptable` and `capture`;
    - the real bugs found in the Info sample;
    - Cohen's kappa on the blind sample, and the share of labels the owner changed;
    - the labelling model's id and the prompt's hash, with a link to the labelling guide;
  - the machine, the engines and their versions, and links to each `report.md`, `report.json`, set manifest and the methodology wiki page at the tag.
- **Charts drawn at build time** as inline SVG: each proportion as a bar with its interval, next to the table it is drawn from. No JavaScript and nothing from third parties.
- **What is not measured stays visible.** A set or metric without a report is shown as "not measured yet", with the reason. It is never shown as a placeholder number or left out.
- **The landing page** gains a short "How Omnisnap is measured" block: a few sentences on the benchmarks, one headline figure per set, and a link to `/benchmarks/`. The site nav gains "Benchmarks".
- **Results name a release, never a development build.** The site shows a report only if the version it was measured with is a release tag (`vX.Y.Z`, optionally `-alpha.N`, `-beta.N` or `-rc.N`).
  - Reports measured on development builds stay in the repository as history and are skipped.
  - A clean report measured with the deployed release is shown as this release's result.
  - A set whose newest release report is from an earlier release shows it and names that release. A patch release can then ship without re-running the long benchmarks.
  - A report marked as measured from a modified tree stops the build.
- **The publishing process is written down.** The owner tags the release locally on `dev` and never pushes that tag, since a pushed `v*` tag publishes a release. The owner then:
  1. runs and scores every benchmark while the local tag exists: a set whose captures pass the reuse check below is scored again from its kept bundles, and any other set is captured again;
  2. commits the reports;
  3. deletes the local tag and merges `dev` into `main`;
  4. tags the release again on `main` and pushes it.

  The release workflow then deploys the site with those reports. The steps go into the wiki's `Release-Process.md` and `Benchmarks.md`.
- **Captures are reused when the capture side is unchanged.** The process scores kept bundles again when `omnisnap-lab bench reuse-check` passes on them, and the page names the build that captured them when it is not the scoring release. The capture builds, the check and stamping come from `reuse-benchmark-captures`; labels carry over in `measure-real-site-precision`.
- **The build checks the numbers.** A report that cannot be read, has an unknown format, or was measured from a modified tree stops the build, and so the deploy. Tests build the page from fixture reports.
- **No third-party content.** No screenshots or crops of third-party sites appear, matching the benchmarks, which commit none. The real-site lists are linked, not reproduced.
- **Timing.** The page's first deploy needs the reports of the four benchmark changes under "Depends on". The Web Platform Tests set is not one of them. The first deploy of the page is the release that follows the owner's analysis and fixes, measured with the process above.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `website`:
  - adds the benchmarks page, the rule that its numbers come only from committed reports measured with a release, how unmeasured results are shown, the landing page's summary block and nav entry, and the ban on third-party content on the page;
  - changes "Versions on the site match the deployed release" so that a result measured with an earlier release may be shown, named as such.

## Impact

- **Code:**
  - `tools/site/build.py`: read the reports, render `/benchmarks/`, its SVG charts and the landing block;
  - `tools/site/test_build.py` and its `testdata/`: fixture reports and the checks;
  - `site/benchmarks.html` (new): the page's prose and placeholders;
  - `site/index.html` and `site/site.css`.

  The site build stays on the Python standard library only, as today. `deploy.yml` and `release.yml` need no change, since the reports are in the tag.
- **Docs:**
  - `specs/SPEC-website.md`: the pages table and the behaviour;
  - the wiki pages:
    - `Website.md`;
    - `Benchmarks.md` ("Publishing numbers": the release tag, the reuse check in the process, and the site reading the same reports as the README);
    - `Release-Process.md`: the benchmark run before a release, with the reuse check.
- **Depends on:**
  - the benchmark changes, each with its report committed: `add-benchmark-harness`, `expand-planted-suite`, `benchmark-mutation-recall` and `measure-real-site-precision`. `add-reference-benchmarks` was one of them until 2026-12-27, when the owner left it out of the next release;
  - `reuse-benchmark-captures`, archived first: the capture builds, the report's `capture` field and `bench reuse-check`;
  - `redesign-website` archived first, so that this delta applies to the redesigned site's spec.
