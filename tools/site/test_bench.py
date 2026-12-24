"""Tests for the measured results on omnisnap.org (tools/site/bench.py): which
reports are shown, that every figure on the built pages is the report's own,
and what stops the build. The fixture reports in testdata/bench/ are small and
invented, in the real format.

python3 -m unittest discover tools/site
"""

import copy
import html
import json
import pathlib
import re
import shutil
import tempfile
import unittest

import bench
import build

FIXTURES = pathlib.Path(__file__).resolve().parent / "testdata" / "bench"
TAG = "v0.1.0-rc.7"
SETS = ("mutation", "real-sites", "planted-engines", "planted", "wpt")


def text(markup: str) -> str:
    """The visible text of some markup, with its whitespace collapsed."""
    return " ".join(html.unescape(re.sub(r"<[^>]+>", " ", markup)).split())


def proportions(v):
    """Every measured proportion anywhere in a report."""
    if isinstance(v, dict):
        if "k" in v and "n" in v:
            if v["n"]:
                yield v
            return
        for child in v.values():
            yield from proportions(child)
    elif isinstance(v, list):
        for child in v:
            yield from proportions(child)


class Fixture(unittest.TestCase):
    def setUp(self):
        self.tmp = pathlib.Path(tempfile.mkdtemp())
        self.addCleanup(shutil.rmtree, self.tmp)
        self.results = self.tmp / "results"
        shutil.copytree(FIXTURES, self.results)
        self.out = self.tmp / "_site"

    def path(self, set_name: str, version: str = TAG) -> pathlib.Path:
        found = [p for p in self.results.glob("*/report.json")
                 if (d := json.loads(p.read_text()))["omnisnap"]["version"] == version and d["sets"][0]["name"] == set_name]
        self.assertEqual(len(found), 1)
        return found[0]

    def report(self, set_name: str, version: str = TAG) -> dict:
        return json.loads(self.path(set_name, version).read_text())

    def edit(self, set_name: str, change, version: str = TAG) -> str:
        """Change one fixture report; return the name the build should give it."""
        path = self.path(set_name, version)
        doc = json.loads(path.read_text())
        change(doc)
        path.write_text(json.dumps(doc))
        return f"bench/results/{path.parent.name}/report.json"

    def build(self, tag: str = TAG) -> str:
        build.build(self.out, tag, None, None, results=self.results)
        return (self.out / "benchmarks" / "index.html").read_text()

    def section(self, page: str, set_name: str) -> str:
        ident = {"real-sites": "precision"}.get(set_name, set_name)
        return re.search(rf'<section id="{ident}">.*?</section>', page, re.S).group(0)

    def fails(self, where: str, message: str, tag: str = TAG) -> None:
        with self.assertRaises(build.BuildError) as e:
            self.build(tag)
        self.assertIn(where, str(e.exception))
        self.assertRegex(str(e.exception), message)
        self.assertFalse(self.out.exists() and (self.out / "benchmarks").exists())


class Choosing(Fixture):
    def test_the_newest_release_report_wins_and_development_builds_are_skipped(self):
        shown = bench.load_reports(self.results, TAG)
        self.assertEqual({k: v.version for k, v in shown.items()},
                         {"planted": "v0.1.0-rc.6", "planted-engines": TAG, "mutation": TAG, "real-sites": TAG})
        page = self.build()
        self.assertIn("24/24", self.section(page, "planted"))
        for hidden in ("20/24", "7/24", "gccccccc"):
            self.assertNotIn(hidden, page)

    def test_release_order(self):
        tags = ["v0.1.0-alpha.2", "v0.1.0-beta.1", "v0.1.0-rc.2", "v0.1.0-rc.10", "v0.1.0", "v0.1.1", "v0.10.0", "v1.0.0-rc.1"]
        self.assertEqual(sorted(tags, key=bench.release_order), tags)
        for dev in ("v0.3.0-10-g0c7ba42", "v0.3", "main", ""):
            self.assertIsNone(bench.release_order(dev))

    def test_an_unreadable_report_stops_the_build(self):
        path = self.path("planted-engines")
        path.write_text("{")
        self.fails(path.parent.name, "cannot be read")

    def test_an_unknown_format_stops_the_build(self):
        self.fails(self.edit("mutation", lambda d: d.update(schema="bench-report/2")), "bench-report/2")

    def test_a_modified_tree_stops_the_build(self):
        self.fails(self.edit("mutation", lambda d: d["omnisnap"].update(dirty=True)), "modified tree")

    def test_a_modified_capture_tree_stops_the_build(self):
        self.fails(self.edit("mutation", lambda d: d["capture"][1].update(dirty=True)), "modified tree, commit ddddddd")

    def test_a_later_release_stops_the_build(self):
        where = self.edit("mutation", lambda d: d["omnisnap"].update(version="v0.2.0"))
        self.fails(where, "v0.2.0.*" + TAG)

    def test_a_report_without_a_required_field_stops_the_build(self):
        self.fails(self.edit("mutation", lambda d: d["sets"][0]["stability"].pop("measured")), "not a valid report")

    def test_a_modified_development_build_is_only_history(self):
        self.edit("planted", lambda d: d["omnisnap"].update(dirty=True), "v0.1.0-rc.6-4-gccccccc")
        self.build()


