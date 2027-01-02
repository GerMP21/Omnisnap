# Tasks

## 1. Network changes

- [x] 1.1 Load the page again on `ERR_NETWORK_CHANGED`, with unit tests (`TestPageIsLoadedAgainWhenTheNetworkChanges`)
- [x] 1.2 Check it with a real Chrome. **Done 2026-12-27:** Chrome in an isolated network namespace whose interface gains an address while a connection is being opened. When the image's connection is cut, v0.3.0 keeps a capture without the image and this build loads the page again and has it. When the page's own connection is cut, v0.3.0 fails the capture and this build completes it. When every load is cut, the capture is kept after the third load with its failed request recorded

## 2. Browser connection

- [x] 2.1 Reproduce the closed connection in a unit test, then detach writes from the call's context (`TestALateCallKeepsTheConnection`)
- [x] 2.2 End a child target's setup when the target goes away
- [x] 2.3 Driver tests with the race detector
- [x] 2.4 Capture hostinger.com, where Chrome was lost in about 3 of 5 captures, several times: no "use of closed network connection". **2026-12-23:** 10 of 10 captures finished, but on a quieter machine than the one that failed, so the unit test is the proof of the fix

- [x] 2.5 Raise the WebDriver page-load and script timeouts for calls with a later deadline (`TestLongerDeadlinesReachTheDriver`)

## 3. Finish

- [x] 3.1 Specs, wiki, backlog and release notes
- [x] 3.2 `go vet` with every tag, `go test ./...` and the browser conformance suite **Done 2026-12-23:** vet with every tag, unit, conformance (Chrome, Firefox, WebKitGTK, WPE), browser and end-to-end tests pass on the final tree.
