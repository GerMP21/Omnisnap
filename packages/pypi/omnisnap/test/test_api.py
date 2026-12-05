"""Task 84: the Python API against a stub binary."""
import json
import os
import stat
import sys
from pathlib import Path

import pytest

import omnisnap
from omnisnap import OmnisnapError, browsers, merge, report, run

STUB = r'''#!{python}
import json, os, sys
from pathlib import Path
args = sys.argv[1:]
out_index = args.index("--out") if "--out" in args else None
out = args[out_index + 1] if out_index is not None else "./omnisnap-out"
def progress(t, **kw):
    print(json.dumps({{"type": t, **kw}}), flush=True)
if args[0] == "browsers":
    print(json.dumps([{{"id": "chrome", "family": "blink", "protocol": "cdp", "executable": "/bin/chrome", "version": "157", "name": "Chrome", "source": "path"}}]))
    sys.exit(0)
if args[0] == "run":
    if "--max-browsers" in args:
        cap = args[args.index("--max-browsers") + 1]
        if not cap.isdigit() or int(cap) < 1:
            sys.stderr.write('omnisnap: invalid value "' + cap + '" for flag -max-browsers: want a whole number of 1 or more\n')
            sys.exit(1)
    progress("job", pages=1)
    progress("warning", message="skipped brave: not installed", engine="brave")
    progress("pageStart", slug="home")
    progress("capture", slug="home", engine="chrome", run="a", nodes=42, ms=12)
    progress("pageDone", slug="home", status="ok")
    if os.environ.get("STUB_FAIL") == "1":
        sys.stderr.write("stub: capture failed\n")
        sys.exit(3)
    Path(out).mkdir(parents=True, exist_ok=True)
    summary = {{"$schema": "x", "tool": {{"name": "omnisnap", "version": "1.0.0"}},
               "generated": "2026-11-18T00:00:00Z", "job": {{}}, "hosts": [], "skipped": [], "pages": [], "results": []}}
    Path(out, "summary.json").write_text(json.dumps(summary))
    Path(out, "stub-args.json").write_text(json.dumps(args))
    progress("done", summary=str(Path(out, "summary.json")))
    sys.exit(0)
if args[0] == "merge":
    dest = Path(args[args.index("-o") + 1])
    dest.mkdir(parents=True, exist_ok=True)
    dest.joinpath("summary.json").write_text(json.dumps({{"tool": {{"name": "omnisnap", "version": "1.0.0"}}}}))
    sys.exit(0)
if args[0] == "report":
    Path(args[1], "report.html").write_text("<!doctype html>")
    sys.exit(0)
sys.exit(2)
'''


@pytest.fixture()
def stub(tmp_path, monkeypatch):
    script = tmp_path / "stub.py"
    script.write_text(STUB.format(python=sys.executable))
    script.chmod(script.stat().st_mode | stat.S_IEXEC)
    shim = tmp_path / ("omnisnap.cmd" if sys.platform.startswith("win") else "omnisnap")
    if sys.platform.startswith("win"):
        shim.write_text(f'@echo off\r\n"{sys.executable}" "{script}" %*\r\n')
    else:
        shim.write_text(f'#!/bin/sh\nexec "{sys.executable}" "{script}" "$@"\n')
        shim.chmod(0o755)
    monkeypatch.setenv("OMNISNAP_BINARY", str(shim))
    return shim


def test_run_streams_progress_in_order(stub, tmp_path):
    events = []
    summary = run(pages=["http://localhost:3000/"], engines=["chrome"], out=str(tmp_path / "out"),
                  on_progress=lambda e: events.append(e["type"]))
    assert summary["tool"]["name"] == "omnisnap"
    # A warning event (settle-public-surface-questions) reaches on_progress
    # like the others.
    assert events == ["job", "warning", "pageStart", "capture", "pageDone", "done"]
    job = json.loads((tmp_path / "out" / "omnisnap-job.json").read_text())
    assert job["pages"] == [{"url": "http://localhost:3000/"}]
    assert job["engines"] == ["chrome"]


@pytest.mark.parametrize("allow, want", [(True, True), (False, False)])
def test_allow_small_pages_flag(stub, tmp_path, allow, want):
    out = tmp_path / f"out-{allow}"
    omnisnap.run(pages=["http://localhost:3000/"], out=str(out), allow_small_pages=allow)
    args = json.loads((out / "stub-args.json").read_text())
    assert ("--allow-small-pages" in args) == want, args


@pytest.mark.parametrize("cap, want", [(2, ["--max-browsers", "2"]), (8, ["--max-browsers", "8"]), (None, None)])
def test_max_browsers_flag(stub, tmp_path, cap, want):
    out = tmp_path / f"out-{cap}"
    run(pages=["http://localhost:3000/"], out=str(out), max_browsers=cap)
    args = json.loads((out / "stub-args.json").read_text())
    if want is None:
        assert "--max-browsers" not in args, args
    else:
        i = args.index("--max-browsers")
        assert args[i:i + 2] == want, args


