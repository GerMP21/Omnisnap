# Tasks

## 1. The answer key

- [x] 1.1 Accept container causes in `PositiveCauses` (design decision 1). Verify: unit tests for the three scenarios of the spec, on both sides (a cause with side A and one with side B); the first fails without the change. **Done 2026-12-22:** `TestPositiveCausesOnAContainerForItsChildren`; with the rule switched off its three container causes are not positive.
- [x] 1.2 Recompute the positives of both kept mutation runs from their stored `findings.json`, with the rule and without it. Verify: recall per operator before and after, the number of `columns` causes left out, and a check by hand of ten newly accepted causes are written on this line. **Done 2026-12-22**, from the stored `findings.json`, over effective mutants with a stored diff:

  | Operator | Report, run 2 | Report or Info, run 2 | Report or Info, both runs |
  |---|---|---|---|
  | `order` | 28.7% to 82.7% | 29.3% to 86.7% | 28.6% to 87.5% |
  | `overlap` | 62.8% to 72.7% | 74.8% to 86.0% | 74.6% to 85.7% |
  | `nudge` | 55.7% to 57.6% | 75.8% to 90.2% | 75.9% to 89.7% |
  | `gap` | 54.2% to 58.1% | 76.4% to 80.8% | 77.1% to 82.5% |
  | `padding` | 65.1% to 66.3% | 85.5% to 88.6% | 83.6% to 87.0% |
  | all 19 | 67.4% to 70.5% (4,102) | 82.3% to 86.8% | 82.3% to 86.9% (8,269) |

  No operator falls. A `columns` cause is on the page of 13 mutants still missed (width-shrink 8), so decision 2 stands. Ten newly accepted causes, drawn at random and compared by selector with their mutant's target: eight are on the target, its container or a sibling's copy of it, and two (`nudge` and `order` on t-eurodns.com) are on a container elsewhere in the answer key's neighbourhood.

## 2. Docs

- [x] 2.1 Update `specs/SPEC-ground-truth.md` § 2, `docs/internals/Ground-Truth-and-the-Model.md` and `Benchmarks.md`, saying that reports before this change undercount bugs reported on a container, and B48's Status. Verify: `go test ./...` passes, `test/internals` included. **Done 2026-12-22:** `go test ./...` passes in all 32 packages with tests.

## Workflow follow-up

- The next mutation report is scored with this key.
