# Spec Delta

## Purpose

Says that a page's Content Security Policy does not switch off what Omnisnap adds to the page in order to measure it, and that the policy still applies to the page itself.

## ADDED Requirements

### Requirement: Omnisnap's styles work under any policy

The styles that Omnisnap adds to a page, to normalise it, probe it, photograph it or inject a bug in it, SHALL take effect whatever Content Security Policy the page has, in every engine.

#### Scenario: A fixed header under a strict policy
- **GIVEN** a page 2400 px tall with a fixed header, served with `style-src 'self'`
- **WHEN** Chrome, Firefox and WebKitGTK capture it
- **THEN** the header appears once in each picture, at the top

#### Scenario: The font probe
- **GIVEN** the same page, with text
- **WHEN** it is captured with probes
- **THEN** the font probe's geometry is measured with the probe's font

#### Scenario: An injected bug
- **GIVEN** the same page
- **WHEN** the lab injects a bug that makes an element narrower
- **THEN** the element is narrower in the mutant's capture

#### Scenario: A page that answers to scrolling
- **GIVEN** the same policy, and a page whose script changes an element's inline height when it scrolls
- **WHEN** its joined screenshot is taken
- **THEN** the picture shows the element at the height that was measured

### Requirement: The policy stays in force for the page

Omnisnap SHALL NOT turn off or relax a page's Content Security Policy.

#### Scenario: The page's own inline style
- **GIVEN** a page served with `style-src 'self'` that also has an inline `<style>`
- **WHEN** it is captured
- **THEN** the inline style has no effect, as for a visitor

### Requirement: Nothing is left behind

After a probe, a joined screenshot or an injected bug is undone, the page SHALL have the styles it had before, including the ones it added itself through the same means.

#### Scenario: A page with its own constructed style sheets
- **GIVEN** a page that sets `document.adoptedStyleSheets`
- **WHEN** a probe is applied and reverted
- **THEN** the page's own sheets are still there, in the same order, and Omnisnap's is not
