# merge-determinism Specification

## Purpose
`omnisnap merge` gives one result for one set of inputs, whatever their order.

## Requirements

### Requirement: The merged summary does not depend on input order

Merging the same bundles in any order SHALL write a byte-identical `summary.json`, also when the inputs list different engines, outputs and tool versions.

#### Scenario: Three hosts in two orders
- **WHEN** bundles from hosts `linux`, `macos` and `windows`, with different engine lists, outputs and tool versions, are merged as `linux macos windows` and as `windows linux macos`
- **THEN** the two `summary.json` files are byte-identical

### Requirement: The merged job and tool are defined

The merged job's `engines` SHALL be the union of the inputs' engines, in the order they are first seen when the inputs are sorted by host id and then by directory. Its `output` SHALL be the merge's output directory. The merged `tool` SHALL be the input tool with the highest version, where a release sorts after its candidates, and `schema` SHALL be the highest schema version among the inputs.

#### Scenario: A candidate and a release
- **WHEN** one input was written by `0.3.0-rc.2` and another by `0.3.0`
- **THEN** the merged `tool.version` is `0.3.0`

#### Scenario: Different engines
- **WHEN** host `linux` ran `chrome, firefox` and host `macos` ran `chrome, safari`
- **THEN** the merged job's `engines` is `chrome, firefox, safari`

### Requirement: Renamed hosts get unique ids

With `--rename-hosts`, a host id seen again SHALL get the suffix `-N` with the smallest N ≥ 2 such that the new id is neither an input's host id nor an id already given. Applying a merge SHALL fail, without overwriting, when two copies of the plan have the same destination.

#### Scenario: a, a and a-2
- **WHEN** three inputs have host ids `a`, `a` and `a-2` and `--rename-hosts` is given
- **THEN** the merged hosts are `a`, `a-2` and `a-3`, each with its own files
