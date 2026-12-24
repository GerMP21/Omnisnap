# Proposal

## Why

After the three capture fixes of backlog B49, the most common Report cause left in WebKitGTK is one nobody can see. On the comparison sites captured so far, 62 of its 130 Report causes are `overflow-y` and nothing else, almost all on headings with a tight line height. In 61 of the 62 Chrome measures 5 to 15 px of content beyond the box and WebKitGTK measures none. The box has the same size in both, nothing is clipped, and the pixels agree on most of them.

The two engines measure the same page differently. A developer has nothing to fix.

## What Changes

- **Vertical overflow on its own is Info.** A cause whose only kind is `overflow-y` and whose only consequence is visible `overflow`, on an element with the same size, place and line count in both engines, moves from Report to Info. It stays in `findings.json` and in the report's Info list.
- A box that clips or scrolls its content, a horizontal overflow, or an overflow together with any other change stays in Report.

Captures do not change, so kept captures stay valid.

## Capabilities

### New Capabilities

- `triage-vertical-overflow`: when a vertical overflow is Info and when it is Report.

### Modified Capabilities

None.

## Impact

- **Code:** `internal/triage/tier.go` and its tests.
- **Users:** fewer Report causes, and with them fewer CI failures, mostly for WebKitGTK. The release notes say so.
- **Docs:** `specs/SPEC-triage.md` § 3, `docs/internals/Triage.md`, `README.md`.
