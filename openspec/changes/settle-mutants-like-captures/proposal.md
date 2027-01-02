# Proposal

## Why

The mutation benchmark compares a page with an injected bug against clean captures of it, so the two have to be made and scored alike. Two differences were found on 2026-12-28:

- **The lab loads the page to be mutated with its own copy of the loading code.** The copy skips WebKitGTK's two waits of 1.5 s, the wait for the network after settling, and the reload after a network change. Among the kept mutants whose bug moves nothing, the page's height differs from the clean capture in 24% of WebKitGTK's (41 of 171), against 15% between two clean runs. In Firefox it is 12% against 10%. That suggests an effect, and does not prove it.
- **The answer key looks causes up in the first run when the second was compared** (backlog B59). When the runs number their nodes differently, a cause is looked up on another element.

Both can count a bug as found or missed by mistake, and the first can only be fixed before the recapture.

## What Changes

- **The lab loads and settles a page to be mutated with the product's code.**
- **The answer key looks each cause up on the element it is about**, whichever run was compared.
- **Effect:** the benchmark's recall can change for reasons other than detection. The report says so, as it does for page changes.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `mutation-benchmark`: how a page is loaded before a bug is injected, and which element the answer key takes a cause to be about.

## Impact

- **Lab only.** The product's results do not change.
- **Code:** `internal/capture/page.go` (its loading step becomes callable), `internal/groundtruth/mutate.go`, `cmd/omnisnap-lab/mutate.go`, `internal/bench/mutantscore.go`. No new dependency.
- **The recapture takes longer:** about 3 s more per page in WebKitGTK, some 12 minutes for 241 sites.
- **Docs:** `specs/SPEC-ground-truth.md`, backlog B59, and the wiki pages Ground-Truth-and-the-Model, Benchmarks and Capture-Pipeline.
