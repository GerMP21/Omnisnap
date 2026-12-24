# Spec Delta

## ADDED Requirements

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
