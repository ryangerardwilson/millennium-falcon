let warpUntil = 0;

function triggerWarp() {
  warpUntil = performance.now() + 1600;
}

// 1. Crisp monochrome pixel-grid background starfield (strict grayscale)
(() => {
  const canvas = document.getElementById("starfield");
  if (!canvas || !canvas.getContext) return;
  const ctx = canvas.getContext("2d");
  const reduced = window.matchMedia && window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  const cell = 3;
  let w = 0, h = 0, stars = [];

  function resize() {
    w = canvas.width = Math.max(160, Math.floor(window.innerWidth / cell));
    h = canvas.height = Math.max(90, Math.floor(window.innerHeight / cell));
    const count = Math.min(130, Math.max(55, Math.floor((w * h) / 700)));
    const shades = ["#ffffff", "#d4d4d4", "#9e9e9e", "#6b6b6b"];
    stars = Array.from({ length: count }, () => ({
      x: (Math.random() - 0.5) * w,
      y: (Math.random() - 0.5) * h,
      z: Math.random() * w + 1,
      shade: shades[Math.floor(Math.random() * shades.length)],
    }));
  }

  function frame() {
    const now = performance.now();
    const warping = now < warpUntil;
    const speed = warping ? 11 : (reduced ? 0.08 : 0.28);

    ctx.fillStyle = warping ? "rgba(5, 5, 5, 0.34)" : "rgba(5, 5, 5, 0.72)";
    ctx.fillRect(0, 0, w, h);

    const cx = w * 0.5;
    const cy = h * 0.5;

    for (const s of stars) {
      const prevZ = s.z;
      s.z -= speed;
      if (s.z <= 1) {
        s.x = (Math.random() - 0.5) * w;
        s.y = (Math.random() - 0.5) * h;
        s.z = w;
        continue;
      }
      const sx = Math.round((s.x / s.z) * w * 0.42 + cx);
      const sy = Math.round((s.y / s.z) * h * 0.42 + cy);
      if (sx < -4 || sx > w + 4 || sy < -4 || sy > h + 4) continue;

      if (warping) {
        const px = Math.round((s.x / prevZ) * w * 0.42 + cx);
        const py = Math.round((s.y / prevZ) * h * 0.42 + cy);
        ctx.strokeStyle = s.shade;
        ctx.lineWidth = 1;
        ctx.beginPath();
        ctx.moveTo(px, py);
        ctx.lineTo(sx, sy);
        ctx.stroke();
      } else {
        const sz = s.z < w * 0.35 ? 2 : 1;
        ctx.fillStyle = s.shade;
        ctx.fillRect(sx, sy, sz, sz);
      }
    }
    requestAnimationFrame(frame);
  }

  resize();
  window.addEventListener("resize", resize);
  requestAnimationFrame(frame);
})();

