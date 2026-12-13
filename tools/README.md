# Tools

Contributor tools. None of them is shipped: the release builds only
`./cmd/omnisnap`.

## Model training

`train.py` trains the cause classifier from a dataset exported by
`omnisnap-lab dataset`: gradient-boosted trees, GroupKFold by site, fixed seed
(7) and fixed rounds, so the same dataset gives the same model bytes with the
pinned LightGBM version.

```
python -m venv .venv && . .venv/bin/activate
pip install -r tools/requirements.txt
python tools/train.py --data lab-out/dataset --models assets/model
go test ./internal/triage/ -run ModelParity
```

Outputs: `assets/model/gbdt.json` (evaluated by `internal/triage`),
`gbdt.txt` (LightGBM native, for other tools), `gbdt-meta.json` (features, tau,
CV metrics), `parity.csv` in the dataset directory, and
`testdata/model/parity.json` (`--parity`), the Go evaluator's fixture: it is
committed with the model and read by
`go test ./internal/triage/ -run ModelParity`, so a model trained without it
is checked against stale scores. A dataset row's label is
1 for an injected bug, 0 for a natural cause of a clean page; compare recall and
false alarms, not precision.

## Other tools

- `release/`: the release check and staging (`go run ./tools/release`) and
  `wheels.py`, which builds the PyPI wheels. See
  [Release process](../docs/internals/Release-Process.md).
- `site/`: `build.py` writes omnisnap.org into `_site/`, and `test_build.py`
  tests it. See [Website](../docs/internals/Website.md).
- `smoke/safari/`: the Safari smoke test, run on macOS. See
  [Testing and CI](../docs/internals/Testing-and-CI.md).
- `contrib/`: the DCO and CLA checks that
  `.github/workflows/contributions.yml` runs on every pull request
  (`go run ./tools/contrib dco|cla`). See
  [Contribution checks](../docs/internals/Contribution-Checks.md).
