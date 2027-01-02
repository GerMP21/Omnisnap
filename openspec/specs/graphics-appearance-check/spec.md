# graphics-appearance-check Specification

## Purpose
Says which elements the appearance-only check compares pixel by pixel when their geometry matched, so a graphic drawn differently is reported even though no box moved.

## Requirements

### Requirement: Replaced and embedded graphics are compared
The appearance-only SSIM check SHALL compare every matched, visible, non-empty `img`, `svg`, `canvas`, `video`, `picture` and `iframe` element that has no geometric change and is not masked as dynamic. It reports an appearance-only cause when the best SSIM of the two crops is below 0.90.

#### Scenario: An image swapped in Firefox only
- **WHEN** the planted page `appearance-image-swap` is compared between Chrome and Firefox
- **THEN** the result has an `appearance` cause on the swapped `img`

### Requirement: Elements with a background image are compared
The check SHALL also compare an element whose capture marks a CSS background image (a computed `background-image` with at least one `url()` image or gradient function), under the same conditions and threshold. Before comparing, the boxes of the element's descendants that have their own text or are themselves compared graphics SHALL be painted out in both crops.

#### Scenario: A background image swapped in Firefox only
- **WHEN** a planted page whose `div` shows a different `background-image` in Firefox is compared between Chrome and Firefox
- **THEN** the result has an `appearance` cause on that `div`

#### Scenario: Text over a background image is not a cause
- **WHEN** a control page with a heading over a background image is compared in every engine
- **THEN** no `appearance` cause is reported on the element with the background image

#### Scenario: The same gradient in every engine is not a cause
- **WHEN** a control page with a gradient panel is compared in every engine
- **THEN** no `appearance` cause is reported on the panel

#### Scenario: Captures without the mark
- **WHEN** captures written before the mark existed are compared
- **THEN** no element is compared for its background image, and the results equal those of the previous release

### Requirement: The capture marks background images
A capture SHALL mark each element that has a background image with the optional node flag `bg`. The flag is optional in `https://omnisnap.org/schema/capture/1.json`, so every capture that validated before still validates.

#### Scenario: Marked element
- **WHEN** a page with `<div style="background-image: url(a.png)">` is captured
- **THEN** that node has `"bg": 1`, a node with only a `linear-gradient(...)` background also has `"bg": 1`, and a node with `background-image: none` has no `bg`
