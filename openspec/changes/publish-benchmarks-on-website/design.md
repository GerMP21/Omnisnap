# Design

## Context

- **The site.** `tools/site/build.py` builds `omnisnap.org` from one release tag into `_site/`, with the Python standard library only. The pieces it builds:
  - the landing page, from `site/index.html` with `{{version}}`-style placeholders;
  - the docs, rendered by GitHub's API;
  - the demo, the schema list and the 404 page.

  `release.yml` runs on every pushed `v*` tag, publishes the release, then deploys the site from that tag. `deploy.yml` can also be started by hand for the latest release. `redesign-website` gave every page one header and footer (`page()`), light and dark themes, no JavaScript dependency and nothing loaded from third parties.
- **The reports.** Each committed report is `bench/results/<date>-<version>-<set>/report.json` (schema `bench-report/1`, `bench/report.schema.json`), with its `report.md` beside it. The JSON already carries:
  - every proportion as `{k, n, rate, low, high}`, the Wilson interval included;
  - each set's breakdowns, false alarms, stability and timing;
  - the machine, the engines with their versions, and the Omnisnap build (`version`, `commit`, `dirty`).

  The mutation set adds `cleanReport`, `byCategoryEngine` and `mutation`. `measure-real-site-precision` adds precision, the categories, kappa and the labelling model.
- **Where a report's version comes from.** `internal/bench/report.go` (`BuildInfo`) sets `omnisnap.version` to `git describe --tags` of the lab's commit, read when `bench run` or `bench score` writes the report. It is not read when the lab is built. A commit with a release tag on it gives exactly `vX.Y.Z`. Without the tag, the same commit gives `<previous tag>-<n>-g<hash>`.
- **The README** cites reports by metric path (`sets.<name>.metrics.recall.report`), and `test/internals/readme_test.go` compares its figures with the reports. The site follows the same convention.

## Goals / Non-Goals

**Goals:**
- The page's prose (how each set is made, what it does not measure, how Omnisnap is measured) is written by hand. Every number on the page, and every row of every breakdown, comes from a report when the site is built.
- What the site shows was measured with a release: the deployed one, or a named earlier one.
- Adding a newer report changes the site with no edit to it. Adding a new set needs one section of prose.
- The page reads well without JavaScript, in both themes, and at phone width.

**Non-Goals:**
- No new measurement. The page shows what the reports hold, and computes nothing new from them beyond choosing a report and formatting it.
- No history of results over time. Only the newest usable report per set is shown; older reports stay in the repository.
- No check that the measured commit's code equals the released commit's code. The version string is the check, and the publishing process keeps the two the same (decision 7).
- No change to the report format or the release workflows. The report's optional `capture` field comes from `reuse-benchmark-captures`.

## Decisions

### 1. A hand-written page template with metric-path placeholders, every report field rendered

The page source is `site/benchmarks.html`, written by hand like `site/index.html`. It holds the prose and placeholders the build resolves from the reports:

- `{{bench:<set>.<metric path>}}` is one figure. For example, `{{bench:planted-engines.metrics.recall.report}}` renders as "88/138 (63.8%, 95% CI 55.5–71.3%)". This is the README's metric-path convention, so the same path names the same figure in both places.
- `{{bench-results:<set>}}` is every result the set's report holds, in a fixed order, generated: the headline figures, then each breakdown present in the JSON as a chart and its table, then stability, timing, the inputs block and the missed cases. It walks the report, not a list, so a breakdown added to the format appears without editing the template. A field the build does not know how to render stops the build, so nothing is dropped silently.
- `{{bench-set:<set>}}` is the measured-with line: the release, the date, the machine, the engines and their versions, and the links to `report.md`, `report.json` and `set.json` at the tag.
- `{{bench-summary}}` is the summary table.

Each set's `<section>` declares two `data-` attributes: its headline metric path, and the reason to show when it has no usable report. A placeholder the build cannot resolve, other than a set with no usable report, stops the build.

*Alternatives:*
- Generate the whole page from the reports, with no prose. It is complete and never drifts, but it reads like `report.md`. It cannot say how answers are known or what a set cannot tell, and without that a figure like 88/138 means nothing to a visitor. This design keeps that completeness through `bench-results` and adds the prose around it.
- Keep the prose in each set's `set.json`. The manifest is read with unknown fields rejected and serves the harness, not the site.
- Copy the figures by hand. They would drift from the reports.

### 2. Which report is shown

The build lists `bench/results/*/report.json`, parses each, and accepts only `"schema": "bench-report/1"`. For each set (`sets[].name`):

1. it keeps the reports whose `omnisnap.version` matches `^v\d+\.\d+\.\d+(-(alpha|beta|rc)\.\d+)?$`, the release-tag form `build.py` already parses in `versions()`;
2. it shows the newest of those by `date`.

