# Omnisnap benchmark report

- Omnisnap: v0.3.0-16-g0c1da82, commit `0c1da82d3524fc64a267d7e74fdef3fe9eb6d792`
- Captured with: no recorded build (3021 case runs); v0.3.0-14-ge202b5f, commit `e202b5fa5447`, stamped (5131 case runs)
- Date: 2026-12-21T16:12:27Z
- Command: `omnisnap-lab bench score --set bench/sets/mutation --bundles /home/german/omnisnap-data/mutation --out bench/results/2026-12-21-v0.3.0-16-g0c1da82-mutation --workers 4`
- Machine: linux/amd64, Intel(R) Core(TM) i5-8250U CPU @ 1.60GHz, 8 logical CPUs, 15740 MB, CI: no
- Engines: chrome (blink, 158.0.8127.36), firefox (gecko, 161.0.1), webkitgtk (webkit, 2.54.4)
- Runs per case: 2

## Set `mutation` (version 1)

Manifest SHA-256 `67fea7ce8401bc72e89fcff0c330a609d150c514f523a1fb1743bdf8f5d3fa11`. 4399 cases, 323 missing (listed in `report.json`).

| Metric | First run | Worst run |
|---|---|---|
| Recall, Report tier | 2602/3849 (67.6%, 95% CI 66.1–69.1%) | 2558/3849 (66.5%, 95% CI 65.0–67.9%) (run 2) |
| Recall, Report or Info | 3185/3849 (82.8%, 95% CI 81.5–83.9%) | |
| False alarms | not measured: no control pages | |
| Report causes per clean page (unlabelled) | 4713 over 227 pages, 20.76 per page | |
| Budget breaks | 0 | |
| Precision | not measured: no labels | |
| Stable cases | 2004/4076 (49.2%, 95% CI 47.6–50.7%) | |
| Same detection in every run, Report tier | 3555/3849 (92.4%, 95% CI 91.5–93.2%) | |
| Same detection in every run, Report or Info | 3552/3849 (92.3%, 95% CI 91.4–93.1%) | |

A case is stable when no Report cause anywhere on its page changed between runs. The sites are live and each run captured them again, so a page that changed counts as unstable too. Same detection only asks whether the mutant was found, or missed, in every run.

### Recall by engine pair

| | Report tier | Report or Info |
|---|---|---|
| firefox | 1309/1913 (68.4%, 95% CI 66.3–70.5%) | 1604/1913 (83.9%, 95% CI 82.1–85.4%) |
| webkitgtk | 1293/1936 (66.8%, 95% CI 64.7–68.8%) | 1581/1936 (81.7%, 95% CI 79.9–83.3%) |

### Recall by category

| | Report tier | Report or Info |
|---|---|---|
| align-self | 56/73 (76.7%, 95% CI 65.8–84.9%) | 61/73 (83.6%, 95% CI 73.4–90.3%) |
| border | 89/227 (39.2%, 95% CI 33.1–45.7%) | 177/227 (78.0%, 95% CI 72.1–82.9%) |
| clip | 206/229 (90.0%, 95% CI 85.4–93.2%) | 209/229 (91.3%, 95% CI 86.9–94.3%) |
| ellipsis-clip | 11/15 (73.3%, 95% CI 48.0–89.1%) | 11/15 (73.3%, 95% CI 48.0–89.1%) |
| font-up | 141/243 (58.0%, 95% CI 51.7–64.1%) | 201/243 (82.7%, 95% CI 77.5–87.0%) |
| gap | 98/188 (52.1%, 95% CI 45.0–59.2%) | 146/188 (77.7%, 95% CI 71.2–83.0%) |
| hide | 216/229 (94.3%, 95% CI 90.5–96.7%) | 217/229 (94.8%, 95% CI 91.1–97.0%) |
| invisible | 204/218 (93.6%, 95% CI 89.5–96.1%) | 204/218 (93.6%, 95% CI 89.5–96.1%) |
| letter-spacing | 74/176 (42.0%, 95% CI 35.0–49.4%) | 136/176 (77.3%, 95% CI 70.5–82.8%) |
| line-height | 88/188 (46.8%, 95% CI 39.8–53.9%) | 164/188 (87.2%, 95% CI 81.7–91.3%) |
| margin-top | 113/192 (58.9%, 95% CI 51.8–65.6%) | 154/192 (80.2%, 95% CI 74.0–85.2%) |
| nowrap | 173/202 (85.6%, 95% CI 80.1–89.8%) | 177/202 (87.6%, 95% CI 82.4–91.5%) |
| nudge | 135/245 (55.1%, 95% CI 48.8–61.2%) | 184/245 (75.1%, 95% CI 69.3–80.1%) |
| order | 43/146 (29.4%, 95% CI 22.7–37.3%) | 43/146 (29.4%, 95% CI 22.7–37.3%) |
| overlap | 140/214 (65.4%, 95% CI 58.8–71.5%) | 165/214 (77.1%, 95% CI 71.0–82.2%) |
| padding | 144/231 (62.3%, 95% CI 55.9–68.3%) | 192/231 (83.1%, 95% CI 77.8–87.4%) |
| padding-left | 168/233 (72.1%, 95% CI 66.0–77.5%) | 206/233 (88.4%, 95% CI 83.7–91.9%) |
| width-shrink | 301/376 (80.0%, 95% CI 75.7–83.8%) | 333/376 (88.6%, 95% CI 85.0–91.4%) |
| wrap-narrow | 202/224 (90.2%, 95% CI 85.6–93.4%) | 205/224 (91.5%, 95% CI 87.1–94.5%) |

