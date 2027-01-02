# Proposal

## Why

Some Report causes carry in their own data the proof that they are not layout differences: the element holds other words in each engine, or it is hidden in both, or its picture is the same a little higher or lower because the whole page had moved. A developer has nothing to fix (backlog B57).

## What Changes

- **Three kinds of cause move from Report to Info:** different text, hidden in both engines, and a picture displaced together with what surrounds it. Each says why.
- **An element outside the page's canvas stays in Report:** measured, that rule lost too many real bugs (design decision 6).
- **A cause with a hard consequence stays in Report**, as `specs/SPEC-triage.md` demands: missing, hidden, clipped or truncated content is never moved.
- **An element that is only below the end of the picture stays in Report.** A visitor can scroll to it.
- **User-visible effect:** fewer Report causes and fewer CI failures. The causes stay in `findings.json` and in the report's Info list.

Captures do not change.

## Capabilities

### New Capabilities

- `triage-content-differences`: when a cause is Info because the content differs, cannot be seen, or was displaced as a whole.

### Modified Capabilities

None.

## Impact

- **Needs the owner's approval:** it changes the Report/Info rule. The cost in missed bugs is measured first (task 1.1), and the owner decides on it.
- **Code:** `internal/triage/`, `internal/appearance/`, `internal/pipeline/diff.go`. Nothing in `bench/capture-paths.txt`.
- **Depends on** `use-compared-run-evidence`: without it, a picture can look displaced because it is the wrong one.
- **Docs:** `specs/SPEC-triage.md` § 3, `specs/SPEC-appearance-diff.md`, `docs/internals/Triage.md`, `docs/internals/Appearance-Diff.md`, `README.md`.
