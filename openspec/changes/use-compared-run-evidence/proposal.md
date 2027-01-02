# Proposal

## Why

Every engine is captured twice and Omnisnap compares the two runs whose page states match best. The geometry follows that choice, but the pictures and the probes always come from the first run. When the second run is chosen, elements are cut out of the wrong picture, the report draws its boxes on the wrong picture, and the reason for a difference is worked out from another load of the page. It happens in 42 of 236 comparisons on the benchmark's development sites (backlog B55).

## What Changes

- **Pictures, probes and page facts come from the runs that are compared**, in the CLI and in the lab.
- **The report and `summary.json` point at those pictures.** `shots.*.src` may now name `<engine>-b.png`. The field and its meaning do not change.
- **The crops for labelling come from the same runs.**
- **User-visible effect:** fewer false "Drawn differently" causes, and boxes that sit on their elements.

Captures do not change, so kept captures stay valid.

## Capabilities

### New Capabilities

- `compared-run-evidence`: which run's pictures, probes and page facts a comparison uses and shows.

### Modified Capabilities

None.

## Impact

- **Code:** `internal/pipeline/diff.go`, `internal/cli/bundle.go`, `internal/bench/{bundle,scorebundles,packets,labels}.go`. Nothing in `bench/capture-paths.txt`.
- **Labels:** 251 of the 800 labels of 2026-12-27 are on pairs whose crops came from the wrong run. They are not published; see the design.
- **Docs:** `specs/SPEC-appearance-diff.md`, `specs/SPEC-layout-diff.md`, `specs/SPEC-bundle-schema.md`, and the wiki pages that describe these files.