### Recall by source

| | Report tier | Report or Info |
|---|---|---|
| mutation | 2602/3849 (67.6%, 95% CI 66.1–69.1%) | 3185/3849 (82.8%, 95% CI 81.5–83.9%) |

### Recall by the engine the bug lives in

| | Report tier | Report or Info |
|---|---|---|
| gecko | 1309/1913 (68.4%, 95% CI 66.3–70.5%) | 1604/1913 (83.9%, 95% CI 82.1–85.4%) |
| webkit | 1293/1936 (66.8%, 95% CI 64.7–68.8%) | 1581/1936 (81.7%, 95% CI 79.9–83.3%) |

### Recall by operator and engine, Report tier

An operator with fewer than 50 effective mutants in an engine is marked under quota.

| Operator | gecko | webkit |
|---|---|---|
| align-self | 27/36 (75.0%, 95% CI 58.9–86.2%), under quota (36) | 29/37 (78.4%, 95% CI 62.8–88.6%), under quota (37) |
| border | 47/131 (35.9%, 95% CI 28.2–44.4%) | 42/96 (43.8%, 95% CI 34.3–53.7%) |
| clip | 108/115 (93.9%, 95% CI 88.0–97.0%) | 98/114 (86.0%, 95% CI 78.4–91.2%) |
| ellipsis-clip | 6/7 (85.7%, 95% CI 48.7–97.4%), under quota (7) | 5/8 (62.5%, 95% CI 30.6–86.3%), under quota (8) |
| font-up | 74/129 (57.4%, 95% CI 48.7–65.6%) | 67/114 (58.8%, 95% CI 49.6–67.4%) |
| gap | 46/82 (56.1%, 95% CI 45.3–66.3%) | 52/106 (49.1%, 95% CI 39.7–58.4%) |
| hide | 109/113 (96.5%, 95% CI 91.2–98.6%) | 107/116 (92.2%, 95% CI 85.9–95.9%) |
| invisible | 117/122 (95.9%, 95% CI 90.8–98.2%) | 87/96 (90.6%, 95% CI 83.1–95.0%) |
| letter-spacing | 41/82 (50.0%, 95% CI 39.4–60.6%) | 33/94 (35.1%, 95% CI 26.2–45.2%) |
| line-height | 42/96 (43.8%, 95% CI 34.3–53.7%) | 46/92 (50.0%, 95% CI 40.0–60.0%) |
| margin-top | 55/96 (57.3%, 95% CI 47.3–66.7%) | 58/96 (60.4%, 95% CI 50.4–69.6%) |
| nowrap | 81/91 (89.0%, 95% CI 80.9–93.9%) | 92/111 (82.9%, 95% CI 74.8–88.8%) |
| nudge | 68/115 (59.1%, 95% CI 50.0–67.7%) | 67/130 (51.5%, 95% CI 43.0–60.0%) |
| order | 22/80 (27.5%, 95% CI 18.9–38.1%) | 21/66 (31.8%, 95% CI 21.9–43.8%) |
| overlap | 71/108 (65.7%, 95% CI 56.4–74.0%) | 69/106 (65.1%, 95% CI 55.6–73.5%) |
| padding | 75/117 (64.1%, 95% CI 55.1–72.2%) | 69/114 (60.5%, 95% CI 51.3–69.0%) |
| padding-left | 75/102 (73.5%, 95% CI 64.2–81.1%) | 93/131 (71.0%, 95% CI 62.7–78.1%) |
| width-shrink | 145/182 (79.7%, 95% CI 73.2–84.9%) | 156/194 (80.4%, 95% CI 74.3–85.4%) |
| wrap-narrow | 100/109 (91.7%, 95% CI 85.0–95.6%) | 102/115 (88.7%, 95% CI 81.6–93.3%) |

