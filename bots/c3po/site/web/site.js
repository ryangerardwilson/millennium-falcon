let warpUntil = 0;
const prefersReducedMotion = !!(window.matchMedia && window.matchMedia("(prefers-reduced-motion: reduce)").matches);
let motionPaused = prefersReducedMotion;
const motionListeners = [];

function setMotionPaused(paused) {
  motionPaused = !!paused;
  document.documentElement.dataset.motion = motionPaused ? "paused" : "running";
  const btn = document.getElementById("motionBtn");
  if (btn) {
    btn.textContent = motionPaused ? "[motion: off]" : "[motion: on]";
    btn.setAttribute("aria-pressed", motionPaused ? "true" : "false");
  }
  for (const fn of motionListeners) fn(motionPaused);
}

function triggerWarp(durationMs = 1650) {
  if (motionPaused) return;
  warpUntil = performance.now() + durationMs;
}

setMotionPaused(prefersReducedMotion);
const motionBtn = document.getElementById("motionBtn");
if (motionBtn) {
  motionBtn.addEventListener("click", () => setMotionPaused(!motionPaused));
}

if (!motionPaused) {
  triggerWarp(1350);
}

function valMap(x, fromMin, fromMax, toMin, toMax) {
  const t = Math.max(0, Math.min(1, (x - fromMin) / (fromMax - fromMin)));
  return toMin + t * (toMax - toMin);
}

// Track scroll state on <html> for header transition (inspired by edh.dev)
const docRoot = document.documentElement;
let scrollNorm = 0;
function updateScrollState() {
  const vh = Math.max(1, window.innerHeight);
  scrollNorm = window.scrollY / vh;
  docRoot.dataset.scroll = window.scrollY > 12 ? "true" : "false";
}
updateScrollState();
window.addEventListener("scroll", updateScrollState, { passive: true });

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

  let rafId = 0;
  function frame() {
    rafId = 0;
    const now = performance.now();
    const warping = !motionPaused && now < warpUntil;
    const speed = motionPaused ? 0 : (warping ? 11 : (reduced ? 0.08 : 0.28));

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
    if (!motionPaused) {
      rafId = requestAnimationFrame(frame);
    }
  }

  resize();
  window.addEventListener("resize", () => { resize(); if (motionPaused) frame(); });
  motionListeners.push((paused) => { if (!paused && !rafId) rafId = requestAnimationFrame(frame); });
  frame();
})();

