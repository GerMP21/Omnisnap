#!/usr/bin/env python3
"""Build omnisnap.org (specs/SPEC-website.md) into _site/ for Cloudflare Workers.

The site is built from one release tag:

- /                  site/index.html, with the release's version substituted;
- /benchmarks/       site/benchmarks.html, with every figure read from the
                     reports under bench/results/ (bench.py);
- /docs/<slug>/      the three user guides, rendered as HTML by GitHub's API
                     from the tag (the contents endpoint with
                     Accept: application/vnd.github.html), with their links
                     rewritten for the site;
- /demo/             the report.html of a merged bundle and only the
                     screenshots it references (--demo);
- /schema/           the schema list, and each schema at the path its $id
                     names (https://omnisnap.org/schema/<name>/<major>.json);
- /404.html          the not-found page.

Only the standard library is used. wrangler.json uploads the output as the
Worker's static assets; .github/workflows/deploy.yml runs this for a release.

usage: python3 tools/site/build.py --version <tag> [--demo <merged-dir>]
                                   [--out _site] [--skip-docs]

GITHUB_TOKEN (or GH_TOKEN) authenticates the docs requests. --skip-docs builds
without them, for a local preview only. With --demo, a bundle that compared
nothing (every result failed or unreachable, or no summary.json) is an error:
the deploy stops and the live site keeps serving the previous release.
"""

from __future__ import annotations

import argparse
import glob
import html
import json
import os
import pathlib
import posixpath
import re
import shutil
import sys
import urllib.error
import urllib.request
from typing import Callable

import bench
from bench import GITHUB, REPO, BuildError

ROOT = pathlib.Path(__file__).resolve().parents[2]

# The guides published under /docs/: (slug, source path, title).
GUIDES = [
    ("quickstart", "docs/quickstart.md", "Quick start"),
    ("github-action", "docs/github-action-setup.md", "The GitHub Action"),
    ("fork-comments", "docs/github-action-fork-comments.md", "Comments on pull requests from forks"),
]

# One line per guide, for the docs index.
GUIDE_SUMMARIES = {
    "quickstart": "Install Omnisnap from the release, from source or from a package manager, and run it on a page.",
    "github-action": "Add the Action to a repository: the workflow on a pull request, then comments on pull requests from forks.",
    "fork-comments": "How the follow-up workflow posts the report on a fork's pull request without running its code.",
}

# Result statuses that mean nothing was compared (internal/schema/progress.go).
NOT_COMPARED = {"failed", "unreachable"}


# Versions ------------------------------------------------------------------

_PEP440 = {"alpha": "a", "beta": "b", "rc": "rc"}


def versions(tag: str) -> dict[str, str]:
    """The three spellings of a release: the tag, npm's and PyPI's (PEP 440)."""
    m = bench.RELEASE_TAG.match(tag)
    if not m:
        raise BuildError(f"--version {tag!r} is not a release tag like v0.1.0 or v0.1.0-rc.7")
    major, minor, patch, pre, n = m.groups()
    base = f"{major}.{minor}.{patch}"
    npm = base + (f"-{pre}.{n}" if pre else "")
    pypi = base + (f"{_PEP440[pre]}{n}" if pre else "")
    return {"version": tag, "npm_version": npm, "pypi_version": pypi}


# Page template ---------------------------------------------------------------

NAV = [("/demo/", "Demo"), ("/docs/", "Docs"), ("/benchmarks/", "Benchmarks"), ("/schema/", "Schemas"), (GITHUB, "GitHub")]

DESCRIPTION = "Element-level cross-browser layout diffs from the browsers you already have."

# The logo mark (site/favicon.svg's bold crop of docs/logo.svg); site.css
# colours its two layers, so it follows the theme.
_MARK_PATHS = (
    '<circle cx="{x}" cy="{y}" r="203"/>'
    '<line x1="{x}" y1="{t}" x2="{x}" y2="808"/>'
    '<line x1="{t}" y1="{y}" x2="808" y2="{y}"/>'
)
MARK = (
    '<svg class="mark" viewBox="176 176 672 672" aria-hidden="true" focusable="false">'
    '<g class="mark-back" fill="none" stroke-width="56" stroke-linecap="round">'
    + _MARK_PATHS.format(x=548, y=544, t=248)
    + '</g><g class="mark-front" fill="none" stroke-width="56" stroke-linecap="round">'
    + _MARK_PATHS.format(x=512, y=512, t=216)
    + "</g></svg>"
)

