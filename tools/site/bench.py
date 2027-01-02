"""The measured results on omnisnap.org (specs/SPEC-website.md, "Benchmarks").

Every number on /benchmarks/ and in the landing page's summary is read here,
when the site is built, from the reports committed under bench/results/
(bench/report.schema.json). Nothing is computed from them beyond choosing a
report and formatting it, and a field this module does not know stops the
build, so no result is dropped silently.
"""

from __future__ import annotations

import datetime
import html
import json
import pathlib
import re
from typing import Any, Callable, Iterable

REPO = "GerMP21/Omnisnap"
GITHUB = f"https://github.com/{REPO}"
SCHEMA = "bench-report/1"


class BuildError(Exception):
    """A problem that must stop the build, and so the deploy."""


# Choosing the reports --------------------------------------------------------

RELEASE_TAG = re.compile(r"^v(\d+)\.(\d+)\.(\d+)(?:-(alpha|beta|rc)\.(\d+))?$")
_PRE = {"alpha": 0, "beta": 1, "rc": 2, None: 3}


def release_order(tag: str) -> tuple[int, ...] | None:
    """A sort key for a release tag, or None for anything else (a development build)."""
    m = RELEASE_TAG.match(tag)
    if not m:
        return None
    major, minor, patch, pre, n = m.groups()
    return int(major), int(minor), int(patch), _PRE[pre], int(n or 0)


class Shown:
    """The report shown for one set."""

    def __init__(self, directory: str, doc: dict, set_doc: dict, date: datetime.datetime):
        self.dir = directory  # its name under bench/results/
        self.doc = doc
        self.set = set_doc
        self.date = date

    @property
    def name(self) -> str:
        return self.set["name"]

    @property
    def version(self) -> str:
        return self.doc["omnisnap"]["version"]


def load_reports(results: pathlib.Path, tag: str) -> dict[str, Shown]:
    """The newest report of each set that was measured with a release.

    A report measured with a development build is history: it is skipped. A
    report that cannot be trusted stops the build, naming its file.
    """
    deployed = release_order(tag)
    if deployed is None:
        raise BuildError(f"{tag!r} is not a release tag")
    shown: dict[str, Shown] = {}
    for path in sorted(results.glob("*/report.json")):
        where = f"bench/results/{path.parent.name}/report.json"
        try:
            doc = json.loads(path.read_text(encoding="utf-8"))
        except (OSError, ValueError) as e:
            raise BuildError(f"{where}: cannot be read: {e}") from e
        found = doc.get("schema") if isinstance(doc, dict) else None
        if found != SCHEMA:
            raise BuildError(f"{where}: its format is {found!r}, and this build knows only {SCHEMA}")
        try:
            build = doc["omnisnap"]
            order = release_order(build["version"])
            if order is None:
                continue
            if build["dirty"]:
                raise BuildError(f"{where}: measured with {build['version']} from a modified tree")
            for c in doc.get("capture", []):
                if c["dirty"]:
                    raise BuildError(f"{where}: captured from a modified tree, commit {short(c['commit'])}")
            if order > deployed:
                raise BuildError(f"{where}: measured with {build['version']}, a later release than {tag}, the one being deployed")
            date = datetime.datetime.fromisoformat(doc["date"].replace("Z", "+00:00"))
            for s in doc["sets"]:
                old = shown.get(s["name"])
                if old is None or date > old.date:
                    shown[s["name"]] = Shown(path.parent.name, doc, s, date)
        except (KeyError, TypeError, ValueError, AttributeError) as e:
            raise BuildError(f"{where}: not a valid report: {type(e).__name__}: {e}") from e
    return shown


# Formatting ------------------------------------------------------------------

LABELS = ("bug", "acceptable", "capture", "unclear")  # the labelling guide's categories
TALL = 40  # a table with more rows than this scrolls in its own box
LIST_MAX = 10  # lists longer than this are counted, as report.md does

NAMES = {
    "chrome": "Chrome", "chromium": "Chromium", "edge": "Edge", "firefox": "Firefox", "safari": "Safari",
    "webkitgtk": "WebKitGTK", "wpe": "WPE", "blink": "Blink", "gecko": "Gecko", "webkit": "WebKit",
    "held-out": "Held-out half", "development": "Development half", "all": "All",
}


def esc(v: Any) -> str:
    return html.escape(str(v), quote=True)


def name(key: str) -> str:
    return esc(NAMES.get(key, key))


