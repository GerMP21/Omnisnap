# Omnisnap benchmark report

- Omnisnap: v0.3.1, commit `034f9a37f0121c81636ac51f38c3572322cc05bb`
- Date: 2027-01-01T11:53:03Z
- Command: `omnisnap-lab bench score --set /home/german/omnisnap-data/mutation-2026-12-29/set/mutation --bundles /home/german/omnisnap-data/mutation-2026-12-29 --out /home/german/omnisnap-data/mutation-2026-12-29/report-mutation --workers 4`
- Machine: linux/amd64, Intel(R) Core(TM) i5-8250U CPU @ 1.60GHz, 4 logical CPUs, 15740 MB, CI: no
- Engines: chrome (blink, 158.0.8127.36), firefox (gecko, 162.0.1), webkitgtk (webkit, 2.54.5)
- Runs per case: 2

## Set `mutation` (version 1)

Manifest SHA-256 `0abf87a335c3d30fceee1b1f23a148eacdc88d58df4966e3a937852f850a58c2`. 5274 cases, 274 missing (listed in `report.json`).

| Metric | First run | Worst run |
|---|---|---|
| Recall, Report tier | 3499/4733 (73.9%, 95% CI 72.7–75.2%) | 3415/4733 (72.2%, 95% CI 70.9–73.4%) (run 2) |
| Recall, Report or Info | 4339/4733 (91.7%, 95% CI 90.8–92.4%) | |
| False alarms | not measured: no control pages | |
| Report causes per clean page (unlabelled) | 2281 over 267 pages, 8.54 per page | |
| Budget breaks | 0 | |
| Precision | not measured: no labels | |
| Stable cases | 2899/5000 (58.0%, 95% CI 56.6–59.3%) | |
| Same detection in every run, Report tier | 4455/4733 (94.1%, 95% CI 93.4–94.8%) | |
| Same detection in every run, Report or Info | 4516/4733 (95.4%, 95% CI 94.8–96.0%) | |

A case is stable when no Report cause anywhere on its page changed between runs. The sites are live and each run captured them again, so a page that changed counts as unstable too. Same detection only asks whether the mutant was found, or missed, in every run.

### Recall by engine pair

| | Report tier | Report or Info |
|---|---|---|
| firefox | 1849/2486 (74.4%, 95% CI 72.6–76.0%) | 2287/2486 (92.0%, 95% CI 90.9–93.0%) |
| webkitgtk | 1650/2247 (73.4%, 95% CI 71.6–75.2%) | 2052/2247 (91.3%, 95% CI 90.1–92.4%) |

### Recall by category

| | Report tier | Report or Info |
|---|---|---|
| align-self | 76/100 (76.0%, 95% CI 66.8–83.3%) | 85/100 (85.0%, 95% CI 76.7–90.7%) |
| border | 122/262 (46.6%, 95% CI 40.6–52.6%) | 226/262 (86.3%, 95% CI 81.6–89.9%) |
| clip | 271/290 (93.5%, 95% CI 90.0–95.8%) | 275/290 (94.8%, 95% CI 91.6–96.8%) |
| ellipsis-clip | 12/13 (92.3%, 95% CI 66.7–98.6%) | 12/13 (92.3%, 95% CI 66.7–98.6%) |
| font-up | 180/282 (63.8%, 95% CI 58.1–69.2%) | 254/282 (90.1%, 95% CI 86.0–93.0%) |
| gap | 139/232 (59.9%, 95% CI 53.5–66.0%) | 197/232 (84.9%, 95% CI 79.7–88.9%) |
| hide | 282/286 (98.6%, 95% CI 96.5–99.5%) | 282/286 (98.6%, 95% CI 96.5–99.5%) |
| invisible | 262/265 (98.9%, 95% CI 96.7–99.6%) | 262/265 (98.9%, 95% CI 96.7–99.6%) |
| letter-spacing | 101/210 (48.1%, 95% CI 41.4–54.8%) | 177/210 (84.3%, 95% CI 78.8–88.6%) |
| line-height | 113/228 (49.6%, 95% CI 43.1–56.0%) | 206/228 (90.3%, 95% CI 85.8–93.5%) |
| margin-top | 157/251 (62.5%, 95% CI 56.4–68.3%) | 225/251 (89.6%, 95% CI 85.3–92.8%) |
| nowrap | 222/251 (88.4%, 95% CI 83.9–91.8%) | 227/251 (90.4%, 95% CI 86.2–93.5%) |
| nudge | 154/290 (53.1%, 95% CI 47.4–58.8%) | 279/290 (96.2%, 95% CI 93.3–97.9%) |
| order | 147/175 (84.0%, 95% CI 77.8–88.7%) | 161/175 (92.0%, 95% CI 87.0–95.2%) |
| overlap | 203/269 (75.5%, 95% CI 70.0–80.2%) | 246/269 (91.5%, 95% CI 87.5–94.2%) |
| padding | 183/285 (64.2%, 95% CI 58.5–69.5%) | 261/285 (91.6%, 95% CI 87.8–94.3%) |
| padding-left | 216/283 (76.3%, 95% CI 71.0–80.9%) | 261/283 (92.2%, 95% CI 88.5–94.8%) |
| width-shrink | 393/470 (83.6%, 95% CI 80.0–86.7%) | 433/470 (92.1%, 95% CI 89.3–94.2%) |
| wrap-narrow | 266/291 (91.4%, 95% CI 87.6–94.1%) | 270/291 (92.8%, 95% CI 89.2–95.2%) |

