# Design

## Context

See proposal.md for the motivation, and `specs/element-selectors/spec.md` and `specs/design-intent-check/spec.md` for the required behaviour. What the code does today (`44d8299`):

- **Classes in the capture.** `extract.js`'s `walk` reads `class` through `attr(el, 'class')`, normalizes it with `norm` (`s.replace(/\s+/g, ' ').trim()`) and keeps the first six names: `node.c = cls.split(' ').slice(0, 6).join(' ')`. JavaScript's `\s` matches U+00A0, U+1680, U+2000-U+200A, U+2028, U+2029, U+202F, U+205F, U+3000, U+FEFF and U+000B, so `btn` U+00A0 `primary` is stored as `btn primary`. After that, nothing can tell it from two classes. The same `norm` is used for own text (`ownText`) and names (`n`); this change leaves both as they are.
- **Classes in Go.** Three places split `Node.C` with `strings.Fields`, which also splits on Unicode spaces:
  - `selector.Segment` (`internal/selector/selector.go:84`), which writes up to two classes;
  - `intentSig` (`internal/layoutdiff/intent.go:67`), up to three sorted classes, the "same component" test;
  - `signature` (`internal/triage/group.go:56`), up to two classes per level, the grouping key.

  `layoutdiff.match.go` uses the raw `C` string as a matching token, so a consistent capture already matches consistently.
- **Escaping.** `selector.Ident` follows the CSSOM's "serialize an identifier", and `TestIdentMatchesCSSEscape` pins it to Chrome 158's `CSS.escape()` output. Code points ≥ U+0080 are written as they are. That is valid CSS: a non-ASCII code point is an ident code point, so `.btn` U+00A0 `primary` is one class selector. But the character is invisible, and when a person copies the selector from a report, a PR comment or a terminal, it often turns into a plain space, which is a descendant combinator.
- **The cause id** is `<slugBase>|<kinds>|<selector>` (`triage/group.go:105`), so a selector change is also a cause id change.
- **Thirds.** `writeBundle` (`internal/cli/bundle.go:105-111`) and the lab's `compare` (`cmd/omnisnap-lab/diff.go:101-107`) pass every other engine in the job as a `pipeline.ThirdCapture`. `pipeline.Run` calls `prepThirds` twice, once for `layoutdiff.IntentViolations` and once for triage's consensus evidence (`diff.go:131` and `:149`). `checkPairAt` (`layoutdiff/intent.go:123`) counts engines: a relation is intended when `nHold >= 2` and is broken when some engine does not hold it. SPEC-layout-diff §6 says "≥ 2 engine families". In an eight-engine job, the four Blink engines (identical within 0.5 px, cap-live-browsers task 3.7) are four of the holders, so any layout where Gecko or WebKit differs from Blink becomes violations in every pair. That is the 24 `intent-size` causes on `28-table-layout`, against one `columns` cause with three engines.

## Goals / Non-Goals

**Goals:**
- A selector built for an element with a non-ASCII space in its class or id selects that element in the captured page.
- Several engines of one family count as one opinion in design intent and in consensus.
- Unchanged results for every job with one engine per family: the planted gates, golden cause parity, golden triage parity, and the recorded three-engine progress stream.

**Non-Goals:**
- Changing how own text or names are normalized (`tx`, `th`, `n`). That changes text matching and hashes. It is not part of B12, and it would invalidate every golden.
- Changing an intent threshold (`intentHold`, `intentBreak`, `intentRel`, `intentMaxMag`).
- Consensus across a family (majority within Blink, for example). The family's best-matching engine stands for the family (Decision 3).

## Decisions

### 1. One class rule on both sides: ASCII whitespace

- **`extract.js`:** a new `normClass = (s) => (s || '').replace(/[\t\n\f\r ]+/g, ' ').trim()` is used for `class` only, and the split stays `split(' ')`. After it, `node.c` holds the class names separated by single ASCII spaces, and a U+00A0 inside a name is kept. The spike's copy and `SHA256SUMS` change in the same commit (CONVENTIONS, "The injected JavaScript is pinned").
- **Go:** `selector.Classes(c string) []string` splits on exactly those five characters (`strings.FieldsFunc` with an ASCII-whitespace predicate). `Segment`, `intentSig` and `signature` call it instead of `strings.Fields`, so all three read the same classes.
- **Old captures** already hold ASCII spaces only (their `norm` turned every Unicode space into U+0020), so `Classes` reads them exactly as `strings.Fields` did. Captures from before this change, in a resumed bundle, in `omnisnap report` or in the goldens, give the same selectors and groups as today.
- *Alternative:* fix only Go and keep `extract.js`. It does not work: the capture has already replaced the U+00A0, so Go cannot recover it.

### 2. `Ident` escapes non-ASCII whitespace

`Ident` writes any rune ≥ U+0080 for which `unicode.IsSpace(r)` holds, or U+FEFF, as `\<hex> ` (U+00A0 → `\a0 `). Every other rune is written as today. U+000B is below U+0020, so it is already escaped (`\b `). `TestIdentMatchesCSSEscape` keeps its Chrome-recorded table, and a new `TestIdentEscapesUnicodeSpaces` lists the exceptions. Its comment says why they differ from `CSS.escape()`: equivalent CSS that a person can see and copy.

- *Alternative:* keep exact `CSS.escape()` parity and write U+00A0 as it is. The selector would be valid and would work in `querySelector`, but it would break when copied. B12's own success criterion asks for the escape. Open Question 2.

### 3. Thirds: one per other family, the best-matching one