def code(v: Any) -> str:
    return f"<code>{esc(v)}</code>"


def short(commit: str) -> str:
    return commit[:7]


def not_measured(why: str) -> str:
    return f'<span class="unmeasured">not measured: {esc(why)}</span>'


def prop(p: dict) -> str:
    """k/n with its rate and 95% Wilson interval, as report.md writes it."""
    known(p, {"k", "n", "rate", "low", "high"}, "a proportion")
    if p["n"] == 0 or p.get("rate") is None:
        return not_measured("no cases")
    return f"{p['k']}/{p['n']} ({p['rate'] * 100:.1f}%, 95% CI {p['low'] * 100:.1f}–{p['high'] * 100:.1f}%)"


def count(c: dict, pages: str = "pages") -> str:
    return f"{c['count']} over {c['cases']} {pages}, {c['perPage']:.2f} per page"


def ms(t: dict | None, field: str) -> str:
    return f"{t[field]} ms" if t and t["n"] else "–"


def known(doc: dict, fields: Iterable[str], where: str) -> None:
    extra = sorted(set(doc) - set(fields))
    if extra:
        raise BuildError(f"{where} has a field this build does not know: {', '.join(extra)}")


def table(head: list[str], rows: list[list[str]], label: str) -> str:
    """A table in its own scroller (sideways, and down when it is very long);
    the first cell of a row is its header."""
    top = "".join(f'<th scope="col">{h}</th>' for h in head)
    body = "".join(
        f'<tr><th scope="row">{r[0]}</th>' + "".join(f"<td>{c}</td>" for c in r[1:]) + "</tr>" for r in rows)
    tall = " tall" if len(rows) > TALL else ""
    return (f'<div class="table-scroll{tall}" role="region" aria-label="{esc(label)}" tabindex="0"><table>'
            f"<thead><tr>{top}</tr></thead><tbody>{body}</tbody></table></div>")


# Charts ----------------------------------------------------------------------

BAR, GAP, LABEL, ROW = 10, 3, 18, 12  # heights in CSS pixels


def chart(rows: list[tuple[str, list[dict | None]]]) -> str:
    """Horizontal bars with their 95% intervals, on a 0-100% axis.

    Positions across are percentages of the drawing's own width, so it fits
    any screen without scaling its text. The table beside it is the
    accessible form.
    """
    marks, y = [], 0
    for label, series in rows:
        marks.append(f'<text class="chart-label" x="0" y="{y + 12}">{label}</text>')
        y += LABEL
        for i, p in enumerate(series):
            if p and p["n"] and p.get("rate") is not None:
                rate, low, high = (f"{p[k] * 100:.2f}%" for k in ("rate", "low", "high"))
                mid = y + BAR / 2
                marks.append(
                    f'<rect class="chart-bar chart-bar-{i + 1}" x="0" y="{y}" width="{rate}" height="{BAR}"/>'
                    f'<g class="chart-ci"><line x1="{low}" y1="{mid:g}" x2="{high}" y2="{mid:g}"/>'
                    f'<line x1="{low}" y1="{y + 2}" x2="{low}" y2="{y + BAR - 2}"/>'
                    f'<line x1="{high}" y1="{y + 2}" x2="{high}" y2="{y + BAR - 2}"/></g>')
            y += BAR + GAP
        y += ROW
    ticks = "".join(
        f'<line class="chart-grid" x1="{t}%" y1="0" x2="{t}%" y2="{y}"/>'
        f'<text class="chart-tick" x="{t}%" y="{y + 14}" text-anchor="{a}">{t}%</text>'
        for t, a in ((0, "start"), (25, "middle"), (50, "middle"), (75, "middle"), (100, "end")))
    return (f'<svg class="chart" width="100%" height="{y + 20}" role="img" '
            f'aria-label="Bar chart of the table below">{ticks}{"".join(marks)}</svg>')


def legend(series: list[str]) -> str:
    keys = "".join(f'<span class="key key-{i + 1}">{esc(s)}</span>' for i, s in enumerate(series))
    return f'<p class="chart-legend">{keys}<span class="key key-ci">95% interval</span></p>'


