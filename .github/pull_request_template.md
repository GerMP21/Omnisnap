<!--
Thank you for contributing! Write this description in your own words; the
diff already shows what changed. See CONTRIBUTING.md, "Submitting a pull
request". Delete any section that doesn't apply, and these comments.
-->

## Why

<!-- The problem this solves or the need it addresses. Link the related issue,
discussion, backlog item or OpenSpec change. -->

## What changes

<!-- What changed, and how users will notice it. Say so explicitly if it breaks
a schema, a CLI flag, the job file, or an existing report's meaning. -->

## How it was verified

<!-- The exact commands you ran and what they reported. If the change can't
reasonably be tested (documentation only, for example), say why. -->

## Out of scope

<!-- What this pull request deliberately leaves for later. -->

## AI use

<!-- The tools used, by name and without model names or versions; what they
were used for; and how you reviewed and verified their output. Write "None"
if no AI tool was used beyond single-line completion or spelling fixes. -->

## Checklist

- [ ] Every commit is signed off (`git commit -s`) by its author, under the [Developer Certificate of Origin](https://github.com/GerMP21/Omnisnap/blob/main/DCO.txt). AI tools neither author nor sign off commits.
- [ ] Everyone who contributed has signed the [Contributor License Agreement](https://github.com/GerMP21/Omnisnap/blob/main/CLA.md), or will sign it in a comment when the `Omnisnap CLA` check asks. If an employer or a client may own this work, I read section 5.2 of the agreement.
- [ ] The change meets the [basic requirements](https://github.com/GerMP21/Omnisnap/blob/main/CONTRIBUTING.md#basic-requirements): tests, comments, the README, quickstart and module spec, and the developer wiki in `docs/internals/`, all updated in this pull request.
- [ ] The checks in [Build and test](https://github.com/GerMP21/Omnisnap/blob/main/CONTRIBUTING.md#build-and-test) pass locally (`go test ./...`, `golangci-lint run ./...`, `go test ./test/internals/`).