# Applies a theme the visitor chose (site.js stores it) before the first
# paint, so a page never flashes the other theme. Without it, or without
# JavaScript, the OS preference applies (site.css).
THEME_SCRIPT = (
    '<script>try{var t=localStorage.getItem("omnisnap-theme");'
    'if(t==="light"||t==="dark")document.documentElement.setAttribute("data-theme",t)}catch(e){}</script>'
)

THEME_TOGGLE = (
    '<button class="theme-toggle" type="button" aria-label="Switch theme" hidden>'
    '<svg class="icon-moon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" '
    'stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M21 12.8A9 9 0 1 1 11.2 3a7 7 0 0 0 9.8 9.8z"/></svg>'
    '<svg class="icon-sun" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" '
    'stroke-linecap="round" aria-hidden="true"><circle cx="12" cy="12" r="4"/>'
    '<path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4"/></svg>'
    "</button>"
)


def page(title: str, body: str, version: str = "", active: str = "", main_class: str = "") -> str:
    """A full HTML page with the shared header, nav and footer.

    main_class "home" is the full-width landing page; every other page sits
    in the centred column (class "page").
    """
    links = []
    for href, label in NAV:
        current = ' aria-current="page"' if href == active else ""
        links.append(f'<a href="{href}"{current}>{label}</a>')
    full_title = "Omnisnap" if title == "Omnisnap" else f"{title} · Omnisnap"
    cls = "home" if main_class == "home" else " ".join(c for c in ("page", main_class) if c)
    if version:
        v = html.escape(version)
        release = f'<p class="footer-version">Release <a href="{GITHUB}/releases/tag/{v}">{v}</a></p>'
    else:
        release = ""
    return (
        "<!doctype html>\n"
        '<html lang="en">\n<head>\n<meta charset="utf-8">\n'
        '<meta name="viewport" content="width=device-width, initial-scale=1">\n'
        f"{THEME_SCRIPT}\n"
        f"<title>{html.escape(full_title)}</title>\n"
        f'<meta name="description" content="{DESCRIPTION}">\n'
        '<meta name="color-scheme" content="light dark">\n'
        '<link rel="icon" href="/favicon.svg" type="image/svg+xml">\n'
        '<link rel="preload" href="/fonts/IBMPlexSans-Regular-Latin1.woff2" as="font" type="font/woff2" crossorigin>\n'
        '<link rel="stylesheet" href="/site.css">\n'
        '<script src="/site.js" defer></script>\n</head>\n<body>\n'
        '<a class="skip-link" href="#main">Skip to content</a>\n'
        '<header class="site-header"><div class="wrap header-inner">\n'
        f'<a class="brand" href="/">{MARK}<span>Omnisnap</span></a>\n'
        f'<nav class="site-nav" aria-label="Site">{" ".join(links)}</nav>\n'
        f"{THEME_TOGGLE}\n</div></header>\n"
        f'<main id="main" class="{cls}">\n{body}\n</main>\n'
        '<footer class="site-footer"><div class="wrap footer-grid">\n'
        f'<div class="footer-about"><a class="brand" href="/">{MARK}<span>Omnisnap</span></a>\n'
        f"<p>{DESCRIPTION}</p>\n{release}</div>\n"
        '<nav aria-label="Product"><h2>Product</h2><ul>'
        '<li><a href="/demo/">Live demo</a></li>'
        '<li><a href="/docs/">Docs</a></li>'
        '<li><a href="/benchmarks/">Benchmarks</a></li>'
        '<li><a href="/schema/">JSON Schemas</a></li></ul></nav>\n'
        '<nav aria-label="Project"><h2>Project</h2><ul>'
        f'<li><a href="{GITHUB}">GitHub</a></li>'
        f'<li><a href="{GITHUB}/releases">Releases</a></li>'
        f'<li><a href="{GITHUB}/blob/main/LICENSE.txt">License: AGPL-3.0-or-later</a></li></ul></nav>\n'
        "</div></footer>\n"
        "</body>\n</html>\n"
    )


# Docs ------------------------------------------------------------------------

Renderer = Callable[[str], str]