class Results:
    """Everything one set's report holds, as HTML."""

    def __init__(self, shown: Shown, tag: str):
        self.r, self.s, self.tag = shown, shown.set, tag
        self.out: list[str] = []

    def heading(self, text: str) -> None:
        ident = f"{self.r.name}-{re.sub(r'[^a-z0-9]+', '-', text.lower()).strip('-')}"
        self.out.append(f'<h4 id="{esc(ident)}">{esc(text)}</h4>')

    def para(self, markup: str) -> None:
        self.out.append(f"<p>{markup}</p>")

    def items(self, markup: list[str]) -> None:
        self.out.append("<ul>" + "".join(f"<li>{m}</li>" for m in markup) + "</ul>")

    def table(self, title: str, head: list[str], rows: list[list[str]]) -> None:
        self.out.append(table(head, rows, f"{title}, {self.r.name}"))

    def figure(self, title: str, head: list[str], series: list[str],
               rows: list[tuple[str, list[dict | None], list[str]]]) -> None:
        """A chart and the table it is drawn from: (label, proportions, further cells)."""
        body = [[label, *(prop(p) if p else not_measured("no cases") for p in ps), *more] for label, ps, more in rows]
        self.out.append(
            f'<figure class="bench-figure">{legend(series)}{chart([(label, ps) for label, ps, _ in rows])}'
            f'{table(head, body, f"{title}, {self.r.name}")}'
            f'<figcaption>{esc(title)}: set {code(self.r.name)}, measured with {esc(self.r.version)}.</figcaption></figure>')

    def report_link(self, text: str) -> str:
        return f'<a href="{GITHUB}/blob/{esc(self.tag)}/bench/results/{esc(self.r.dir)}/report.json">{text}</a>'

    # The report's parts, in report.md's order.

    def html(self) -> str:
        s = self.s
        known(s, {"name", "version", "source", "manifestSha256", "cases", "missing", "metrics", "worst", "stability",
                  "timing", "results", "mutation", "runDates", "precision"}, f"set {s['name']}")
        known(s["metrics"], {"recall", "falseAlarms", "cleanReport", "budgetBreaks", "intent", "precision"},
              f"set {s['name']}: metrics")
        self.headline()
        if s.get("precision"):
            self.precision(s["precision"])
        self.recall()
        self.false_alarms()
        self.clean_report()
        if s.get("mutation"):
            self.mutation(s["mutation"])
        self.unstable()
        self.timing()
        self.missed()
        return "\n".join(self.out)

    def headline(self) -> None:
        s, m = self.s, self.s["metrics"]
        missing = s["missing"]
        text = f"{s['cases']} cases, {len(missing)} missing"
        if 0 < len(missing) <= LIST_MAX:
            text += f" ({', '.join(code(c) for c in missing)})"
        elif missing:
            text += f" (listed in {self.report_link('report.json')})"
        self.para(text + ".")
        rows = []
        worst = s.get("worst")
        if worst:
            known(worst, {"recallRun", "recall", "falseAlarmsRun", "falseAlarms"}, "worst")
        if m["recall"]["report"]["n"]:
            rows.append(["Recall, Report tier", prop(m["recall"]["report"]),
                         f"{prop(worst['recall'])} (run {worst['recallRun']})" if worst else "–"])
            rows.append(["Recall, Report or Info", prop(m["recall"]["reportOrInfo"]), "–"])
        else:
            rows.append(["Recall", not_measured("no planted or injected bugs"), "–"])
        fa = m["falseAlarms"]
        if fa["cases"]:
            rows.append(["False alarms", count(fa),
                         f"{count(worst['falseAlarms'])} (run {worst['falseAlarmsRun']})" if worst else "–"])
        else:
            rows.append(["False alarms", not_measured("no control pages"), "–"])
        if m.get("cleanReport"):
            label = "Report causes per page" if s.get("precision") else "Report causes per clean page (unlabelled)"
            rows.append([label, count(m["cleanReport"]), "–"])
        rows.append(["Budget breaks", esc(m["budgetBreaks"]), "–"])
        if m.get("intent"):
            rows.append(["Intent violations found", prop(m["intent"]), "–"])
        if s.get("precision"):
            rows.append(["Precision", "per engine pair and half, below", "–"])
        elif m.get("precision"):
            p = m["precision"]
            known(p, {"k", "n", "rate", "low", "high", "unclear", "unlabelled"}, "metrics.precision")
            plain = {k: v for k, v in p.items() if k not in ("unclear", "unlabelled")}
            rows.append(["Precision", f"{prop(plain)}, {p['unclear']} unclear, {p['unlabelled']} unlabelled", "–"])
        else:
            rows.append(["Precision", not_measured("no labels"), "–"])
        st = s["stability"]
        known(st, {"measured", "stable", "unstable", "detection", "detectionReportOrInfo", "changesByKind"}, "stability")
        stable = st.get("stable") if st["measured"] else None
        rows.append(["Stable cases", prop(stable) if stable else not_measured("one run"), "–"])
        if st.get("detection"):
            rows.append(["Same detection in every run, Report tier", prop(st["detection"]), "–"])
        if st.get("detectionReportOrInfo"):
            rows.append(["Same detection in every run, Report or Info", prop(st["detectionReportOrInfo"]), "–"])
        self.table("Results", ["Metric", "First run", "Worst run"], rows)

    TITLES = {
        "byPair": "Recall by engine pair", "byCategory": "Recall by category", "bySource": "Recall by source",
        "byEngine": "Recall by the engine the bug lives in", "bySplit": "Recall by half",
        "byCategoryEngine": "Recall by category and engine",
    }

    @staticmethod
    def title(prefix: str, field: str) -> str:
        """A title for a breakdown this module has no name for: byViewport, "by viewport"."""
        return prefix + " " + re.sub(r"(?<=[a-z])(?=[A-Z])", " ", field).lower()

    def recall(self) -> None:
        r = self.s["metrics"]["recall"]
        if not r["report"]["n"]:
            return
        order = list(self.TITLES)
        for field in sorted(set(r) - {"report", "reportOrInfo"}, key=lambda f: (order.index(f) if f in order else 99, f)):
            if not (field.startswith("by") and isinstance(r[field], dict)):
                raise BuildError(f"set {self.s['name']}: metrics.recall has a field this build does not know: {field}")
            if not r[field]:
                continue
            title = self.TITLES.get(field) or self.title("Recall", field)
            rows = []
            for key, v in sorted(r[field].items()):
                pairs = {"": v} if "report" in v else v
                for sub, pair in sorted(pairs.items()):
                    known(pair, {"report", "reportOrInfo"}, f"metrics.recall.{field}.{key}")
                    label = name(key) + (f", {name(sub)}" if sub else "")
                    rows.append((label, [pair["report"], pair["reportOrInfo"]], []))
            self.heading(title)
            self.figure(title, ["Group", "Report tier", "Report or Info"], ["Report tier", "Report or Info"], rows)

    def counts(self, block: dict, what: str, titles: dict[str, str]) -> None:
        """The per-page counts of a block (false alarms, causes on clean pages), broken down."""
        for field in sorted(set(block) - {"count", "cases", "perPage"}):
            if not (field.startswith("by") and isinstance(block[field], dict)):
                raise BuildError(f"set {self.s['name']}: {what.lower()} has a field this build does not know: {field}")
            if not block[field]:
                continue
            title = titles.get(field) or self.title(what, field)
            self.heading(title)
            rows = []
            for key, c in sorted(block[field].items()):
                known(c, {"count", "cases", "perPage"}, f"{what} {field}.{key}")
                rows.append([name(key), f"{c['count']} over {c['cases']} pages", f"{c['perPage']:.2f}"])
            self.table(title, ["Group", what, "Per page"], rows)

    def false_alarms(self) -> None:
        fa = self.s["metrics"]["falseAlarms"]
        if fa["cases"]:
            self.counts(fa, "False alarms", {"byPair": "False alarms by engine pair", "bySplit": "False alarms by half"})

    def clean_report(self) -> None:
        c = self.s["metrics"].get("cleanReport")
        if c:
            self.counts(c, "Report causes", {"byPair": "Report causes per clean page, by engine pair"})
            if not self.s.get("precision"):
                self.para("Natural engine differences on real pages are not labelled in this set, so these counts are "
                          "neither false alarms nor a precision.")

    def precision(self, p: dict) -> None:
        known(p, {"labelsSha256", "seed", "unlabelled", "groups", "agreement", "changed", "carriedOver", "new", "models",
                  "promptSha256s"}, "precision")
        for g in p["groups"]:
            known(g, {"engine", "split", "tier", "pages", "population", "sample", "sites", "mostPerSite", "counts",
                      "precision", "acceptablePerPage", "capturePerPage"}, "precision.groups")
            known(g["counts"], LABELS, "precision.groups.counts")
        if p["unlabelled"]:
            self.para(not_measured(f"{len(p['unlabelled'])} sampled causes have no final label"))
        tiers = sorted((g for g in p["groups"] if g["tier"] == "report"), key=lambda g: (g["split"] != "held-out", g["engine"]))
        title = "Precision by half and engine pair"
        self.heading(title)
        self.figure(title, ["Group", "Precision, Report tier", "Labelled", "Sites (most from one)"], ["Precision, Report tier"],
                    [(f"{name(g['split'])}, {name(g['engine'])}", [g.get("precision")],
                      [f"{g['sample']} of {g['population']}", f"{g['sites']} ({g['mostPerSite']})"]) for g in tiers])
        title = "What the labelled Report causes were"
        self.heading(title)
        rows = []
        for g in tiers:
            per = [f"{g[k]:.2f}" if g.get(k) is not None else "–" for k in ("acceptablePerPage", "capturePerPage")]
            rows.append([f"{name(g['split'])}, {name(g['engine'])}", *(esc(g["counts"][c]) for c in LABELS), *per])
        self.table(title, ["Group", "Bug", "Acceptable", "Capture", "Unclear", "Acceptable per page", "Capture per page"], rows)
        info = sorted((g for g in p["groups"] if g["tier"] != "report"), key=lambda g: (g["split"] != "held-out", g["engine"]))
        if info:
            title = "Real bugs the Report tier leaves out"
            self.heading(title)
            self.para("From a sample of the Info causes.")
            self.table(title, ["Group", "Labelled", "Bug", "Acceptable", "Capture", "Unclear"],
                       [[f"{name(g['split'])}, {name(g['engine'])}", f"{g['sample']} of {g['population']}",
                         *(esc(g["counts"][c]) for c in LABELS)] for g in info])
        self.heading("How far the labels can be trusted")
        a = p.get("agreement")
        lines = []
        if a:
            known(a, {"n", "kappa", "kappaBug", "confusion"}, "precision.agreement")
            k = [f"{a[f]:.2f}" if a.get(f) is not None else "undefined" for f in ("kappa", "kappaBug")]
            lines.append(f"Cohen's kappa between the model and the owner, on {a['n']} causes the owner labelled without seeing "
                         f"the model's label: {k[0]} over the four categories, {k[1]} over bug against the rest.")
        else:
            lines.append("Agreement: " + not_measured("the blind sample is not finished"))
        lines += [
            f"Outside that sample the owner saw the model's label and changed {prop(p['changed'])}.",
            f"Labels carried over from an earlier report: {p['carriedOver']}; made for this one: {p['new']}.",
            f"Labelling model: {', '.join(code(m) for m in p['models']) or 'none'}. Prompt and guide SHA-256: "
            f"{', '.join(code(h) for h in p['promptSha256s']) or 'none'}.",
            f"Sample seed: {code(p['seed'])}. Labels SHA-256: {code(p['labelsSha256'])}.",
        ]
        self.items(lines)
        if a:
            title = "The blind sample, by the model's label and the owner's"
            self.heading(title)
            self.table(title, ["Model's label", *(f"Owner: {c}" for c in LABELS)],
                       [[c, *(esc(a["confusion"].get(c, {}).get(o, 0)) for o in LABELS)] for c in LABELS])

    def mutation(self, mi: dict) -> None:
        known(mi, {"sites", "sitesSha256", "sitesGenerated", "sitesRejected", "trainingSha256", "mutateJsSha256", "excluded",
                   "ineffective", "firstSession", "lastSession"}, "mutation")
        self.heading("Inputs")
        lines = [
            f'Site list: <a href="{GITHUB}/blob/{esc(self.tag)}/{esc(mi["sites"])}">{code(mi["sites"])}</a>, SHA-256 '
            f'{code(mi["sitesSha256"])}, written {esc(mi["sitesGenerated"][:10])}.',
            f"Training site list SHA-256 {code(mi['trainingSha256'])}.",
            f"Injection script SHA-256 {code(mi['mutateJsSha256'])}.",
            f"Sessions: {esc(mi['firstSession'])} to {esc(mi['lastSession'])}.",
        ]
        lines += [f"Run {i + 1}: {esc(d)}." for i, d in enumerate(self.s.get("runDates") or [])]
        lines.append(f"Sites left out of the set: {len(mi['excluded'])}, each with its reason in {self.report_link('report.json')}.")
        self.items(lines)
        if mi["sitesRejected"]:
            title = "Sites rejected when the list was written"
            self.heading(title)
            self.table(title, ["Reason", "Sites"], [[esc(k), esc(v)] for k, v in sorted(mi["sitesRejected"].items())])
        if mi["ineffective"]:
            title = "Changes that moved nothing"
            self.heading(title)
            self.para("Counted, and left out of recall.")
            engines = sorted({e for by in mi["ineffective"].values() for e in by})
            self.table(title, ["Operator", *(name(e) for e in engines)],
                       [[esc(op), *(esc(by.get(e, 0)) for e in engines)] for op, by in sorted(mi["ineffective"].items())])

    def unstable(self) -> None:
        st = self.s["stability"]
        cases = st.get("unstable") or []
        kinds = st.get("changesByKind") or {}
        if kinds:
            title = "Report causes that changed between runs"
            self.heading(title)
            self.para(f"{len(cases)} cases had {sum(kinds.values())} causes that appeared or disappeared, by kind. "
                      f"{self.report_link('report.json')} lists the cases.")
            self.table(title, ["Kinds", "Changes"],
                       [[esc(k), esc(v)] for k, v in sorted(kinds.items(), key=lambda kv: (-kv[1], kv[0]))])
        elif cases:
            self.heading("Unstable cases")
            self.items([f"{code(u['case'])}, {name(c['engine'])}, run {c['run']}: {code(c['cause'])} {esc(c['change'])}"
                        for u in cases for c in u["changes"]])

    def timing(self) -> None:
        t = self.s["timing"]
        known(t, {"capture", "captureAll", "diff", "diffAll"}, "timing")
        title = "Time per page"
        self.heading(title)
        workers = self.r.doc.get("workers", 0)
        if workers > 1:
            self.para(f"Measured with {workers} sites scored in parallel, so these times are higher than one site at a time would give.")
        rows = []
        for e in sorted(set(t["capture"]) | set(t["diff"])) + ["all"]:
            c, d = (t["captureAll"], t["diffAll"]) if e == "all" else (t["capture"].get(e), t["diff"].get(e))
            rows.append([name(e), ms(c, "medianMs"), ms(c, "p95Ms"), ms(d, "medianMs"), ms(d, "p95Ms")])
        self.table(title, ["Engine", "Capture, median", "Capture, 95th percentile", "Compare, median", "Compare, 95th percentile"], rows)

    def missed(self) -> None:
        missed = [c["id"] for c in self.s["results"]
                  if c["kind"] == "bug" and not c.get("missing") and c.get("runs") and not c["runs"][0].get("found")]
        if not missed:
            return
        self.heading("Bugs missed in the first run")
        if self.s.get("mutation") and len(missed) > LIST_MAX:
            self.para(f"{len(missed)}, listed in {self.report_link('report.json')}.")
        else:
            self.para(f"{len(missed)} without a Report cause: " + ", ".join(code(c) for c in missed) + ".")