@pytest.mark.parametrize("config, want", [
    ("ci.config.json", ["--config", str(Path("ci.config.json").resolve())]),
    (False, ["--no-config"]),
    (None, None),
])
def test_config_flag(stub, tmp_path, config, want):
    out = tmp_path / f"out-{config}"
    run(pages=["http://localhost:3000/"], out=str(out), config=config)
    args = json.loads((out / "stub-args.json").read_text())
    flags = [i for i, a in enumerate(args) if a in ("--config", "--no-config")]
    if want is None:
        assert not flags, args
    else:
        assert args[flags[0]:flags[0] + len(want)] == want, args


@pytest.mark.parametrize("neutral", [True, False, None])
def test_neutral_job_field(stub, tmp_path, neutral):
    out = tmp_path / f"out-{neutral}"
    run(pages=["http://localhost:3000/"], out=str(out), neutral=neutral)
    job = json.loads((out / "omnisnap-job.json").read_text())
    if neutral is None:
        assert "neutral" not in job, job
    else:
        assert job["neutral"] is neutral, job
    args = json.loads((out / "stub-args.json").read_text())
    assert "--neutral" not in args, args


@pytest.mark.parametrize("host_id", ["laptop", None])
def test_host_id_job_field(stub, tmp_path, host_id):
    out = tmp_path / f"out-{host_id}"
    run(pages=["http://localhost:3000/"], out=str(out), host_id=host_id)
    job = json.loads((out / "omnisnap-job.json").read_text())
    if host_id is None:
        assert "hostId" not in job, job
    else:
        assert job["hostId"] == host_id, job


@pytest.mark.parametrize("viewports", [[{"width": 1280, "height": 800}, {"width": 390, "height": 844}], None])
def test_viewports_job_field(stub, tmp_path, viewports):
    out = tmp_path / f"out-{viewports is None}"
    run(pages=["http://localhost:3000/"], out=str(out), viewports=viewports)
    job = json.loads((out / "omnisnap-job.json").read_text())
    if viewports is None:
        assert "viewports" not in job, job
    else:
        assert job["viewports"] == viewports, job


def test_call_without_new_options_is_unchanged(stub, tmp_path):
    out = tmp_path / "out"
    run(pages=["http://localhost:3000/"], engines=["chrome"], out=str(out))
    args = json.loads((out / "stub-args.json").read_text())
    assert args == ["run", str((out / "omnisnap-job.json").resolve()), "--json", "--out", str(out.resolve())]
    job = json.loads((out / "omnisnap-job.json").read_text())
    assert job == {"pages": [{"url": "http://localhost:3000/"}], "engines": ["chrome"]}


def test_invalid_cap_reaches_the_binary(stub, tmp_path):
    with pytest.raises(OmnisnapError) as info:
        run(pages=["http://localhost:3000/"], out=str(tmp_path / "out"), max_browsers=0)
    assert info.value.code == 1
    assert "max-browsers" in info.value.stderr


def test_nonzero_exit_is_typed(stub, tmp_path, monkeypatch):
    monkeypatch.setenv("STUB_FAIL", "1")
    with pytest.raises(OmnisnapError) as info:
        run(pages=["http://localhost:3000/"], out=str(tmp_path / "out"))
    assert info.value.code == 3
    assert "capture failed" in info.value.stderr


def test_browsers(stub):
    got = browsers()
    assert got[0]["id"] == "chrome"


def test_merge_and_report(stub, tmp_path):
    summary = merge(["/a", "/b"], str(tmp_path / "merged"))
    assert summary["tool"]["name"] == "omnisnap"
    bundle = tmp_path / "bundle"
    bundle.mkdir()
    html = report(str(bundle))
    assert Path(html).read_text().startswith("<!doctype")


def test_version_exposed():
    assert omnisnap.__version__ == "0.3.0rc3"


def test_types_match_the_schema_field_names():
    """Backlog B27: the TypedDicts are written by hand. Summary, Result and
    Cause must have exactly the schema's fields: none missing, none extra."""
    from omnisnap import types

    root = Path(__file__).resolve().parents[4]
    schema = json.loads((root / "schema" / "summary.schema.json").read_text())
    problems = []
    for name, props in (("Summary", schema["properties"]),
                        ("Result", schema["$defs"]["result"]["properties"]),
                        ("Cause", schema["$defs"]["cause"]["properties"])):
        cls = getattr(types, name)
        have = set(cls.__required_keys__) | set(cls.__optional_keys__)
        problems += [f"{name}.{f} is in the schema but not in types.py" for f in sorted(set(props) - have)]
        problems += [f"{name}.{f} is in types.py but not in the schema" for f in sorted(have - set(props))]
    assert problems == []


def test_license_copy_matches_the_repository():
    """The wheel ships packages/pypi/LICENSE.txt (license-files): it must be
    the repository's LICENSE.txt, word for word."""
    pypi = Path(__file__).resolve().parents[2]
    root = pypi.parent.parent
    if not (root / "LICENSE.txt").is_file():
        pytest.skip("not in a repository checkout")
    assert (pypi / "LICENSE.txt").read_bytes() == (root / "LICENSE.txt").read_bytes()