### Recall by source

| | Report tier | Report or Info |
|---|---|---|
| mutation | 3499/4733 (73.9%, 95% CI 72.7–75.2%) | 4339/4733 (91.7%, 95% CI 90.8–92.4%) |

### Recall by the engine the bug lives in

| | Report tier | Report or Info |
|---|---|---|
| gecko | 1849/2486 (74.4%, 95% CI 72.6–76.0%) | 2287/2486 (92.0%, 95% CI 90.9–93.0%) |
| webkit | 1650/2247 (73.4%, 95% CI 71.6–75.2%) | 2052/2247 (91.3%, 95% CI 90.1–92.4%) |

### Recall by operator and engine, Report tier

An operator with fewer than 50 effective mutants in an engine is marked under quota.

| Operator | gecko | webkit |
|---|---|---|
| align-self | 41/54 (75.9%, 95% CI 63.0–85.4%) | 35/46 (76.1%, 95% CI 62.1–86.1%), under quota (46) |
| border | 66/151 (43.7%, 95% CI 36.0–51.7%) | 56/111 (50.4%, 95% CI 41.3–59.6%) |
| clip | 143/152 (94.1%, 95% CI 89.1–96.9%) | 128/138 (92.8%, 95% CI 87.2–96.0%) |
| ellipsis-clip | 7/7 (100.0%, 95% CI 64.6–100.0%), under quota (7) | 5/6 (83.3%, 95% CI 43.6–97.0%), under quota (6) |
| font-up | 92/153 (60.1%, 95% CI 52.2–67.5%) | 88/129 (68.2%, 95% CI 59.8–75.6%) |
| gap | 70/109 (64.2%, 95% CI 54.9–72.6%) | 69/123 (56.1%, 95% CI 47.3–64.5%) |
| hide | 150/152 (98.7%, 95% CI 95.3–99.6%) | 132/134 (98.5%, 95% CI 94.7–99.6%) |
| invisible | 151/154 (98.0%, 95% CI 94.4–99.3%) | 111/111 (100.0%, 95% CI 96.7–100.0%) |
| letter-spacing | 52/102 (51.0%, 95% CI 41.4–60.5%) | 49/108 (45.4%, 95% CI 36.3–54.8%) |
| line-height | 60/128 (46.9%, 95% CI 38.5–55.5%) | 53/100 (53.0%, 95% CI 43.3–62.5%) |
| margin-top | 85/132 (64.4%, 95% CI 55.9–72.0%) | 72/119 (60.5%, 95% CI 51.5–68.8%) |
| nowrap | 107/122 (87.7%, 95% CI 80.7–92.4%) | 115/129 (89.1%, 95% CI 82.6–93.4%) |
| nudge | 80/144 (55.6%, 95% CI 47.4–63.4%) | 74/146 (50.7%, 95% CI 42.7–58.7%) |
| order | 82/100 (82.0%, 95% CI 73.3–88.3%) | 65/75 (86.7%, 95% CI 77.2–92.6%) |
| overlap | 108/142 (76.1%, 95% CI 68.4–82.3%) | 95/127 (74.8%, 95% CI 66.6–81.5%) |
| padding | 100/152 (65.8%, 95% CI 57.9–72.9%) | 83/133 (62.4%, 95% CI 53.9–70.2%) |
| padding-left | 110/137 (80.3%, 95% CI 72.8–86.1%) | 106/146 (72.6%, 95% CI 64.9–79.2%) |
| width-shrink | 207/243 (85.2%, 95% CI 80.2–89.1%) | 186/227 (81.9%, 95% CI 76.4–86.4%) |
| wrap-narrow | 138/152 (90.8%, 95% CI 85.1–94.4%) | 128/139 (92.1%, 95% CI 86.4–95.5%) |