# One figure ------------------------------------------------------------------

def figures(shown: Shown, path: str) -> list[tuple[str, str]]:
    """The figure at a metric path (the README's convention), as (label, HTML).

    A "*" takes every key and labels each figure with it. precision.groups is
    read as groups.<half>.<engine>.<tier>.
    """
    s = dict(shown.set)
    if path.startswith("precision.") and not s.get("precision"):
        return [("", not_measured("no labels"))]
    if path.startswith("metrics.falseAlarms") and not s["metrics"]["falseAlarms"]["cases"]:
        return [("", not_measured("no control pages"))]
    if path.startswith("stability.stable") and not s["stability"]["measured"]:
        return [("", not_measured("one run"))]
    if s.get("precision"):
        groups: dict = {}
        for g in s["precision"]["groups"]:
            groups.setdefault(g["split"], {}).setdefault(g["engine"], {})[g["tier"]] = g
        s["precision"] = {**s["precision"], "groups": groups}
    nodes: list[tuple[list[str], Any]] = [([], s)]
    parts = path.split(".")
    for i, part in enumerate(parts):
        following = []
        for label, node in nodes:
            if part == "*" and isinstance(node, dict) and node:
                following += [(label + [name(k)], v) for k, v in sorted(node.items())]
            elif isinstance(node, dict) and part in node:
                following.append((label, node[part]))
            elif part == "precision" and i == len(parts) - 1 and isinstance(node, dict) and "sample" in node:
                following.append((label, None))
            else:
                raise BuildError(f"site: the {shown.name} report has no {path!r} (bench/results/{shown.dir}/report.json)")
        nodes = following
    return [(", ".join(label), figure(v, path)) for label, v in nodes]


