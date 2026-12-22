import QtQuick

// TesseractField renders the screensaver's centerpiece in the monochrome
// space-navigator language: a true 4D rotating hypercube (16 vertices,
// 32 depth-sorted edges, subtle smoked-glass facets, and edge-hopping light
// pulses) nested inside six precessing 3D gyroscopic orbital shells with
// glowing electrons, a 3D perspective starfield, warm core bloom, and
// expanding harmonic ripple rings. It stays hypnotically alive on its own and
// flares with live Musica audio frames and kicks when a track is playing.
Canvas {
    id: field

    property var levels: []
    property var peaks: []
    property real bass: 0
    property real energy: 0
    property real kick: 0
    property bool playing: false

    // Internal simulation state kept out of QML property bindings so the
    // animation loop produces zero declarative churn.
    property var sim: null

    antialiasing: true

    function dot3(a, b) {
        return a[0] * b[0] + a[1] * b[1] + a[2] * b[2];
    }

    function cross3(a, b) {
        return [
            a[1] * b[2] - a[2] * b[1],
            a[2] * b[0] - a[0] * b[2],
            a[0] * b[1] - a[1] * b[0]
        ];
    }

    function turn3(v, k, angle) {
        const c = Math.cos(angle);
        const s = Math.sin(angle);
        const along = dot3(k, v) * (1 - c);
        const swing = cross3(k, v);
        return [
            v[0] * c + swing[0] * s + k[0] * along,
            v[1] * c + swing[1] * s + k[1] * along,
            v[2] * c + swing[2] * s + k[2] * along
        ];
    }

    function makePlane(tilt, turn) {
        return {
            ux: Math.cos(turn),
            uy: Math.sin(turn),
            vx: -Math.cos(tilt) * Math.sin(turn),
            vy: Math.cos(tilt) * Math.cos(turn),
            vz: Math.sin(tilt)
        };
    }

    function initSim() {
        const vertices = [];
        for (let i = 0; i < 16; i++) {
            vertices.push([
                (i & 1) ? 0.5 : -0.5,
                (i & 2) ? 0.5 : -0.5,
                (i & 4) ? 0.5 : -0.5,
                (i & 8) ? 0.5 : -0.5
            ]);
        }

        const edges = [];
        const adj = [];
        for (let i = 0; i < 16; i++)
            adj.push([]);
        for (let i = 0; i < 16; i++) {
            for (let b = 0; b < 4; b++) {
                const j = i ^ (1 << b);
                adj[i].push(j);
                if (i < j) {
                    edges.push({
                        a: i,
                        b: j,
                        axis: b,
                        hyper: b === 3
                    });
                }
            }
        }

        // 24 square faces of the 4D hypercube (one for each pair of axes and
        // each of the 4 assignments of the remaining two coordinates).
        const faces = [];
        for (let b1 = 0; b1 < 4; b1++) {
            for (let b2 = b1 + 1; b2 < 4; b2++) {
                const rest = [];
                for (let b = 0; b < 4; b++) {
                    if (b !== b1 && b !== b2)
                        rest.push(b);
                }
                for (let mask = 0; mask < 4; mask++) {
                    let base = 0;
                    if (mask & 1)
                        base |= (1 << rest[0]);
                    if (mask & 2)
                        base |= (1 << rest[1]);
                    const v0 = base;
                    const v1 = base | (1 << b1);
                    const v2 = base | (1 << b1) | (1 << b2);
                    const v3 = base | (1 << b2);
                    faces.push([v0, v1, v2, v3]);
                }
            }
        }

        // Autonomous light pulses hopping across the 4D hypercube edges.
        const pulses = [];
        for (let i = 0; i < 8; i++) {
            const from = (i * 2) % 16;
            const neighbors = adj[from];
            const to = neighbors[i % neighbors.length];
            pulses.push({
                from: from,
                to: to,
                t: Math.random(),
                speed: 0.42 + 0.36 * Math.random(),
                warmth: i % 2 === 0 ? 1 : 0.35
            });
        }

        // Six precessing 3D gyroscopic orbital shells around the tesseract.
        const shellCount = 6;
        const startTurn = Math.random() * Math.PI;
        const slots = [0, 1, 2, 3, 4, 5];
        for (let i = shellCount - 1; i > 0; i--) {
            const pick = Math.floor(Math.random() * (i + 1));
            const tmp = slots[i];
            slots[i] = slots[pick];
            slots[pick] = tmp;
        }
        const most = Math.cos(40 * Math.PI / 180);
        const shells = [];
        for (let i = 0; i < shellCount; i++) {
            const slot = slots[i];
            const tilt = (slot % 2 === 0 ? 58 + 12 * Math.random() : 32 + 14 * Math.random()) * Math.PI / 180;
            const turn = startTurn + (slot + 0.28 * (Math.random() - 0.5)) * Math.PI / shellCount + (Math.random() < 0.5 ? Math.PI : 0);
            const p = makePlane(tilt, turn);
            const normal = cross3([p.ux, p.uy, 0], [p.vx, p.vy, p.vz]);
            let axis = null;
            while (axis === null) {
                const z = 2 * Math.random() - 1;
                const around = 2 * Math.PI * Math.random();
                const flat = Math.sqrt(1 - z * z);
                const pick = [flat * Math.cos(around), flat * Math.sin(around), z];
                if (Math.abs(dot3(pick, normal)) <= most)
                    axis = pick;
            }
            shells.push({
                start: p,
                axis: axis,
                period: 7.5 + 1.25 * i + 0.4 * (Math.random() - 0.5),
                spin: Math.random() * Math.PI * 2,
                angle: 0.5 + i * 2.39996,
                dir: i % 2 === 0 ? 1 : -1,
                shine: 0,
                spark: 0,
                radiusFactor: 0.255 + 0.038 * i
            });
        }

        // 3D perspective starfield / cosmic dust.
        const stars = [];
        for (let i = 0; i < 72; i++) {
            stars.push({
                x: (Math.random() * 2 - 1) * 1.35,
                y: (Math.random() * 2 - 1) * 1.15,
                z: 0.14 + Math.random() * 0.86,
                size: 0.7 + Math.random() * 1.6,
                phase: Math.random() * Math.PI * 2,
                warm: Math.random() < 0.45
            });
        }

        const vertexSpark = [];
        for (let i = 0; i < 16; i++)
            vertexSpark.push(0);

        field.sim = {
            vertices: vertices,
            edges: edges,
            faces: faces,
            adj: adj,
            pulses: pulses,
            shells: shells,
            stars: stars,
            vertexSpark: vertexSpark,
            ripples: [],
            time: 0,
            aXW: 0.45,
            aYZ: 0.62,
            aZW: 0.28,
            aXY: 0.18,
            swell: 0,
            glow: 0,
            energyEase: 0,
            lastKickRipple: -10,
            lastIdleRipple: 0
        };
    }

    function bandValue(values, index, peak) {
        if (!values || values.length === 0)
            return 0;
        const span = Math.max(1, Math.floor(values.length / 6));
        const start = index * span;
        let total = 0;
        let top = 0;
        for (let i = start; i < Math.min(values.length, start + span); i++) {
            const v = Number(values[i]) || 0;
            total += v;
            if (v > top)
                top = v;
        }
        return peak ? top : total / span;
    }

    function rotate4D(v, aXW, aYZ, aZW, aXY) {
        let x = v[0];
        let y = v[1];
        let z = v[2];
        let w = v[3];

        // XW plane (4D eversion)
        let c = Math.cos(aXW);
        let s = Math.sin(aXW);
        let nx = x * c - w * s;
        let nw = x * s + w * c;
        x = nx;
        w = nw;

        // YZ plane (3D tumble)
        c = Math.cos(aYZ);
        s = Math.sin(aYZ);
        let ny = y * c - z * s;
        let nz = y * s + z * c;
        y = ny;
        z = nz;

        // ZW plane (secondary 4D twist)
        c = Math.cos(aZW);
        s = Math.sin(aZW);
        nz = z * c - w * s;
        nw = z * s + w * c;
        z = nz;
        w = nw;

        // XY plane (slow precession)
        c = Math.cos(aXY);
        s = Math.sin(aXY);
        nx = x * c - y * s;
        ny = x * s + y * c;
        x = nx;
        y = ny;

        return [x, y, z, w];
    }

    function project4D(r4, cx, cy, cubeScale, wDist, zDist) {
        const s4 = wDist / (wDist - r4[3]);
        const x3 = r4[0] * s4;
        const y3 = r4[1] * s4;
        const z3 = r4[2] * s4;
        const s3 = zDist / (zDist - z3);
        const depth = z3 + 0.55 * r4[3];
        const near = Math.max(0, Math.min(1, (depth + 1.55) / 3.1));
        return {
            x: cx + x3 * s3 * cubeScale,
            y: cy + y3 * s3 * cubeScale,
            z3: z3,
            w: r4[3],
            depth: depth,
            near: near,
            scale: s4 * s3
        };
    }

    function mixColor(near, alpha) {
        // Warm white (255, 244, 230) near the viewer/core; cool white (222, 236, 255) far.
        const t = Math.max(0, Math.min(1, near));
        const r = Math.round(222 + (255 - 222) * t);
        const g = Math.round(236 + (244 - 236) * t);
        const b = Math.round(255 + (230 - 255) * t);
        return "rgba(" + r + "," + g + "," + b + "," + Math.max(0, Math.min(1, alpha)).toFixed(3) + ")";
    }

    function step(seconds) {
        if (!field.sim)
            initSim();

        const st = field.sim;
        const dt = Math.min(0.06, Math.max(0.001, seconds));
        st.time += dt;

        const kick = field.playing ? Math.max(0, Math.min(1, field.kick)) : 0;
        const quiet = field.playing ? 1 : 0.14;
        const ease = 1 - Math.exp(-dt * 8.5);
        st.swell += (field.bass * quiet - st.swell) * ease;
        st.glow += ((0.6 * field.bass + 0.4 * field.energy) * quiet - st.glow) * ease;
        st.energyEase += (field.energy * quiet - st.energyEase) * ease;

        // Multi-plane 4D rotation at mutually incommensurate rates.
        st.aXW = (st.aXW + dt * (0.36 + 0.52 * st.energyEase + 2.1 * kick)) % (Math.PI * 2);
        st.aYZ = (st.aYZ + dt * (0.21 + 0.34 * st.energyEase + 1.1 * kick)) % (Math.PI * 2);
        st.aZW = (st.aZW + dt * (0.15 + 0.26 * st.energyEase + 0.85 * kick)) % (Math.PI * 2);
        st.aXY = (st.aXY + dt * (0.09 + 0.16 * st.energyEase)) % (Math.PI * 2);

        // Decay vertex arrival sparks.
        const sparkDecay = Math.exp(-dt * 4.5);
        for (let i = 0; i < 16; i++)
            st.vertexSpark[i] *= sparkDecay;

        // Advance autonomous edge-hopping energy pulses.
        const pulseBoost = 1 + 1.4 * st.energyEase + 4.2 * kick;
        for (let i = 0; i < st.pulses.length; i++) {
            const p = st.pulses[i];
            p.t += dt * p.speed * pulseBoost;
            if (p.t >= 1) {
                p.t -= 1;
                const arrived = p.to;
                st.vertexSpark[arrived] = Math.min(1, st.vertexSpark[arrived] + 0.85);
                const choices = st.adj[arrived];
                let next = choices[Math.floor(Math.random() * choices.length)];
                if (next === p.from)
                    next = choices[(choices.indexOf(next) + 1) % choices.length];
                p.from = arrived;
                p.to = next;
            }
        }

        // Advance 3D precessing orbital shells and electrons.
        for (let i = 0; i < st.shells.length; i++) {
            const sh = st.shells[i];
            const blow = kick * Math.pow(0.66, i);
            sh.shine += (bandValue(field.levels, i, false) * quiet - sh.shine) * ease;
            sh.spark += (bandValue(field.peaks, i, true) * quiet - sh.spark) * ease;
            sh.spin = (sh.spin + 2 * Math.PI * dt / sh.period) % (Math.PI * 2);
            const angular = sh.dir * dt * ((0.22 + 1.65 * sh.shine) * (1 - 0.05 * i) + 14 * blow);
            sh.angle = (sh.angle + angular + Math.PI * 2) % (Math.PI * 2);
        }

        // Advance 3D starfield toward the viewer.
        const starSpeed = 0.042 + 0.12 * st.energyEase + 0.58 * kick;
        for (let i = 0; i < st.stars.length; i++) {
            const star = st.stars[i];
            star.z -= dt * starSpeed;
            if (star.z < 0.08) {
                star.x = (Math.random() * 2 - 1) * 1.35;
                star.y = (Math.random() * 2 - 1) * 1.15;
                star.z = 0.96 + Math.random() * 0.08;
                star.size = 0.7 + Math.random() * 1.6;
            }
        }

        // Spawn harmonic ripple rings on music kicks or slow autonomous breaths.
        if (kick > 0.28 && st.time - st.lastKickRipple > 0.28) {
            st.lastKickRipple = st.time;
            st.ripples.push({
                progress: 0,
                strength: 0.45 + 0.55 * kick,
                speed: 0.72 + 0.35 * kick
            });
        } else if (!field.playing && st.time - st.lastIdleRipple > 5.4) {
            st.lastIdleRipple = st.time;
            st.ripples.push({
                progress: 0,
                strength: 0.34,
                speed: 0.24
            });
        }

        for (let i = st.ripples.length - 1; i >= 0; i--) {
            st.ripples[i].progress += dt * st.ripples[i].speed;
            if (st.ripples[i].progress >= 1)
                st.ripples.splice(i, 1);
        }
        if (st.ripples.length > 7)
            st.ripples.splice(0, st.ripples.length - 7);

        field.requestPaint();
    }

    function drawShellHalf(ctx, cx, cy, unit, radius, plane, isFront, shine, spark, blow, index) {
        const segments = 40;
        const pts = [];
        for (let s = 0; s <= segments; s++) {
            const t = Math.PI * s / segments;
            const sign = isFront ? 1 : -1;
            const px = radius * (plane.ux * Math.cos(t) + plane.vx * Math.sin(t) * sign);
            const py = radius * (plane.uy * Math.cos(t) + plane.vy * Math.sin(t) * sign);
            pts.push([cx + px, cy + py]);
        }

        const depthDim = isFront ? 1 : Math.max(0.38, 1 - 0.36 * Math.abs(plane.vz));
        const baseOpacity = Math.min(1, (0.27 + 0.65 * shine) * (1 - 0.055 * index) * depthDim + 0.55 * blow);
        const warmth = 1 - index / 5;

        // Soft outer glow stroke.
        ctx.beginPath();
        ctx.moveTo(pts[0][0], pts[0][1]);
        for (let i = 1; i < pts.length; i++)
            ctx.lineTo(pts[i][0], pts[i][1]);
        ctx.strokeStyle = mixColor(warmth, baseOpacity * 0.10);
        ctx.lineWidth = Math.max(3, 8 * unit);
        ctx.stroke();

        // Crisp inner hairline.
        ctx.beginPath();
        ctx.moveTo(pts[0][0], pts[0][1]);
        for (let i = 1; i < pts.length; i++)
            ctx.lineTo(pts[i][0], pts[i][1]);
        ctx.strokeStyle = mixColor(warmth, baseOpacity * 0.72);
        ctx.lineWidth = Math.max(0.8, (1.0 + 0.55 * spark + 1.8 * blow) * unit);
        ctx.stroke();
    }

    function drawShellElectron(ctx, cx, cy, unit, radius, plane, sh, blow, drawFront) {
        const trailCount = 5;
        const stepAngle = 0.055 + 0.09 * sh.shine + 0.24 * blow;
        for (let behind = trailCount - 1; behind >= 0; behind--) {
            const ang = sh.angle - sh.dir * behind * stepAngle;
            const c = Math.cos(ang);
            const s = Math.sin(ang);
            const near = plane.a[2] * c + plane.b[2] * s;
            if (drawFront ? near < 0 : near >= 0)
                continue;

            const ex = cx + radius * (plane.a[0] * c + plane.b[0] * s);
            const ey = cy + radius * (plane.a[1] * c + plane.b[1] * s);
            const dotR = Math.max(1.0, unit * (2.6 + 2.4 * sh.shine + 3.6 * blow) * (1 - 0.16 * behind) * (0.85 + 0.15 * near));
            const alpha = Math.min(1, (0.62 + 0.45 * sh.shine + 0.45 * blow) * (behind === 0 ? 1 : 0.46 / behind));

            if (behind === 0) {
                const haloR = dotR * 3.4;
                const halo = ctx.createRadialGradient(ex, ey, 0, ex, ey, haloR);
                halo.addColorStop(0, mixColor(1, alpha * 0.45));
                halo.addColorStop(0.5, mixColor(0.8, alpha * 0.14));
                halo.addColorStop(1, "rgba(255,255,255,0)");
                ctx.fillStyle = halo;
                ctx.beginPath();
                ctx.arc(ex, ey, haloR, 0, Math.PI * 2);
                ctx.fill();
            }

            ctx.fillStyle = mixColor(behind === 0 ? 1 : 0.15, alpha);
            ctx.beginPath();
            ctx.arc(ex, ey, dotR, 0, Math.PI * 2);
            ctx.fill();
        }
    }

    FrameAnimation {
        running: field.visible && field.width > 0 && field.height > 0
        onTriggered: field.step(frameTime)
    }

    onPaint: {
        if (!field.sim)
            initSim();

        const ctx = getContext("2d");
        const w = width;
        const h = height;
        if (w <= 0 || h <= 0)
            return;

        const st = field.sim;
        const kick = field.playing ? Math.max(0, Math.min(1, field.kick)) : 0;
        const breath = 0.5 - 0.5 * Math.cos(st.time * Math.PI * 2 / 5.4);

        // Subtle slow Lissajous drift prevents static burn-in over long idle spans.
        const cx = w * 0.5 + Math.sin(st.time * 0.055) * 18;
        const cy = h * 0.485 + Math.sin(st.time * 0.089) * 10;
        const side = Math.min(w, h);
        const unit = side / 600;

        ctx.clearRect(0, 0, w, h);
        ctx.lineCap = "round";
        ctx.lineJoin = "round";

        // 1. Warm radial core bloom behind everything.
        const bloomR = side * (0.28 + 0.04 * breath + 0.06 * st.swell + 0.22 * kick);
        const bloomAlpha = Math.min(1, 0.24 + 0.09 * breath + 0.34 * st.glow + 0.52 * kick);
        const bloom = ctx.createRadialGradient(cx, cy, 0, cx, cy, bloomR);
        bloom.addColorStop(0, "rgba(255,244,230," + (0.22 * bloomAlpha).toFixed(3) + ")");
        bloom.addColorStop(0.32, "rgba(255,244,230," + (0.09 * bloomAlpha).toFixed(3) + ")");
        bloom.addColorStop(0.68, "rgba(222,236,255," + (0.025 * bloomAlpha).toFixed(3) + ")");
        bloom.addColorStop(1, "rgba(222,236,255,0)");
        ctx.fillStyle = bloom;
        ctx.beginPath();
        ctx.arc(cx, cy, bloomR, 0, Math.PI * 2);
        ctx.fill();

        // 2. 3D perspective starfield / cosmic dust.
        const halfW = w * 0.55;
        const halfH = h * 0.55;
        for (let i = 0; i < st.stars.length; i++) {
            const star = st.stars[i];
            const invZ = 1 / Math.max(0.08, star.z);
            const sx = cx + star.x * halfW * 0.34 * invZ;
            const sy = cy + star.y * halfH * 0.34 * invZ;
            if (sx < -12 || sx > w + 12 || sy < -12 || sy > h + 12)
                continue;

            const fadeFar = Math.min(1, (1 - star.z) / 0.22);
            const fadeNear = Math.min(1, (star.z - 0.08) / 0.14);
            const twinkle = 0.72 + 0.28 * Math.sin(st.time * 1.6 + star.phase);
            const alpha = Math.max(0, Math.min(0.62, 0.42 * fadeFar * fadeNear * twinkle + 0.25 * kick));
            const r = Math.max(0.6, star.size * (0.45 + 0.7 * (1 - star.z)) * unit);

            if (kick > 0.12) {
                const prevInvZ = 1 / (star.z + 0.06 * kick);
                const px = cx + star.x * halfW * 0.34 * prevInvZ;
                const py = cy + star.y * halfH * 0.34 * prevInvZ;
                ctx.strokeStyle = mixColor(star.warm ? 0.85 : 0.15, alpha * 0.65);
                ctx.lineWidth = Math.max(0.7, r * 0.9);
                ctx.beginPath();
                ctx.moveTo(px, py);
                ctx.lineTo(sx, sy);
                ctx.stroke();
            }

            ctx.fillStyle = mixColor(star.warm ? 0.85 : 0.15, alpha);
            ctx.beginPath();
            ctx.arc(sx, sy, r, 0, Math.PI * 2);
            ctx.fill();
        }

        // 3. Expanding harmonic ripple rings.
        for (let i = 0; i < st.ripples.length; i++) {
            const rp = st.ripples[i];
            const eased = 1 - Math.pow(1 - rp.progress, 2.2);
            const rr = side * (0.045 + 0.50 * eased);
            const fade = Math.pow(1 - rp.progress, 1.8) * rp.strength;
            ctx.strokeStyle = mixColor(1 - rp.progress, fade * 0.42);
            ctx.lineWidth = Math.max(0.8, (2.2 - 1.3 * rp.progress) * unit);
            ctx.beginPath();
            ctx.arc(cx, cy, rr, 0, Math.PI * 2);
            ctx.stroke();
        }

        // Compute current 3D orbital planes once for both back and front passes.
        const shellPoses = [];
        for (let i = 0; i < st.shells.length; i++) {
            const sh = st.shells[i];
            const blow = kick * Math.pow(0.66, i);
            const p = sh.start;
            const a = turn3([p.ux, p.uy, 0], sh.axis, sh.spin);
            const b = turn3([p.vx, p.vy, p.vz], sh.axis, sh.spin);
            const sq = cross3(a, b);
            const lean = Math.hypot(sq[0], sq[1]);
            const ux = lean > 1e-09 ? -sq[1] / lean : 1;
            const uy = lean > 1e-09 ? sq[0] / lean : 0;
            const plane = {
                ux: ux,
                uy: uy,
                vx: -sq[2] * uy,
                vy: sq[2] * ux,
                vz: sq[0] * uy - sq[1] * ux,
                a: a,
                b: b
            };
            const radius = side * sh.radiusFactor * (1 + 0.045 * sh.shine + 0.24 * blow);
            shellPoses.push({
                sh: sh,
                plane: plane,
                radius: radius,
                blow: blow
            });
        }

        // 4. Back halves of the 6 precessing 3D orbital shells & back electrons.
        for (let i = 0; i < shellPoses.length; i++) {
            const sp = shellPoses[i];
            drawShellHalf(ctx, cx, cy, unit, sp.radius, sp.plane, false, sp.sh.shine, sp.sh.spark, sp.blow, i);
            drawShellElectron(ctx, cx, cy, unit, sp.radius, sp.plane, sp.sh, sp.blow, false);
        }

        // 5. Transform & project the 4D hypercube (16 vertices).
        const wDist = 2.45 - 0.14 * breath - 0.22 * kick;
        const zDist = 3.6;
        const cubeScale = side * 0.215 * (1 + 0.035 * breath + 0.05 * st.swell + 0.16 * kick);

        const rot4 = [];
        const proj = [];
        for (let i = 0; i < 16; i++) {
            const r4 = rotate4D(st.vertices[i], st.aXW, st.aYZ, st.aZW, st.aXY);
            rot4.push(r4);
            proj.push(project4D(r4, cx, cy, cubeScale, wDist, zDist));
        }

        // 5a. Subtle smoked-glass crystalline facets (depth-sorted, ultra-low alpha).
        const faceList = [];
        for (let i = 0; i < st.faces.length; i++) {
            const f = st.faces[i];
            const d = (proj[f[0]].depth + proj[f[1]].depth + proj[f[2]].depth + proj[f[3]].depth) * 0.25;
            const near = (proj[f[0]].near + proj[f[1]].near + proj[f[2]].near + proj[f[3]].near) * 0.25;
            faceList.push({ f: f, d: d, near: near });
        }
        faceList.sort(function(a, b) { return a.d - b.d; });

        for (let i = 0; i < faceList.length; i++) {
            const item = faceList[i];
            const f = item.f;
            const p0 = proj[f[0]];
            const p1 = proj[f[1]];
            const p2 = proj[f[2]];
            const p3 = proj[f[3]];
            const alpha = (0.008 + 0.024 * item.near) * (1 + 0.65 * kick + 0.35 * st.glow);
            ctx.fillStyle = mixColor(item.near, alpha);
            ctx.beginPath();
            ctx.moveTo(p0.x, p0.y);
            ctx.lineTo(p1.x, p1.y);
            ctx.lineTo(p2.x, p2.y);
            ctx.lineTo(p3.x, p3.y);
            ctx.closePath();
            ctx.fill();
        }

        // 5b. Inner dark-glass singularity nucleus at the center of the tesseract.
        const coreR = side * 0.036 * (1 + 0.05 * breath + 0.72 * kick);
        const coreBody = ctx.createRadialGradient(cx, cy, 0, cx, cy, coreR * 1.65);
        coreBody.addColorStop(0, "rgba(255,244,230," + (0.14 + 0.28 * st.glow + 0.55 * kick).toFixed(3) + ")");
        coreBody.addColorStop(0.55, "rgba(6,7,10,0.88)");
        coreBody.addColorStop(0.68, "rgba(222,236,255," + (0.28 + 0.35 * kick).toFixed(3) + ")");
        coreBody.addColorStop(1, "rgba(222,236,255,0)");
        ctx.fillStyle = coreBody;
        ctx.beginPath();
        ctx.arc(cx, cy, coreR * 1.65, 0, Math.PI * 2);
        ctx.fill();

        ctx.strokeStyle = mixColor(0.25, 0.42 + 0.45 * kick);
        ctx.lineWidth = Math.max(1.0, 1.3 * unit);
        ctx.beginPath();
        ctx.arc(cx, cy, coreR, 0, Math.PI * 2);
        ctx.stroke();

        // 5c. Depth-sorted 32 hypercube edges (dual-pass halo + crisp core).
        const edgeList = [];
        for (let i = 0; i < st.edges.length; i++) {
            const e = st.edges[i];
            const pa = proj[e.a];
            const pb = proj[e.b];
            edgeList.push({
                e: e,
                pa: pa,
                pb: pb,
                depth: (pa.depth + pb.depth) * 0.5,
                near: (pa.near + pb.near) * 0.5
            });
        }
        edgeList.sort(function(a, b) { return a.depth - b.depth; });

        for (let i = 0; i < edgeList.length; i++) {
            const item = edgeList[i];
            const near = item.near;
            const boost = (item.e.hyper ? 1.08 : 1.0) * (1 + 0.35 * st.glow + 0.6 * kick);
            const haloAlpha = Math.min(0.24, (0.04 + 0.11 * near) * boost);
            const lineAlpha = Math.min(1, (0.18 + 0.76 * near) * boost);
            const lineW = Math.max(0.8, (0.85 + 1.55 * near + 0.85 * kick) * unit);

            // Soft luminous halo.
            ctx.strokeStyle = mixColor(near, haloAlpha);
            ctx.lineWidth = lineW * 4.0;
            ctx.beginPath();
            ctx.moveTo(item.pa.x, item.pa.y);
            ctx.lineTo(item.pb.x, item.pb.y);
            ctx.stroke();

            // Razor-sharp core edge.
            ctx.strokeStyle = mixColor(near, lineAlpha);
            ctx.lineWidth = lineW;
            ctx.beginPath();
            ctx.moveTo(item.pa.x, item.pa.y);
            ctx.lineTo(item.pb.x, item.pb.y);
            ctx.stroke();
        }

        // 5d. Edge-hopping energy pulses with 4D perspective-accurate comet trails.
        const trailSteps = 6;
        for (let i = 0; i < st.pulses.length; i++) {
            const pulse = st.pulses[i];
            const va = rot4[pulse.from];
            const vb = rot4[pulse.to];
            for (let s = trailSteps - 1; s >= 0; s--) {
                const u = Math.max(0, pulse.t - s * 0.048);
                const interp = [
                    va[0] + (vb[0] - va[0]) * u,
                    va[1] + (vb[1] - va[1]) * u,
                    va[2] + (vb[2] - va[2]) * u,
                    va[3] + (vb[3] - va[3]) * u
                ];
                const pp = project4D(interp, cx, cy, cubeScale, wDist, zDist);
                const frac = 1 - s / trailSteps;
                const r = Math.max(0.9, (1.1 + 2.1 * frac * (0.6 + 0.4 * pp.near) + 1.4 * kick * frac) * unit);
                const alpha = Math.min(1, (0.28 + 0.72 * frac * frac) * (0.45 + 0.55 * pp.near));

                if (s === 0) {
                    const pr = r * 3.8;
                    const pg = ctx.createRadialGradient(pp.x, pp.y, 0, pp.x, pp.y, pr);
                    pg.addColorStop(0, mixColor(pulse.warmth, alpha * 0.55));
                    pg.addColorStop(0.5, mixColor(pulse.warmth, alpha * 0.16));
                    pg.addColorStop(1, "rgba(255,255,255,0)");
                    ctx.fillStyle = pg;
                    ctx.beginPath();
                    ctx.arc(pp.x, pp.y, pr, 0, Math.PI * 2);
                    ctx.fill();
                }

                ctx.fillStyle = mixColor(pulse.warmth, alpha);
                ctx.beginPath();
                ctx.arc(pp.x, pp.y, r, 0, Math.PI * 2);
                ctx.fill();
            }
        }

        // 5e. Depth-sorted 16 luminous glass vertices.
        const vertOrder = [];
        for (let i = 0; i < 16; i++)
            vertOrder.push(i);
        vertOrder.sort(function(a, b) { return proj[a].depth - proj[b].depth; });

        for (let k = 0; k < 16; k++) {
            const idx = vertOrder[k];
            const p = proj[idx];
            const spark = st.vertexSpark[idx];
            const vr = Math.max(1.5, (1.9 + 2.4 * p.near + 2.2 * spark + 2.0 * kick) * unit);
            const haloR = vr * (3.2 + 1.4 * spark + 1.2 * kick);
            const alpha = Math.min(1, 0.35 + 0.65 * p.near + 0.4 * spark + 0.35 * kick);

            const vg = ctx.createRadialGradient(p.x, p.y, 0, p.x, p.y, haloR);
            vg.addColorStop(0, mixColor(p.near, alpha * 0.55));
            vg.addColorStop(0.42, mixColor(p.near, alpha * 0.18));
            vg.addColorStop(1, "rgba(255,255,255,0)");
            ctx.fillStyle = vg;
            ctx.beginPath();
            ctx.arc(p.x, p.y, haloR, 0, Math.PI * 2);
            ctx.fill();

            ctx.fillStyle = mixColor(Math.min(1, p.near + 0.25), alpha);
            ctx.beginPath();
            ctx.arc(p.x, p.y, vr, 0, Math.PI * 2);
            ctx.fill();
        }

        // 6. Front halves of the 6 precessing 3D orbital shells & front electrons.
        for (let i = 0; i < shellPoses.length; i++) {
            const sp = shellPoses[i];
            drawShellHalf(ctx, cx, cy, unit, sp.radius, sp.plane, true, sp.sh.shine, sp.sh.spark, sp.blow, i);
            drawShellElectron(ctx, cx, cy, unit, sp.radius, sp.plane, sp.sh, sp.blow, true);
        }
    }
}
