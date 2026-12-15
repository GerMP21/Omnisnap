# Contribution checks

How a pull request's DCO sign-offs and CLA signatures are checked. The rules
contributors follow are in [`CONTRIBUTING.md`](https://github.com/GerMP21/Omnisnap/blob/main/CONTRIBUTING.md), "Signing off your commits (DCO)" and "Contributor License Agreement (CLA)"; the texts are [`DCO.txt`](https://github.com/GerMP21/Omnisnap/blob/main/DCO.txt), [`CLA.md`](https://github.com/GerMP21/Omnisnap/blob/main/CLA.md) and [`CLA-ENTITY.md`](https://github.com/GerMP21/Omnisnap/blob/main/CLA-ENTITY.md). This page is how the checks work.

## The workflow

[`contributions.yml`](https://github.com/GerMP21/Omnisnap/blob/main/.github/workflows/contributions.yml) has two jobs, both running `go run ./tools/contrib <check>`:

| Job | Runs on | Permissions | Sets |
|---|---|---|---|
| `DCO` | `pull_request_target` (opened, reopened, synchronize) | `contents: read`, `pull-requests: read`, `statuses: write` | the `Omnisnap DCO` status; the job fails too when a commit fails |
| `CLA` | `pull_request_target`, and `issue_comment` on a pull request when the comment could be a signature or a `recheck` | `contents: write` (the record), `pull-requests: write` (the comment), `statuses: write` | the `Omnisnap CLA` status, and one comment on the pull request |

Both use `pull_request_target` because a pull request from a fork gets no write token on `pull_request`, and the CLA check must write. The price is that the token can write, so the workflow checks out the base branch (the event's default), never the pull request, and runs only `tools/contrib` from it. The commits are read as data through the REST API, the event payload is parsed by the Go code rather than interpolated into a shell, `persist-credentials` is off, and the Go cache is off, so a fork cannot seed it. GitHub takes `pull_request_target` from the workflow file on the base branch and `issue_comment` from the file on the default branch, so signing in a comment only works once the workflow is on `main`.

Since 2026-12-02 GitHub blocks `pull_request_target` by default in public repositories that have no Actions event policy ([Securely using `pull_request_target`](https://docs.github.com/en/actions/reference/security/securely-using-pull_request_target#default-policy-for-pull_request_target)): the run ends in a startup failure, with no jobs and nothing in a log. The repository has an Actions policy (Settings, Actions, Policies) that targets only `contributions.yml` and allows `pull_request_target` and `issue_comment`. If the checks stop appearing on pull requests, check that policy and its Policy insights first. Do not widen it to other workflows.

The checks report through commit statuses on the pull request's head, not through the jobs' own results. A job's check run belongs to the run that made it: when someone signs in a comment, that run cannot turn the pull request's earlier failed run green. A status with the same context can be replaced. So the CLA job exits 0 when signatures are missing (the status says so) and fails only when the check could not run; branch protection on `main` and `dev` should require the `Omnisnap DCO` and `Omnisnap CLA` statuses.

## The DCO check

`dcoProblems` (in [`dco.go`](https://github.com/GerMP21/Omnisnap/blob/main/tools/contrib/dco.go)) reads each commit's message, author and committer, and fails it when:

- no `Signed-off-by:` trailer has the author's email (compared without case) and a name;
- a `Signed-off-by:` line is not in the form `Name <email>` (reported, not skipped, so a typo is visible);
- the author, the committer, or any sign-off is an automated identity: `isAutomated` (in [`identity.go`](https://github.com/GerMP21/Omnisnap/blob/main/tools/contrib/identity.go)) knows Claude Code's `noreply@anthropic.com`, Cursor's agent, `action@github.com`, GitHub's `noreply@github.com`, every `…[bot]@users.noreply.github.com` and the Copilot coding agent;
- the committer is another person who did not sign it off. GitHub's web interface (`noreply@github.com`) is accepted as a committer, because the author is still the person.

Merge commits get the same rules. The pull request commits endpoint lists at most 250 commits, so a larger pull request is refused rather than checked in part.

## The CLA check

`requiredSigners` (in [`cla.go`](https://github.com/GerMP21/Omnisnap/blob/main/tools/contrib/cla.go)) decides who must have signed: whoever opened the pull request, the GitHub account linked to each commit's author, and every person a `Co-authored-by:` trailer credits. An email is matched to an account when a commit of the same pull request links it, or when it is a GitHub noreply address (`ID+login@…`, or the old `login@…`, which costs one `/users/{login}` lookup). Bots, the automated identities above and the repository owner need no signature. An author or co-author that cannot be matched is a problem the check lists, and fails on, because that person could never sign.

Signatures are kept in `signatures/individual-cla-<version>.json` on the `cla-signatures` branch, an orphan branch that shares no history with the code. Each entry has the signer's numeric GitHub ID (the key: a login can change hands), login, the comment's time, ID and link, and the pull request. The file's header records the version and the SHA-256 of `CLA.md`.

A comment counts as a signature only if its whole text, with whitespace folded, is `claPhrase`. `recordSignature` rereads the file and writes it with the blob SHA it read; GitHub refuses a write against a stale SHA (409 or 422), and the check rereads and retries up to five times, so two pull requests signing at once both land. The first signature creates the branch through the Git data API (a tree, a parentless commit, a ref); a 422 there means another run created it first, and it retries the same way.

The comment is found again by a marker at its start, and only a bot's comment with the marker counts, so nobody can take it over by quoting the marker. It is posted when something is missing and edited from then on, until it says that everyone signed; a pull request that passes from the start gets none.

## Changing the CLA

`claSHA256` is the SHA-256 of `CLA.md` with LF line endings. The check refuses to run when the file differs, and `TestCLADocumentMatchesItsVersion` fails, so any edit to the text forces a decision: a new text is a new version. Bump `claVersion`, `claPhrase` and `claSHA256` together, and the version line and the phrase in `CLA.md`. The new version's signatures go to a new file, so everyone signs again, as section 13 of the agreement expects; the old file stays as the record of the old version. The entity agreement is not hashed: its signatures are issues, which keep their own text.

## Tests

`go test ./tools/contrib/` runs without network: the DCO rules case by case, `requiredSigners` with every kind of contributor, and the whole flow against an in-memory GitHub (`fakeGitHub` in `cla_test.go`): opened unsigned, a look-alike comment ignored, a signature with stray whitespace recorded once, a second pull request passing at once, concurrent writes retried, a record of another text refused, a changed `CLA.md` refused, and the owner's and bots' pull requests exempt.

## Source files

- [`.github/workflows/contributions.yml`](https://github.com/GerMP21/Omnisnap/blob/main/.github/workflows/contributions.yml): runs both checks on pull requests and comments
- [`tools/contrib/main.go`](https://github.com/GerMP21/Omnisnap/blob/main/tools/contrib/main.go): the command, the event, the statuses, the comment and the run summary
- [`tools/contrib/dco.go`](https://github.com/GerMP21/Omnisnap/blob/main/tools/contrib/dco.go): the DCO rules for one commit
- [`tools/contrib/cla.go`](https://github.com/GerMP21/Omnisnap/blob/main/tools/contrib/cla.go): the CLA version, who must sign, the signature record, the comment
- [`tools/contrib/identity.go`](https://github.com/GerMP21/Omnisnap/blob/main/tools/contrib/identity.go): trailers, automated identities, GitHub noreply addresses
- [`tools/contrib/github.go`](https://github.com/GerMP21/Omnisnap/blob/main/tools/contrib/github.go): the REST calls, on net/http
- [`CLA.md`](https://github.com/GerMP21/Omnisnap/blob/main/CLA.md): the individual agreement
- [`CLA-ENTITY.md`](https://github.com/GerMP21/Omnisnap/blob/main/CLA-ENTITY.md): the entity agreement
- [`.github/ISSUE_TEMPLATE/entity_cla.yml`](https://github.com/GerMP21/Omnisnap/blob/main/.github/ISSUE_TEMPLATE/entity_cla.yml): the form an entity signs with
- [`.github/pull_request_template.md`](https://github.com/GerMP21/Omnisnap/blob/main/.github/pull_request_template.md): the checklist that reminds contributors of both
- [`DCO.txt`](https://github.com/GerMP21/Omnisnap/blob/main/DCO.txt): the Developer Certificate of Origin 1.1