def figure(v: Any, path: str) -> str:
    if v is None:
        return not_measured("causes without a final label")
    if isinstance(v, dict) and "k" in v:
        return prop(v)
    if isinstance(v, dict) and "perPage" in v:
        return count(v)
    if isinstance(v, bool) or not isinstance(v, (int, float, str)):
        raise BuildError(f"site: {path!r} is not a figure")
    return f"{v:.2f}" if isinstance(v, float) else esc(v)


def measured_with(shown: Shown, tag: str) -> str:
    """The release a report was measured with, named as earlier when it is."""
    v = esc(shown.version)
    link = f'<a href="{GITHUB}/releases/tag/{v}">{v}</a>'
    return link if shown.version == tag else f"{link}, an earlier release than {esc(tag)}"


def set_details(shown: Shown, tag: str) -> str:
    doc = shown.doc
    known(doc, {"schema", "date", "omnisnap", "capture", "command", "machine", "engines", "runs", "workers", "sets"},
          f"bench/results/{shown.dir}/report.json")
    rows = [("Measured with", f"{measured_with(shown, tag)}, on {shown.date.day} {shown.date:%B %Y}")]
    captured = []
    for c in doc.get("capture", []):
        known(c, {"version", "commit", "dirty", "stamped", "caseRuns"}, "capture")
        if c["commit"] == doc["omnisnap"]["commit"]:
            continue
        runs = f"{c['caseRuns']} page captures" if c["caseRuns"] != 1 else "1 page capture"
        if not c["commit"]:
            captured.append(f"a build that was not recorded ({runs})")
            continue
        commit = f'<a href="{GITHUB}/commit/{esc(c["commit"])}">{code(short(c["commit"]))}</a>'
        captured.append(f"commit {commit} ({'stamped, ' if c.get('stamped') else ''}{runs})")
    if captured:
        rows.append(("Captured with", "; ".join(captured)))
    m = doc["machine"]
    known(m, {"os", "arch", "cpu", "cpus", "memoryMB", "ci"}, "machine")
    rows.append(("Machine", f"{esc(m['os'])}/{esc(m['arch'])}, {esc(m['cpu'])}, {m['cpus']} logical CPUs, {m['memoryMB']} MB"
                 + (", in CI" if m["ci"] else "")))
    rows.append(("Engines", ", ".join(f"{name(e['id'])} {esc(e.get('version') or '(version not recorded)')}" for e in doc["engines"])))
    rows.append(("Runs per case", esc(doc["runs"])))
    base = f"{GITHUB}/blob/{esc(tag)}/bench"
    rows.append(("Sources", f'<a href="{base}/results/{esc(shown.dir)}/report.md">report.md</a>, '
                            f'<a href="{base}/results/{esc(shown.dir)}/report.json">report.json</a>, '
                            f'<a href="{base}/sets/{esc(shown.name)}/set.json">set.json</a>'))
    return '<dl class="bench-details">' + "".join(f"<div><dt>{k}</dt><dd>{v}</dd></div>" for k, v in rows) + "</dl>"