def github_renderer(ref: str, token: str | None) -> Renderer:
    """Fetch a repository file at ref, rendered as HTML the way github.com shows it."""

    def render(path: str) -> str:
        url = f"https://api.github.com/repos/{REPO}/contents/{path}?ref={ref}"
        req = urllib.request.Request(url, headers={
            "Accept": "application/vnd.github.html",
            "X-GitHub-Api-Version": "2022-11-28",
            "User-Agent": "omnisnap-site-build",
        })
        if token:
            req.add_header("Authorization", f"Bearer {token}")
        try:
            with urllib.request.urlopen(req, timeout=60) as res:
                return res.read().decode("utf-8")
        except urllib.error.HTTPError as e:
            raise BuildError(f"rendering {path} at {ref}: GitHub answered {e.code} {e.reason}") from e
        except urllib.error.URLError as e:
            raise BuildError(f"rendering {path} at {ref}: {e.reason}") from e

    return render


_ARTICLE = re.compile(r"<article\b[^>]*>(.*)</article>", re.S)


def article(rendered: str) -> str:
    """The rendered file without GitHub's wrapper (<div id="file"><article>)."""
    m = _ARTICLE.search(rendered)
    return m.group(1) if m else rendered


# Only <a> tags: a literal href="…" inside a code block is escaped or split
# into highlight spans by GitHub, so it never matches.
_HREF = re.compile(r'(<a\b[^>]*?\bhref=")([^"]*)(")')
_SCHEME = re.compile(r"^[a-zA-Z][a-zA-Z0-9+.-]*:")


def rewrite_links(body: str, source: str, ref: str, root: pathlib.Path = ROOT) -> str:
    """Point a guide's links at the site (other guides) or at GitHub at ref.

    A relative link to a file that does not exist at ref is an error: it would
    be a broken link on the site.
    """
    guides = {src: slug for slug, src, _ in GUIDES}
    problems = []

    def one(m: re.Match) -> str:
        target = html.unescape(m.group(2))
        if not target or target.startswith("#") or target.startswith("//") or _SCHEME.match(target):
            return m.group(0)
        path, _, fragment = target.partition("#")
        frag = f"#{fragment}" if fragment else ""
        if path.startswith("/"):
            resolved = posixpath.normpath(path.lstrip("/"))
        else:
            resolved = posixpath.normpath(posixpath.join(posixpath.dirname(source), path))
        if resolved.startswith("../") or resolved == "..":
            problems.append(f"{source}: link {target!r} leaves the repository")
            return m.group(0)
        if resolved in guides:
            new = f"/docs/{guides[resolved]}/{frag}"
        else:
            local = root / resolved
            if not local.exists():
                problems.append(f"{source}: link {target!r} names {resolved}, which does not exist")
                return m.group(0)
            kind = "tree" if local.is_dir() else "blob"
            new = f"{GITHUB}/{kind}/{ref}/{resolved}{frag}"
        return m.group(1) + html.escape(new, quote=True) + m.group(3)

    out = _HREF.sub(one, body)
    if problems:
        raise BuildError("; ".join(problems))
    return out


_USER_CONTENT = re.compile(r'\b(id|name)="user-content-')


def fix_anchors(body: str) -> str:
    """Drop GitHub's user-content- prefix so plain #heading links work.

    github.com maps #x to id="user-content-x" with JavaScript; the site works
    without script, so the ids carry the plain slug instead.
    """
    return _USER_CONTENT.sub(r'\1="', body)


# Code blocks and GitHub's table wrapper scroll sideways on a narrow screen.
_SCROLLER = re.compile(r"<(pre|markdown-accessiblity-table)\b(?![^>]*\btabindex=)")


def focusable(body: str) -> str:
    """Let the keyboard reach every region that may scroll (WCAG 2.1.1).

    GitHub makes its tables focusable with script; the site must work without
    it, so the tabindex is in the HTML.
    """
    return _SCROLLER.sub(r'<\1 tabindex="0"', body)


# A section heading of GitHub's rendered Markdown and, right after it, the
# permalink anchor that carries its id (after fix_anchors: the plain slug).
_HEADING = re.compile(r"<h([23])\b([^>]*)>(.*?)</h\1>(\s*<a\b[^>]*>)?", re.S)
_ID = re.compile(r'\bid="([^"]+)"')
_MARKUP = re.compile(r"<[^>]+>")