### Report causes per clean page (unlabelled), by engine pair

Natural engine differences on real pages are not labelled, so these counts are neither false alarms nor a precision.

| Pair | Report causes | Per page |
|---|---|---|
| firefox | 719 over 267 pages | 2.69 |
| webkitgtk | 1562 over 267 pages | 5.85 |

### Inputs

- Site list: `bench/sets/mutation/sites.json`, SHA-256 `b79a278bcbeabbeb918d8728960099d038487438082be9409a92b5649ea5f284`, written 2026-12-16T12:54:27Z; rejected: adult 270, bot challenge 141, brand 352, gambling 24, http 202 8, http 204 3, http 400 10, http 401 5, http 402 1, http 403 195, http 404 31, http 405 1, http 418 1, http 422 1, http 429 3, http 498 2, http 503 2, http 522 3, infrastructure 358, network 547, no title 21, not html 6, redirects to another site 191, sign-in redirect 7, too small 68, training 590,
- Training site list SHA-256 `2255d3f653c199bb64e9a3ffd5123ca8643492314a7d7ced56ca3ef70f69f2bc` (`assets/model/training-sites.txt`)
- `mutate.js` SHA-256 `b3cac1585b1305bb44bd7af6b0eacfa2c366b0d03fb1bc7f96caecda612e11b3`
- Run 1 sessions: 2026-12-29 to 2027-01-01
- Run 2 sessions: 2026-12-30 to 2027-01-01
- Sites left out of the set: 31

### Ineffective mutants

Mutants that moved nothing: counted, and left out of recall.

| Operator | Engine | Ineffective |
|---|---|---|
| align-self | firefox | 80 |
| align-self | webkitgtk | 76 |
| border | firefox | 12 |
| border | webkitgtk | 16 |
| clip | firefox | 9 |
| clip | webkitgtk | 15 |
| ellipsis-clip | firefox | 47 |
| ellipsis-clip | webkitgtk | 51 |
| font-up | firefox | 25 |
| font-up | webkitgtk | 29 |
| gap | firefox | 25 |
| gap | webkitgtk | 36 |
| hide | firefox | 4 |
| hide | webkitgtk | 10 |
| invisible | firefox | 10 |
| invisible | webkitgtk | 10 |
| letter-spacing | firefox | 57 |
| letter-spacing | webkitgtk | 59 |
| line-height | firefox | 36 |
| line-height | webkitgtk | 52 |
| margin-top | firefox | 17 |
| margin-top | webkitgtk | 20 |
| nowrap | firefox | 31 |
| nowrap | webkitgtk | 43 |
| nudge | firefox | 4 |
| nudge | webkitgtk | 9 |
| order | firefox | 55 |
| order | webkitgtk | 56 |
| overlap | firefox | 21 |
| overlap | webkitgtk | 30 |
| padding | firefox | 13 |
| padding | webkitgtk | 10 |
| padding-left | firefox | 14 |
| padding-left | webkitgtk | 17 |
| width-shrink | firefox | 11 |
| width-shrink | webkitgtk | 18 |
| wrap-narrow | firefox | 2 |
| wrap-narrow | webkitgtk | 3 |

### Sites left out

