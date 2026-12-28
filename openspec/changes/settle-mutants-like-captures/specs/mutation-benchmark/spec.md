# Spec Delta

## ADDED Requirements

### Requirement: A mutated page is loaded like a clean one

Before a bug is injected, the page SHALL be loaded and settled with the same steps, waits and reloads as a clean capture in the same engine.

#### Scenario: Content that arrives late in WebKitGTK
- **GIVEN** a page that adds a block 1 s after its load event
- **WHEN** the lab makes a clean capture and a mutant of it in WebKitGTK
- **THEN** both hold the block

#### Scenario: A network change while the page loads
- **GIVEN** a load in Chrome that loses a request to a network change
- **WHEN** the lab loads the page to inject a bug
- **THEN** the page is loaded again first, as for a clean capture

### Requirement: The answer key finds the element a cause is about

When a mutant is scored, each cause of the mutant's comparison and of the clean comparison SHALL be taken as being about the element it names in the runs that were compared, whichever run each of them is.

#### Scenario: The second run was compared
- **GIVEN** a baseline whose two runs number their nodes differently, and a comparison that used the second
- **WHEN** a mutant is scored
- **THEN** a cause on the injected element counts as positive, and a cause on the element that has the same number in the first run does not
