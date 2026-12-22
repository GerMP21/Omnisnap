# Spec Delta

## Purpose

Measure how many of the Report-tier causes Omnisnap raises on real, held-out web pages are real cross-engine bugs, from labels made by a model and validated by the owner, and publish that precision with an honest measure of how much the labels can be trusted.

## ADDED Requirements

### Requirement: A random sample of the corpus's Report causes is labelled

The corpus SHALL be the clean pages of held-out sites that share no domain or brand with the training sites.

For each compared pair, a random sample of 240 Report causes from the held-out half of the sites and 60 from the development half SHALL be labelled, together with 100 Info causes from the held-out half. A group with fewer causes SHALL be labelled whole.

#### Scenario: A group smaller than its sample

- **GIVEN** a pair with 45 Report causes in the development half
- **WHEN** the sample is drawn
- **THEN** all 45 are labelled, and the report says 45 of 45

#### Scenario: A sampled Report cause without a label

- **WHEN** the corpus is scored and one sampled Report cause has no final label
- **THEN** the report gives no precision for the set, and names the cause that is missing a label

### Requirement: The sample can be drawn again

The draw SHALL depend only on a recorded seed and on each cause's page, pair, element and kinds. A larger sample drawn with the same seed SHALL contain the smaller one.

#### Scenario: The draw is repeated

- **WHEN** the sample is drawn twice from the same causes with the same seed, listed in a different order
- **THEN** both draws hold the same causes

#### Scenario: The sample grows

- **GIVEN** a labelled sample of 240 causes
- **WHEN** the sample is drawn again with the same seed and a size of 400
- **THEN** it holds the 240 labelled causes and 160 new ones

### Requirement: Labels use four categories defined in a guide

Each label SHALL be one of `bug`, `acceptable`, `capture` or `unclear`, as defined in `bench/labelling/GUIDE.md`.

Precision SHALL be `bug` divided by `bug` + `acceptable` + `capture`. `unclear` SHALL be counted apart.

#### Scenario: Counting categories

- **WHEN** a pair's held-out sample has 40 `bug`, 30 `acceptable`, 25 `capture` and 5 `unclear` Report causes
- **THEN** its precision is 40/95, its false alarms are 55, split 30 and 25, and 5 causes are shown as unclear

### Requirement: A model labels first and the owner's label is final

Each cause SHALL receive a model label with a reason, the model's id and the prompt's hash. The model SHALL see the packet only: never the tier score or another label.

The owner SHALL then confirm or change every label. A cause SHALL count only once the owner has done so.

#### Scenario: The owner changes a label

- **WHEN** the model labels a cause `bug` and the owner changes it to `capture`
- **THEN** the final label is `capture`, the model's label stays recorded, and the cause counts in the share the owner changed

### Requirement: Labels carry over to a rescoring of the same captures

When the same captures are scored again by a later build, a cause on the same page and engine pair, for the same element and with the same kinds, SHALL keep its labels. Only the other causes in the new sample SHALL be labelled by the model and reviewed by the owner. A label whose cause is gone or no longer in the sample SHALL be kept and not counted. The report SHALL give how many labels were carried over and how many were made for it.

#### Scenario: A release that changed only triage

- **GIVEN** labelled captures, and a release that scores them again and whose sample keeps 570 labelled causes unchanged and has 30 without a label
- **WHEN** the labels are prepared for the release's report
- **THEN** the 570 keep their labels, only the 30 go to the model and the owner, and the report says 570 carried over and 30 new

#### Scenario: The same element with different kinds

- **WHEN** a rescoring gives a cause on the same element as a labelled cause but with different kinds
- **THEN** it is labelled again

### Requirement: Agreement is measured on a blind sample

Before reviewing, the owner SHALL label a random 10% of the sampled causes, and at least 60, without seeing the model's labels.

The report SHALL give Cohen's kappa between the model and the owner on that sample, over the four categories and over `bug` against the rest. It SHALL also give the share of labels the owner changed in the non-blind review.

#### Scenario: Blind sample not done

- **WHEN** the owner has reviewed every sampled cause but has not labelled the blind sample
- **THEN** the report gives precision, says the agreement was not measured, and gives no kappa

### Requirement: Labels measure only

Labelled real-site causes SHALL NOT be used to train the ranking model, to choose a threshold or `tier_tau`, or to set a rule's tier.

Sites SHALL be split into a development half and a held-out half by a hash of the domain. Triage changes may be informed only by development-half labels. The headline precision SHALL be the held-out half's. The halves and the pairs SHALL be reported apart and never added into one precision, because they are sampled at different rates.

#### Scenario: Exporting a training dataset

- **WHEN** `omnisnap-lab dataset` is run over bundles that include the labelled corpus
- **THEN** the labels are not read, and no row's label comes from them

#### Scenario: The published precision

- **WHEN** the report is written
- **THEN** it gives precision for the held-out half as the headline, with the development half beside it and no figure for both together

### Requirement: The report shows how the sample was drawn

The committed report SHALL give the size of each sample and of the group it was drawn from, the seed, the number of sites the sample covers and the most causes one site has in it. It SHALL say that the intervals treat causes as independent, though causes of one page resemble each other.

#### Scenario: Reading the precision of a pair

- **WHEN** someone reads a pair's held-out precision in `report.md`
- **THEN** they can see how many causes were labelled, out of how many, and from how many sites

### Requirement: The published report shows the labels behind the number

The committed report SHALL give:
- Report-tier precision per engine pair, with Wilson intervals;
- estimated false alarms per page, split into `acceptable` and `capture`: the group's Report causes per page times the share of its sample with that label;
- the real bugs found in the Info sample;
- the per-category counts;
- the agreement figures;
- the model id and the prompt hash.

The labels file SHALL be committed with the report. No crop or capture SHALL be committed.

#### Scenario: Estimating false alarms per page

- **GIVEN** a pair with 1,200 Report causes over 100 held-out pages, and a sample of 240 with 60 `acceptable` and 36 `capture`
- **WHEN** the report is written
- **THEN** it gives an estimated 3.0 `acceptable` and 1.8 `capture` false alarms per page

#### Scenario: Checking a number against the labels

- **WHEN** someone recounts `bug` and the other categories for one pair from the committed `labels.json`
- **THEN** they get the counts and the precision in the report
