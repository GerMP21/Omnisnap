# Spec Delta

## Purpose

Measure how many of the Report-tier causes Omnisnap raises on real, held-out web pages are real cross-engine bugs, from labels made by a model and validated by the owner, and publish that precision with an honest measure of how much the labels can be trusted.

## ADDED Requirements

### Requirement: Every Report cause on the corpus is labelled

The corpus SHALL be the clean pages of held-out sites that share no domain or brand with the training sites. Every Report cause in every compared pair SHALL be labelled, together with a random sample of 200 Info causes. The sample's seed SHALL be recorded.

#### Scenario: A Report cause without a label

- **WHEN** the corpus is scored and one Report cause has no final label
- **THEN** the report gives no precision for the set, and names the cause that is missing a label

### Requirement: Labels use four categories defined in a guide

Each label SHALL be one of `bug`, `acceptable`, `capture` or `unclear`, as defined in `bench/labelling/GUIDE.md`.

Precision SHALL be `bug` divided by `bug` + `acceptable` + `capture`. `unclear` SHALL be counted apart.

#### Scenario: Counting categories

- **WHEN** a pair has 40 `bug`, 30 `acceptable`, 25 `capture` and 5 `unclear` Report causes
- **THEN** its precision is 40/95, its false alarms are 55, split 30 and 25, and 5 causes are shown as unclear

### Requirement: A model labels first and the owner's label is final

Each cause SHALL receive a model label with a reason, the model's id and the prompt's hash. The model SHALL see the packet only: never the tier score or another label.

The owner SHALL then confirm or change every label. A cause SHALL count only once the owner has done so.

#### Scenario: The owner changes a label

- **WHEN** the model labels a cause `bug` and the owner changes it to `capture`
- **THEN** the final label is `capture`, the model's label stays recorded, and the cause counts in the share the owner changed

### Requirement: Labels carry over to a rescoring of the same captures

When the same captures are scored again by a later build, a cause on the same page and engine pair, for the same element and with the same kinds, SHALL keep its labels. Only the other causes SHALL be labelled again by the model and reviewed by the owner. The report SHALL give how many labels were carried over and how many were made for it.

#### Scenario: A release that changed only triage

- **GIVEN** labelled captures, and a release that scores them again and keeps 400 of their causes unchanged while adding 30
- **WHEN** the labels are prepared for the release's report
- **THEN** the 400 keep their labels, only the 30 go to the model and the owner, and the report says 400 carried over and 30 new

#### Scenario: The same element with different kinds

- **WHEN** a rescoring gives a cause on the same element as a labelled cause but with different kinds
- **THEN** it is labelled again

### Requirement: Agreement is measured on a blind sample

Before reviewing, the owner SHALL label a random 10% of the causes, and at least 60, without seeing the model's labels.

The report SHALL give Cohen's kappa between the model and the owner on that sample, over the four categories and over `bug` against the rest. It SHALL also give the share of labels the owner changed in the non-blind review.

#### Scenario: Blind sample not done

- **WHEN** the owner has reviewed every cause but has not labelled the blind sample
- **THEN** the report gives precision, says the agreement was not measured, and gives no kappa

### Requirement: Labels measure only

Labelled real-site causes SHALL NOT be used to train the ranking model, to choose a threshold or `tier_tau`, or to set a rule's tier.

Sites SHALL be split into a development half and a held-out half by a hash of the domain. Triage changes may be informed only by development-half labels. The headline precision SHALL be the held-out half's.

#### Scenario: Exporting a training dataset

- **WHEN** `omnisnap-lab dataset` is run over bundles that include the labelled corpus
- **THEN** the labels are not read, and no row's label comes from them

#### Scenario: The published precision

- **WHEN** the report is written
- **THEN** it gives precision for the held-out half as the headline, and the development half and both halves together beside it

### Requirement: The published report shows the labels behind the number

The committed report SHALL give:
- Report-tier precision per engine pair, with Wilson intervals;
- false alarms per page, split into `acceptable` and `capture`;
- the real bugs found in the Info sample;
- the per-category counts;
- the agreement figures;
- the model id and the prompt hash.

The labels file SHALL be committed with the report. No crop or capture SHALL be committed.

#### Scenario: Checking a number against the labels

- **WHEN** someone recounts `bug` and the other categories for one pair from the committed `labels.json`
- **THEN** they get the counts and the precision in the report