// 2. Full-Viewport Scroll-Choreographed Three.js Bayer-Dithered Pixel-Art Millennium Falcon + 4D Tesseract
async function initPixelFalcon() {
  const canvas = document.getElementById("falconStage");
  if (!canvas) return;
  const telem = document.getElementById("stageTelemetry");

  let THREE;
  try {
    THREE = await import("https://cdn.jsdelivr.net/npm/three@0.170.0/build/three.module.min.js");
  } catch {
    if (telem) telem.textContent = "OFFLINE FALLBACK";
    return;
  }

  let renderer;
  try {
    renderer = new THREE.WebGLRenderer({ canvas, antialias: false, alpha: true, powerPreference: "high-performance" });
  } catch {
    if (telem) telem.textContent = "WEBGL UNAVAILABLE";
    return;
  }
  renderer.setPixelRatio(1);
  renderer.setClearColor(0x050505, 0);

  const scene = new THREE.Scene();
  scene.fog = new THREE.Fog(0x050505, 9, 30);

  const camera = new THREE.PerspectiveCamera(42, window.innerWidth / window.innerHeight, 0.1, 80);
  camera.position.set(0.2, 2.0, 5.4);
  camera.lookAt(0, 0.2, 0);

  // Ordered 4x4 Bayer dithering monochrome ShaderMaterial for crisp 3D pixel art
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

  const hullMat = makeDitherMaterial(0.18, 1.02);
  const darkMat = makeDitherMaterial(0.06, 0.92);
  const brightMat = makeDitherMaterial(0.34, 1.14);
  const engineMat = new THREE.MeshBasicMaterial({ color: 0xffffff });
  const edgeMat = new THREE.LineBasicMaterial({ color: 0xe6e6e6, transparent: true, opacity: 0.78 });
  const wireFaintMat = new THREE.LineBasicMaterial({ color: 0x6e6e6e, transparent: true, opacity: 0.55 });

  function addPixelMesh(parent, geo, mat, withEdges = true) {
    const mesh = new THREE.Mesh(geo, mat);
    parent.add(mesh);
    if (withEdges) {
      mesh.add(new THREE.LineSegments(new THREE.EdgesGeometry(geo, 22), edgeMat));
    }
    return mesh;
  }

  // YT-1300 Millennium Falcon voxel/low-poly assembly
  const rig = new THREE.Group();
  rig.position.set(0, 0.95, 0);
  scene.add(rig);

  const ship = new THREE.Group();
  rig.add(ship);

  addPixelMesh(ship, new THREE.CylinderGeometry(1.45, 1.52, 0.34, 16), hullMat);
  const upperDeck = addPixelMesh(ship, new THREE.CylinderGeometry(0.95, 1.28, 0.18, 12), brightMat);
  upperDeck.position.y = 0.24;
  const lowerDeck = addPixelMesh(ship, new THREE.CylinderGeometry(1.18, 0.85, 0.14, 12), darkMat);
  lowerDeck.position.y = -0.22;

  for (const side of [-1, 1]) {
    const mandible = addPixelMesh(ship, new THREE.BoxGeometry(0.52, 0.24, 1.48), hullMat);
    mandible.position.set(side * 0.48, -0.01, -1.55);
    mandible.rotation.y = side * -0.14;
    const tip = addPixelMesh(ship, new THREE.BoxGeometry(0.34, 0.16, 0.42), brightMat);
    tip.position.set(side * 0.37, 0.0, -2.35);
    tip.rotation.y = side * -0.14;
  }

  for (const side of [-1, 1]) {
    const dock = addPixelMesh(ship, new THREE.CylinderGeometry(0.24, 0.24, 0.36, 8), darkMat);
    dock.rotation.z = Math.PI / 2;
    dock.position.set(side * 1.56, 0, 0.05);
  }

  const arm = addPixelMesh(ship, new THREE.BoxGeometry(0.95, 0.2, 0.34), hullMat);
  arm.position.set(1.36, 0.04, -0.62);
  arm.rotation.y = 0.48;
  const cockpit = addPixelMesh(ship, new THREE.CylinderGeometry(0.18, 0.24, 0.92, 8), brightMat);
  cockpit.rotation.x = Math.PI / 2;
  cockpit.position.set(1.78, 0.06, -1.24);
  const canopy = addPixelMesh(ship, new THREE.ConeGeometry(0.18, 0.34, 8), darkMat);
  canopy.rotation.x = -Math.PI / 2;
  canopy.position.set(1.78, 0.06, -1.85);

  const turret = addPixelMesh(ship, new THREE.CylinderGeometry(0.26, 0.32, 0.16, 8), darkMat);
  turret.position.set(0, 0.38, 0.05);
  const dishPivot = new THREE.Group();
  dishPivot.position.set(-0.62, 0.44, -0.58);
  ship.add(dishPivot);
  addPixelMesh(dishPivot, new THREE.CylinderGeometry(0.05, 0.05, 0.24, 6), darkMat, false);
  const dish = addPixelMesh(dishPivot, new THREE.BoxGeometry(0.46, 0.24, 0.08), brightMat);
  dish.position.set(0, 0.16, -0.05);

  const engineStrip = new THREE.Mesh(new THREE.BoxGeometry(1.65, 0.14, 0.12), engineMat);
  engineStrip.position.set(0, 0, 1.46);
  ship.add(engineStrip);

  // Orbiting 4D wireframe Tesseract halo
  const tesseract = new THREE.Group();
  tesseract.position.set(0, 0.1, -0.4);
  rig.add(tesseract);
  tesseract.add(
    new THREE.LineSegments(new THREE.EdgesGeometry(new THREE.BoxGeometry(4.4, 4.4, 4.4)), wireFaintMat),
    new THREE.LineSegments(new THREE.EdgesGeometry(new THREE.BoxGeometry(2.4, 2.4, 2.4)), wireFaintMat)
  );
  const strutPos = [];
  for (const sx of [-1, 1]) {
    for (const sy of [-1, 1]) {
      for (const sz of [-1, 1]) {
        strutPos.push(sx * 1.2, sy * 1.2, sz * 1.2, sx * 2.2, sy * 2.2, sz * 2.2);
      }
    }
  }
  const strutGeo = new THREE.BufferGeometry();
  strutGeo.setAttribute("position", new THREE.Float32BufferAttribute(strutPos, 3));
  tesseract.add(new THREE.LineSegments(strutGeo, wireFaintMat));

  // Monochrome voxel star-streaks
  const starCount = 110;
  const starGeo = new THREE.BoxGeometry(0.05, 0.05, 0.38);
  const starMat = new THREE.MeshBasicMaterial({ color: 0xb8b8b8 });
  const starField = new THREE.InstancedMesh(starGeo, starMat, starCount);
  const starData = Array.from({ length: starCount }, () => ({
    x: (Math.random() - 0.5) * 18,
    y: (Math.random() - 0.5) * 12,
    z: -Math.random() * 26,
    speed: 0.08 + Math.random() * 0.12,
  }));
  scene.add(starField);

  // Click-and-drag orbit parallax (inspired by edh.dev's tactile drag) + gentle cursor drift
  const parallax = { x: 0, y: 0 };
  let dragStart = null;
  let pointerX = 0, pointerY = 0;

  canvas.addEventListener("pointerdown", (e) => {
    if (e.pointerType !== "mouse") return;
    dragStart = { x: e.clientX, y: e.clientY };
  }, { passive: true });

  window.addEventListener("pointermove", (e) => {
    pointerX = (e.clientX / window.innerWidth - 0.5) * 2;
    pointerY = (e.clientY / window.innerHeight - 0.5) * 2;
    if (dragStart && e.pointerType === "mouse") {
      parallax.x = Math.max(-1.4, Math.min(1.4, parallax.x + (e.clientX - dragStart.x) / (window.innerWidth * 0.38)));
      parallax.y = Math.max(-0.9, Math.min(0.9, parallax.y + (e.clientY - dragStart.y) / (window.innerHeight * 0.38)));
      dragStart = { x: e.clientX, y: e.clientY };
    }
  }, { passive: true });

  window.addEventListener("pointerup", () => { dragStart = null; }, { passive: true });

  // Keyboard rotation when the spacecraft stage is focused (UI-8).
  canvas.addEventListener("keydown", (e) => {
    const step = 0.22;
    if (e.key === "ArrowLeft") { parallax.x = Math.max(-1.4, parallax.x - step); e.preventDefault(); }
    else if (e.key === "ArrowRight") { parallax.x = Math.min(1.4, parallax.x + step); e.preventDefault(); }
    else if (e.key === "ArrowUp") { parallax.y = Math.max(-0.9, parallax.y - step); e.preventDefault(); }
    else if (e.key === "ArrowDown") { parallax.y = Math.min(0.9, parallax.y + step); e.preventDefault(); }
    else return;
    if (motionPaused) animate();
  });

  function resizeStage() {
    const w = Math.max(320, window.innerWidth);
    const h = Math.max(240, window.innerHeight);
    // Crisp 3x pixel-art downsampling across the full viewport
    renderer.setSize(Math.max(180, Math.floor(w / 3)), Math.max(110, Math.floor(h / 3)), false);
    camera.aspect = w / h;
    camera.updateProjectionMatrix();
    if (motionPaused) animate();
  }
  resizeStage();
  window.addEventListener("resize", resizeStage);

  const dummy = new THREE.Object3D();
  const reduced = window.matchMedia && window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  let t = 0;
  let stageRaf = 0;

  function animate() {
    stageRaf = 0;
    const now = performance.now();
    const warping = !motionPaused && now < warpUntil;
    if (!motionPaused) {
      t += reduced ? 0.004 : (warping ? 0.036 : 0.011);
    }

    // Scroll-driven camera pullback & opacity fade (hero showcases Falcon prominently, then pulls back calmly)
    const zoom = valMap(scrollNorm, 0, 1.0, 0, 1);
    const targetCamZ = valMap(zoom, 0, 1, 4.75, 10.6);
    const targetCamY = valMap(zoom, 0, 1, 1.6, 3.4);
    const targetCamX = (parallax.x * 1.9 + pointerX * 0.45) * valMap(zoom, 0, 1, 0.6, 1.05);

    const lerp = motionPaused ? 1.0 : 0.07;
    camera.position.x += (targetCamX - camera.position.x) * lerp;
    camera.position.y += ((targetCamY - parallax.y * 0.9 - pointerY * 0.25) - camera.position.y) * lerp;
    camera.position.z += (targetCamZ - camera.position.z) * (motionPaused ? 1.0 : 0.08);
    camera.lookAt(0, valMap(zoom, 0, 1, 0.35, 0.0), 0);

    // Center the Falcon prominently in the open upper 65% of the arrival viewport, then sweep calmly as chapters rise
    rig.position.y = valMap(zoom, 0, 1, 0.72, -0.35) + Math.sin(t * 1.35) * 0.11;
    rig.position.x = valMap(zoom, 0, 1, 0.0, 1.65);
    ship.rotation.y = Math.PI * 0.16 + zoom * 1.05 + Math.sin(t * 0.5) * 0.24 + parallax.x * 0.55;
    ship.rotation.x = 0.06 + zoom * 0.18 + Math.cos(t * 0.75) * 0.05 + parallax.y * 0.25;
    ship.rotation.z = -parallax.x * 0.24 - pointerX * 0.12 + Math.sin(t * 0.65) * 0.06;

    const fade = valMap(scrollNorm, 0.65, 1.35, 1, 0.14);
    canvas.style.opacity = fade.toFixed(3);
    canvas.style.pointerEvents = scrollNorm > 0.6 ? "none" : "auto";

    dishPivot.rotation.y = t * 1.6;
    const pulse = warping ? 1.0 : 0.65 + 0.35 * Math.sin(t * 6.0);
    const shade = Math.round(160 + pulse * 95);
    engineMat.color.setRGB(shade / 255, shade / 255, shade / 255);
    engineStrip.scale.z = warping ? 3.4 : 1.0;

    const tessScale = valMap(zoom, 0, 1, 1.0, 1.35);
    tesseract.scale.setScalar(tessScale);
    tesseract.rotation.x = t * 0.32 + zoom * 0.7;
    tesseract.rotation.y = -t * 0.44 - zoom * 0.9;
    tesseract.rotation.z = t * 0.18;

    for (let i = 0; i < starCount; i++) {
      const s = starData[i];
      if (!motionPaused) {
        s.z += warping ? s.speed * 15 : s.speed * (reduced ? 0.25 : 1.0);
      }
      if (s.z > 7) {
        s.z = -20 - Math.random() * 6;
        s.x = (Math.random() - 0.5) * 18;
        s.y = (Math.random() - 0.5) * 12;
      }
      dummy.position.set(s.x, s.y, s.z);
      dummy.scale.set(1, 1, warping ? 10 : 1.0);
      dummy.updateMatrix();
      starField.setMatrixAt(i, dummy.matrix);
    }
    starField.instanceMatrix.needsUpdate = true;

    if (telem) {
      telem.textContent = motionPaused ? "MOTION PAUSED" : (warping ? "WARP SPEED" : (zoom > 0.5 ? "ORBIT VIEW" : "CRUISING"));
    }

    renderer.render(scene, camera);
    if (!motionPaused) {
      stageRaf = requestAnimationFrame(animate);
    }
  }
  motionListeners.push((paused) => { if (!paused && !stageRaf) stageRaf = requestAnimationFrame(animate); else if (paused) animate(); });
  animate();
}