def toc(body: str, source: str, deepest: int = 3) -> list[tuple[int, str, str]]:
    """The guide's h2/h3 sections as (level, id, text), in order.

    A guide with no h2, or a heading without an id, is an error: the page's
    "On this page" list would silently miss sections (specs/SPEC-website.md).
    Headings below the deepest level are left out.
    """
    items = []
    for m in _HEADING.finditer(body):
        level, attrs, inner, after = m.groups()
        if int(level) > deepest:
            continue
        found = _ID.search(attrs)
        if not found and after and 'class="anchor"' in after:
            found = _ID.search(after)
        text = " ".join(html.unescape(_MARKUP.sub("", inner)).split())
        if not found:
            raise BuildError(f"{source}: the heading {text!r} has no id to link to")
        items.append((int(level), found.group(1), text))
    if not any(level == 2 for level, _, _ in items):
        raise BuildError(f"{source}: no h2 sections, so no table of contents")
    return items


def toc_html(items: list[tuple[int, str, str]]) -> str:
    """Nested <ol>: each h2, with the h3s under it."""
    groups: list[tuple[tuple[str, str], list[tuple[str, str]]]] = []
    for level, ident, text in items:
        if level == 2 or not groups:
            groups.append(((ident, text), []))
        else:
            groups[-1][1].append((ident, text))

    def link(ident: str, text: str) -> str:
        return f'<a href="#{html.escape(ident, quote=True)}">{html.escape(text)}</a>'

    out = []
    for (ident, text), subs in groups:
        inner = ""
        if subs:
            inner = "<ol>" + "".join(f"<li>{link(i, t)}</li>" for i, t in subs) + "</ol>"
        out.append(f"<li>{link(ident, text)}{inner}</li>")
    return "<ol>" + "".join(out) + "</ol>"


def guide_nav(current: str) -> str:
    links = []
    for slug, _, title in GUIDES:
        mark = ' aria-current="page"' if slug == current else ""
        links.append(f'<li><a href="/docs/{slug}/"{mark}>{html.escape(title)}</a></li>')
    return (
        '<nav class="doc-nav" aria-label="Guides"><p class="side-title">Guides</p>'
        f'<ul>{"".join(links)}</ul></nav>'
    )


GUIDE_ICON = (
    '<span class="card-icon" aria-hidden="true"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" '
    'stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round"><path d="M6 3h9l4 4v14H6z"/>'
    '<path d="M14 3v5h5M9 13h7M9 17h5"/></svg></span>'
)


def build_docs(out: pathlib.Path, render: Renderer, ref: str, version: str, root: pathlib.Path = ROOT) -> None:
    cards = []
    for slug, src, title in GUIDES:
        body = focusable(fix_anchors(rewrite_links(article(render(src)), src, ref, root)))
        sections = toc_html(toc(body, src))
        edit = f'<p class="doc-source">Source: <a href="{GITHUB}/blob/{ref}/{src}"><code>{src}</code></a> at {html.escape(ref)}</p>'
        doc = (
            '<div class="doc-layout">\n'
            f"{guide_nav(slug)}\n"
            '<aside class="doc-toc" aria-label="On this page"><details open>'
            f"<summary>On this page</summary>{sections}</details></aside>\n"
            f'<div class="doc-main"><article class="markdown-body">\n{body}\n</article>\n{edit}</div>\n'
            "</div>"
        )
        write(out / "docs" / slug / "index.html", page(title, doc, version, "/docs/", "doc"))
        cards.append(
            f'<li><a class="card ticked" href="/docs/{slug}/">{GUIDE_ICON}'
            f"<h2>{html.escape(title)}</h2><p>{html.escape(GUIDE_SUMMARIES[slug])}</p></a></li>"
        )
    index = (
        '<header class="page-head"><h1>Docs</h1>\n'
        "<p>The user guides, as of this release. The full README, the command reference and the "
        f'developer wiki are on <a href="{GITHUB}">GitHub</a>.</p></header>\n'
        '<ul class="card-grid doc-cards">\n' + "\n".join(cards) + "\n</ul>"
    )
    write(out / "docs" / "index.html", page("Docs", index, version, "/docs/", "doc"))


# Landing page ----------------------------------------------------------------

_PLACEHOLDER = re.compile(r"\{\{(\w+)\}\}")


def build_landing(out: pathlib.Path, vers: dict[str, str], measured: str, root: pathlib.Path = ROOT) -> None:
    """The landing page; measured is the benchmark sets' headline figures."""
    src = (root / "site" / "index.html").read_text()
    values = {**vers, "measured": measured}

    def sub(m: re.Match) -> str:
        if m.group(1) not in values:
            raise BuildError(f"site/index.html: unknown placeholder {m.group(0)}")
        return values[m.group(1)]

    body = _PLACEHOLDER.sub(sub, src)
    write(out / "index.html", page("Omnisnap", body, vers["version"], "", "home"))
    copy_assets(out, root)


