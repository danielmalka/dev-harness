(function () {
  var root = document.documentElement;
  var bar = document.getElementById("progress");
  var btn = document.getElementById("tema");
  var links = {};
  document.querySelectorAll(".sumario a[href^='#']").forEach(function (a) {
    var href = a.getAttribute("href");
    if (href) links[href.slice(1)] = a;
  });
  var visible = new Set();
  function onScroll() {
    var h = document.documentElement;
    var max = h.scrollHeight - h.clientHeight;
    if (bar && max > 0) bar.style.transform = "scaleX(" + (h.scrollTop / max) + ")";
  }
  window.addEventListener("scroll", onScroll, { passive: true });
  onScroll();
  if ("IntersectionObserver" in window) {
    var io = new IntersectionObserver(function (entries) {
      entries.forEach(function (e) {
        visible[e.isIntersecting ? "add" : "delete"](e.target.id);
      });
      var first = Object.keys(links).find(function (id) { return visible.has(id); });
      Object.keys(links).forEach(function (id) {
        links[id].classList.toggle("ativo", id === first);
      });
    }, { rootMargin: "0px 0px -70% 0px" });
    document.querySelectorAll("h2[id]").forEach(function (h) { io.observe(h); });
  }

  var nodes = [].slice.call(document.querySelectorAll("pre.mermaid"));
  nodes.forEach(function (n) {
    if (!n.getAttribute("data-src")) n.setAttribute("data-src", n.textContent);
  });
  var TM = {
    dark: { primaryColor: "#23221E", primaryBorderColor: "#E3AA52", primaryTextColor: "#EDE8DE", lineColor: "#A29A8B", secondaryColor: "#1B1A17", tertiaryColor: "#1B1A17", fontFamily: "Newsreader, Georgia, serif", fontSize: "16px" },
    light: { primaryColor: "#E6DFCD", primaryBorderColor: "#8A5A12", primaryTextColor: "#201C15", lineColor: "#635C4E", secondaryColor: "#F1ECDF", tertiaryColor: "#F1ECDF", fontFamily: "Newsreader, Georgia, serif", fontSize: "16px" }
  };
  function renderMermaid() {
    if (!window.mermaid || !nodes.length) return;
    var dark = root.getAttribute("data-theme") !== "light";
    try {
      window.mermaid.initialize({ startOnLoad: false, securityLevel: "strict", theme: "base", themeVariables: TM[dark ? "dark" : "light"] });
      nodes.forEach(function (n) {
        n.removeAttribute("data-processed");
        n.textContent = n.getAttribute("data-src");
      });
      window.mermaid.run({ nodes: nodes });
    } catch (e) {}
  }
  function applyTheme(t) {
    root.setAttribute("data-theme", t);
    if (btn) {
      btn.textContent = t === "dark" ? "Tema: escuro" : "Tema: claro";
      btn.setAttribute("aria-pressed", t === "light" ? "true" : "false");
    }
    try { localStorage.setItem("dh-doc-tema", t); } catch (e) {}
  }
  if (btn) btn.addEventListener("click", function () {
    applyTheme(root.getAttribute("data-theme") === "dark" ? "light" : "dark");
    renderMermaid();
  });
  var saved = null;
  try { saved = localStorage.getItem("dh-doc-tema"); } catch (e) {}
  applyTheme(saved === "light" ? "light" : "dark");
  window.addEventListener("load", renderMermaid);
})();
