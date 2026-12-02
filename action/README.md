# Omnisnap Action

Report-only cross-engine layout comparison on GitHub runners. One reusable
workflow (one job per OS — Linux, Windows and macOS, with Safari — plus the merged
report and one PR comment) and this composite action for custom matrices.

> **Slow Linux setup: use `v0.1.0-rc.5` or later.** The Ubuntu job installs
> WebKitGTK, Weston and the parity fonts from the Ubuntu package mirror, which
> can be slow depending on demand (on 2026-11-20 it served about 50 KB/s). Up to
> `v0.1.0-rc.4` that download had no time limit of its own: it could take 15
> minutes or more, or run into GitHub's 30-minute job limit and leave the report
> without a Linux host. From `v0.1.0-rc.5` the Action caches the packages per
> runner image, so a later run on the same image downloads nothing, and stops
> downloading after `setup-timeout` (300 s by default): past it the job warns
> and captures with Chrome and Firefox. A pull request's first run still pays
> for the download, so on a slow day that run can lose WebKitGTK.

**Setting it up in your repository:** [docs/github-action-setup.md](../docs/github-action-setup.md)
— the workflow file, the `start` command per stack, the pages list, and the
fork path.

```yaml
on: pull_request
jobs:
  omnisnap:
    uses: GerMP21/Omnisnap/.github/workflows/report.yml@v0.2.0-rc.5
    with:
      start: npm ci && npm run build && npx serve -l 3000 dist
      wait-on: http://localhost:3000
      pages: |
        http://localhost:3000/
        http://localhost:3000/pricing
```

The job never fails the build. Before a release exists, `binary` points the
action at an executable you built yourself (this is how `e2e-action.yml` tests
it), and `allow-small-pages` drops the bot-wall rule (under 50 elements with an
empty or challenge title) and the small-page warning, for the planted pages.

The action runs the binary in the workspace, so the repository's
`omnisnap.config.json` (README, "Config file") applies to the capture. The
action always writes `baseline` and `runs` into its job file from its inputs
(defaults `chrome` and `2`), and those win over the config file; the file's
other settings (`engines` when the input is empty, `viewport` or `viewports`
when the `viewports` input is empty, `timeouts`, `probes`, `fontParity`,
`neutral`, `hostId`) apply.

`viewports` takes one `WIDTHxHEIGHT` per line. With more than one, every page
is captured at each viewport under its own slug (`pricing--390x844`), the
report and the comment name the viewport next to the URL, and the job takes
about that many times as long.

On Linux the action installs the parity fonts, plus Weston and the WebKitGTK
driver when WebKitGTK is wanted (`engines` empty, or naming `webkitgtk`). The
downloaded packages are cached per runner image with `actions/cache`: an exact
hit installs them with no download at all, and a miss downloads them under
`setup-timeout` (default 300 s). Past that the step warns, and the capture goes
on with the engines the image ships (Chrome and Firefox). The cache belongs to
your repository: a pull request's first run downloads the packages and its
later pushes reuse them, and pull requests can also read the caches of the
default branch. The logic is in [`linux-engines.sh`](linux-engines.sh).

For your own matrix, use the composite action directly — it is referenced by
path, because the repository root has no `action.yml`:

```yaml
- uses: GerMP21/Omnisnap/action@v0.2.0-rc.5
  with:
    version: v0.2.0-rc.5
    pages: |
      http://localhost:3000/
```

 Fork PRs get their comment from a `workflow_run`
follow-up that never runs fork code (see [Pull requests from forks](#pull-requests-from-forks)). The macOS job
carries Safari and is on by default (`macos: every`); `labelled` runs it only
on PRs labelled `omnisnap:safari` and `never` drops it.

## Pull requests from forks

A `pull_request` run started by a fork gets a read-only `GITHUB_TOKEN`, so it
cannot post its comment. `report.yml` skips its own comment step when the PR
head is another repository, and the comment comes from a `workflow_run`
follow-up that never checks out or executes fork code.

The follow-up is
[`.github/workflow-templates/omnisnap-fork-comment.yml`](../.github/workflow-templates/omnisnap-fork-comment.yml).
Copy it to `.github/workflows/` in your repository, on the **default branch**
(GitHub only fires `workflow_run` for a file that exists there), and set
`workflows:` to the `name:` of the workflow that calls `report.yml`.

Full explanation — permissions, the three-level chaining limit, the cross-run
artifact download, troubleshooting:
[docs/github-action-fork-comments.md](../docs/github-action-fork-comments.md).

Note that GitHub's template gallery reads `workflow-templates/` from an
organization's `.github` repository; in this project repository the folder is
an inert, versioned copy.
