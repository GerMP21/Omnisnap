# Spec Delta

## ADDED Requirements

### Requirement: An element without a complete picture is not judged by its picture

When either engine's screenshot has no picture of a part of an element, Omnisnap SHALL NOT report a difference in how the element is drawn, and SHALL NOT use its pixels as evidence for or against another cause. The element's geometry SHALL still be compared.

#### Scenario: A box past the window's right edge
- **GIVEN** a page with the same red box at 1400 px in every engine, in a 1280 px wide window
- **WHEN** it is compared between Chrome and WebKitGTK
- **THEN** no cause says that the box is drawn differently

#### Scenario: A real move past the edge
- **GIVEN** the page above, with the box 100 px lower in WebKitGTK
- **WHEN** it is compared
- **THEN** the result has a cause for the moved box

#### Scenario: Pictures made before this rule
- **WHEN** a bundle captured by an earlier release is compared
- **THEN** its results equal those of that release's pictures, whose empty parts are white
