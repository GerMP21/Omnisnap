# mutant-labels Specification

## Purpose
Defines how the ground-truth lab marks a mutated page's causes as positive, what a mutant's `labels.json` records, and how the dataset exporter turns those labels into training rows and counts.

## Requirements

### Requirement: The clean-diff exclusion compares elements, not selectors
A cause of a mutant's cross-engine diff SHALL be excluded as "already in the clean diff" only when the clean diff has a cause with the same kinds, on the same side, on the same element. When both causes carry node ids, "the same element" SHALL mean the same node of the clean capture (a side-B cause mapped through the clean-vs-mutant match, a side-A cause by its baseline node). The selector SHALL be compared only when a node id is missing.

#### Scenario: Two elements in one shadow tree
- **GIVEN** a component whose open shadow root holds `div.a` and `div.b`, both named by the host's selector `my-card`
- **AND** the clean diff has a size cause on `div.a`
- **WHEN** a mutation changes the size of `div.b`, and the mutant's diff has a size cause on `div.b`
- **THEN** that cause is positive, and the cause on `div.a` is not

#### Scenario: The same element in both diffs
- **GIVEN** the clean diff has a size cause on `p#t`
- **WHEN** the mutant's diff has a size cause on the same `p#t`
- **THEN** that cause is not positive

#### Scenario: A bundle without node ids
- **GIVEN** a mutant bundle whose `findings.json` causes have no `nodeId`
- **WHEN** it is labelled
- **THEN** the exclusion compares kinds and selector, as before this change

### Requirement: A diffed mutant records its positive causes, even when there are none
When the lab diffed a mutant, its `labels.json` SHALL carry a `causes` list, sorted, which is empty when no cause is positive. When the lab could not diff the mutant (no baseline capture, or the diff failed), `labels.json` SHALL carry no `causes` key. Two runs of the same label SHALL write identical bytes.

#### Scenario: An ineffective mutant
- **GIVEN** a mutant that moved nothing, diffed against a baseline
- **WHEN** the lab writes its `labels.json`
- **THEN** the file has `"effective": false` and `"causes": []`

#### Scenario: An effective mutant whose diff marks nothing
- **GIVEN** a mutant that changed its neighbourhood, but none of whose diff causes is positive
- **WHEN** the lab writes its `labels.json`
- **THEN** the file has `"effective": true` and `"causes": []`

#### Scenario: A mutant with no baseline
- **GIVEN** a page captured in one engine only
- **WHEN** the lab writes a mutant's `labels.json`
- **THEN** the file has no `causes` key, and no `findings.json` is written for the mutant

### Requirement: The exporter counts every labelled mutant and exports only its positives
`omnisnap-lab dataset` with group `mut` SHALL treat a mutant directory that has both `findings.json` and `labels.json` as labelled: it counts the mutant (`mutants`, and `effective` when it was effective) and exports only the causes `labels.json` lists, with label 1. A missing `causes` key there SHALL be read as an empty list. A mutant without `labels.json` SHALL keep the uniform `--label`, as before.

#### Scenario: An ineffective mutant written by the lab
- **GIVEN** an ineffective mutant whose `labels.json` was written by the lab's own writer, and whose `findings.json` has two causes
- **WHEN** the bundle is exported with `--group mut --label 1`
- **THEN** no row comes from it, and the metadata counts it in `mutants` and not in `effective`

#### Scenario: A mutant written before this change
- **GIVEN** a mutant directory written before this change, with `findings.json` and a `labels.json` that has no `causes` key
- **WHEN** the bundle is exported with `--group mut --label 1`
- **THEN** no row comes from it, and it is counted in `mutants`

#### Scenario: A mutant without labels.json
- **GIVEN** a mutant directory with `findings.json` and no `labels.json`
- **WHEN** the bundle is exported with `--group mut --label 1`
- **THEN** each of its causes is exported with label 1, as before, and it is not counted in `mutants`

### Requirement: The fix is measured on the existing bundles
Before the change is closed, the existing mutant bundles SHALL be exported with the exporter before and after the change, and the `mutants`, `effective`, `pos` and `neg` counts of both runs SHALL be recorded with the bundle list.

#### Scenario: Counts recorded
- **WHEN** the change's measurement task is done
- **THEN** its record gives both sets of counts and the number of mutants whose rows changed

### Requirement: A cause that names a container for its children counts as found
A cause with the kind `children-moved` or `children-differ` SHALL be positive when a direct child of its element is a positive element of the mutant, even when the element itself did not change. A cause that the clean cross-engine diff already had SHALL stay excluded. Other kinds of cause on that element SHALL NOT become positive by this rule.

#### Scenario: An item moved to the front of a flex container
- **GIVEN** a flex container with five items of the same size, that keeps its own size and place
- **WHEN** a mutation gives the last item `order: -1`, and the mutant's diff has one `children-moved` cause, on the container
- **THEN** that cause is positive

#### Scenario: The container already had the cause
- **GIVEN** the clean diff has a `children-moved` cause on the container
- **WHEN** the same mutation is labelled
- **THEN** that cause is not positive

#### Scenario: Another cause on the container
- **WHEN** the mutant's diff has a `text-shifted` cause on the container, whose own box did not change
- **THEN** that cause is not positive
