# Design

## Context

`groundtruth.CaptureBaseline` sizes the window, navigates, waits, stabilizes and extracts. `capture.load` does the same steps with more waits and the reload. `CaptureMutants` calls the first; the lab's clean captures come from `capture.Page`, which calls the second.

`internal/capture` has tests in its own package that import `internal/groundtruth`, so `groundtruth` cannot import `capture` without a cycle.

`pipeline.Pair` already says which runs it compared, in `RunA` and `RunB` (`use-compared-run-evidence`).

## Goals / Non-Goals

**Goals:**
- One loading path for the product and the lab.

**Non-Goals:**
- A new load per mutant: several mutants keep sharing one.
- Cookies and storage between runs (backlog B61).

## Decisions

### 1. The lab hands the loading step to `groundtruth`

`capture` exports its loading step (window size, navigation, waits, stabilize, reload). `MutateOptions` and `BaselineOptions` get a required function field for it, and the lab passes `capture`'s. An empty field is an error, not a silent second path; the copied steps are deleted.

*Alternatives:*
- Move the loading step to a third package that both import: more to move, for one caller.
- Copy the missing waits: it is how the two came apart.

### 2. The scorer turns every reference into one to run a

The answer key works in run a: the label's elements are numbered by the clean run a, and `PositiveCauses` reads side A in the baseline's run a. The causes are numbered by the runs that were compared, and there are two comparisons, the mutant's and the clean one, which can pick different runs.

So `Score` translates each cause's node before it calls the answer key. When `RunA` or `RunB` of the comparison it came from is `b`, the node is looked up in that engine's run a with the same tree match that the key already uses between captures. The mutant's own side needs no translation: a mutant has one run. A node without a match in run a is not on any labelled element, so its cause is not positive.

*Alternative:* pass the compared captures to the key instead. It would mend the baseline side of the mutant's comparison only: the label and the clean causes could still belong to another run.

## Risks / Trade-offs

- [Recall changes and it looks like a change in detection] → Task 2.2 measures B59's part on the kept captures. The settling part cannot be separated from the recapture itself, and the report says so.
- [More waiting finds more pages that keep changing] → It is what the clean captures already see.
