# Tasks

Starts after `use-compared-run-evidence` is in.

## 1. Before changing the product

- [x] 1.1 Apply the text and visibility rules to the kept mutation runs, development half, without changing the product (design decision 5). Verify: injected bugs found in Report and natural Report causes per page, before and after, per engine and per rule, are in `design.md`. **Done 2026-12-28:** design decision 6. The rules as planned lose more than the proposed limit.
- [x] 1.2 Give the owner those figures. Verify: the approved rules and the limit are written on this line; a rule that is not approved is taken out of the specification. **Approved 2026-12-28:** different text (each side has a text the other lacks), hidden in both, and the displaced picture; limit 0.7 points per engine. Outside the canvas and without area are out.

## 2. The rules

- [x] 2.1 Different text (design decision 1). Verify: a unit test for each scenario of the requirement, and one where only the order of the texts differs.
- [x] 2.2 Hidden in both (design decision 2). Verify: a unit test for each scenario.
- [x] 2.3 Displaced picture (design decision 3). Verify: a unit test for each scenario; dpbossx.net's kept captures lose their displaced causes; the time per page over 10 kept sites, before and after, is on this line. **Done 2026-12-28:** dpbossx.net goes from 39 Report causes to 20. Over the 10 kept sites with the most pictures drawn differently, a comparison takes 13.9 s on average instead of 13.1 (6% more), with other work running.
- [x] 2.4 Write the reason in the title and check that no hard consequence is moved (design decision 4). Verify: a unit test for each hard consequence together with each rule.
- [x] 2.5 Add a planted page with a misplaced background, and a control with other text in one engine. Verify: the first is Report and the second is not.
- [x] 2.6 Update the docs of the proposal and the release notes. Verify: `go test ./test/internals/` passes.

## 3. Integration

- [x] 3.1 Score the kept mutation runs, development half, with the finished rules. Verify: recall per engine stays within the limit of 1.2, and Report causes per page are on this line. **Done 2026-12-28:** the product's rules applied to the kept findings lose 14 of 1,634 found bugs in Firefox (0.62 points) and 14 of 1,546 in WebKitGTK (0.64); the displaced picture loses none. The mutants were not compared again. The clean pages of run 1 were: 930 Report causes to 823, or 3.9 to 3.5 per site and engine; 65 causes are Info for their text, 38 for a displaced picture and 17 for being hidden in both. Six fewer leave Report than when whole causes are judged, because a group can hold elements the reason is not true of.
- [x] 3.2 Run `go vet ./...`, `go test ./...` and the planted gates with the browsers. Verify: every planted bug is found as before. **Done 2026-12-28:** all pass; `internal/groundtruth` needed `TMPDIR` on the disk, because its crawl tests want 5 GB free and `/tmp` had 4.7.

## Workflow follow-up

- Point backlog B57 at the result when this is archived.
