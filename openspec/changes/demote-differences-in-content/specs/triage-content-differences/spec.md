# Spec Delta

## Purpose

Says when a cause is Info because the engines were given other content, because the element is hidden in both, or because the picture as a whole was displaced, and when it stays in Report.

## ADDED Requirements

### Requirement: A cause on an element with other text is Info

A cause SHALL be Info when each engine shows, inside the cause's element, a text that the other engine does not have there at all, shown or hidden, and the cause has no hard consequence. The order of the texts SHALL NOT count.

#### Scenario: Another headline
- **WHEN** a news card holds one headline in Chrome and another in Firefox, and is one line taller in Firefox
- **THEN** its cause is Info, and its title says that the text differs

#### Scenario: The same text wraps
- **WHEN** a card holds the same text in both engines and takes one more line in Firefox
- **THEN** its cause is Report

#### Scenario: Text that is missing
- **WHEN** a paragraph exists in Chrome and not in Firefox
- **THEN** its cause is Report

#### Scenario: Text only one engine has
- **WHEN** a card holds a line in Chrome that Firefox does not have, and everything Firefox shows is also in Chrome
- **THEN** its cause is Report

### Requirement: A cause on an element hidden in both engines is Info

A cause without a hard consequence SHALL be Info when its element is hidden in both engines. An element that is outside the page's canvas, or below the end of the picture, SHALL NOT count as hidden.

#### Scenario: A slide beyond the right edge
- **WHEN** a carousel's slide lies wholly beyond the page's right edge in both engines and is 35 px shorter in one
- **THEN** its cause is Report, because the carousel can bring it into view

#### Scenario: Seen in one engine
- **WHEN** an element is hidden in Chrome and shown in Firefox
- **THEN** its cause is not moved to Info by this rule

#### Scenario: A very long page
- **WHEN** a card 18,000 px down the page is 30 px taller in one engine, and the picture ends at 16,000 px
- **THEN** its cause is Report

### Requirement: A picture displaced with its surroundings is Info

A cause whose only kind is `appearance` SHALL be Info when the element's drawing is found higher or lower in the other engine's picture and the unchanged text around it is displaced by the same amount.

#### Scenario: The page had moved
- **GIVEN** a picture in which everything below a banner sits 50 px lower than the geometry says
- **WHEN** an unchanged card below the banner is compared
- **THEN** its cause is Info, and its title gives the 50 px

#### Scenario: Only the background is misplaced
- **WHEN** an element's background image is drawn 10 px lower in one engine and the text around it is in place
- **THEN** its cause is Report

### Requirement: Hard consequences are not moved

These rules SHALL NOT move a cause with a hard consequence out of Report.

#### Scenario: Clipped text that also differs
- **WHEN** a clipped box holds other text in each engine
- **THEN** its cause is Report
