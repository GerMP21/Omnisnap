/* omnisnap.org conveniences. Every page is complete without this script
   (specs/SPEC-website.md): it adds copy buttons, the install tabs, the docs
   table-of-contents highlight and the theme switch. */
(function () {
  "use strict";
  var root = document.documentElement;
  function load(k) { try { return localStorage.getItem(k); } catch (e) { return null; } }
  function save(k, v) { try { localStorage.setItem(k, v); } catch (e) { /* private mode */ } }
  function each(sel, fn, scope) { Array.prototype.forEach.call((scope || document).querySelectorAll(sel), fn); }

  /* Theme: the OS preference unless the visitor picked one; the inline
     script in <head> applies a stored choice before the first paint. */
  var dark = window.matchMedia("(prefers-color-scheme: dark)");
  var toggle = document.querySelector(".theme-toggle");
  function theme() { return root.getAttribute("data-theme") || (dark.matches ? "dark" : "light"); }
  function label() { toggle.setAttribute("aria-label", theme() === "dark" ? "Switch to light theme" : "Switch to dark theme"); }
  if (toggle) {
    toggle.hidden = false;
    label();
    toggle.addEventListener("click", function () {
      var next = theme() === "dark" ? "light" : "dark";
      root.setAttribute("data-theme", next);
      save("omnisnap-theme", next);
      label();
    });
    if (dark.addEventListener) dark.addEventListener("change", label);
  }

  /* Copy buttons: the code's text, without "$ " prompts. */
  if (navigator.clipboard && window.isSecureContext) {
    each("pre", function (pre) {
      var box = document.createElement("div");
      var button = document.createElement("button");
      box.className = "code-block";
      button.type = "button";
      button.className = "copy-button";
      button.textContent = "Copy";
      button.setAttribute("aria-live", "polite");
      pre.parentNode.insertBefore(box, pre);
      box.appendChild(pre);
      box.appendChild(button);
      button.addEventListener("click", function () {
        var text = pre.textContent.replace(/\n+$/, "").split("\n")
          .map(function (line) { return line.replace(/^\$ /, ""); }).join("\n");
        navigator.clipboard.writeText(text).then(function () {
          button.textContent = "Copied";
          button.setAttribute("data-copied", "");
        }, function () {
          button.textContent = "Copy failed";
        });
        setTimeout(function () { button.textContent = "Copy"; button.removeAttribute("data-copied"); }, 2000);
      });
    });
  }

  /* Tabs (WAI-ARIA tabs pattern) from headed panels; the choice is kept. */
  each("[data-tabs]", function (box) {
    var panels = Array.prototype.filter.call(box.children, function (el) { return el.classList.contains("tab-panel"); });
    if (panels.length < 2) return;
    var key = "omnisnap-tab-" + box.id;
    var list = document.createElement("div");
    list.className = "tablist";
    list.setAttribute("role", "tablist");
    list.setAttribute("aria-label", box.getAttribute("data-tabs"));
    var tabs = panels.map(function (panel) {
      var tab = document.createElement("button");
      tab.type = "button";
      tab.id = panel.id + "-tab";
      tab.setAttribute("role", "tab");
      tab.setAttribute("aria-controls", panel.id);
      tab.textContent = panel.querySelector("h3").textContent;
      panel.setAttribute("role", "tabpanel");
      panel.setAttribute("aria-labelledby", tab.id);
      panel.tabIndex = 0;
      list.appendChild(tab);
      return tab;
    });
    function select(i, focus) {
      tabs.forEach(function (tab, j) {
        tab.setAttribute("aria-selected", String(i === j));
        tab.tabIndex = i === j ? 0 : -1;
        panels[j].hidden = i !== j;
      });
      if (focus) tabs[i].focus();
    }
    tabs.forEach(function (tab, i) {
      tab.addEventListener("click", function () { select(i); save(key, panels[i].id); });
      tab.addEventListener("keydown", function (e) {
        var n = tabs.length;
        var to = { ArrowRight: (i + 1) % n, ArrowLeft: (i + n - 1) % n, Home: 0, End: n - 1 }[e.key];
        if (to === undefined) return;
        e.preventDefault();
        select(to, true);
        save(key, panels[to].id);
      });
    });
    var stored = load(key);
    var start = Math.max(0, panels.map(function (p) { return p.id; }).indexOf(stored));
    box.insertBefore(list, panels[0]);
    box.setAttribute("data-ready", "");
    select(start);
  });

  /* Docs: mark the section being read in "On this page". */
  var toc = document.querySelector(".doc-toc");
  if (toc) {
    var details = toc.querySelector("details");
    if (details && window.matchMedia("(max-width: 68.74rem)").matches) details.open = false;
    var links = [], targets = [];
    each('a[href^="#"]', function (a) {
      var target = document.getElementById(decodeURIComponent(a.getAttribute("href").slice(1)));
      if (target) { links.push(a); targets.push(target); }
    }, toc);
    var update = function () {
      var line = parseFloat(getComputedStyle(root).scrollPaddingTop) || 80;
      var current = -1;
      targets.forEach(function (t, i) { if (t.getBoundingClientRect().top <= line + 8) current = i; });
      links.forEach(function (a, i) {
        if (i === current) a.setAttribute("aria-current", "true"); else a.removeAttribute("aria-current");
      });
    };
    if ("IntersectionObserver" in window && targets.length) {
      var io = new IntersectionObserver(update, { rootMargin: "0px 0px -60% 0px" });
      targets.forEach(function (t) { io.observe(t); });
      window.addEventListener("hashchange", update);
    }
  }
})();