A report from a development build (`v0.3.0-10-g0c7ba42`) is skipped and stays in the repository as history; today's reports are all of this kind. A usable report with `omnisnap.dirty: true` stops the build, since a published number must come from a clean tree. The directory name is never parsed.

*Alternative:* fail on any development-build report. The repository already holds such reports, cited by the README, and they are legitimate history.

### 3. A result from an earlier release is shown and named

When a set's shown report has a version different from the deployed tag, its measured-with line names that release as earlier than the deployed one. The summary table and the landing block show the release beside each headline. Patch releases and manual redeploys then need no re-run of the long benchmarks (the mutation sessions take about two days, and precision needs labelling). The figures never claim to be the deployed release's own.

*Alternatives:*
- Fail the deploy unless every set has a report for the deployed release: every patch would need every benchmark re-run.
- Show "not measured for this release" with no figures: hides valid results behind a link.

### 4. "Not measured" is decided from the report, never defaulted

- A set with no usable report shows its section's `data-unmeasured` reason, and the summary row says "not measured yet".
- Within a report:
  - an absent `precision` reads "not measured: no labels";
  - `falseAlarms.cases == 0` reads "not measured: no control pages";
  - `runs == 1` makes stability read "not measured: one run".

  These are the same rules `internal/bench/markdown.go` uses, so the page and `report.md` agree.
- A missing proportion renders as "not measured", never as 0.

### 5. Charts as inline SVG, drawn by the build

Each breakdown renders a `<figure>`. It holds an SVG of horizontal bars, with the rate as the bar, the Wilson interval as a whisker and a 0–100% axis, and the `<table>` it is drawn from, which is the accessible form. A `figcaption` names the metric and the report. Colours are CSS custom properties, so both themes work. The SVG uses no script and no external reference.

*Alternatives:*
- A charting library: a dependency, and it would load from a third party or need vendoring.
- A canvas drawn by JavaScript: breaks the no-JavaScript requirement.

### 6. The landing block

`site/index.html` gains a "How Omnisnap is measured" section with a few hand-written sentences:
- planted bugs in every engine;
- bugs injected into real sites it was never trained on;
- confirmed Web Platform Tests;
- real-site causes labelled by a model and checked by a person.

Then a `{{measured}}` placeholder, which the build fills with each set's headline figure, the set's name and its release, and a link to `/benchmarks/`. A set with no usable report is listed as not measured yet. The landing page shows no figure that `/benchmarks/` does not.

### 7. The publishing process: benchmarks run on a local tag of the release

The release's own code is measured before it is published. `release.yml` publishes on any pushed `v*` tag, so the tag used for measuring must never leave the owner's machine.

```
 dev: fixes done, tree clean
   |
   | 1. git tag vX.Y.Z                     (local only; never pushed)
   v
 commit C carries vX.Y.Z  --> 2. build the lab; for each set, run the reuse
   |                              check (decision 9). It passes: bench score
   |                              the kept bundles. It fails: capture again
   |                              (bench run; mutation sessions, then score).
   |                              Labels carry over, new causes are labelled.
   |                              Each report says version vX.Y.Z, commit C,
   |                              dirty false, and names its capture build
   | 3. copy reports to bench/results/<date>-vX.Y.Z-<set>/,
   |    update the README rows, commit on dev
   | 4. git tag -d vX.Y.Z
   v
 merge dev into main (main has nothing dev lacks) --> merge commit M
   |
   | 5. git tag vX.Y.Z on M, push the tag
   v
 release.yml publishes vX.Y.Z --> deploy builds the site from M:
 the newest reports say vX.Y.Z, so the site shows this release's results
```

What each rule guards against:

- **Local only.** Pushing the tag in step 1 would publish a release from `dev` before any benchmark runs. Deleting a pushed tag afterwards does not undo the release or the packages.
- **Score before deleting the tag.** The version is read when the report is written (Context). A set scored after step 4 says `<previous tag>-<n>-g<hash>`, and the site skips it. This matters for the sets whose scoring is a separate step: mutation after its sessions, precision after labelling.
- **Check each report before committing.** Each `report.json` must have `omnisnap.version == "vX.Y.Z"` and `dirty == false`, and its capture builds must be clean.
- **Reuse only what the check allows.** A set is rescored from kept bundles only when the reuse check passes for every capture build its bundles name (decision 9). The check's output is kept with the release's notes in this step, so the owner sees why each set was or was not captured again.
- **Main has nothing dev lacks.** M's code is then C's plus the committed reports and README rows. The site checks only the version string, so a hotfix made on `main` and not merged into `dev` would ship code the benchmarks never ran. It goes into `dev` first.
- **Only the owner tags, deletes tags and pushes** (`AGENTS.md`, Git).
- **A patch release** that skips steps 1–4 deploys with the earlier release's reports, named as such (decision 3). With the reuse check, a patch release can also run steps 1–4 in hours instead of days when it changed nothing on the capture side.

