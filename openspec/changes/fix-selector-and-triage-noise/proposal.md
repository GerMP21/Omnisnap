# Proposal

## Why

Two defects found during the B6 work and the PR #20 review are still open, and the owner grouped them for `v0.3.0-rc.1` (2026-11-29). First, a selector built for an element whose class holds a non-breaking space names two classes, so it matches nothing (backlog B12). Second, with several engines of one family in a job, the design-intent check counts each one as a separate opinion. An eight-engine job then floods a planted page with Report causes: 24 `intent-size` causes on `28-table-layout`, whose budget is 3 (backlog B13).

## What Changes

- **Classes are split the way HTML splits them** (B12). HTML separates class names only on ASCII whitespace (tab, line feed, form feed, carriage return, space). `extract.js` and Go (the selector, the grouping signature and the intent signature) split on Unicode whitespace too. Both sides now split on ASCII whitespace only, so `class="btn primary"` (with U+00A0) is one class.
- **Selectors escape non-ASCII whitespace.** A class or id containing U+00A0 or another non-ASCII space comes out with a CSS hex escape (`.btn\a0 primary`). The selector stays valid CSS that selects the element, and a reader can see the character, which a copy-paste would otherwise turn into a plain space. It is the one place `selector.Ident` differs from `CSS.escape()` (design Open Question 2).
- **This is a user-visible selector change, not BREAKING.** It changes only the selector, and so the cause id (`<page>@<engine>|<kinds>|<selector>`), of elements whose class or id holds a non-ASCII space. The old selector matched nothing, which the selector spec never allowed. No schema, flag or event changes. The v0.3.0-rc.1 release notes say so (design Decision 4).
- **Each engine family counts once in design intent and consensus** (B13). The third opinion for a pair comes from one engine per family other than the two compared: the one whose capture matches the baseline best, ties broken by engine id. Today every other engine in the job is used. A job with one engine per family (the default on CI, and every planted gate) is unchanged by construction. A job with several Blink or Gecko engines gets fewer intent causes, and its `keptBy` lists name fewer engines.

## Capabilities

### New Capabilities

- `element-selectors`: how a captured element's classes are read and how its selector is written, so that `document.querySelector` returns that element.
- `design-intent-check`: which engines give the third opinion for design intent and consensus, so that several engines of one family count as one.

### Modified Capabilities

None. The only OpenSpec capability is `website`, which this change does not touch. The project specs `specs/SPEC-layout-diff.md` ("Selectors" and §6) and `specs/SPEC-triage.md` (the consensus evidence row) are updated in the same change.

## Impact

- **Code:**
  - `assets/inject/extract.js`, its spike copy `spikes/layout-diff/inject/extract.js` and `assets/inject/SHA256SUMS`: the class normalization. This is an injected-script change (CONVENTIONS "Ask first"; design Open Question 1).
  - `internal/selector/selector.go`: `Classes` and `Ident`.
  - `internal/layoutdiff/intent.go` (`intentSig`) and `internal/triage/group.go` (`signature`): both read classes through `selector.Classes`.
  - `internal/pipeline/diff.go`: `ThirdCapture.Family`, the family fields of `Inputs`, and the per-family pick in `prepThirds`.
  - `internal/cli/bundle.go` and `cmd/omnisnap-lab/diff.go`: they pass the families.
- **Public surface:**
  - Selector strings, and so cause ids, change for elements whose class or id holds a non-ASCII space.
  - Intent and consensus results change in jobs with more than one engine of a family.
  - No CLI, schema, progress, Action or wrapper change.
- **CI and the Action:** hosted runners capture one working engine per family (Chromium and Edge fail to launch on Ubuntu, backlog B1). Windows has Chrome, Edge and Firefox, two of them Blink, so Windows intent results can change, and they are compared before and after in task 2.6. The planted gates run on goldens with one engine per family and do not change.
- **Docs:**
  - `specs/SPEC-layout-diff.md`, `specs/SPEC-triage.md` and `specs/SPEC-capture.md` (the extract step's class rule).
  - The developer wiki pages `grep -rl` finds: `Layout-Diff`, `Triage`, `Capture-Pipeline`, `Architecture`, `CLI-and-Orchestration`, `Ground-Truth-and-the-Model`, `Glossary` and `DOM-Audit`.
  - `tasks/backlog.md`: B12 and B13 point here.
- **Out of scope:**
  - Text and name normalization in `extract.js` (`tx`, `th`, `n`). They change matching and hashes, and are not part of B12.
  - The lab's shadow-tree label keys (B15, change `fix-lab-labels`).
  - Any intent threshold.
