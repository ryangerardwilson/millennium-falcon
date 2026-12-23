(function () {
  var root = document.documentElement;
  var saved = localStorage.getItem("theme");
  if (saved === "dark" || saved === "light") root.setAttribute("data-theme", saved);

  function isDark() {
    var set = root.getAttribute("data-theme");
    if (set === "dark") return true;
    if (set === "light") return false;
    return window.matchMedia("(prefers-color-scheme: dark)").matches;
  }

  var theme = document.querySelector(".theme-toggle");
  if (theme) {
    theme.addEventListener("click", function () {
      var next = isDark() ? "light" : "dark";
      root.setAttribute("data-theme", next);
      localStorage.setItem("theme", next);
    });
  }

  var open = document.querySelector(".nav-search");
  var overlay = document.querySelector(".search-overlay");
  if (open && overlay) {
    var input = overlay.querySelector("input");
    var list = overlay.querySelector(".search-results");
    function show(on) {
      overlay.hidden = !on;
      if (on) input.focus();
    }
    open.addEventListener("click", function () { show(true); });
    overlay.addEventListener("click", function (e) {
      if (e.target === overlay) show(false);
    });
    document.addEventListener("keydown", function (e) {
      if ((e.metaKey || e.ctrlKey) && (e.key === "k" || e.key === "K")) {
        e.preventDefault();
        show(overlay.hidden);
      }
      if (e.key === "Escape") show(false);
    });
    var timer;
    input.addEventListener("input", function () {
      clearTimeout(timer);
      var q = input.value.trim();
      timer = setTimeout(function () { search(q, list); }, 120);
    });
  }

  document.querySelectorAll("[data-confirm]").forEach(function (form) {
    form.addEventListener("submit", function (e) {
      if (!window.confirm(form.getAttribute("data-confirm"))) e.preventDefault();
    });
  });

  function search(q, list) {
    list.replaceChildren();
    if (!q) return;
    fetch("/search.json?q=" + encodeURIComponent(q))
      .then(function (r) { return r.json(); })
      .then(function (rows) { paint(list, rows); })
      .catch(function () {});
  }

  function paint(list, rows) {
    list.replaceChildren();
    if (!rows.length) {
      var empty = document.createElement("li");
      empty.className = "search-empty";
      empty.textContent = "No essays";
      list.appendChild(empty);
      return;
    }
    rows.forEach(function (row) {
      var li = document.createElement("li");
      li.className = "search-result";
      var a = document.createElement("a");
      a.href = "/essays/" + row.slug;
      var title = document.createElement("div");
      title.className = "search-result-title";
      title.textContent = row.title;
      a.appendChild(title);
      li.appendChild(a);
      list.appendChild(li);
    });
  }
})();
