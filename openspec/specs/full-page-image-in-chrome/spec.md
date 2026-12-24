# full-page-image-in-chrome Specification

## Purpose
Says what a page may notice while a full-page image of it is taken, so that the image shows the page as it was measured and not its answer to a window size that nobody sees.

## Requirements

### Requirement: Taking the image does not resize the page

A page SHALL NOT notice a change of window size while Omnisnap takes its full-page image, unless the page is wider than its window or the screen is scaled.

#### Scenario: A page that listens to its window's size
- **GIVEN** a page several screens tall that notes every `resize` event and every change of a width media query
- **WHEN** Omnisnap takes its full-page image, in any engine
- **THEN** the page has noted nothing

### Requirement: A fixed box that fades appears once

A fixed element SHALL appear once in a joined image, also when it or its content changes with a CSS transition.

#### Scenario: Buttons with a transition in a fixed box
- **GIVEN** a page several screens tall with a fixed box whose content has `transition: all .5s`
- **WHEN** Omnisnap takes its full-page image
- **THEN** the content appears once, on the first screen