initPixelFalcon();

// 3. Interactive Millennium Falcon UNIX Shell (inspired by edh.dev's terminal)
(() => {
  const out = document.getElementById("termOut");
  const form = document.getElementById("termForm");
  const input = document.getElementById("termInput");
  const quick = document.getElementById("termQuick");
  const dataEl = document.getElementById("bridgeData");
  if (!out || !form || !input) return;

  let bridge = { Home: { Crew: [], Socials: [] }, Featured: null, Releases: [] };
  try {
    if (dataEl) bridge = JSON.parse(dataEl.textContent || "{}");
  } catch {}

  let allLogsCache = null;
  async function loadAllLogs() {
    if (allLogsCache) return allLogsCache;
    const res = await fetch("/search.json");
    if (!res.ok) {
      throw new Error(`unable to load release notes index (HTTP ${res.status})`);
    }
    allLogsCache = await res.json();
    return allLogsCache;
  }

  function print(text, cls = "") {
    const div = document.createElement("div");
    div.className = "term-line" + (cls ? " " + cls : "");
    div.textContent = text;
    out.appendChild(div);
    out.scrollTop = out.scrollHeight;
  }

  function printLink(prefix, label, href) {
    const div = document.createElement("div");
    div.className = "term-line term-line-link";
    const pre = document.createTextNode(prefix);
    const a = document.createElement("a");
    a.href = href;
    a.textContent = label;
    div.append(pre, a);
    out.appendChild(div);
    out.scrollTop = out.scrollHeight;
  }

  function boot() {
    print("RYAN GERARD WILSON // INTERACTIVE TERMINAL", "term-line-cmd");
    if (bridge.Featured) {
      printLink("LATEST NOTE -> ", `${bridge.Featured.date_key} :: ${bridge.Featured.title}`, `/logs/${bridge.Featured.slug}`);
    } else {
      print("NEXT DAILY RELEASE NOTE: 05:00 IST", "term-line-dim");
    }
    print("Type `help`, `ls`, `latest`, `tools`, `about`, `warp`, or click a command below.", "term-line-dim");
  }

  const history = [];
  let histIdx = 0;

  async function runCommand(raw) {
    const cmdline = raw.trim();
    if (!cmdline) return;
    history.push(cmdline);
    histIdx = history.length;
    print(`ryan@web:~$ ${cmdline}`, "term-line-cmd");

    const parts = cmdline.split(/\s+/);
    const cmd = parts[0].toLowerCase();
    const arg = parts.slice(1).join(" ").trim();

    switch (cmd) {
      case "help":
      case "?":
        print("COMMANDS:");
        print("  ls [notes|tools]   list sections and published notes");
        print("  latest             preview the latest engineering release note");
        print("  about              read a short bio and background");
        print("  tools [name]       inspect how I build software with coding agents");
        print("  grep <term>        search all published release notes");
        print("  open <notes|about> open a page or release note directly");
        print("  warp               trigger starfield warp jump");
        print("  clear              clear terminal output");
        break;

      case "clear":
        out.innerHTML = "";
        break;

      case "warp":
        triggerWarp();
        print(">> WARP ENGAGED", "term-line-cmd");
        break;

      case "ls": {
        const sub = arg.toLowerCase().replace(/\/$/, "");
        if (!sub || sub === ".") {
          print("notes/   tools/   about.md   rss.xml");
          break;
        }
        if (sub === "notes" || sub === "logs") {
          const logs = await loadAllLogs();
          if (!logs.length) {
            print("(no published release notes yet — next run at 05:00 IST)", "term-line-dim");
          } else {
            logs.slice(0, 10).forEach((l) => printLink(`${l.date_key}  `, l.slug, `/logs/${l.slug}`));
          }
          break;
        }
        if (sub === "tools" || sub === "crew") {
          const crew = (bridge.Home && bridge.Home.crew) || [];
          print(crew.map((c) => c.code.toLowerCase().replace(/\s+/g, "-")).join("   ") || "publisher   code-guard   sandbox   memory   workspace");
          break;
        }
        print(`ls: cannot access '${arg}': No such file or directory`, "term-line-dim");
        break;
      }

      case "latest": {
        const logs = await loadAllLogs();
        const top = logs[0] || bridge.Featured;
        if (!top) {
          print("No release notes published yet. Next scheduled run: 05:00 IST.", "term-line-dim");
          break;
        }
        print(`${top.date_key} | ${top.minutes} min read`, "term-line-dim");
        print(top.title, "term-line-cmd");
        if (top.subtitle || top.excerpt) print(top.subtitle || top.excerpt);
        printLink("-> READ: ", `/logs/${top.slug}`, `/logs/${top.slug}`);
        break;
      }

      case "about":
      case "whoami":
        print((bridge.Home && bridge.Home.about_text) || "I shepherd coding agents from a bespoke Linux workstation—turning specs, guardrails, and daily commits into clean, durable software.");
        printLink("-> ABOUT ME: ", "/about", "/about");
        break;

      case "tools":
      case "crew": {
        const crew = (bridge.Home && bridge.Home.crew) || [];
        const filter = arg.toLowerCase().replace(/[^a-z0-9]/g, "");
        const matched = filter ? crew.filter((c) => c.code.toLowerCase().replace(/[^a-z0-9]/g, "").includes(filter)) : crew;
        if (!matched.length) {
          print(`unknown tool: ${arg}`, "term-line-dim");
          break;
        }
        for (const c of matched) {
          print(`${c.code} [${c.role}]`, "term-line-cmd");
          print(`  ${c.summary}`, "term-line-dim");
        }
        break;
      }

      case "cat": {
        const target = arg.toLowerCase();
        if (target === "dossier.md" || target === "about" || target === "about.md") {
          await runCommand("about");
          break;
        }
        if (target === "manifest.txt") {
          await runCommand("crew");
          break;
        }
        if (target.startsWith("crew/")) {
          await runCommand("crew " + target.slice(5));
          break;
        }
        print(`cat: ${arg || "<file>"}: try 'cat about.md' or 'tools'`, "term-line-dim");
        break;
      }

      case "grep":
      case "search": {
        if (!arg) {
          print("usage: grep <keyword>", "term-line-dim");
          break;
        }
        const logs = await loadAllLogs();
        const q = arg.toLowerCase();
        const hits = logs.filter((e) => [e.title, e.subtitle, e.excerpt, ...(e.tags || []), ...(e.repos || [])].join(" ").toLowerCase().includes(q));
        if (!hits.length) {
          print(`0 matches for '${arg}'`, "term-line-dim");
          break;
        }
        hits.slice(0, 8).forEach((h) => printLink(`${h.stardate}  `, h.title, `/logs/${h.slug}`));
        break;
      }

      case "open":
      case "cd": {
        const t = arg.toLowerCase().replace(/^\//, "");
        if (t === "notes" || t === "logs" || t === "archive") { window.location.href = "/logs"; break; }
        if (t === "about" || t === "dossier") { window.location.href = "/about"; break; }
        if (t === "rss" || t === "rss.xml") { window.location.href = "/rss.xml"; break; }
        if (t) { window.location.href = "/logs/" + t.replace(/^logs\//, ""); break; }
        print("usage: open notes | open about | open <slug>", "term-line-dim");
        break;
      }

      default:
        print(`command not found: ${cmd} (type 'help')`, "term-line-dim");
    }
  }

  boot();

  const execCommand = (val) => {
    runCommand(val).catch((err) => {
      print(`error: ${err && err.message ? err.message : "request failed"}`, "term-line-dim");
    });
  };

  form.addEventListener("submit", (e) => {
    e.preventDefault();
    const val = input.value;
    input.value = "";
    execCommand(val);
  });

  out.addEventListener("click", () => input.focus());

  input.addEventListener("keydown", (e) => {
    if (e.key === "ArrowUp" && history.length > 0) {
      e.preventDefault();
      histIdx = Math.max(0, histIdx - 1);
      input.value = history[histIdx] || "";
    } else if (e.key === "ArrowDown" && history.length > 0) {
      e.preventDefault();
      histIdx = Math.min(history.length, histIdx + 1);
      input.value = history[histIdx] || "";
    } else if (e.key === "Tab") {
      e.preventDefault();
      const cmds = ["help", "ls", "latest", "tools", "about", "cat about.md", "grep ", "open notes", "open about", "warp", "clear"];
      const match = cmds.find((c) => c.startsWith(input.value.toLowerCase()));
      if (match) input.value = match;
    }
  });

  if (quick) {
    quick.addEventListener("click", (e) => {
      const btn = e.target.closest(".crt-chip");
      if (!btn) return;
      const cmd = btn.dataset.cmd || "";
      if (cmd) execCommand(cmd);
      input.focus();
    });
  }
})();

// 4. Warp button
const warpBtn = document.getElementById("warpBtn");
if (warpBtn) warpBtn.addEventListener("click", triggerWarp);

// 5. Reading progress bar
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

// 6. Copy buttons for code blocks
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

// 7. Archive live search + tag filter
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
      tagPills.querySelectorAll(".tag-pill").forEach((b) => {
        const active = b === pill;
        b.classList.toggle("is-active", active);
        b.setAttribute("aria-pressed", active ? "true" : "false");
      });
      applyFilter();
    });
  }
}