// 2. Slick Three.js Bayer-dithered monochrome pixel-art Millennium Falcon + 4D Tesseract
async function initPixelFalcon() {
  const canvas = document.getElementById("falconStage");
  if (!canvas) return;
  const wrap = document.getElementById("falconStageWrap");
  const telem = document.getElementById("stageTelemetry");
  if (wrap) wrap.addEventListener("click", triggerWarp);

  let THREE;
  try {
    THREE = await import("https://cdn.jsdelivr.net/npm/three@0.170.0/build/three.module.min.js");
  } catch {
    if (telem) telem.textContent = "OFFLINE FALLBACK";
    return;
  }

  let renderer;
  try {
    renderer = new THREE.WebGLRenderer({ canvas, antialias: false, alpha: false, powerPreference: "high-performance" });
  } catch {
    if (telem) telem.textContent = "WEBGL UNAVAILABLE";
    return;
  }
  renderer.setPixelRatio(1);
  renderer.setClearColor(0x060606, 1);

  const scene = new THREE.Scene();
  scene.fog = new THREE.Fog(0x060606, 8, 26);

  const camera = new THREE.PerspectiveCamera(38, 16 / 10, 0.1, 60);
  camera.position.set(0.3, 2.35, 6.2);
  camera.lookAt(0, 0.05, 0);

  // Ordered 4x4 Bayer dithering monochrome ShaderMaterial for razor-sharp 3D pixel art
  function makeDitherMaterial(baseBrightness, contrast) {
    return new THREE.ShaderMaterial({
      uniforms: {
        uLightDir: { value: new THREE.Vector3(0.55, 0.85, 0.65).normalize() },
        uLightDir2: { value: new THREE.Vector3(-0.7, -0.25, 0.55).normalize() },
        uBase: { value: baseBrightness },
        uContrast: { value: contrast },
      },
      vertexShader: `
        varying vec3 vNormalW;
        void main() {
          vNormalW = normalize(mat3(modelMatrix) * normal);
          gl_Position = projectionMatrix * modelViewMatrix * vec4(position, 1.0);
        }
      `,
      fragmentShader: `
        uniform vec3 uLightDir;
        uniform vec3 uLightDir2;
        uniform float uBase;
        uniform float uContrast;
        varying vec3 vNormalW;

        float bayer4(vec2 p) {
          int x = int(mod(p.x, 4.0));
          int y = int(mod(p.y, 4.0));
          int idx = y * 4 + x;
          if (idx == 0) return 0.0/16.0;
          if (idx == 1) return 8.0/16.0;
          if (idx == 2) return 2.0/16.0;
          if (idx == 3) return 10.0/16.0;
          if (idx == 4) return 12.0/16.0;
          if (idx == 5) return 4.0/16.0;
          if (idx == 6) return 14.0/16.0;
          if (idx == 7) return 6.0/16.0;
          if (idx == 8) return 3.0/16.0;
          if (idx == 9) return 11.0/16.0;
          if (idx == 10) return 1.0/16.0;
          if (idx == 11) return 9.0/16.0;
          if (idx == 12) return 15.0/16.0;
          if (idx == 13) return 7.0/16.0;
          if (idx == 14) return 13.0/16.0;
          return 5.0/16.0;
        }

        void main() {
          vec3 n = normalize(vNormalW);
          float key = max(dot(n, uLightDir), 0.0);
          float fill = max(dot(n, uLightDir2), 0.0) * 0.35;
          float lum = clamp((uBase + key * 0.72 + fill) * uContrast, 0.04, 0.98);
          float levels = 5.0;
          float scaled = lum * levels;
          float low = floor(scaled);
          float frac = scaled - low;
          float thresh = bayer4(floor(gl_FragCoord.xy));
          float q = (low + (frac > thresh ? 1.0 : 0.0)) / levels;
          gl_FragColor = vec4(vec3(q), 1.0);
        }
      `,
      flatShading: true,
    });
  }

  const hullMat = makeDitherMaterial(0.16, 1.0);
  const darkMat = makeDitherMaterial(0.06, 0.92);
  const brightMat = makeDitherMaterial(0.32, 1.12);
  const engineMat = new THREE.MeshBasicMaterial({ color: 0xffffff });
  const edgeMat = new THREE.LineBasicMaterial({ color: 0xe6e6e6, transparent: true, opacity: 0.78 });
  const wireFaintMat = new THREE.LineBasicMaterial({ color: 0x6e6e6e, transparent: true, opacity: 0.55 });

  function addPixelMesh(parent, geo, mat, withEdges = true) {
    const mesh = new THREE.Mesh(geo, mat);
    parent.add(mesh);
    if (withEdges) {
      const edges = new THREE.LineSegments(new THREE.EdgesGeometry(geo, 22), edgeMat);
      mesh.add(edges);
    }
    return mesh;
  }

  // YT-1300 Millennium Falcon voxel/low-poly assembly
  const ship = new THREE.Group();
  scene.add(ship);

  // Main saucer disc + stepped upper/lower deck
  addPixelMesh(ship, new THREE.CylinderGeometry(1.45, 1.52, 0.34, 16), hullMat);
  const upperDeck = addPixelMesh(ship, new THREE.CylinderGeometry(0.95, 1.28, 0.18, 12), brightMat);
  upperDeck.position.y = 0.24;
  const lowerDeck = addPixelMesh(ship, new THREE.CylinderGeometry(1.18, 0.85, 0.14, 12), darkMat);
  lowerDeck.position.y = -0.22;

  // Twin forward mandibles with center notch
  for (const side of [-1, 1]) {
    const mandible = addPixelMesh(ship, new THREE.BoxGeometry(0.52, 0.24, 1.48), hullMat);
    mandible.position.set(side * 0.48, -0.01, -1.55);
    mandible.rotation.y = side * -0.14;
    const tip = addPixelMesh(ship, new THREE.BoxGeometry(0.34, 0.16, 0.42), brightMat);
    tip.position.set(side * 0.37, 0.0, -2.35);
    tip.rotation.y = side * -0.14;
  }

  // Side docking rings
  for (const side of [-1, 1]) {
    const dock = addPixelMesh(ship, new THREE.CylinderGeometry(0.24, 0.24, 0.36, 8), darkMat);
    dock.rotation.z = Math.PI / 2;
    dock.position.set(side * 1.56, 0, 0.05);
  }

  // Starboard offset cockpit arm + cylindrical pod
  const arm = addPixelMesh(ship, new THREE.BoxGeometry(0.95, 0.2, 0.34), hullMat);
  arm.position.set(1.36, 0.04, -0.62);
  arm.rotation.y = 0.48;
  const cockpit = addPixelMesh(ship, new THREE.CylinderGeometry(0.18, 0.24, 0.92, 8), brightMat);
  cockpit.rotation.x = Math.PI / 2;
  cockpit.position.set(1.78, 0.06, -1.24);
  const canopy = addPixelMesh(ship, new THREE.ConeGeometry(0.18, 0.34, 8), darkMat);
  canopy.rotation.x = -Math.PI / 2;
  canopy.position.set(1.78, 0.06, -1.85);

  // Dorsal quad turret + rotating rectenna dish
  const turret = addPixelMesh(ship, new THREE.CylinderGeometry(0.26, 0.32, 0.16, 8), darkMat);
  turret.position.set(0, 0.38, 0.05);
  const dishPivot = new THREE.Group();
  dishPivot.position.set(-0.62, 0.44, -0.58);
  ship.add(dishPivot);
  addPixelMesh(dishPivot, new THREE.CylinderGeometry(0.05, 0.05, 0.24, 6), darkMat, false);
  const dish = addPixelMesh(dishPivot, new THREE.BoxGeometry(0.46, 0.24, 0.08), brightMat);
  dish.position.set(0, 0.16, -0.05);

  // Rear sublight engine glow strip (pure white grayscale)
  const engineStrip = new THREE.Mesh(new THREE.BoxGeometry(1.65, 0.14, 0.12), engineMat);
  engineStrip.position.set(0, 0, 1.46);
  ship.add(engineStrip);

  // Orbiting 4D wireframe Tesseract halo behind the ship
  const tesseract = new THREE.Group();
  tesseract.position.set(0, 0.1, -0.4);
  scene.add(tesseract);
  const outerBox = new THREE.LineSegments(new THREE.EdgesGeometry(new THREE.BoxGeometry(4.3, 4.3, 4.3)), wireFaintMat);
  const innerBox = new THREE.LineSegments(new THREE.EdgesGeometry(new THREE.BoxGeometry(2.35, 2.35, 2.35)), wireFaintMat);
  tesseract.add(outerBox, innerBox);

  // Connect inner & outer vertices for true tesseract silhouette
  const strutPos = [];
  const signs = [-1, 1];
  for (const sx of signs) {
    for (const sy of signs) {
      for (const sz of signs) {
        strutPos.push(sx * 1.175, sy * 1.175, sz * 1.175, sx * 2.15, sy * 2.15, sz * 2.15);
      }
    }
  }
  const strutGeo = new THREE.BufferGeometry();
  strutGeo.setAttribute("position", new THREE.Float32BufferAttribute(strutPos, 3));
  tesseract.add(new THREE.LineSegments(strutGeo, wireFaintMat));

  // 3D monochrome voxel star-streaks
  const starCount = 90;
  const starGeo = new THREE.BoxGeometry(0.05, 0.05, 0.36);
  const starMat = new THREE.MeshBasicMaterial({ color: 0xb8b8b8 });
  const starField = new THREE.InstancedMesh(starGeo, starMat, starCount);
  const starData = Array.from({ length: starCount }, () => ({
    x: (Math.random() - 0.5) * 14,
    y: (Math.random() - 0.5) * 9,
    z: -Math.random() * 22,
    speed: 0.08 + Math.random() * 0.12,
  }));
  scene.add(starField);

  const dummy = new THREE.Object3D();
  let targetMX = 0, targetMY = 0, curMX = 0, curMY = 0;

  window.addEventListener("pointermove", (e) => {
    targetMX = (e.clientX / window.innerWidth - 0.5) * 2;
    targetMY = (e.clientY / window.innerHeight - 0.5) * 2;
  }, { passive: true });

  function resizeStage() {
    const rect = canvas.getBoundingClientRect();
    const cssW = Math.max(240, Math.floor(rect.width));
    const cssH = Math.max(180, Math.floor(rect.height));
    // Crisp 3x pixel-art downsampling
    const pxW = Math.max(120, Math.floor(cssW / 3));
    const pxH = Math.max(84, Math.floor(cssH / 3));
    renderer.setSize(pxW, pxH, false);
    camera.aspect = cssW / cssH;
    camera.updateProjectionMatrix();
  }

  resizeStage();
  window.addEventListener("resize", resizeStage);

  const reduced = window.matchMedia && window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  let t = 0;

  function animate() {
    const now = performance.now();
    const warping = now < warpUntil;
    t += reduced ? 0.004 : (warping ? 0.035 : 0.012);

    curMX += (targetMX - curMX) * 0.06;
    curMY += (targetMY - curMY) * 0.06;

    // Gentle banked cruising + subtle mouse orbit
    ship.position.y = Math.sin(t * 1.4) * 0.14;
    ship.rotation.y = Math.PI * 0.18 + Math.sin(t * 0.55) * 0.28 + curMX * 0.45;
    ship.rotation.x = 0.08 + Math.cos(t * 0.8) * 0.06 + curMY * 0.22;
    ship.rotation.z = -curMX * 0.26 + Math.sin(t * 0.7) * 0.07;

    dishPivot.rotation.y = t * 1.6;
    const pulse = warping ? 1.0 : 0.65 + 0.35 * Math.sin(t * 6.0);
    const shade = Math.round(160 + pulse * 95);
    engineMat.color.setRGB(shade / 255, shade / 255, shade / 255);
    engineStrip.scale.z = warping ? 3.2 : 1.0;

    tesseract.rotation.x = t * 0.35;
    tesseract.rotation.y = -t * 0.48;
    tesseract.rotation.z = t * 0.2;

    for (let i = 0; i < starCount; i++) {
      const s = starData[i];
      s.z += warping ? s.speed * 14 : s.speed * (reduced ? 0.25 : 1.0);
      if (s.z > 6) {
        s.z = -18 - Math.random() * 6;
        s.x = (Math.random() - 0.5) * 14;
        s.y = (Math.random() - 0.5) * 9;
      }
      dummy.position.set(s.x, s.y, s.z);
      dummy.scale.set(1, 1, warping ? 9.5 : 1.0);
      dummy.updateMatrix();
      starField.setMatrixAt(i, dummy.matrix);
    }
    starField.instanceMatrix.needsUpdate = true;

    if (telem) {
      telem.textContent = warping ? "HYPERSPACE 9.99" : "SUBLIGHT 0.50";
    }

    renderer.render(scene, camera);
    requestAnimationFrame(animate);
  }
  requestAnimationFrame(animate);
}