### Report causes per clean page (unlabelled), by engine pair

Natural engine differences on real pages are not labelled, so these counts are neither false alarms nor a precision.

| Pair | Report causes | Per page |
|---|---|---|
| firefox | 1361 over 227 pages | 6.00 |
| webkitgtk | 3352 over 227 pages | 14.77 |

### Inputs

- Site list: `bench/sets/mutation/sites.json`, SHA-256 `b79a278bcbeabbeb918d8728960099d038487438082be9409a92b5649ea5f284`, written 2026-12-16T12:54:27Z; rejected: adult 270, bot challenge 141, brand 352, gambling 24, http 202 8, http 204 3, http 400 10, http 401 5, http 402 1, http 403 195, http 404 31, http 405 1, http 418 1, http 422 1, http 429 3, http 498 2, http 503 2, http 522 3, infrastructure 358, network 547, no title 21, not html 6, redirects to another site 191, sign-in redirect 7, too small 68, training 590,
- Training site list SHA-256 `2255d3f653c199bb64e9a3ffd5123ca8643492314a7d7ced56ca3ef70f69f2bc` (`assets/model/training-sites.txt`)
- `mutate.js` SHA-256 `a9dd178ad9c12c6d0e0f4d01878b1e96e086f73e3cbc3f7177b503a1ac82cce9`
- Run 1 sessions: 2026-12-16 to 2026-12-19
- Run 2 sessions: 2026-12-17 to 2026-12-19
- Sites left out of the set: 68

### Ineffective mutants

Mutants that moved nothing: counted, and left out of recall.

| Operator | Engine | Ineffective |
|---|---|---|
| align-self | firefox | 72 |
| align-self | webkitgtk | 69 |
| border | firefox | 16 |
| border | webkitgtk | 14 |
| clip | firefox | 16 |
| clip | webkitgtk | 14 |
| ellipsis-clip | firefox | 38 |
| ellipsis-clip | webkitgtk | 37 |
| font-up | firefox | 27 |
| font-up | webkitgtk | 27 |
| gap | firefox | 35 |
| gap | webkitgtk | 24 |
| hide | firefox | 16 |
| hide | webkitgtk | 7 |
| invisible | firefox | 17 |
| invisible | webkitgtk | 8 |
| letter-spacing | firefox | 55 |
| letter-spacing | webkitgtk | 50 |
| line-height | firefox | 37 |
| line-height | webkitgtk | 43 |
| margin-top | firefox | 21 |
| margin-top | webkitgtk | 20 |
| nowrap | firefox | 37 |
| nowrap | webkitgtk | 35 |
| nudge | firefox | 8 |
| nudge | webkitgtk | 5 |
| order | firefox | 52 |
| order | webkitgtk | 40 |
| overlap | firefox | 27 |
| overlap | webkitgtk | 29 |
| padding | firefox | 21 |
| padding | webkitgtk | 13 |
| padding-left | firefox | 22 |
| padding-left | webkitgtk | 15 |
| width-shrink | firefox | 27 |
| width-shrink | webkitgtk | 17 |
| wrap-narrow | firefox | 14 |
| wrap-narrow | webkitgtk | 6 |

### Sites left out