def build_benchmarks(out: pathlib.Path, measured: bench.Page, version: str) -> None:
    body = measured.body()
    sections = toc_html(toc(body, "site/benchmarks.html", deepest=2))
    layout = (
        '<div class="doc-layout bench-layout">\n'
        '<aside class="doc-toc" aria-label="On this page"><details open>'
        f"<summary>On this page</summary>{sections}</details></aside>\n"
        f'<div class="doc-main bench-main">\n{body}\n</div>\n</div>'
    )
    write(out / "benchmarks" / "index.html", page("Benchmarks", layout, version, "/benchmarks/", "doc"))


# Files under site/ published as they are, at the same path. The tab icon is
# favicon.svg for the site's pages and favicon.ico for pages without an icon
# link (the demo is the viewer's own report).
ASSETS = (
    "site.css",
    "site.js",
    "favicon.svg",
    "favicon.ico",
    "fonts/IBMPlexSans-Regular-Latin1.woff2",
    "fonts/IBMPlexSans-Italic-Latin1.woff2",
    "fonts/IBMPlexSans-SemiBold-Latin1.woff2",
    "fonts/IBMPlexMono-Regular-Latin1.woff2",
    "fonts/OFL.txt",
    "img/report.webp",
)


def copy_assets(out: pathlib.Path, root: pathlib.Path = ROOT) -> None:
    missing = [name for name in ASSETS if not (root / "site" / name).is_file()]
    if missing:
        raise BuildError("site/ is missing " + ", ".join(missing))
    for name in ASSETS:
        target = out / name
        target.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(root / "site" / name, target)


# Schemas ---------------------------------------------------------------------

def build_schemas(out: pathlib.Path, version: str, root: pathlib.Path = ROOT) -> int:
    paths = sorted(glob.glob(str(root / "schema" / "*.schema.json")))
    if not paths:
        raise BuildError("no schema/*.schema.json found")
    published = []
    for path in paths:
        text = pathlib.Path(path).read_text()
        doc = json.loads(text)
        ident = doc.get("$id", "")
        marker = "omnisnap.org/"
        if marker not in ident:
            raise BuildError(f"{path}: $id is not on omnisnap.org")
        rel = ident.split(marker, 1)[1]
        write(out / rel, text)
        published.append((rel, doc.get("title", rel), first_sentence(doc.get("description", ""))))
    cards = "\n".join(
        f'<li class="card"><h2><a href="/{rel}">{html.escape(title)}</a></h2>'
        f'<p class="card-meta"><code>/{rel}</code></p>'
        f"<p>{html.escape(summary)}</p></li>"
        for rel, title, summary in published
    )
    body = (
        '<header class="page-head"><h1>JSON Schemas</h1>\n'
        "<p>The contracts of Omnisnap's job file, config file and bundle. <code>host.json</code>, "
        "<code>summary.json</code>, <code>findings.json</code> and the job file Omnisnap writes "
        "name their schema in <code>$schema</code>; captures and progress events do not. Each "
        "schema is published at the URL its <code>$id</code> names. Changes are additive within "
        "a major version.</p></header>\n"
        f'<ul class="card-grid schema-cards">\n{cards}\n</ul>\n'
        f'<p class="page-note">Specification: <a href="{GITHUB}/blob/main/specs/SPEC-bundle-schema.md">SPEC-bundle-schema.md</a>.</p>'
    )
    write(out / "schema" / "index.html", page("JSON Schemas", body, version, "/schema/"))
    return len(published)


def first_sentence(text: str) -> str:
    """Text up to the first sentence end (". " outside parentheses), or all of it."""
    depth = 0
    for i, ch in enumerate(text):
        if ch == "(":
            depth += 1
        elif ch == ")":
            depth = max(0, depth - 1)
        elif ch == "." and depth == 0 and (i + 1 == len(text) or text[i + 1] == " "):
            return text[: i + 1]
    return text


def build_404(out: pathlib.Path, version: str) -> None:
    body = (
        '<section class="not-found">\n'
        '<div class="dim"><span>404</span></div>\n'
        "<h1>Nothing measured here</h1>\n"
        "<p>There is no page or schema at this address.</p>\n"
        '<p class="actions"><a class="button primary" href="/">Home</a>'
        '<a class="button" href="/docs/">Docs</a>'
        '<a class="button" href="/demo/">Demo</a></p>\n'
        "</section>"
    )
    write(out / "404.html", page("Not found", body, version))