class Figures(Fixture):
    def test_every_proportion_of_each_shown_report_is_on_the_page(self):
        page = self.build()
        for shown in bench.load_reports(self.results, TAG).values():
            section = text(self.section(page, shown.name))
            found = list(proportions({k: v for k, v in shown.set.items() if k != "results"}))
            self.assertGreater(len(found), 4)
            for p in found:
                self.assertIn(f"{p['k']}/{p['n']} ({p['rate'] * 100:.1f}%, 95% CI {p['low'] * 100:.1f}–{p['high'] * 100:.1f}%)", section)

    def test_every_row_of_every_breakdown(self):
        section = self.section(self.build(), "mutation")
        recall = self.report("mutation")["sets"][0]["metrics"]["recall"]
        self.assertIn("byViewport", recall)  # one the build has no title for
        self.assertIn("Recall by viewport", section)
        for key in ("narrow", "wide", "border, Gecko", "hide, WebKit", "Firefox"):
            self.assertIn(f'<th scope="row">{key}</th>', section)

    def test_a_weak_row_is_shown(self):
        section = text(self.section(self.build(), "planted-engines"))
        self.assertIn("forms 0/9 (0.0%, 95% CI 0.0–29.9%)", section)

    def test_counts_per_page(self):
        page = self.build()
        self.assertIn("23 over 196 pages, 0.12 per page", text(self.section(page, "planted-engines")))
        self.assertIn("4713 over 227 pages, 20.76 per page", text(self.section(page, "mutation")))

    def test_an_unknown_field_stops_the_build(self):
        for change in (lambda s: s.update(speed=1), lambda s: s["metrics"].update(f1=1),
                       lambda s: s["metrics"]["recall"].update(best=1), lambda s: s["timing"].update(probe=1)):
            with self.subTest(change):
                before = self.path("mutation").read_text()
                self.fails(self.edit("mutation", lambda d: change(d["sets"][0])), "does not know")
                self.path("mutation").write_text(before)

    def test_precision(self):
        section = text(self.section(self.build(), "real-sites"))
        for want in ("Held-out half, Firefox 17/27", "Development half, WebKitGTK 11/29", "Real bugs the Report tier leaves out",
                     "0.71 over the four categories", "changed 11/140", "example-model", "1" * 64):
            self.assertIn(want, section)

    def test_the_metric_path_is_the_readmes(self):
        shown = bench.load_reports(self.results, TAG)["planted-engines"]
        self.assertEqual(bench.figures(shown, "metrics.recall.report"), [("", "88/138 (63.8%, 95% CI 55.5–71.3%)")])
        self.assertEqual(bench.figures(shown, "metrics.falseAlarms.count"), [("", "23")])
        with self.assertRaisesRegex(build.BuildError, "metrics.recall.f1"):
            bench.figures(shown, "metrics.recall.f1")

    def test_one_figure_by_placeholder(self):
        reports = bench.load_reports(self.results, TAG)
        attrs = " ".join(f'{f}="planted"' for f in bench.SECTION_FIELDS)
        page = bench.Page(f"<section {attrs}>{{{{bench:planted.metrics.recall.report}}}}</section>",
                          {"planted": reports["planted"]}, build.versions(TAG))
        self.assertEqual(page.body(), '<section id="planted">24/24 (100.0%, 95% CI 86.2–100.0%)</section>')
        for bad, message in (("bench:planted.metrics.nope", "no 'metrics.nope'"), ("bench:other.cases", "'other'"), ("nope", "unknown placeholder")):
            page.template = f"<section {attrs}>{{{{{bad}}}}}</section>"
            with self.assertRaisesRegex(build.BuildError, message):
                page.body()


