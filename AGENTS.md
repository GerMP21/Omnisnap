# Omnisnap

Rules for every coding agent working in this repository. Claude Code reads them
through `CLAUDE.md`, which imports this file and adds the one rule that applies
only to Claude Code cloud sessions.

## Git

- Never commit, amend, push, or open a pull request, unless a tool-specific
  file (today only `CLAUDE.md`, for Claude Code cloud sessions) says otherwise
  for your environment. Leave every change uncommitted in the working tree;
  the owner commits and pushes them.
- Do not treat an earlier "push it" or "commit it" as standing permission; this
  rule applies unless the owner asks for that specific action in the message
  being handled.
- Opening a pull request always needs the owner's ask.
- Never force-push, rewrite history that has been pushed, or push to `main`.
- Never add a `Signed-off-by:` trailer, and never post the CLA signature
  phrase, in anyone's name, your own included: the DCO and the CLA are
  statements only a person can make (`CONTRIBUTING.md`, "Signing off your
  commits (DCO)"). Credit yourself with `Co-Authored-By:` instead.
- When a task is finished, give the owner:
  - a ready-to-use commit message for it (subject, blank line, body), unless it
    was already committed, and
  - when a branch or pull request is part of the work, the PR title and body.

## Planning

- A planned change is an OpenSpec change under `openspec/changes/` (proposal,
  design, `tasks.md`), driven by the `openspec` CLI and the `openspec-*`
  skills. Its `tasks.md` is the only place its tasks are tracked.
- `tasks/backlog.md` holds problems nobody has planned yet. When one is picked
  up, its Status line points at the change instead of repeating it.
- `tasks/todo.md` and `tasks/plan.md` are the closed record of the first plan
  (2026-11-08, which they call "v1"; not the version `v1`); do not add work
  to them.
- How to plan and propose a change: "Planning significant changes" in
  `CONTRIBUTING.md`.

## History (work journal)

The History MCP is the owner's work journal; Omnisnap's project key there is
`ZANZIBAR`. This section applies to sessions working for the owner, where the
History MCP is configured; an outside contributor's agent skips it. Register in
the same session as the work, not afterwards:

- **Every feature** (a backlog item, an OpenSpec change): `search` first so it
  is not a duplicate, then `create_feature`. Move it with
  `change_feature_status` as it is picked up, blocked, finished or dropped
  (blocked and dropped carry the reason).
- **Every decision** (the owner's calls and any design choice made between
  alternatives): `propose_decision` with context, the decision, the
  alternatives and the consequences, linked to its features. Only the owner
  accepts it, on the web.
- **Every finished unit of work, and work that was not done:** `log_work` with
  the outcome, the reason and the evidence (`GerMP21/Omnisnap` plus the commit
  hash once there is one; otherwise the files), linked to its features and
  decisions.
- Before saying something was or was not done, `search` History (and the git
  log); an empty result means "no record", not "not done".
- Fix a wrong entry with `correct_entry`, never with a second entry.
- When the History MCP is not connected, end the task with the list of
  features, decisions and work that still need registering.

## Developer wiki

- `docs/internals/` is the developer wiki; `.github/workflows/wiki.yml`
  publishes it to the GitHub Wiki when `main` changes. Never edit the GitHub
  Wiki directly.
- Every change updates, in the same change, every page there that describes
  what it touched (rule 7 in `CONTRIBUTING.md`): `grep -rl '<path>'
  docs/internals/` finds them. New files go in a page's `## Source files`.
- `go test ./test/internals/` must pass.
