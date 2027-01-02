# Proposal

## Why

Comparing the same captures twice can name a cause differently. `internal/layoutdiff/analyze.go` builds the "only in one engine" and "children differ" causes by ranging over a Go map (`byParent`, line 410), and Go randomises map order on every run. Triage then groups similar causes and names each group after its head instance. When two instances tie on weight, visibility and height, as the slides of a carousel do, the head is whichever came first, so the group's id changes from run to run.

`reuse-benchmark-captures` task 3.3 found it. Scoring the mutants of the first mutation run again with the capture build's own code, 4 mutants differed from what their session had stored, each in one positive cause's id: `div#testimonial-carousel-slides-item-5` instead of `-item-3` on altervista.org, for example. Scoring altervista.org three times with the same binary gave the stored ids once and the other ids twice.

This breaks things that are meant to hold:
- **`omnisnap` itself:** the same page can name the same cause differently on two runs, so a cause's id is not a stable handle;
- **`benchmark-harness`, "Scoring is reproducible":** two scorings of the same bundles must give the same report apart from the date and the times;
- **stability between runs**, which matches Report causes across runs, and possibly a cause's tier when it depends on the head instance.

Three other places pick a result from map order: the table "columns" causes (`layoutdiff/tables.go:37`), and the dominant line height (`triage/kb.go:56`) and font (`triage/evidence/calibration.go:182`) when two candidates tie. Tracked as backlog B47.

## What Changes

- **Causes come out in document order.** The "only in one engine", "children differ" and "columns" causes are built by walking their parents in document order (node uid order), not in map order.
- **Ties pick the first candidate in document order.** The dominant line height and the dominant font take, among equal counts, the one met first in the tree.
- **A test guards the rule.** It lists every `range` over a map in the packages that turn captures into findings (`internal/layoutdiff`, `internal/triage`, `internal/triage/evidence`, `internal/pipeline`) and fails on one that is not marked as order-free with its reason.
- **Determinism tests** analyse and triage fixture captures with such ties many times, and fail when any run differs.
- **User-visible effect:** on pages with such ties, a cause's id and the order of causes can differ from earlier releases, once; from then on they are the same on every run. Planted gates and the ranking model's features are unchanged. The release notes say so.

## Capabilities

### New Capabilities

- `finding-determinism`: the same captures give the same findings on every run, and ties are broken by document order.

### Modified Capabilities

None. `benchmark-harness`'s "Scoring is reproducible" already requires this; this change makes the code meet it.

## Impact

- **Code:**
  - `internal/layoutdiff/analyze.go` and `tables.go`: parents in uid order;
  - `internal/triage/kb.go` and `internal/triage/evidence/calibration.go`: ties by first appearance;
  - new tests in those packages, and the map-range guard.
- **Docs:** `specs/SPEC-triage.md` (a determinism rule), the wiki pages on layout diff and triage, and the release notes of the next release.
- **Other changes:** `reuse-benchmark-captures` task 3.3 records its differences as this bug, and checks after this change that two recomputations of a run agree.