class NotMeasured(Fixture):
    def test_a_set_without_a_usable_report(self):
        section = text(self.section(self.build(), "wpt"))
        self.assertIn("Not measured yet. The set is planned and has not been built.", section)
        self.assertNotRegex(section, r"\d+/\d+")

    def test_only_development_builds(self):
        self.edit("mutation", lambda d: d["omnisnap"].update(version="v0.1.0-rc.6-9-gccccccc"))
        page = self.build()
        self.assertIn("Not measured yet.", self.section(page, "mutation"))
        self.assertNotIn("4713", page)

    def test_no_reports_at_all(self):
        shutil.rmtree(self.results)
        self.results.mkdir()
        page = self.build()
        self.assertEqual(page.count("Not measured yet."), len(SETS))

    def test_metrics_a_report_did_not_measure(self):
        page = self.build()
        mutation, real = (text(self.section(page, s)) for s in ("mutation", "real-sites"))
        self.assertIn("False alarms not measured: no control pages", mutation)
        self.assertIn("Precision not measured: no labels", mutation)
        self.assertIn("Stable cases not measured: one run", real)
        self.assertIn("Recall not measured: no planted or injected bugs", real)

    def test_unfinished_labels_give_no_precision(self):
        def unfinish(d):
            p = d["sets"][0]["precision"]
            p["unlabelled"] = ["0123 c1"]
            p.pop("agreement")
            for g in p["groups"]:
                for k in ("precision", "acceptablePerPage", "capturePerPage"):
                    g.pop(k, None)
        self.edit("real-sites", unfinish)
        page = self.build()
        section = text(self.section(page, "real-sites"))
        self.assertIn("1 sampled causes have no final label", section)
        self.assertIn("the blind sample is not finished", section)
        self.assertNotRegex(section, r"half, Firefox \d+/\d+ \(")
        self.assertIn("not measured: causes without a final label", text(page))


class Releases(Fixture):
    def test_an_earlier_release_is_named_as_such(self):
        page = self.build()
        self.assertIn(f"v0.1.0-rc.6 , an earlier release than {TAG}", text(self.section(page, "planted")))
        self.assertNotIn("an earlier release", self.section(page, "mutation"))

    def test_capture_builds_are_named_by_commit_and_never_as_a_release(self):
        section = text(self.section(self.build(), "mutation"))
        self.assertIn("a build that was not recorded (12 page captures); commit ddddddd (stamped, 34 page captures)", section)
        self.assertNotIn("gddddddd", section)

    def test_captures_by_the_scoring_release_itself_are_not_repeated(self):
        self.edit("mutation", lambda d: d.update(capture=[{"version": TAG, "commit": "c" * 40, "dirty": False, "caseRuns": 5}]))
        self.assertNotIn("Captured with", self.section(self.build(), "mutation"))


class Charts(Fixture):
    def test_each_bar_and_whisker_matches_its_row(self):
        section = self.section(self.build(), "planted-engines")
        fig = re.search(r'<h4 id="planted-engines-recall-by-category">.*?(<figure.*?</figure>)', section, re.S).group(1)
        rows = self.report("planted-engines")["sets"][0]["metrics"]["recall"]["byCategory"]
        want = [p for _, pair in sorted(rows.items()) for p in (pair["report"], pair["reportOrInfo"])]
        bars = re.findall(r'<rect class="chart-bar chart-bar-\d" x="0" y="\d+" width="([\d.]+)%"', fig)
        whiskers = re.findall(r'<g class="chart-ci"><line x1="([\d.]+)%" y1="[\d.]+" x2="([\d.]+)%"', fig)
        self.assertEqual([float(b) for b in bars], [round(p["rate"] * 100, 2) for p in want])
        self.assertEqual([(float(a), float(b)) for a, b in whiskers],
                         [(round(p["low"] * 100, 2), round(p["high"] * 100, 2)) for p in want])
        self.assertIn("<table>", fig)

    def test_every_chart_is_drawn_without_script_or_other_origins(self):
        page = self.build()
        main = re.search(r"<main.*</main>", page, re.S).group(0)
        self.assertNotIn("<script", main)
        self.assertNotIn("<img", main)
        self.assertEqual(main.count("<svg"), main.count("<figure"))
        allowed = re.compile(r"^(?:/|#|https://github\.com/GerMP21/Omnisnap(?:/|$))")
        for ref in re.findall(r'\b(?:href|src)="([^"]*)"', main):
            self.assertRegex(ref, allowed)


