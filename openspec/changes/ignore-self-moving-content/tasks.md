# Tasks

- [x] 1.1 Prototype outside the repo, compared with today's build on seven sites with movement and three without, two rounds. **Done 2026-12-23:** Report causes 194 to 117 (Firefox 41 to 38 and 45 to 24, WebKitGTK 48 to 35 and 60 to 20), no failed capture, the three still sites unchanged. In the six sites checked, only carousels, logo strips and animated demos were marked. cloudx.ai did not improve
- [x] 1.2 Mark moving elements in `stabilize.js` and `extract.js` (and the spike copies), with the schema field
- [x] 1.3 Mask them, and never mask the page's content because of `html` or `body`, with unit tests
- [x] 1.4 Browser test in the conformance suite, every engine **Done 2026-12-23:** Chrome, Firefox, WebKitGTK and WPE.
- [x] 2.1 Specs, wiki, backlog and release notes
- [x] 2.2 `go vet` with every tag, `go test ./...`, the planted tests and the browser conformance suite **Done 2026-12-23:** vet with every tag, unit, conformance (Chrome, Firefox, WebKitGTK, WPE), browser and end-to-end tests pass on the final tree.