- `t-abcnews.com`: chrome: capture t-abcnews.com chrome run a: cdp: navigate https://abcnews.com/: navigation failed: net::ERR_NAME_NOT_RESOLVED
- `t-aditude.io`: engines disagree: webkitgtk 1304 nodes, firefox 1831
- `t-ahrefs.com`: firefox: capture t-ahrefs.com firefox run a: screenshot: the browser painted none of the page's text: 23 of 359 visible text boxes have ink in the screenshot
- `t-akismet.com`: chrome: capture t-akismet.com chrome run a: stabilize: cdp: Runtime.evaluate: Inspected target navigated or closed (-32000)
- `t-bigcommerce.com`: engines disagree: webkitgtk 891 nodes, chrome 2544
- `t-clerk.com`: webkitgtk: capture t-clerk.com webkitgtk run a: stabilize: classic: unknown error: Could not parse script result
- `t-crossthegame.com`: webkitgtk: capture t-crossthegame.com webkitgtk run a: stabilize: classic: POST /session/f8b2c1ce-7502-4195-8a7a-624c6ca87818/execute/async: timeout: context deadline exceeded
- `t-deepintent.com`: chrome: capture t-deepintent.com chrome run a: stabilize: cdp: Runtime.evaluate: timeout
- `t-engadget.com`: engines disagree: webkitgtk 930 nodes, chrome 1436
- `t-ethz.ch`: chrome: capture t-ethz.ch chrome run a: screenshot: the browser painted none of the page's text: 15 of 164 visible text boxes have ink in the screenshot
- `t-fapello.com`: webkitgtk: capture t-fapello.com webkitgtk run a: classic: timeout: 
- `t-ford.com`: webkitgtk: capture t-ford.com webkitgtk run a: classic: timeout: 
- `t-ifeng.com`: webkitgtk: capture t-ifeng.com webkitgtk run a: classic: timeout: 
- `t-iqiyi.com`: webkitgtk: capture t-iqiyi.com webkitgtk run b: classic: timeout: 
- `t-istockphoto.com`: engines disagree: chrome 47 nodes, webkitgtk 1492
- `t-khanacademy.org`: webkitgtk: capture t-khanacademy.org webkitgtk run a: classic: POST /session/8339131e-37d2-4ce2-bfa6-af0ccd523889/url: timeout: context deadline exceeded
- `t-mastercard.com`: chrome: capture t-mastercard.com chrome run a: cdp: navigate https://www.mastercard.com/lac/es.html: navigation failed: net::ERR_NAME_NOT_RESOLVED
- `t-matterport.com`: webkitgtk: capture t-matterport.com webkitgtk run a: stabilize: classic: POST /session/b6ca147e-e56f-4194-b37f-bdda6448bb4a/execute/async: timeout: context deadline exceeded
- `t-ndtv.com`: chrome: capture t-ndtv.com chrome run a: cdp: navigate https://www.ndtv.com/: timeout
- `t-openai.com`: engines disagree: webkitgtk 15 nodes, chrome 738
- `t-patreon.com`: webkitgtk: capture t-patreon.com webkitgtk run a: stabilize: classic: POST /session/053acd51-66ac-43e3-ae05-9060d70b5bef/execute/async: timeout: context deadline exceeded
- `t-polymarket.com`: chrome: capture t-polymarket.com chrome run a: cdp: navigate https://polymarket.com/: navigation failed: net::ERR_NAME_NOT_RESOLVED
- `t-railway.app`: engines disagree: webkitgtk 416 nodes, chrome 3599
- `t-samsungknox.com`: engines disagree: webkitgtk 651 nodes, chrome 815
- `t-sony.com`: webkitgtk: capture t-sony.com webkitgtk run a: stabilize: classic: POST /session/edc8cf56-fdd4-4900-b0d5-c8b01c416655/execute/async: timeout: context deadline exceeded
- `t-substack.com`: engines disagree: webkitgtk 830 nodes, chrome 1408
- `t-tappx.com`: chrome: capture t-tappx.com chrome run a: stabilize: cdp: Runtime.evaluate: Inspected target navigated or closed (-32000)
- `t-tenable.com`: chrome: capture t-tenable.com chrome run a: screenshot: cdp: Page.captureScreenshot: timeout
- `t-trellix.com`: chrome: capture t-trellix.com chrome run b: cdp: navigate https://www.trellix.com/: navigation failed: net::ERR_HTTP2_PROTOCOL_ERROR
- `t-truecaller.com`: webkitgtk: capture t-truecaller.com webkitgtk run a: stabilize: classic: POST /session/1e4e5797-7e38-46f8-9121-27b8950efb95/execute/async: timeout: context deadline exceeded
- `t-usatoday.com`: engines disagree: firefox 1026 nodes, webkitgtk 1583

### Unstable cases

2101 cases, 18103 Report causes that appeared or disappeared. `report.json` lists the cases, each with its first 5 changes.

| Kinds | Changes |
|---|---|
| appearance | 3332 |
| width | 1999 |
| only-in-chrome | 1952 |
| only-in-firefox | 1553 |
| only-in-webkitgtk | 1367 |
| children-differ | 1051 |
| height | 865 |
| intent-column | 787 |
| children-moved | 603 |
| wrap | 479 |
| other | 4115 |

### Time per page

The diff-and-triage time includes reading the bundle from disk. These times were measured with 4 sites scored in parallel, so they are higher than one site at a time would give.

| Engine | Capture median | Capture p95 | Diff and triage median | Diff and triage p95 |
|---|---|---|---|---|
| chrome | 17622 ms | 42690 ms | - | - |
| firefox | 13975 ms | 31671 ms | 12653 ms | 62315 ms |
| webkitgtk | 19110 ms | 43241 ms | 12625 ms | 68043 ms |
| all | 16692 ms | 39557 ms | 12653 ms | 65596 ms |

### Bugs missed in the first run

1234, listed in `report.json`: the `bug` results whose first run has no `found`.
