# Design

## Context

- `layoutdiff.Selector` names an element inside an open shadow tree by its outermost host (`element-selectors`). Distinct elements can therefore share a selector, and every list built from selectors can repeat one.
- Cause ids are already unique: `triage.BuildWithFeatures` appends `|2`, `|3` to an id it has seen (`group.go`). The ids carry the engine (`<slug>@<engine>|<kinds>|<selector>`), so the PR comment cannot key on them to fold one cause across browsers.
- The comment folds by `page slug + title + selector` (`comment.go`, `gatherPages`). That merges the same cause across browsers, which is wanted, and also merges two causes of one result inside one component, which is B15's bug.
- B15's lab half was fixed by `fix-lab-labels` (node identity for labels). This change covers the shipped output only.

## Goals / Non-Goals

**Goals:** each list of selectors names a selector once; the PR comment keeps two causes of one result apart; output is unchanged wherever no two elements share a selector. Besides shadow trees, two elements can share one only when a selector reaches its five-segment limit (`element-selectors`), and the same rule applies there.

**Non-goals:** new selectors that reach inside a shadow root (not possible with `querySelector`); changing triage grouping, tiers, ids or the model's features; a schema property for the shared selector.

## Decisions

1. **Dedup at the source, not in each consumer.** `instances` is deduplicated where triage builds it, the dynamic selectors in `topMasked`, the symptoms where layout-diff appends them. Every consumer (summary, findings, viewer, comment, wrappers) then sees one list. The alternative, deduplicating in each renderer, would leave `summary.json` repeating selectors.
2. **`count` stays the number of elements.** It feeds the viewer's "N instances" and the comment; changing it would hide that three elements are affected. The cap of 50 applies to distinct selectors.
3. **The comment keys a cause by its occurrence.** The key becomes `slug + title + selector + n`, where `n` counts the earlier Report causes of the same result with that title and selector. A single cause per (title, selector) keeps `n = 0`, so every comment on a page without such duplicates is unchanged, and the same cause still folds across browsers and hosts. Keying by cause id was rejected: ids carry the engine. One row with a count was the alternative the owner did not choose (2026-12-02).
4. **The viewer note is the only new text.** The viewer shows the note when `instances.length < min(count, 50)`. The comment needs no note: its two rows differ by their deltas.
5. **Schema descriptions only.** `instances`' description says "distinct selectors"; structure, `$id` and required fields stay, as CONVENTIONS ("Schema majors are never edited") allows only additions, and a description is neither.

## Risks / Trade-offs

- [A tool counted `instances` to get the element count] → `count` has always been that number; the notes say `instances` lists distinct selectors.
- [Two comment rows look like duplicates] → they show each browser's delta, which differs; the owner chose this over one row with a count.
- [The occurrence key pairs the wrong causes across browsers when engines order them differently] → causes are ordered by rank within a result, so the strongest pairs with the strongest; a mismatch shows the same two rows with their browsers swapped, which is no worse than before.

## Migration Plan

Ships in `v0.3.0-rc.2`. No user action. Rollback is a revert.

## Open Questions

None.
