# Spec Delta

## MODIFIED Requirements

### Requirement: Omnisnap's browsers are killed first under memory pressure on Linux
On Linux, every process Omnisnap launches, and every descendant of those processes, SHALL run with the highest out-of-memory score adjustment (`oom_score_adj` 1000). Omnisnap's own process SHALL keep its score. Omnisnap SHALL re-apply the score to every launched tree when it opens a page and again once the page has loaded, before it measures the page, so a process the browser started or lowered while loading the page carries 1000 during the measurement.

#### Scenario: Browser processes carry the score
- **GIVEN** a job running on Linux with Chrome, Firefox and WebKitGTK
- **WHEN** the first page is being captured
- **THEN** every process in each browser's process tree (renderers and content processes included), and each driver and the private Weston, reads 1000 in `/proc/<pid>/oom_score_adj`
- **AND** the `omnisnap` process reads the value it started with

#### Scenario: A content process lowered during the load
- **GIVEN** a job running on Linux, and a browser that sets one of its content processes to `oom_score_adj` 0 while a page loads
- **WHEN** the page has loaded and Omnisnap starts measuring it
- **THEN** that content process reads 1000

#### Scenario: The kernel kills an Omnisnap browser, not the user's
- **GIVEN** a Linux machine under memory pressure, with a user browser and an Omnisnap job both running
- **WHEN** the kernel's out-of-memory killer runs
- **THEN** it kills a process of one of Omnisnap's browsers
- **AND** the crash policy retries the capture in a fresh browser, or reports the engine as lost, and the job still writes its bundle
