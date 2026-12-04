# Design

## Context

`Merge` (`internal/merge/merge.go`) checks that every input ran the same job (`canonicalJob` ignores `engines`, `output` and `host_id`) and the same schema major. It then assigns host ids in input order, builds the summary from `bundles[0]`'s `schema`, `tool` and `job`, and sorts results, hosts and skipped engines. `Apply` hard-links or copies each planned file with `os.Create`, which overwrites.

## Goals / Non-Goals

**Goals:** the owner's rule for the merged values (2026-12-02); unique renamed ids; no silent overwrite. **Non-goals:** merging different jobs, or bundles of different schema majors (still refused).

## Decisions

1. **Canonical input order first.** `Merge` sorts its inputs by `(hostID, Dir)` before the host-id loop. Renaming, the engine union and every later step then see one order. The directory breaks ties between two bundles of one host, so `--rename-hosts` gives the same names for the same directories.
2. **Engines: union in first-seen order** (owner). It keeps the baseline first, since every input lists it first, and reads like the job a person would write.
3. **Output: the merge's `--out`.** The merged summary describes the merged bundle. An input's output path is a detail of its own machine.
4. **Tool and schema: the highest version** (owner). A small comparison in `merge`: numeric release parts first, then a version without a prerelease after one with it, then the prerelease's dot-separated parts (numbers numerically, otherwise by string), then the full string, so the order is total. `install.compareVersions` is not reused: it ignores prereleases and would put `0.3.0-rc.1` after `0.3.0`.
5. **Rename: reserve every input id.** The first occurrence of an id keeps it. A repeat gets the smallest `-N` that is neither an input id nor already given.
6. **Apply refuses duplicates.** It keeps a set of destinations and returns an error naming both sources before writing a second copy to one path. Merge's plan cannot produce one after decision 5, so this is a guard.

## Risks / Trade-offs

- [`job.output` changes for every merge] → it now names the merged bundle, which is what a reader of the merged summary needs; the release notes say so.

## Migration Plan

Ships in `v0.3.0-rc.2`. Rollback is a revert.

## Open Questions

None.
