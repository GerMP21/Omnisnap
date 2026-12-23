# Design

## Context

`PositiveCauses` (`internal/groundtruth/label.go`) maps each cause's element to the clean capture and accepts it when that element is in `PositiveUIDs`: elements in the target's neighbourhood whose own size or parent-relative position changed. Three kinds of cause name an element for what happened to its children: `children-moved`, `children-differ` and `columns`.

What the 222 missed `order` mutants look like (runs 1 and 2, captured 2026-12-16 to 2026-12-20, analysed with this build's `layoutdiff`):

| Count | Reason |
|---|---|
| 181 | `children-moved` on the target's container |
| 6 | the target is in a region masked as changing by itself |
| 7 | the target or its container was not found or not matched |
| 9 | siblings were resized too, so the moves are explained by the resize |
| 19 | no such cause, and at most one sibling moved in the first element with the target's selector (selectors can repeat, so this may be another element) |

B48's guess, that each item's move is explained by another's, holds for at most the 9.

## Goals / Non-Goals

**Goals:**
- A bug that Omnisnap reports on the container counts as found.

**Non-Goals:**
- A new cause kind for reordered items. At most 41 of 311 `order` mutants have no cause of their own today, for several reasons, so it would gain little and add causes on real pages.
- Retraining the ranking model with the new labels.

## Decisions

### 1. Accept the container only through its direct children

A cause with the kind `children-moved` or `children-differ` is positive when a direct child of its element is in `PositiveUIDs`. The clean comparison's causes stay excluded first, as today.

*Alternatives:*
- Put the container in `PositiveUIDs`: any cause on it would count, such as a width the mutation did not touch.
- Accept any ancestor: a cause far from the bug would count as finding it.

### 2. Leave `columns` out

A `columns` cause names a table for its cells, which are not its direct children. Task 1.2 counts how many mutants that would affect; it is a separate decision if the number matters.

## Risks / Trade-offs

- [The new rule flatters recall] → The measurement in task 1.2 lists the gain per operator, and a sample of ten newly accepted causes is checked by hand.
- [Old and new reports are compared] → The report's method page says when the key changed, and the figures to compare are the ones scored by the same build.
