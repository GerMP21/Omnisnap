# Design

## Context

- Go randomises the order of `range` over a map on every run. In the code that turns captures into findings, four loops let that order reach the result:
  - `internal/layoutdiff/analyze.go:410` ranges over `byParent` (parent uid → elements only in one engine) and appends "only in" and "children differ" causes in that order;
  - `internal/layoutdiff/tables.go:37` ranges over `byTable` and appends one "columns" cause per table;
  - `internal/triage/kb.go:56` picks the dominant line height as the count with the largest weight; equal weights fall to map order;
  - `internal/triage/evidence/calibration.go:182` picks the dominant font the same way.
- Triage groups causes by signature (`internal/triage/group.go`) and names each group after its head: the instance with the largest weight times visibility, then the smallest `Y`. Equal on both, the head is the first instance, so the cause order above decides the group's id.
- Node uids are assigned in pre-order as `Prep` walks the capture (`layoutdiff/match.go`), so uid order is document order.
- The other map ranges in those packages either sort their result (`layoutdiff/intent.go`, `triage/novelty.go`) or only fill other maps (`triage/evidence/calibration.go:84`, `:88`, `mechanism.go`), and `kb.go:168` only validates. A scan with `go/types`, the same one the guard test of decision 3 runs, found them.

## Goals / Non-Goals

**Goals:**
- The same captures give the same findings on every run, in every pair.
- New code cannot bring map order back unnoticed.

**Non-Goals:**
- Changing which causes are found, their tiers or their kinds, apart from the ties above.
- Stable ids across different captures of the same page. Ids still name the element, so they change when the page does.

## Decisions

### 1. Walk parents in uid order

`analyze.go` and `tables.go` collect the map's keys, sort them ascending, and append causes in that order. Uid order is document order, so the causes come out top to bottom, as the rest of `Analyze` already emits them.

*Alternative:* sort `res.Causes` at the end of `Analyze`. It would reorder causes that are already in a meaningful order, and every consumer reads them in order.

### 2. Ties fall to the first candidate met

The dominant line height and font keep, beside each count, the position at which its key was first met in the walk, and among equal weights or counts the smallest position wins. The walk is the tree's own order, so the choice is the first in document order.

*Alternative:* break ties by the key's string. Deterministic, but it would pick by spelling (`"1.2"` before `"normal"`), not by what the page shows first.

### 3. A guard test for map ranges

A test parses and type-checks the four packages with `go/types` (standard library), finds every `range` over a map, and fails on one whose line, or the line before it, has no `// order-free:` comment with a reason. Each existing order-free loop gets that comment. The test names the file and line it rejects.

*Alternatives:*
- A linter: a new dependency, and none is in the build today.
- Relying on review: the four loops above passed review.

### 4. Determinism tests run the analysis many times

Map order is random per range, so one run proves nothing. The tests build fixture captures with the ties above (parents with only-in children, carousel-like groups with equal weight and height, equal line heights and fonts) and run the analysis and triage 50 times, failing on any difference. Without the fix, a 50-run test on two or more buckets fails with near certainty.

## Risks / Trade-offs

- [Ids change once on pages with ties] → Expected and stated in the release notes; after this change they no longer change between runs.
- [The guard rejects a legitimate loop] → The `// order-free:` comment with a reason is enough to pass, and the reason is reviewed with the code.
- [The planted gates move] → They are run in task 3.2; a cause's tier does not change unless its group's head did, which only happens on ties.

## Migration Plan

Nothing stored changes format. Reports and benchmark bundles written before keep their ids; a benchmark scored again after this change uses the new, stable ones.
