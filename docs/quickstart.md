# Quickstart

## From the release (a candidate for now)

One binary, no runtime to install. `SHA256SUMS` on the
[release page](https://github.com/GerMP21/Omnisnap/releases/tag/v0.3.0-rc.3)
lists every asset's SHA-256; the second and third lines check the download
against it (on macOS, `shasum -a 256 -c --ignore-missing SHA256SUMS`).

```sh
curl -fsSLO https://github.com/GerMP21/Omnisnap/releases/download/v0.3.0-rc.3/omnisnap_v0.3.0-rc.3_linux_amd64
curl -fsSLO https://github.com/GerMP21/Omnisnap/releases/download/v0.3.0-rc.3/SHA256SUMS
sha256sum -c --ignore-missing SHA256SUMS
chmod +x omnisnap_v0.3.0-rc.3_linux_amd64 && sudo mv omnisnap_v0.3.0-rc.3_linux_amd64 /usr/local/bin/omnisnap

omnisnap http://localhost:3000 --out ./omnisnap-out
open ./omnisnap-out/report.html        # xdg-open on Linux
```

macOS is `omnisnap_v0.3.0-rc.3_darwin_arm64` (or `_darwin_amd64`), Windows is
`omnisnap_v0.3.0-rc.3_windows_amd64.exe`.

## From source

Requires Go 1.27.4+. A run needs a Blink browser for the baseline (Chrome,
Chromium, Edge, Brave, Opera or Vivaldi; without one it exits 2) and a browser
of another family to compare it with (Firefox, WebKitGTK, or Safari on macOS):
with one family only, it captures and prints a hint, but finds no cross-engine
difference. `omnisnap install firefox` adds Firefox.

```sh
go build -o bin/omnisnap ./cmd/omnisnap
bin/omnisnap http://localhost:3000 --out ./omnisnap-out
open ./omnisnap-out/report.html        # xdg-open on Linux
```

The report has the engines side by side, every difference outlined on both,
Report causes first, and a quiet Info list for expected engine behaviour. A
job file covers many pages:

```json
{
  "pages": [{ "url": "http://localhost:3000/" }, { "url": "http://localhost:3000/pricing", "slug": "pricing" }],
  "engines": ["chrome", "firefox", "webkitgtk"],
  "baseline": "chrome",
  "runs": 2,
  "output": "./omnisnap-out"
}
```

Point `"$schema"` at `https://omnisnap.org/schema/job/1.json` to get validation
and completion in your editor; the same schema is in `schema/job.schema.json`.

```sh
bin/omnisnap run job.json
bin/omnisnap run job.json --resume          # after an interruption
bin/omnisnap browsers                        # what was found, and why
bin/omnisnap check-fonts                     # font parity pre-flight
bin/omnisnap report ./omnisnap-out           # re-render the report
```

No Firefox? `bin/omnisnap install firefox` downloads Mozilla's official build,
verifies its SHA-512 **and** Mozilla's OpenPGP signature, and keeps it in the
Omnisnap cache; `uninstall firefox` removes it. A run that includes Brave or
Edge visits example.com and wikipedia.org once per browser every 7 days, or
after a major version change, to prepare its profile, unless the job is neutral
or you pass `--no-warm`; `bin/omnisnap warm brave` (or `edge`) visits the same
two pages when you run it. Nothing else goes to the network.

**Memory.** By default Omnisnap uses every browser it finds, but keeps at
most three open at once: with more, it captures every page with the first
three (the baseline among them), closes them, and goes on with the next
group. Pages are then captured minutes apart between groups, so a page that
changes over time can differ between them. `--max-browsers N` changes the
limit (with enough memory, set it to the number of engines to capture them
all together), and `--engines` runs fewer browsers, for example
`--engines chrome,firefox,webkit` (one per engine family; `webkit` is
WebKitGTK, else WPE, on Linux and Safari on macOS). On Linux, if
memory still runs out, the system closes one of Omnisnap's browsers before
your own programs; Omnisnap retries that capture or reports the engine.

**Chrome or WebKitGTK dies at startup in a container or on Ubuntu 24.04+?**
Set `OMNISNAP_NO_SANDBOX=1`; it and the other switches are in the README's
[Environment list](../README.md#browsers-and-platforms).

## From a package manager

The npm and PyPI packages carry the same binary, for Linux and macOS (x64 and
arm64) and Windows (x64):

```sh
npx omnisnap http://localhost:3000 --out ./omnisnap-out    # or npm install omnisnap

pip install --pre omnisnap                                # --pre while the release is a candidate
omnisnap http://localhost:3000 --out ./omnisnap-out
```

Each install also gives you the library below.

## From a test suite

```js
import { run } from 'omnisnap';
const summary = await run({ pages: ['http://localhost:3000/'], out: './omnisnap-out' });
```

```python
from omnisnap import run
summary = run(pages=["http://localhost:3000/"], out="./omnisnap-out")
```

Both are thin wrappers around the same binary. From this repository:

```sh
cd packages/npm/omnisnap && npm test          # against a stub binary
cd packages/pypi && python -m pytest
```

## In CI

```yaml
name: Omnisnap report          # the fork follow-up matches this string exactly

on: pull_request

permissions:
  contents: read
  pull-requests: write         # to post the comment

jobs:
  omnisnap:
    uses: GerMP21/Omnisnap/.github/workflows/report.yml@v0.3.0-rc.3
    with:
      start: npm ci && npm run build && npx serve -l 3000 dist
      wait-on: http://localhost:3000
      pages: |
        http://localhost:3000/
        http://localhost:3000/pricing
```

One job per OS (Linux, Windows and macOS — the macOS job carries Safari and
can be limited with the `macos` input), one merged report, one PR comment
(updated in place). Report only: the Action never fails a build. Fork PRs get
their comment from a `workflow_run` follow-up that never runs fork code.

The full setup — the `start` command for your stack, the pages list, the fork
path and the troubleshooting table: [github-action-setup.md](github-action-setup.md).

## Privacy

Captures, reports and browser profiles stay in the output directory and the
Omnisnap cache. There is no service and no upload. `install firefox` downloads
only when invoked. A run that includes Brave or Edge visits example.com and
wikipedia.org once per browser every 7 days, or after a major version change,
so the browser fetches its blocking lists; `--no-warm` or a neutral job turns
that off. `omnisnap warm brave` (or `edge`) visits the same two pages when you
run it. No page content or result is sent anywhere.