class Page(Fixture):
    def test_a_summary_row_and_a_section_for_each_set(self):
        page = self.build()
        summary = re.search(r'<h2 id="summary">.*?</table>', page, re.S).group(0)
        self.assertEqual(summary.count("<tr>"), 1 + len(SETS))
        for s in SETS:
            self.section(page, s)
        for shown in bench.load_reports(self.results, TAG).values():
            self.assertIn(f"https://github.com/GerMP21/Omnisnap/blob/{TAG}/bench/results/{shown.dir}/report.md", self.section(page, shown.name))
        self.assertNotIn("{{", page)
        self.assertNotIn("data-unmeasured", page)
        for set_name in ("planted", "planted-engines"):
            self.assertIn("not precision on real sites", text(self.section(page, set_name)))

    def test_ids_are_unique_and_every_fragment_has_a_target(self):
        page = self.build()
        ids = re.findall(r'\bid="([^"]+)"', page)
        self.assertEqual(sorted(ids), sorted(set(ids)))
        landing = (self.out / "index.html").read_text()
        for target in re.findall(r'href="#([^"]+)"', page) + re.findall(r'href="/benchmarks/#([^"]+)"', landing):
            self.assertIn(target, ids)

    def test_the_landing_page_agrees(self):
        page = text(self.build())
        landing = re.search(r'<ul class="measured">.*?</ul>', (self.out / "index.html").read_text(), re.S).group(0)
        figures = re.findall(r"\d+/\d+ \([^)]*\)", landing)
        self.assertEqual(len(figures), 5)  # one per measured set, and two pairs for precision
        for f in figures:
            self.assertIn(f, page)
        self.assertEqual(landing.count("not measured yet"), 1)
        self.assertIn("Measured with v0.1.0-rc.6 , an earlier release", text(landing))

    def test_a_reported_set_without_a_section_stops_the_build(self):
        self.edit("planted-engines", lambda d: d["sets"][0].update(name="new-set"))
        self.fails("new-set", "has no section")

    def test_a_template_link_to_a_missing_file_stops_the_build(self):
        page = bench.Page('<a href="https://github.com/GerMP21/Omnisnap/blob/{{version}}/bench/nope.md">', {}, build.versions(TAG))
        with self.assertRaisesRegex(build.BuildError, "bench/nope.md"):
            page.check_links(build.ROOT)


class Committed(unittest.TestCase):
    """The reports in the repository, so a problem shows before a deploy."""

    def test_every_committed_report_can_be_shown(self):
        vers = build.versions("v999.0.0")
        template = (build.ROOT / "site" / "benchmarks.html").read_text()
        bench.Page(template, bench.load_reports(build.ROOT / "bench" / "results", "v999.0.0"), vers).body()
        # Development-build reports are never shown, but they have the format
        # the next release's will have.
        for path in sorted((build.ROOT / "bench" / "results").glob("*/report.json")):
            with self.subTest(path.parent.name), tempfile.TemporaryDirectory() as tmp:
                doc = json.loads(path.read_text())
                doc["omnisnap"] = {**copy.deepcopy(doc["omnisnap"]), "version": "v999.0.0", "dirty": False}
                target = pathlib.Path(tmp) / path.parent.name / "report.json"
                target.parent.mkdir()
                target.write_text(json.dumps(doc))
                body = bench.Page(template, bench.load_reports(pathlib.Path(tmp), "v999.0.0"), vers).body()
                self.assertIn(f"bench/results/{path.parent.name}/report.md", body)


if __name__ == "__main__":
    unittest.main()