- `pipeline.ThirdCapture` gains `Family schema.Family`, and `pipeline.Inputs` gains `BaselineFamily` and `EngineFamily`.
- `pipeline.Run` calls `prepThirds` once, then `pickThirds`. `pickThirds` drops every third whose family is A's or B's, and keeps, per remaining family, the one with the most matched nodes (`len(M.PairOf)`), ties broken by the lower engine id. The same picked set feeds `IntentViolations`, triage's `Thirds` and `HasThirds`.
- When a family is empty (a caller that does not set it: unit tests, `bench_test.go`, the e2e golden tests), the third counts as its own family, so those callers keep today's behaviour exactly.
- `writeBundle` fills the families from `p.engines` (`discovery.Browser.Family`). Lab bundles have no `host.json` (nothing in `cmd/omnisnap-lab` or `internal/groundtruth` writes one), so the lab's `compare` takes the family from the id through a new `discovery.FamilyOf(id)`, which reads the catalog (`byID`, plus `safari`). An unknown id gets an empty family and counts as its own family.
- **Why the best match:** it picks the family member that rendered the same page state as the baseline (no bot wall, no unsized viewport, no crash retake), so a broken capture in one engine does not become the family's opinion. `prepThirds` already computes the match, so the choice costs nothing extra.
- *Alternatives:*
  - The first engine of each family by id: simple, but it would let an unsized WPE or a WebKitGTK without weston speak for WebKit while a healthy one is in the job.
  - A family consensus (a relation holds in the family when most of its engines hold it): more code, and with two members a tie has no answer.
  - Counting families inside `checkPairAt`: the engines would still all be matched and measured, and the per-family rule would be spread across intent and consensus. One pick, upstream of both, keeps the rule in one place.
- **By construction:** with one engine per family, `pickThirds` keeps every third except one of A's or B's family, and that set is empty in such jobs. So the three-engine path is the same set of calls as today.
- **Fewer calls:** `prepThirds` was called twice per pair. It is now called once. That is faster, and gives the same result.

### 4. What users see, and the release-note lines

These are user-visible, but not breaking. No schema, flag or event changes, and both fixes make the output follow rules the specs already state (SPEC-layout-diff "Selectors": `document.querySelector` returns the element; §6: "≥ 2 engine families"). The lines `release-v0-3-0` puts in the v0.3.0-rc.1 notes:

- "**Selectors with non-breaking spaces.** A class that contains a non-breaking space (or another non-ASCII space) is now read as one class, as HTML reads it, and the character is written as a CSS escape: `button.btn\a0 primary`. Before, the selector split it into two classes (`button.btn.primary`) and matched nothing. Only elements with such a class or id get a new selector, and so a new cause id. A tool that matches causes across releases by id sees them as new causes once."
- "**Design intent with several browsers of one engine.** When a job has more than one browser of an engine family (for example Chrome, Edge and Brave, or Firefox and Firefox ESR), each family now counts once as a third opinion. Jobs with many installed browsers report far fewer `intent-*` causes, and `keptBy` lists one browser per family. Jobs with one browser per family (the usual Chrome, Firefox and WebKit) are unchanged."

## Risks / Trade-offs

- [`extract.js` changes, and `align-specs-with-code` changes it too (the `bg` flag), both for v0.3.0-rc.1] → The two edits touch different lines of `walk`. Whichever change lands second rebases, updates the spike copy and regenerates `SHA256SUMS`. Task 1.1 states this.
- [Cause ids change for affected elements, and the lab's labels key causes by id (B15's area)] → Only classes or ids with non-ASCII spaces are affected. Task 1.5 counts them in the shipped corpus fingerprints and the golden captures. Zero is expected, since the goldens and the corpus were captured with the old `norm`. The lab's existing labeled bundles are old captures and read the same.
- [Picking one engine per family drops a genuine third opinion when two engines of a family really differ (Firefox and Firefox ESR on a new feature)] → That difference is a same-family difference. It is reported in that engine's own pair against the baseline, and design intent asks for a family's opinion, not a version's. This is recorded in SPEC-layout-diff §6.
- [The Windows runner (Chrome, Edge and Firefox) has no WebKit, so with Edge no longer standing in as a third, its Firefox pair gets no intent check] → Measured in task 2.6. Today Edge acts as a Blink "third" against Chrome-versus-Firefox, which counts Blink twice, the defect itself. So the Windows intent results were Blink-against-Gecko votes that Blink always won. Losing them is the fix. The merged report still gets intent from the Linux and macOS jobs, which have WebKit.
- [An all-Blink job loses intent entirely] → Correct per §6. Its results say "needs a third engine family", as a two-engine job's do today.

## Migration Plan

- Lands on `dev` as its own pull request, ships in `v0.3.0-rc.1`, and is tagged by `release-v0-3-0`.
- Old bundles re-rendered with `omnisnap report` keep their selectors, because old captures hold ASCII spaces only. Their intent results are recomputed with the new third rule.
- Rollback: a revert. Captures written by v0.3.0-rc.1 with a U+00A0 inside `c` would then split in two again in an older binary, which is today's behaviour.

## Open Questions

These are owner decisions. The tasks follow the recommendation.

1. **Approve the `extract.js` change.** B12 says "an `extract.js` change: ask first", and CONVENTIONS requires the spike copy to change with it. Recommendation: approve it. It is a class-only normalization, and it changes nothing for classes without non-ASCII spaces, which `TestGoldenGeometry` and `TestPlantedSelectors` confirm. Task 1.1.
2. **Escape U+00A0 in selectors, so that `Ident` differs from `CSS.escape()` for non-ASCII spaces.** B12's criterion asks for the escape. The selector package's comment promises `CSS.escape()` parity. Recommendation: escape. The selector stays equivalent CSS, and it survives copy and paste. The package comment and SPEC-layout-diff "Escaping" name the exception. Task 1.3.