initPixelFalcon();

// 3. Warp button
const warpBtn = document.getElementById("warpBtn");
if (warpBtn) warpBtn.addEventListener("click", triggerWarp);

// 4. Reading progress bar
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

// 5. Copy buttons for code blocks
document.querySelectorAll(".code-block").forEach((block) => {
  const code = block.querySelector("pre code");
  if (!code) return;
  const btn = document.createElement("button");
  btn.type = "button";
  btn.className = "copy-btn";
  btn.textContent = "[COPY]";
  btn.addEventListener("click", async () => {
    try {
      await navigator.clipboard.writeText(code.textContent || "");
      btn.textContent = "[OK]";
      setTimeout(() => (btn.textContent = "[COPY]"), 1400);
    } catch {
      btn.textContent = "[ERR]";
    }
  });
  block.appendChild(btn);
});

// 6. Archive live search + tag filter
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
      const visible = (!activeTag || tags.includes(activeTag)) && (!q || text.includes(q));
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

// 7. Holonet scanner modal (/)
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
    meta.textContent = `${h.stardate} | ${h.minutes} min`;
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
  renderHits(await ensureIndex(), scanInput ? scanInput.value : "");
  if (scanInput) scanInput.focus();
}

function closeModal() {
  if (!modal) return;
  modal.hidden = true;
  modal.setAttribute("aria-hidden", "true");
}

if (openScan) openScan.addEventListener("click", openModal);
if (modal) modal.querySelectorAll("[data-close-scan]").forEach((el) => el.addEventListener("click", closeModal));
if (scanInput) scanInput.addEventListener("input", async () => renderHits(await ensureIndex(), scanInput.value));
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