# The page --------------------------------------------------------------------

_SECTION = re.compile(r'<section\b([^>]*\bdata-set="[^>]*)>')
_ATTR = re.compile(r'([\w-]+)="([^"]*)"')
_PLACEHOLDER = re.compile(r"\{\{([^{}]*)\}\}")
_REPO_LINK = re.compile(r'href="' + re.escape(GITHUB) + r'/(?:blob|tree)/\{\{version\}\}/([^"#]+)')
SECTION_FIELDS = ("id", "data-set", "data-title", "data-measures", "data-headline", "data-headline-label", "data-unmeasured")


class Page:
    """site/benchmarks.html with its placeholders resolved, and the landing page's summary."""

    def __init__(self, template: str, reports: dict[str, Shown], vers: dict[str, str]):
        # The opening comment is for editors, and names the placeholders.
        self.template = re.sub(r"\A\s*<!--.*?-->\s*", "", template, flags=re.S)
        self.reports, self.vers, self.tag = reports, vers, vers["version"]
        self.sections: dict[str, dict[str, str]] = {}
        for m in _SECTION.finditer(self.template):
            attrs = {k: html.unescape(v) for k, v in _ATTR.findall(m.group(1))}
            missing = [f for f in SECTION_FIELDS if not attrs.get(f)]
            if missing:
                raise BuildError(f"site/benchmarks.html: the section for {attrs['data-set']!r} has no {', '.join(missing)}")
            self.sections[attrs["data-set"]] = attrs
        undescribed = sorted(set(reports) - set(self.sections))
        if undescribed:
            raise BuildError(f"site/benchmarks.html has no section for the set {', '.join(undescribed)}")

    def check_links(self, root: pathlib.Path) -> None:
        gone = [p for p in _REPO_LINK.findall(self.template) if not (root / p).exists()]
        if gone:
            raise BuildError(f"site/benchmarks.html links to {', '.join(gone)}, which does not exist")

    def headline(self, set_name: str) -> str:
        """The set's headline figure, or that it is not measured yet."""
        attrs, shown = self.sections[set_name], self.reports.get(set_name)
        if not shown:
            return '<span class="unmeasured">not measured yet</span>'
        return self._guard(shown, lambda: "<br>".join(
            f"{label}: {fig}" if label else fig for label, fig in figures(shown, attrs["data-headline"])))

    def summary(self) -> str:
        rows = []
        for key, a in self.sections.items():
            shown = self.reports.get(key)
            rows.append([f'<a href="#{esc(a["id"])}">{esc(a["data-title"])}</a>', esc(a["data-measures"]),
                         f'<span class="figure-label">{esc(a["data-headline-label"])}</span> {self.headline(key)}',
                         measured_with(shown, self.tag) if shown else "–"])
        return table(["Set", "What it measures", "Headline", "Measured with"], rows, "Summary of every benchmark set")

    def landing(self) -> str:
        """The landing page's list: the same headlines as the summary table."""
        items = []
        for key, a in self.sections.items():
            shown = self.reports.get(key)
            source = f"Measured with {measured_with(shown, self.tag)}" if shown else ""
            items.append(
                f'<li><h3><a href="/benchmarks/#{esc(a["id"])}">{esc(a["data-title"])}</a></h3>'
                f'<p>{esc(a["data-headline-label"])}</p><p class="measured-figure">{self.headline(key)}</p>'
                + (f'<p class="measured-source">{source}</p>' if source else "") + "</li>")
        return '<ul class="measured">\n' + "\n".join(items) + "\n</ul>"

    def _set(self, set_name: str) -> Shown | None:
        if set_name not in self.sections:
            raise BuildError(f"site/benchmarks.html: a placeholder names the set {set_name!r}, which has no section")
        return self.reports.get(set_name)

    def resolve(self, m: re.Match) -> str:
        text = m.group(1)
        if text in self.vers:
            return self.vers[text]
        kind, _, arg = text.partition(":")
        if text == "bench-summary":
            return self.summary()
        if kind == "bench-set":
            shown = self._set(arg)
            return set_details(shown, self.tag) if shown else ""
        if kind == "bench-results":
            shown = self._set(arg)
            if not shown:
                why = esc(self.sections[arg]["data-unmeasured"])
                return f'<p class="unmeasured-note"><strong>Not measured yet.</strong> {why}</p>'
            return self._guard(shown, lambda: Results(shown, self.tag).html())
        if kind == "bench":
            set_name, _, path = arg.partition(".")
            shown = self._set(set_name)
            if not shown:
                return '<span class="unmeasured">not measured yet</span>'
            return self._guard(shown, lambda: "; ".join(f"{la}: {f}" if la else f for la, f in figures(shown, path)))
        raise BuildError(f"site/benchmarks.html: unknown placeholder {m.group(0)}")

    @staticmethod
    def _guard(shown: Shown, render: Callable[[], str]) -> str:
        """Name the report when its content is not what the format says."""
        where = f"bench/results/{shown.dir}/report.json"
        try:
            return render()
        except BuildError as e:
            raise e if where in str(e) else BuildError(f"{where}: {e}") from e
        except (KeyError, TypeError, ValueError, AttributeError) as e:
            raise BuildError(f"{where}: not a valid report: {type(e).__name__}: {e}") from e

    def body(self) -> str:
        def opening(m: re.Match) -> str:
            attrs = _ATTR.findall(m.group(1))
            return "<section" + "".join(f' {k}="{v}"' for k, v in attrs if not k.startswith("data-")) + ">"

        return _SECTION.sub(opening, _PLACEHOLDER.sub(self.resolve, self.template))
