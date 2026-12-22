# mutation-benchmark Specification

## Purpose
Measure recall on realistic bugs injected into real web pages that the ranking model never saw, in every compared engine, with results that anyone can trace to the sites, the seeds and the run.

## Requirements

### Requirement: Benchmark sites are disjoint from training sites

The repository SHALL list the registrable domains of every site the shipped model was trained on.

The mutation benchmark's sites SHALL be chosen with the crawl list's filters, and SHALL exclude every listed domain and every site of the same brand.

#### Scenario: A training site in the candidate list

- **WHEN** `omnisnap-lab sites --exclude assets/model/training-sites.txt` meets a candidate whose registrable domain is in the file
- **THEN** the candidate is rejected with the reason `training`, and the versioned output lists it

#### Scenario: Same brand, other domain

- **WHEN** a candidate is a different domain of a brand already in the training list
- **THEN** it is rejected with the reason `training`

### Requirement: Mutants are injected in every compared engine

The benchmark SHALL inject mutants in Firefox and in WebKit, and compare each one with a clean Blink capture of the same page from the same session.

Every operator SHALL have at least 50 effective mutants in each engine pair. The report SHALL give the count per operator and pair.

#### Scenario: An operator below its quota

- **WHEN** a run ends with fewer than 50 effective mutants of one operator in the WebKit pair
- **THEN** the report marks that operator's WebKit recall as under quota, and gives the count

### Requirement: Clean and mutated captures come from the same session

For each site, the clean captures in every engine and the mutants SHALL be taken in one session. The whole set SHALL be run twice.

A site whose clean captures differ between engines in node count by more than 20%, or that cannot be captured, SHALL be listed with the reason and left out of the set.

#### Scenario: A site that changed between runs

- **WHEN** a site serves different content in run 2 than in run 1
- **THEN** each run's mutants are scored against that run's own clean captures, and the site's cases are marked unstable in the report

### Requirement: A mutant counts as found by its label

An effective mutant SHALL count as found in the Report tier when at least one of its positive causes is in the Report tier, and found in Report or Info when any positive cause exists. Its positive causes SHALL be the scoring build's causes on the elements its `labels.json` marks changed, by the labelling rule in `SPEC-ground-truth.md` §2.

Ineffective mutants SHALL be counted and reported, and SHALL be left out of recall.

#### Scenario: An effective mutant with an Info-only positive

- **WHEN** an effective mutant's only positive cause is in the Info tier
- **THEN** it counts as missed for Report-tier recall and as found for Report-or-Info recall

#### Scenario: An ineffective mutant

- **WHEN** a mutant's label has `effective: false`
- **THEN** the report counts it among the ineffective mutants of its operator, and recall does not include it

### Requirement: Clean pages report unlabelled causes, not a precision

For the clean pages of the set, the report SHALL give the Report causes per page, per engine pair, named "Report causes per clean page (unlabelled)". The report SHALL NOT present this as precision or as a false-alarm rate.

#### Scenario: The Markdown report

- **WHEN** `report.md` is written for the mutation set
- **THEN** the clean-page row is named "Report causes per clean page (unlabelled)", and no precision is shown for the set

### Requirement: The published report can be traced to its inputs

The committed report SHALL name:
- the site list's version and its rejection counts;
- the training site list's hash;
- the engines and their versions;
- the date of each run;
- the `mutate.js` hash.

Recall SHALL be reported per engine pair, per operator and overall, with Wilson intervals.

#### Scenario: Checking the mutation script

- **WHEN** someone compares the report's `mutate.js` hash with `internal/groundtruth/inject/SHA256SUMS`
- **THEN** the two match for a report produced from an unmodified tree

### Requirement: The report separates page changes from detection changes

With two or more runs, the report SHALL give, besides the share of stable cases, the share of mutants with the same outcome (found or missed) in every run, for the Report tier and for Report or Info. `report.md` SHALL say that the sites are live and were captured again for each run.

#### Scenario: A page changed but the mutant was found in both runs

- **WHEN** a mutant is found in both runs and an unrelated Report cause on its page appears only in the second
- **THEN** the case counts as unstable, and its detection counts as the same in every run

### Requirement: The mutation report is compact and can be rendered again

A mutation set's `report.json` SHALL keep every case's score, and SHALL leave out the expected elements, which the set manifest holds. It SHALL keep at most the first 5 changes of an unstable case, with their total, and the count of every change by kinds. `report.md` SHALL summarise missing, unstable and missed cases once there are more than 10.

`bench render` SHALL write `report.md` again from `report.json` without bundles and without changing any score or the build the report names.

#### Scenario: Rendering a finished report

- **WHEN** `bench render` runs on a report this build wrote
- **THEN** `report.json` and `report.md` are byte for byte the same

#### Scenario: A report from a later format

- **WHEN** `report.json` holds a field the build does not know
- **THEN** `bench render` fails and leaves the files as they are
