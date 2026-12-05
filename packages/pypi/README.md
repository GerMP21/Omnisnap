# omnisnap (PyPI)

Thin wrapper around the Omnisnap binary: writes a job, streams progress,
returns the summary. No runtime dependencies, no download at install time.

## API

```python
from omnisnap import run, browsers

summary = run(pages=["http://localhost:3000/"], engines=["chrome", "firefox"],
              out="./omnisnap-out", on_progress=lambda e: print(e["type"]))
print([(r["engine"]["engine"], r["stats"]["report"]) for r in summary["results"]])
```

Keyword options beyond the job's own fields: `allow_small_pages=True` passes
`--allow-small-pages` (no small page is a bot wall, and no small-page warning),
`max_browsers` passes `--max-browsers` (browsers alive at once, default 3; more
engines run in groups), `neutral` sets the job's `neutral` field (fresh
profiles, branded blocking disabled where possible), and `config` names the
config file (`--config`) or is `False` for none (`--no-config`). Without
`config`, the binary reads `omnisnap.config.json` from the current directory
when it exists; the options you pass win over it.

`viewports=[{"width": 1280, "height": 800}, {"width": 390, "height": 844}]`
captures every page at each viewport, each under its own slug
(`<slug>--390x844`), and each result then names its `viewport`.

The binary is `OMNISNAP_BINARY` when it is set, else the one in the wheel for
this platform, else `omnisnap` on `PATH`. Errors are `OmnisnapError` with `code` and `stderr`; findings never
raise.

## Command line

The package also installs the `omnisnap` command, using the same binary.
pip skips release candidates unless asked, hence `--pre`:

```sh
pip install --pre omnisnap                 # into the active environment
omnisnap version
```

```sh
omnisnap browsers                          # the engines found, with versions and paths
omnisnap http://localhost:3000 http://localhost:3000/pricing
omnisnap http://localhost:3000 --engines chrome,firefox --runs 1
omnisnap run job.json --json               # a job file; NDJSON progress on stdout
omnisnap install firefox                   # add Gecko when no Firefox is installed
omnisnap report omnisnap-out               # re-render a bundle's report.html
```

Each run writes a bundle to `./omnisnap-out` (`--out` to change it), with a
self-contained `report.html` to open in a browser. Findings never fail a run:
the exit code is `0` with or without differences, `1` for a usage error, `2`
when no Blink baseline (Chrome, Edge, Chromium, Brave) is available, `3` when
every capture failed, `4` for an internal error and `130` for an interrupt
(`--resume` finishes the job). Every command and flag:
[the main README](https://github.com/GerMP21/Omnisnap#commands).
