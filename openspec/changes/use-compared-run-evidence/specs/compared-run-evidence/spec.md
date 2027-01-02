# Spec Delta

## Purpose

Says which of an engine's two runs the pictures, the probes and the page facts of a comparison come from, so that every element is looked up in the picture of the page it was measured on.

## ADDED Requirements

### Requirement: A comparison uses the evidence of the runs it compares

Every picture, probe and page fact that a comparison uses SHALL come from the same run as the geometry it compares, on each side. When that run has no picture or no probes, the comparison SHALL go on without them and SHALL NOT use the other run's.

#### Scenario: The second run is compared
- **GIVEN** an engine whose first run is 24 px shorter than its second, and a comparison that chooses the second
- **WHEN** an element that looks the same in both engines is compared
- **THEN** it has no "Drawn differently" cause

#### Scenario: The chosen run has no picture
- **GIVEN** a comparison that chooses a second run whose picture is missing
- **WHEN** the engines are compared
- **THEN** the result has its layout causes, and no cause or evidence taken from pictures

### Requirement: The report shows the pictures that were compared

`summary.json` SHALL name, and the HTML report SHALL show, the pictures of the runs that were compared, with their sizes.

#### Scenario: Boxes on the second run's picture
- **GIVEN** a comparison that chose the second run of the compared engine
- **WHEN** the report is opened
- **THEN** that engine's pane shows the second run's picture, and each box surrounds its element

### Requirement: Labelling crops show the compared runs

The crops given for labelling SHALL come from the runs that were compared. A label SHALL carry over to a later scoring only when its crops came from the runs that scoring compares.

#### Scenario: A label from another run
- **GIVEN** a label whose crops came from the first run, and a scoring that compares the second
- **WHEN** the labels are prepared
- **THEN** the cause is labelled again