// 8. Holonet scanner modal (/)
const modal = document.getElementById("scanModal");
const openScan = document.getElementById("openScan");
const scanInput = document.getElementById("scanInput");
const scanResults = document.getElementById("scanResults");
let indexCache = null;

async function ensureIndex() {
  if (indexCache) return indexCache;
  const res = await fetch("/search.json");
  if (!res.ok) {
    throw new Error(`Search index unavailable (HTTP ${res.status}).`);
  }
  indexCache = await res.json();
  return indexCache;
}

function renderScanMessage(text) {
  if (!scanResults) return;
  scanResults.innerHTML = "";
  const msg = document.createElement("div");
  msg.className = "scan-hit-sub";
  msg.style.padding = "0.8rem";
  msg.textContent = text;
  scanResults.appendChild(msg);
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
    empty.textContent = "No matching release notes found.";
    scanResults.appendChild(empty);
    return;
  }
  for (const h of hits) {
    const a = document.createElement("a");
    a.className = "scan-hit";
    a.href = "/logs/" + h.slug;
    const meta = document.createElement("div");
    meta.className = "scan-hit-meta";
    meta.textContent = `${h.date_key} | ${h.minutes} min`;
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

async function refreshModalHits() {
  if (!indexCache) renderScanMessage("Loading release notes index...");
  try {
    renderHits(await ensureIndex(), scanInput ? scanInput.value : "");
  } catch (err) {
    renderScanMessage(err && err.message ? err.message : "Could not load search index. Try again.");
  }
}

let modalReturnFocus = null;

async function openModal() {
  if (!modal) return;
  modalReturnFocus = document.activeElement instanceof HTMLElement ? document.activeElement : openScan;
  modal.hidden = false;
  modal.setAttribute("aria-hidden", "false");
  if (scanInput) scanInput.focus();
  await refreshModalHits();
}

function closeModal() {
  if (!modal) return;
  modal.hidden = true;
  modal.setAttribute("aria-hidden", "true");
  if (modalReturnFocus && typeof modalReturnFocus.focus === "function") {
    modalReturnFocus.focus();
  }
  modalReturnFocus = null;
}

if (openScan) openScan.addEventListener("click", openModal);
if (modal) modal.querySelectorAll("[data-close-scan]").forEach((el) => el.addEventListener("click", closeModal));
if (scanInput) scanInput.addEventListener("input", refreshModalHits);
document.addEventListener("keydown", (e) => {
  if (modal && !modal.hidden) {
    if (e.key === "Escape") {
      closeModal();
      return;
    }
    if (e.key === "Tab") {
      const focusable = Array.from(modal.querySelectorAll("button, input, a[href], [tabindex]:not([tabindex='-1'])")).filter((el) => !el.hidden && !el.disabled);
      if (focusable.length > 0) {
        const first = focusable[0];
        const last = focusable[focusable.length - 1];
        if (e.shiftKey && document.activeElement === first) {
          e.preventDefault();
          last.focus();
        } else if (!e.shiftKey && document.activeElement === last) {
          e.preventDefault();
          first.focus();
        }
      }
    }
  }
  const tag = document.activeElement && document.activeElement.tagName;
  if (e.key === "/" && tag !== "INPUT" && tag !== "TEXTAREA") {
    e.preventDefault();
    openModal();
  }
});


// 9. Calm scroll-reveal for paced landing chapters
(() => {
  const els = document.querySelectorAll(".reveal");
  if (!els.length) return;
  if (!("IntersectionObserver" in window)) {
    els.forEach((el) => el.classList.add("is-visible"));
    return;
  }
  const io = new IntersectionObserver((entries) => {
    for (const entry of entries) {
      if (entry.isIntersecting) {
        entry.target.classList.add("is-visible");
        io.unobserve(entry.target);
      }
    }
  }, { threshold: 0.12 });
  els.forEach((el) => io.observe(el));
})();

// 10. Atari-style monochrome pixelated portrait with constant CRT raster animation
(() => {
  const imgs = Array.from(document.querySelectorAll("img.portrait"));
  if (!imgs.length) return;

  const reduced = window.matchMedia && window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  const bayer4 = [
    0, 8, 2, 10,
    12, 4, 14, 6,
    3, 11, 1, 9,
    15, 7, 13, 5,
  ];
  // 5-tone strict grayscale Atari monochrome palette
  const palette = [5, 58, 122, 192, 245];

  function attachAtari(img) {
    const isLarge = img.classList.contains("portrait-lg");
    const grid = isLarge ? 52 : 34;

    const canvas = document.createElement("canvas");
    canvas.width = grid;
    canvas.height = grid;
    canvas.className = "portrait-atari" + (img.classList.contains("portrait-hero") ? " portrait-hero" : "") + (isLarge ? " portrait-lg" : "");
    canvas.setAttribute("role", "img");
    canvas.setAttribute("aria-label", img.alt || "Portrait");

    const ctx = canvas.getContext("2d", { willReadFrequently: true });
    if (!ctx) return;

    function bootCanvas() {
      if (!img.naturalWidth || !img.naturalHeight) return;
      // Sample center-cropped square luminance from real portrait
      const off = document.createElement("canvas");
      off.width = grid;
      off.height = grid;
      const octx = off.getContext("2d", { willReadFrequently: true });
      if (!octx) return;

      const side = Math.min(img.naturalWidth, img.naturalHeight);
      const sx = (img.naturalWidth - side) * 0.5;
      const sy = (img.naturalHeight - side) * 0.35;
      octx.drawImage(img, sx, sy, side, side, 0, 0, grid, grid);

      let srcData;
      try {
        srcData = octx.getImageData(0, 0, grid, grid).data;
      } catch {
        return;
      }

      const luma = new Float32Array(grid * grid);
      for (let i = 0; i < grid * grid; i++) {
        const r = srcData[i * 4];
        const g = srcData[i * 4 + 1];
        const b = srcData[i * 4 + 2];
        // Contrast-boosted monochrome luminance so facial structure pops in chunky pixels
        const raw = (0.299 * r + 0.587 * g + 0.114 * b) / 255;
        luma[i] = Math.max(0, Math.min(1, (raw - 0.5) * 1.28 + 0.52));
      }

      img.insertAdjacentElement("afterend", canvas);
      img.classList.add("is-atari-ready");

      const frameImg = ctx.createImageData(grid, grid);
      const out = frameImg.data;
      let tick = 0;
      let lastDraw = 0;

      let portraitRaf = 0;
      function render(now) {
        portraitRaf = 0;
        const frozen = reduced || motionPaused;
        if (!frozen && now - lastDraw < 65) {
          portraitRaf = requestAnimationFrame(render);
          return;
        }
        lastDraw = now;
        tick += 1;

        const warping = now < warpUntil;
        const scanY = (tick * (warping ? 1.9 : 0.65)) % (grid + 10) - 5;
        const glitchActive = !reduced && (warping || (tick % 38 === 0) || (tick % 38 === 1));
        const glitchRow = glitchActive ? Math.floor((tick * 7) % grid) : -1;
        const glitchShift = glitchActive ? ((tick % 2 === 0) ? 1 : -1) : 0;
        const phase = reduced ? 0 : (tick * 0.22);

        for (let y = 0; y < grid; y++) {
          // Subtle Atari CRT horizontal scanline cadence
          const scanlineDim = (y % 2 === 1) ? -0.055 : 0.03;
          const distScan = Math.abs(y - scanY);
          const sweepBoost = distScan < 3.5 ? (1 - distScan / 3.5) * 0.22 : 0;
          const rowShift = (y === glitchRow || y === glitchRow + 1) ? glitchShift : 0;

          for (let x = 0; x < grid; x++) {
            const sxPos = Math.max(0, Math.min(grid - 1, x + rowShift));
            const base = luma[y * grid + sxPos];
            const shimmer = reduced ? 0 : Math.sin(phase + x * 0.45 + y * 0.3) * 0.045;
            const v = Math.max(0, Math.min(0.999, base + scanlineDim + sweepBoost + shimmer));

            const bx = (x + (reduced ? 0 : Math.floor(tick / 6))) & 3;
            const by = y & 3;
            const threshold = (bayer4[by * 4 + bx] + 0.5) / 16;

            const scaled = v * (palette.length - 1);
            const lo = Math.floor(scaled);
            const idx = Math.min(palette.length - 1, lo + (scaled - lo > threshold ? 1 : 0));
            const shade = palette[idx];

            const p = (y * grid + x) * 4;
            out[p] = shade;
            out[p + 1] = shade;
            out[p + 2] = shade;
            out[p + 3] = 255;
          }
        }
        ctx.putImageData(frameImg, 0, 0);

        if (!reduced && !motionPaused) {
          portraitRaf = requestAnimationFrame(render);
        }
      }

      motionListeners.push((paused) => { if (!paused && !reduced && !portraitRaf) portraitRaf = requestAnimationFrame(render); });
      portraitRaf = requestAnimationFrame(render);
    }

    if (img.complete && img.naturalWidth > 0) {
      bootCanvas();
    } else {
      img.addEventListener("load", bootCanvas, { once: true });
    }
  }

  imgs.forEach(attachAtari);
})();

// 11. Butter-smooth continuous j/k keyboard scrolling (rAF velocity + inertia, zero key-repeat jitter)
(() => {
  const held = { j: false, k: false };
  let vel = 0;
  let rafId = 0;
  let lastTs = 0;
  let lastG = 0;

  const maxSpeed = 1250; // px/sec when held
  const accel = 5400;    // px/sec^2 ramp-up
  const friction = 12;   // exponential damping on release

  function isEditable(el) {
    if (!el) return false;
    const tag = el.tagName;
    return tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT" || el.isContentEditable;
  }

  function step(ts) {
    if (!lastTs) lastTs = ts;
    const dt = Math.min(0.05, Math.max(0.001, (ts - lastTs) / 1000));
    lastTs = ts;

    const dir = (held.j ? 1 : 0) - (held.k ? 1 : 0);
    if (dir !== 0) {
      // Immediate responsive kick on initial press, then smooth ramp to cruise speed
      if (Math.sign(vel) !== dir || Math.abs(vel) < 340) {
        vel = dir * Math.max(340, Math.abs(vel));
      }
      vel += dir * accel * dt;
      if (Math.abs(vel) > maxSpeed) vel = dir * maxSpeed;
    } else {
      vel *= Math.exp(-friction * dt);
      if (Math.abs(vel) < 8) vel = 0;
    }

    if (vel !== 0) {
      window.scrollBy({ top: vel * dt, left: 0, behavior: "instant" });
      rafId = requestAnimationFrame(step);
    } else {
      rafId = 0;
      lastTs = 0;
    }
  }

  function startLoop() {
    if (!rafId) {
      lastTs = 0;
      rafId = requestAnimationFrame(step);
    }
  }

  function clearHeld() {
    held.j = false;
    held.k = false;
  }

  window.addEventListener("keydown", (e) => {
    if (e.ctrlKey || e.metaKey || e.altKey) return;
    if (isEditable(document.activeElement)) return;
    const scanModal = document.getElementById("scanModal");
    if (scanModal && !scanModal.hidden) return;

    if (e.key === "j" || e.key === "k") {
      e.preventDefault();
      e.stopPropagation();
      held[e.key] = true;
      startLoop();
      return;
    }
    if (e.key === "G" && !e.repeat) {
      e.preventDefault();
      window.scrollTo({ top: document.documentElement.scrollHeight, behavior: "smooth" });
      return;
    }
    if (e.key === "g" && !e.repeat) {
      const now = performance.now();
      if (now - lastG < 400) {
        e.preventDefault();
        window.scrollTo({ top: 0, behavior: "smooth" });
        lastG = 0;
      } else {
        lastG = now;
      }
    }
  }, { capture: true });

  window.addEventListener("keyup", (e) => {
    if (e.key === "j" || e.key === "k") {
      held[e.key] = false;
    }
  }, { capture: true });

  window.addEventListener("blur", clearHeld);
  document.addEventListener("visibilitychange", () => {
    if (document.hidden) clearHeld();
  });

  // Keep smooth scroll for explicit in-page anchor links (e.g. SCROLL cue)
  document.querySelectorAll('a[href^="#"]').forEach((link) => {
    link.addEventListener("click", (e) => {
      const id = link.getAttribute("href");
      if (!id || id === "#") return;
      const target = document.querySelector(id);
      if (!target) return;
      e.preventDefault();
      target.scrollIntoView({ behavior: "smooth" });
    });
  });
})();