The process goes into the wiki's `Release-Process.md`, as a step before tagging, and into `Benchmarks.md` "Publishing numbers".

*Alternatives:*
- Benchmark the published release after it ships, then commit the reports: the site would show the previous release's figures until a redeploy, and a release with regressions would already be out.
- Benchmark a release candidate (`-rc.N`) and ship the final: the report would name the rc, not the release people install.

### 8. Links point at the tag

Report, manifest, site-list and wiki links use `https://github.com/GerMP21/Omnisnap/blob/<tag>/...`, as the docs' repository links do. The page and the files it cites then come from one commit.

### 9. Captures are reused when the release changed nothing on the capture side

Capturing is the long part of a release's benchmark run: the mutation set's two runs take about two days, and new captures give new causes that need labels. So the release scores the kept bundles again with its own build when `omnisnap-lab bench reuse-check` passes on them, and captures again only the sets it fails on. The check, the capture build that every capture records and the report's `capture` field come from `reuse-benchmark-captures` (the owner's call on 2026-12-19, backlog B45, History ZANZIBAR-284). Labels carry over with the captures (`measure-real-site-precision`, design decision 8).

This change adds two things on top:
- **The process runs the check** in step 2 of decision 7, and keeps its output with the release's notes, so the owner sees why each set was or was not captured again.
- **The page names the capture build.** When a shown report's `capture` field names builds other than the scoring release, the measured-with line says "captured with" each of them by commit, and says when a build was stamped. A development build is never named as a release. A capture build from a modified tree stops the site build, like a scoring build from one.

*Alternative:* capture everything again at every release (decision 7 as first written, History ZANZIBAR-280): about two days of machine time and a labelling round per release, and it measures changed page content as well as changed code.

## Built differently (2026-12-24)

- **A separate module.** Reading and rendering the reports is `tools/site/bench.py`, not more of `build.py`, which was already long. `build.py` imports it.
- **Charts without a viewBox.** Positions across are percentages of the width, so the text keeps its size on a phone.
- **More section attributes.** Each `<section>` also carries its title, what it measures and its headline's label, so the summary, the landing block and the section share one source.
- **The WPT section exists before its set.** It reads "Not measured yet". Its headline path is checked when the first report arrives.
- **No published dataset has a section.** None of the papers' datasets can be used (`add-reference-benchmarks` task 1.1).
- **`command` is not shown.** It holds paths of the machine that ran it. The page links `report.json`, which has it.
- **Long tables scroll in their own box** above 40 rows (the mutation set lists over a hundred kinds of change).

## Risks / Trade-offs

- **[A report format change (`bench-report/2`) breaks the deploy]** → This is intended. The build names the file and the unknown schema, and the site keeps its previous deployment until `build.py` learns the new format.
- **[A release tag left behind in a report]**: a report measured on a local tag that was never released carries a release-looking version. → The process commits reports only for the release being made. A report whose version is later than the deployed tag stops the build, since the tag's tree cannot hold a later release's measurement.
- **[Pages age]**: reused captures of real sites can be months old. → Each report already gives its run dates, and the page shows them. A set whose captures are older than the owner wants is captured again by choice; the check only allows reuse, it never requires it.
- **[Code drift between C and M]** → Guarded by the process (main has nothing dev lacks), not by the build: the owner chose the string check. A tree comparison can be added later if this ever bites.
- **[A long page]** → A table of contents, as the docs pages have, and the summary table first, so a visitor can stop after it.
- **[Headline choice can flatter]** → Headlines are fixed in the template and reviewed like code. Where a set has halves, the held-out half's figure is the headline. Every breakdown is on the page regardless.
- **[Third-party names on the page]** → Only the link to `bench/sets/mutation/sites.json` and the counts. No picture of a third-party page is used: the reports hold none, and the spec forbids it.

## Migration Plan

- Archive `redesign-website` before applying, so that this delta lands on the redesigned site's spec.
- The page ships with the first release measured through decision 7. Until then every set reads "not measured yet", because today's reports come from development builds. So the page is not deployed before that release.
- Rollback means redeploying the previous tag: the page exists only in the build output.

## Open Questions

- The first mutation measurement (`benchmark-mutation-recall` task 3.4) was captured before capture builds were recorded. `reuse-benchmark-captures` stamps run 2 and run 1's 55 redone sites from the kept `e202b5f` lab, but run 1's other 245 sites cannot be stamped (their binary was overwritten). At the release, either run 1 is captured again, or run 2 becomes the scored run and run 1 the stability run. The owner decides when the release is prepared; the process and the page work the same either way.

- Which figure is the headline for the WPT and published-dataset sets depends on which datasets pass the licence spike in `add-reference-benchmarks`. The template's `data-headline` is set when that change is done. The mechanism does not change.
