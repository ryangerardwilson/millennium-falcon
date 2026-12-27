(() => {
  // 1. Subtle interactive starfield with hyperdrive warp jump
  const canvas = document.getElementById("starfield");
  let warpUntil = 0;

  if (canvas && canvas.getContext) {
    const ctx = canvas.getContext("2d");
    const reduced = window.matchMedia && window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    let w = 0, h = 0, stars = [];

    function resize() {
      w = canvas.width = window.innerWidth;
      h = canvas.height = window.innerHeight;
      const count = Math.min(140, Math.max(60, Math.floor((w * h) / 14000)));
      stars = Array.from({ length: count }, () => ({
        x: (Math.random() - 0.5) * w,
        y: (Math.random() - 0.5) * h,
        z: Math.random() * w + 1,
        hue: Math.random() > 0.84 ? "#f0c052" : (Math.random() > 0.72 ? "#67e8f9" : "#d9e3f0")
      }));
    }

    function frame() {
      const now = performance.now();
      const warping = now < warpUntil;
      const speed = warping ? 24 : (reduced ? 0.12 : 0.45);

      ctx.fillStyle = warping ? "rgba(5, 7, 10, 0.22)" : "rgba(5, 7, 10, 0.55)";
      ctx.fillRect(0, 0, w, h);

      const cx = w / 2;
      const cy = h / 2;

      for (const s of stars) {
        const prevZ = s.z;
        s.z -= speed;
        if (s.z <= 1) {
          s.x = (Math.random() - 0.5) * w;
          s.y = (Math.random() - 0.5) * h;
          s.z = w;
          continue;
        }
        const sx = (s.x / s.z) * w * 0.45 + cx;
        const sy = (s.y / s.z) * h * 0.45 + cy;
        if (sx < -20 || sx > w + 20 || sy < -20 || sy > h + 20) continue;

        if (warping) {
          const px = (s.x / prevZ) * w * 0.45 + cx;
          const py = (s.y / prevZ) * h * 0.45 + cy;
          ctx.strokeStyle = s.hue;
          ctx.lineWidth = Math.max(0.8, (1 - s.z / w) * 2.2);
          ctx.beginPath();
          ctx.moveTo(px, py);
          ctx.lineTo(sx, sy);
          ctx.stroke();
        } else {
          const r = Math.max(0.55, (1 - s.z / w) * 1.8);
          ctx.fillStyle = s.hue;
          ctx.globalAlpha = Math.min(0.85, (1 - s.z / w) + 0.15);
          ctx.beginPath();
          ctx.arc(sx, sy, r, 0, Math.PI * 2);
          ctx.fill();
          ctx.globalAlpha = 1;
        }
      }
      requestAnimationFrame(frame);
    }

    resize();
    window.addEventListener("resize", resize);
    requestAnimationFrame(frame);
  }

  const warpBtn = document.getElementById("warpBtn");
  if (warpBtn) {
    warpBtn.addEventListener("click", () => {
      warpUntil = performance.now() + 1500;
    });
  }

  // 2. Hyperdrive reading progress bar
  const bar = document.getElementById("readingBar");
  if (bar) {
    const updateBar = () => {
      const doc = document.documentElement;
      const total = doc.scrollHeight - doc.clientHeight;
      const pct = total > 0 ? Math.min(100, (window.scrollY / total) * 100) : 0;
      bar.style.width = pct.toFixed(2) + "%";
    };
    window.addEventListener("scroll", updateBar, { passive: true });
    updateBar();
  }

  // 3. Copy buttons for code blocks
  document.querySelectorAll(".code-block").forEach((block) => {
    const code = block.querySelector("pre code");
    if (!code) return;
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "copy-btn";
    btn.textContent = "COPY";
    btn.addEventListener("click", async () => {
      try {
        await navigator.clipboard.writeText(code.textContent || "");
        btn.textContent = "COPIED";
        setTimeout(() => (btn.textContent = "COPY"), 1400);
      } catch {
        btn.textContent = "ERR";
      }
    });
    block.appendChild(btn);
  });

  // 4. Archive live search + tag filter
  const archiveSearch = document.getElementById("archiveSearch");
  const archiveList = document.getElementById("archiveList");
  const emptyFilter = document.getElementById("emptyFilter");
  const tagPills = document.getElementById("tagPills");
  if (archiveList) {
    let activeTag = "";
    const items = Array.from(archiveList.querySelectorAll(".archive-item"));
    const applyFilter = () => {
      const q = (archiveSearch ? archiveSearch.value : "").trim().toLowerCase();
      let shown = 0;
      for (const el of items) {
        const tags = (el.dataset.tags || "").toLowerCase().split(",").filter(Boolean);
        const text = (el.dataset.search || "").toLowerCase();
        const tagOK = !activeTag || tags.includes(activeTag);
        const textOK = !q || text.includes(q);
        const visible = tagOK && textOK;
        el.hidden = !visible;
        if (visible) shown++;
      }
      if (emptyFilter) emptyFilter.hidden = shown > 0;
    };
    if (archiveSearch) archiveSearch.addEventListener("input", applyFilter);
    if (tagPills) {
      tagPills.addEventListener("click", (e) => {
        const pill = e.target.closest(".tag-pill");
        if (!pill) return;
        activeTag = (pill.dataset.tag || "").toLowerCase();
        tagPills.querySelectorAll(".tag-pill").forEach((b) => b.classList.toggle("is-active", b === pill));
        applyFilter();
      });
    }
  }

  // 5. Holonet scanner modal (/)
  const modal = document.getElementById("scanModal");
  const openScan = document.getElementById("openScan");
  const scanInput = document.getElementById("scanInput");
  const scanResults = document.getElementById("scanResults");
  let indexCache = null;

  async function ensureIndex() {
    if (indexCache) return indexCache;
    try {
      const res = await fetch("/search.json");
      indexCache = res.ok ? await res.json() : [];
    } catch {
      indexCache = [];
    }
    return indexCache;
  }

  function renderHits(entries, query) {
    if (!scanResults) return;
    const q = query.trim().toLowerCase();
    const hits = entries.filter((e) => {
      if (!q) return true;
      const hay = [e.title, e.subtitle, e.excerpt, e.stardate, ...(e.tags || []), ...(e.repos || [])].join(" ").toLowerCase();
      return hay.includes(q);
    }).slice(0, 12);

    scanResults.innerHTML = "";
    if (!hits.length) {
      const empty = document.createElement("div");
      empty.className = "scan-hit-sub";
      empty.style.padding = "0.8rem";
      empty.textContent = "No matching transmissions found.";
      scanResults.appendChild(empty);
      return;
    }
    for (const h of hits) {
      const a = document.createElement("a");
      a.className = "scan-hit";
      a.href = "/logs/" + h.slug;
      const meta = document.createElement("div");
      meta.className = "scan-hit-meta";
      meta.textContent = `${h.stardate} · ${h.minutes} min`;
      const title = document.createElement("div");
      title.className = "scan-hit-title";
      title.textContent = h.title;
      const sub = document.createElement("div");
      sub.className = "scan-hit-sub";
      sub.textContent = h.subtitle || h.excerpt || "";
      a.append(meta, title, sub);
      scanResults.appendChild(a);
    }
  }

  async function openModal() {
    if (!modal) return;
    modal.hidden = false;
    modal.setAttribute("aria-hidden", "false");
    const entries = await ensureIndex();
    renderHits(entries, scanInput ? scanInput.value : "");
    if (scanInput) scanInput.focus();
  }

  function closeModal() {
    if (!modal) return;
    modal.hidden = true;
    modal.setAttribute("aria-hidden", "true");
  }

  if (openScan) openScan.addEventListener("click", openModal);
  if (modal) {
    modal.querySelectorAll("[data-close-scan]").forEach((el) => el.addEventListener("click", closeModal));
  }
  if (scanInput) {
    scanInput.addEventListener("input", async () => {
      renderHits(await ensureIndex(), scanInput.value);
    });
  }
  document.addEventListener("keydown", (e) => {
    if (e.key === "Escape" && modal && !modal.hidden) {
      closeModal();
      return;
    }
    const tag = document.activeElement && document.activeElement.tagName;
    if (e.key === "/" && tag !== "INPUT" && tag !== "TEXTAREA") {
      e.preventDefault();
      openModal();
    }
  });
})();