# Demo ------------------------------------------------------------------------

def _summary(merged: pathlib.Path) -> dict | None:
    path = merged / "summary.json"
    if not path.is_file():
        return None
    return json.loads(path.read_text())


def compared_anything(merged: pathlib.Path) -> bool:
    """Whether the merged bundle holds at least one comparison."""
    s = _summary(merged)
    if s is None:
        return False
    return any(r.get("status") not in NOT_COMPARED for r in s.get("results") or [])


def _safe(rel: str) -> str:
    """A bundle-relative path, refused if it could reach outside the bundle."""
    parts = rel.replace("\\", "/").split("/")
    if not rel or rel.startswith("/") or "\\" in rel or re.match(r"^[a-zA-Z]:", rel) or ".." in parts:
        raise BuildError(f"demo: screenshot path {rel!r} is not inside the bundle")
    return "/".join(p for p in parts if p not in ("", "."))


def build_demo(out: pathlib.Path, merged: pathlib.Path) -> int:
    """Copy the report and only the screenshots it references; return their count."""
    if not compared_anything(merged):
        raise BuildError("the demo compared nothing: every capture failed or no bundle was produced")
    s = _summary(merged)
    report = merged / "report.html"
    if not report.is_file():
        raise BuildError(f"demo: {report} is missing")
    demo = out / "demo"
    demo.mkdir(parents=True, exist_ok=True)
    shutil.copyfile(report, demo / "index.html")
    shots = set()
    for r in s.get("results") or []:
        for side in ("baseline", "engine"):
            src = ((r.get("shots") or {}).get(side) or {}).get("src")
            if src:
                shots.add(_safe(src))
    for rel in sorted(shots):
        source = merged / rel
        if not source.is_file():
            raise BuildError(f"demo: the report references {rel}, which the bundle does not hold")
        target = demo / rel
        target.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(source, target)
    return len(shots)


# Build -----------------------------------------------------------------------

def write(path: pathlib.Path, text: str) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(text)


def build(out: pathlib.Path, tag: str, render: Renderer | None, demo: pathlib.Path | None,
          root: pathlib.Path = ROOT, results: pathlib.Path | None = None) -> str:
    """Build the whole site into out; return a one-line summary.

    results is the directory of benchmark reports (bench/results of root).
    """
    vers = versions(tag)
    if demo is not None and not compared_anything(demo):
        # Checked before anything is written or fetched: this stops the deploy.
        raise BuildError("the demo compared nothing: every capture failed or no bundle was produced")
    # So does a report that cannot be trusted.
    reports = bench.load_reports(results or root / "bench" / "results", tag)
    measured = bench.Page((root / "site" / "benchmarks.html").read_text(), reports, vers)
    measured.check_links(root)
    if out.exists():
        shutil.rmtree(out)
    out.mkdir(parents=True)
    build_landing(out, vers, measured.landing(), root)
    build_benchmarks(out, measured, tag)
    schemas = build_schemas(out, tag, root)
    build_404(out, tag)
    parts = [f"{schemas} schema(s)", f"{len(reports)} of {len(measured.sections)} benchmark set(s) measured"]
    if render is not None:
        build_docs(out, render, tag, tag, root)
        parts.append(f"{len(GUIDES)} guide(s)")
    if demo is not None:
        shots = build_demo(out, demo)
        parts.append(f"demo with {shots} screenshot(s)")
    return ", ".join(parts)


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="Build omnisnap.org into a directory.")
    parser.add_argument("--version", required=True, help="the release tag, e.g. v0.1.0-rc.7")
    parser.add_argument("--out", default=str(ROOT / "_site"))
    parser.add_argument("--demo", help="a merged bundle directory to publish at /demo/")
    parser.add_argument("--skip-docs", action="store_true",
                        help="build without the docs (local preview only; the deploy never passes it)")
    args = parser.parse_args(argv)
    token = os.environ.get("GITHUB_TOKEN") or os.environ.get("GH_TOKEN")
    render = None if args.skip_docs else github_renderer(args.version, token)
    try:
        summary = build(pathlib.Path(args.out), args.version,
                        render, pathlib.Path(args.demo) if args.demo else None)
    except BuildError as e:
        print(f"tools/site: {e}", file=sys.stderr)
        return 1
    print(f"tools/site: {summary} in {args.out}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