- `t-aditude.io`: engines disagree: webkitgtk 1306 nodes, firefox 1830
- `t-ahrefs.com`: firefox: capture t-ahrefs.com firefox run a: screenshot: the browser painted none of the page's text: 26 of 356 visible text boxes have ink in the screenshot
- `t-apkpure.com`: engines disagree: chrome 24 nodes, firefox 1038
- `t-auvik.com`: chrome: capture t-auvik.com chrome run b: cdp: connection closed: browser or page crashed (failed to get reader: use of closed network connection)
- `t-canonical.com`: chrome: capture t-canonical.com chrome run a: cdp: navigate https://canonical.com/: timeout
- `t-case-battle.moe`: engines disagree: webkitgtk 2 nodes, chrome 2839
- `t-cdiscount.com`: engines disagree: chrome 19 nodes, firefox 2118
- `t-clerk.com`: webkitgtk: capture t-clerk.com webkitgtk run a: stabilize: classic: unknown error: Could not parse script result
- `t-conectate.com.do`: webkitgtk: capture t-conectate.com.do webkitgtk run a: probes: apply lh: classic: unknown error: Could not parse script result
- `t-deepintent.com`: chrome: capture t-deepintent.com chrome run a: stabilize: cdp: Runtime.evaluate: timeout
- `t-didiglobal.com`: engines disagree: webkitgtk 239 nodes, chrome 319
- `t-doubao.com`: engines disagree: webkitgtk 6 nodes, firefox 12
- `t-earthlink.net`: engines disagree: chrome 22 nodes, firefox 983
- `t-eleconomista.es`: webkitgtk: capture t-eleconomista.es webkitgtk run a: classic: timeout: 
- `t-ethz.ch`: chrome: capture t-ethz.ch chrome run a: screenshot: the browser painted none of the page's text: 15 of 163 visible text boxes have ink in the screenshot
- `t-euronews.com`: engines disagree: chrome 1787 nodes, firefox 2286
- `t-fapello.com`: webkitgtk: capture t-fapello.com webkitgtk run a: classic: timeout: 
- `t-ford.com`: webkitgtk: capture t-ford.com webkitgtk run a: classic: timeout: 
- `t-geocomply.com`: engines disagree: webkitgtk 24 nodes, firefox 604
- `t-geotrust.com`: engines disagree: chrome 36 nodes, firefox 597
- `t-globenewswire.com`: engines disagree: chrome 5 nodes, firefox 482
- `t-hbomax.com`: engines disagree: chrome 5 nodes, firefox 411
- `t-idealo.de`: engines disagree: chrome 8 nodes, firefox 4180
- `t-inmotionhosting.com`: engines disagree: chrome 31 nodes, firefox 1097
- `t-investopedia.com`: engines disagree: chrome 10 nodes, webkitgtk 772
- `t-istockphoto.com`: engines disagree: chrome 47 nodes, firefox 1528
- `t-judge.me`: engines disagree: chrome 10 nodes, firefox 3477
- `t-khanacademy.org`: webkitgtk: capture t-khanacademy.org webkitgtk run a: classic: navigate https://www.khanacademy.org/: navigation failed: Session terminated without a reply
- `t-kolkataff.tv`: chrome: capture t-kolkataff.tv chrome run b: cdp: connection closed: browser or page crashed (failed to get reader: use of closed network connection)
- `t-ladepeche.fr`: chrome: capture t-ladepeche.fr chrome run a: screenshot: cdp: connection closed: browser or page crashed (failed to get reader: use of closed network connection)
- `t-laravel.com`: chrome: capture t-laravel.com chrome run b: screenshot: cdp: connection closed: browser or page crashed (failed to get reader: use of closed network connection)
- `t-last.fm`: engines disagree: chrome 46 nodes, webkitgtk 274
- `t-lastpass.com`: chrome: capture t-lastpass.com chrome run a: extract: cdp: connection closed: browser or page crashed (failed to get reader: use of closed network connection)
- `t-mapbox.com`: webkitgtk: capture t-mapbox.com webkitgtk run a: classic: timeout: 
- `t-mastercard.com`: webkitgtk: capture t-mastercard.com webkitgtk run a: classic: navigate https://www.mastercard.com/lac/es.html: navigation failed: Session terminated without a reply
- `t-mitre.org`: engines disagree: chrome 5 nodes, webkitgtk 746
- `t-namu.wiki`: engines disagree: chrome 31 nodes, firefox 874
- `t-ndtv.com`: firefox: capture t-ndtv.com firefox run a: bidi: browsingContext.navigate: timeout
- `t-nexx360.io`: chrome: capture t-nexx360.io chrome run a: cdp: Page.navigate: timeout
- `t-openai.com`: engines disagree: chrome 15 nodes, firefox 714
- `t-patreon.com`: webkitgtk: capture t-patreon.com webkitgtk run a: stabilize: classic: unknown error: Could not parse script result
- `t-people.com`: engines disagree: chrome 10 nodes, webkitgtk 1586
- `t-photobucket.com`: engines disagree: chrome 13 nodes, firefox 1277
- `t-polymarket.com`: webkitgtk: capture t-polymarket.com webkitgtk run b: stabilize: classic: POST /session/1e725a91-258d-468c-804c-5cc18a63f7ae/execute/async: timeout: context deadline exceeded
- `t-railway.app`: engines disagree: webkitgtk 1903 nodes, chrome 3471
- `t-rentalcars.com`: engines disagree: chrome 10 nodes, firefox 582
- `t-richaudience.com`: firefox: capture t-richaudience.com firefox run b: screenshot: the browser painted none of the page's text: 5 of 96 visible text boxes have ink in the screenshot
- `t-samsungknox.com`: engines disagree: chrome 649 nodes, firefox 813
- `t-schwab.com`: engines disagree: chrome 5 nodes, firefox 1096
- `t-scientificamerican.com`: engines disagree: chrome 14 nodes, firefox 860
- `t-shaalaa.com`: engines disagree: chrome 24 nodes, firefox 283
- `t-siriusxm.com`: engines disagree: chrome 10 nodes, firefox 1882
- `t-sonos.com`: engines disagree: chrome 8 nodes, firefox 861
- `t-sony.com`: webkitgtk: capture t-sony.com webkitgtk run a: stabilize: classic: POST /session/a1ed3334-6255-4897-a70c-9317455ab4dc/execute/async: timeout: context deadline exceeded
- `t-tabletki.ua`: engines disagree: chrome 31 nodes, firefox 613
- `t-technologyreview.com`: webkitgtk: capture t-technologyreview.com webkitgtk run a: screenshot: the browser painted none of the page's text: 21 of 243 visible text boxes have ink in the screenshot, and none in its element screenshots
- `t-techtarget.com`: chrome: capture t-techtarget.com chrome run a: stabilize: cdp: connection closed: browser or page crashed (failed to get reader: use of closed network connection)
- `t-tenable.com`: chrome: capture t-tenable.com chrome run a: screenshot: cdp: Page.captureScreenshot: timeout
- `t-thousandeyes.com`: engines disagree: chrome 5 nodes, firefox 1036
- `t-ticketmaster.com`: engines disagree: chrome 21 nodes, firefox 1540
- `t-trellix.com`: chrome: capture t-trellix.com chrome run a: cdp: navigate https://www.trellix.com/: navigation failed: net::ERR_HTTP2_PROTOCOL_ERROR
- `t-trip.com`: engines disagree: chrome 666 nodes, webkitgtk 1311
- `t-truecaller.com`: webkitgtk: capture t-truecaller.com webkitgtk run a: stabilize: classic: unknown error: Could not parse script result
- `t-uchicago.edu`: engines disagree: chrome 21 nodes, webkitgtk 644
- `t-ucl.ac.uk`: engines disagree: chrome 23 nodes, firefox 681
- `t-unity.com`: engines disagree: chrome 5 nodes, firefox 1238
- `t-usatoday.com`: engines disagree: firefox 1037 nodes, webkitgtk 1549
- `t-zalando.de`: engines disagree: chrome 39 nodes, firefox 908

### Unstable cases

2072 cases, 26069 Report causes that appeared or disappeared. `report.json` lists the cases, each with its first 5 changes.

| Kinds | Changes |
|---|---|
| appearance | 7516 |
| width | 3973 |
| only-in-chrome | 1442 |
| only-in-webkitgtk | 1388 |
| wrap | 1149 |
| children-differ | 1113 |
| children-moved | 1010 |
| only-in-firefox | 940 |
| overflow-y | 857 |
| height | 841 |
| other | 5840 |

### Time per page

The diff-and-triage time includes reading the bundle from disk. These times were measured with 4 sites scored in parallel, so they are higher than one site at a time would give.

| Engine | Capture median | Capture p95 | Diff and triage median | Diff and triage p95 |
|---|---|---|---|---|
| chrome | 12092 ms | 31973 ms | - | - |
| firefox | 11267 ms | 26454 ms | 7295 ms | 45023 ms |
| webkitgtk | 14787 ms | 37463 ms | 7961 ms | 46294 ms |
| all | 12464 ms | 31495 ms | 7686 ms | 45023 ms |

### Bugs missed in the first run

1247, listed in `report.json`: the `bug` results whose first run has no `found`.
