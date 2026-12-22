pragma ComponentBehavior: Bound
import QtQuick

// TesseractField renders the unified 4D Tesseract orrery purely on the QtQuick
// GPU scene graph using cached SVG sprite textures and batched quads (zero
// per-frame Canvas rasterization, zero CurveRenderer shaders, zero z-order
// thrash, zero per-frame QColor rebuilds). Its central dark-glass nucleus sits
// at (width / 2, height / 2) with resting radius 0.056 * side, matching
// MusicaNucleus across the background, Super+T launcher, Musica center, and
// screensaver. Live Musica frames drive both the 6 precessing 3D orbital
// shells and the 4D hypercube polygon itself (32-edge 1-to-1 spectrum mapping,
// 16-vertex radial elastic displacement, 4D wDist perspective bass punch,
// frequency-coupled 4D rotation surges, and kick vertex spark cascades).
Item {
    id: field

    property var levels: []
    property var peaks: []
    property real bass: 0
    property real energy: 0
    property real kick: 0
    property bool playing: false
    property real refSide: 0
    property real nucleusRatio: 0.056
    property bool driftEnabled: false

    readonly property color warm: Qt.rgba(1, 0.955, 0.9, 1)
    readonly property color cool: Qt.rgba(0.87, 0.925, 1, 1)
    readonly property color edgeTint: Qt.rgba(0.95, 0.96, 1, 1)
    readonly property int starCount: 72
    readonly property int rippleCount: 6
    readonly property int shellCount: 6
    readonly property int electronTrail: 5
    readonly property int edgeCount: 32
    readonly property int vertexCount: 16
    readonly property int pulseCount: 8
    readonly property int pulseTrail: 5

    readonly property string glowSprite: "data:image/svg+xml;base64,PHN2ZyB4bWxucz0naHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmcnIHZpZXdCb3g9JzAgMCA2NCA2NCc+PGRlZnM+PHJhZGlhbEdyYWRpZW50IGlkPSdnJz48c3RvcCBvZmZzZXQ9JzAlJyBzdG9wLWNvbG9yPScjZmZmNGU2JyBzdG9wLW9wYWNpdHk9JzAuNjgnLz48c3RvcCBvZmZzZXQ9JzQwJScgc3RvcC1jb2xvcj0nI2ZmZjRlNicgc3RvcC1vcGFjaXR5PScwLjIwJy8+PHN0b3Agb2Zmc2V0PSc3NCUnIHN0b3AtY29sb3I9JyNkZWVjZmYnIHN0b3Atb3BhY2l0eT0nMC4wNCcvPjxzdG9wIG9mZnNldD0nMTAwJScgc3RvcC1jb2xvcj0nI2RlZWNmZicgc3RvcC1vcGFjaXR5PScwJy8+PC9yYWRpYWxHcmFkaWVudD48L2RlZnM+PGNpcmNsZSBjeD0nMzInIGN5PSczMicgcj0nMzInIGZpbGw9J3VybCgjZyknLz48L3N2Zz4="
    readonly property string bloomSprite: "data:image/svg+xml;base64,PHN2ZyB4bWxucz0naHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmcnIHZpZXdCb3g9JzAgMCAyMDAgMjAwJz48ZGVmcz48cmFkaWFsR3JhZGllbnQgaWQ9J2InPjxzdG9wIG9mZnNldD0nMCUnIHN0b3AtY29sb3I9JyNmZmY0ZTYnIHN0b3Atb3BhY2l0eT0nMC4yOCcvPjxzdG9wIG9mZnNldD0nMzQlJyBzdG9wLWNvbG9yPScjZmZmNGU2JyBzdG9wLW9wYWNpdHk9JzAuMTAnLz48c3RvcCBvZmZzZXQ9JzY4JScgc3RvcC1jb2xvcj0nI2RlZWNmZicgc3RvcC1vcGFjaXR5PScwLjAyOCcvPjxzdG9wIG9mZnNldD0nMTAwJScgc3RvcC1jb2xvcj0nI2RlZWNmZicgc3RvcC1vcGFjaXR5PScwJy8+PC9yYWRpYWxHcmFkaWVudD48L2RlZnM+PGNpcmNsZSBjeD0nMTAwJyBjeT0nMTAwJyByPScxMDAnIGZpbGw9J3VybCgjYiknLz48L3N2Zz4="
    readonly property string frontArcSprite: "data:image/svg+xml;base64,PHN2ZyB4bWxucz0naHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmcnIHZpZXdCb3g9JzAgMCAyNDAgMjQwJz48cGF0aCBkPSdNIDIyMCAxMjAgQSAxMDAgMTAwIDAgMCAxIDIwIDEyMCcgZmlsbD0nbm9uZScgc3Ryb2tlPScjZjRmN2ZmJyBzdHJva2Utb3BhY2l0eT0nMC4xNCcgc3Ryb2tlLXdpZHRoPSc1Jy8+PHBhdGggZD0nTSAyMjAgMTIwIEEgMTAwIDEwMCAwIDAgMSAyMCAxMjAnIGZpbGw9J25vbmUnIHN0cm9rZT0nI2Y0ZjdmZicgc3Ryb2tlLW9wYWNpdHk9JzAuNzgnIHN0cm9rZS13aWR0aD0nMS4xNScvPjwvc3ZnPg=="
    readonly property string backArcSprite: "data:image/svg+xml;base64,PHN2ZyB4bWxucz0naHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmcnIHZpZXdCb3g9JzAgMCAyNDAgMjQwJz48cGF0aCBkPSdNIDIwIDEyMCBBIDEwMCAxMDAgMCAwIDEgMjIwIDEyMCcgZmlsbD0nbm9uZScgc3Ryb2tlPScjZGVlY2ZmJyBzdHJva2Utb3BhY2l0eT0nMC4xNCcgc3Ryb2tlLXdpZHRoPSc1Jy8+PHBhdGggZD0nTSAyMCAxMjAgQSAxMDAgMTAwIDAgMCAxIDIyMCAxMjAnIGZpbGw9J25vbmUnIHN0cm9rZT0nI2RlZWNmZicgc3Ryb2tlLW9wYWNpdHk9JzAuNzgnIHN0cm9rZS13aWR0aD0nMS4xNScvPjwvc3ZnPg=="
    readonly property string nucleusGlowSprite: "data:image/svg+xml;base64,PHN2ZyB4bWxucz0naHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmcnIHZpZXdCb3g9JzAgMCAyMDAgMjAwJz48ZGVmcz48cmFkaWFsR3JhZGllbnQgaWQ9J24nIGN4PSc1MCUnIGN5PSc1NCUnIHI9JzUwJSc+PHN0b3Agb2Zmc2V0PScwJScgc3RvcC1jb2xvcj0nI2ZmZjRlNicgc3RvcC1vcGFjaXR5PScwLjY0Jy8+PHN0b3Agb2Zmc2V0PSc0NSUnIHN0b3AtY29sb3I9JyNmZmY0ZTYnIHN0b3Atb3BhY2l0eT0nMC4yNCcvPjxzdG9wIG9mZnNldD0nODUlJyBzdG9wLWNvbG9yPScjZmZmNGU2JyBzdG9wLW9wYWNpdHk9JzAuMDUnLz48c3RvcCBvZmZzZXQ9JzEwMCUnIHN0b3AtY29sb3I9JyNmZmY0ZTYnIHN0b3Atb3BhY2l0eT0nMCcvPjwvcmFkaWFsR3JhZGllbnQ+PC9kZWZzPjxjaXJjbGUgY3g9JzEwMCcgY3k9JzEwMCcgcj0nOTgnIGZpbGw9J3VybCgjbiknLz48L3N2Zz4="

    property var sim: null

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
                        hyper: b === 3
                    });
                }
            }
        }

        const pulses = [];
        for (let i = 0; i < field.pulseCount; i++) {
            const from = (i * 2) % 16;
            const neighbors = adj[from];
            pulses.push({
                from: from,
                to: neighbors[i % neighbors.length],
                t: Math.random(),
                speed: 0.42 + 0.36 * Math.random()
            });
        }

        const startTurn = Math.random() * Math.PI;
        const slots = [0, 1, 2, 3, 4, 5];
        for (let i = field.shellCount - 1; i > 0; i--) {
            const pick = Math.floor(Math.random() * (i + 1));
            const tmp = slots[i];
            slots[i] = slots[pick];
            slots[pick] = tmp;
        }
        const most = Math.cos(40 * Math.PI / 180);
        const shells = [];
        for (let i = 0; i < field.shellCount; i++) {
            const slot = slots[i];
            const tilt = (slot % 2 === 0 ? 58 + 12 * Math.random() : 32 + 14 * Math.random()) * Math.PI / 180;
            const turn = startTurn + (slot + 0.28 * (Math.random() - 0.5)) * Math.PI / field.shellCount + (Math.random() < 0.5 ? Math.PI : 0);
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
                radiusFactor: 0.255 + 0.035 * i
            });
        }

        const stars = [];
        for (let i = 0; i < field.starCount; i++) {
            stars.push({
                x: (Math.random() * 2 - 1) * 1.35,
                y: (Math.random() * 2 - 1) * 1.15,
                z: 0.14 + Math.random() * 0.86,
                size: 0.8 + Math.random() * 1.6,
                phase: Math.random() * Math.PI * 2
            });
        }

        const ripples = [];
        for (let i = 0; i < field.rippleCount; i++) {
            ripples.push({
                active: false,
                progress: 0,
                strength: 0,
                speed: 0.24
            });
        }

        const vertexSpark = [];
        const rot4 = [];
        const proj = [];
        for (let i = 0; i < 16; i++) {
            vertexSpark.push(0);
            rot4.push([0, 0, 0, 0]);
            proj.push({ x: 0, y: 0, z3: 0, w: 0, depth: 0, near: 0.5 });
        }

        const edgeBand = [];
        const edgePeak = [];
        for (let i = 0; i < 32; i++) {
            edgeBand.push(0);
            edgePeak.push(0);
        }

        field.sim = {
            vertices: vertices,
            edges: edges,
            adj: adj,
            pulses: pulses,
            shells: shells,
            stars: stars,
            ripples: ripples,
            nextRipple: 0,
            vertexSpark: vertexSpark,
            rot4: rot4,
            proj: proj,
            edgeBand: edgeBand,
            edgePeak: edgePeak,
            time: 0,
            aXW: 0.45,
            aYZ: 0.62,
            aZW: 0.28,
            aXY: 0.18,
            swell: 0,
            glow: 0,
            energyEase: 0,
            prevKick: 0,
            lastKickRipple: -10,
            lastIdleRipple: -2.0
        };
    }

    function bandValue(values, index, peak) {
        if (!values || values.length === 0)
            return 0;
        const span = Math.max(1, Math.floor(values.length / field.shellCount));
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

    function bandRange(values, start, count) {
        if (!values || values.length === 0)
            return 0;
        let total = 0;
        const end = Math.min(values.length, start + count);
        const n = Math.max(1, end - start);
        for (let i = start; i < end; i++)
            total += Number(values[i]) || 0;
        return total / n;
    }

    function rotate4D(v, out, aXW, aYZ, aZW, aXY, radialScale) {
        let x = v[0] * radialScale;
        let y = v[1] * radialScale;
        let z = v[2] * radialScale;
        let w = v[3] * radialScale;

        let c = Math.cos(aXW);
        let s = Math.sin(aXW);
        let nx = x * c - w * s;
        let nw = x * s + w * c;
        x = nx;
        w = nw;

        c = Math.cos(aYZ);
        s = Math.sin(aYZ);
        let ny = y * c - z * s;
        let nz = y * s + z * c;
        y = ny;
        z = nz;

        c = Math.cos(aZW);
        s = Math.sin(aZW);
        nz = z * c - w * s;
        nw = z * s + w * c;
        z = nz;
        w = nw;

        c = Math.cos(aXY);
        s = Math.sin(aXY);
        nx = x * c - y * s;
        ny = x * s + y * c;
        x = nx;
        y = ny;

        out[0] = x;
        out[1] = y;
        out[2] = z;
        out[3] = w;
    }

    function project4D(r4, out, cx, cy, cubeScale, wDist, zDist) {
        const s4 = wDist / Math.max(0.45, wDist - r4[3]);
        const x3 = r4[0] * s4;
        const y3 = r4[1] * s4;
        const z3 = r4[2] * s4;
        const s3 = zDist / Math.max(0.65, zDist - z3);
        const depth = z3 + 0.55 * r4[3];
        out.x = cx + x3 * s3 * cubeScale;
        out.y = cy + y3 * s3 * cubeScale;
        out.z3 = z3;
        out.w = r4[3];
        out.depth = depth;
        out.near = Math.max(0, Math.min(1, (depth + 1.55) / 3.1));
    }

    function updateShellHalf(item, cx, cy, radius, angleDeg, minorScale, opacity) {
        if (!item)
            return;
        item.x = cx;
        item.y = cy;
        item.majorAngle = angleDeg;
        item.scaleX = radius / 100;
        item.scaleY = (radius / 100) * minorScale;
        item.opacity = opacity;
    }

    function updateShellElectron(pool, shellIndex, cx, cy, unit, radius, a, b, sh, blow) {
        const stepAngle = 0.055 + 0.09 * sh.shine + 0.24 * blow;
        for (let behind = 0; behind < field.electronTrail; behind++) {
            const dot = pool.itemAt(shellIndex * field.electronTrail + behind);
            if (!dot)
                continue;
            const ang = sh.angle - sh.dir * behind * stepAngle;
            const c = Math.cos(ang);
            const s = Math.sin(ang);
            const near = a[2] * c + b[2] * s;
            const ex = cx + radius * (a[0] * c + b[0] * s);
            const ey = cy + radius * (a[1] * c + b[1] * s);
            const dia = Math.max(2.2, 2 * unit * (2.6 + 2.4 * sh.shine + 3.6 * blow) * (1 - 0.16 * behind) * (0.85 + 0.15 * near));
            const alpha = Math.min(1, (0.62 + 0.45 * sh.shine + 0.45 * blow) * (behind === 0 ? 1 : 0.46 / behind));
            const wantZ = near >= 0 ? 45 : -5;

            dot.x = ex;
            dot.y = ey;
            if (dot.z !== wantZ)
                dot.z = wantZ;
            dot.dotSize = dia;
            dot.opacity = alpha;
        }
    }

    function step(seconds) {
        const w = field.width;
        const h = field.height;
        if (w <= 0 || h <= 0)
            return;
        if (!field.sim)
            initSim();

        const st = field.sim;
        const dt = Math.min(0.05, Math.max(0.001, seconds));
        st.time += dt;

        const kick = field.playing ? Math.max(0, Math.min(1, field.kick)) : 0;
        const quiet = field.playing ? 1 : 0;
        const ease = 1 - Math.exp(-dt * 9.0);
        const bandEase = 1 - Math.exp(-dt * 14.0);
        st.swell += (field.bass * quiet - st.swell) * ease;
        st.glow += ((0.6 * field.bass + 0.4 * field.energy) * quiet - st.glow) * ease;
        st.energyEase += (field.energy * quiet - st.energyEase) * ease;

        // Smooth all 32 frequency bands directly onto the 32 hypercube edges.
        const lv = field.levels;
        const pk = field.peaks;
        const lvLen = lv ? lv.length : 0;
        const pkLen = pk ? pk.length : 0;
        for (let i = 0; i < 32; i++) {
            const targetL = lvLen > 0 ? (Number(lv[i % lvLen]) || 0) * quiet : 0;
            const targetP = pkLen > 0 ? (Number(pk[i % pkLen]) || 0) * quiet : 0;
            st.edgeBand[i] += (targetL - st.edgeBand[i]) * bandEase;
            st.edgePeak[i] += (targetP - st.edgePeak[i]) * bandEase;
        }
        const subBass = bandRange(st.edgeBand, 0, 6);
        const lowMid = bandRange(st.edgeBand, 6, 8);
        const midBand = bandRange(st.edgeBand, 14, 10);
        const highBand = bandRange(st.edgeBand, 24, 8);

        const breath = 0.5 - 0.5 * Math.cos(st.time * Math.PI * 2 / 5.2);
        const driftX = field.driftEnabled ? Math.sin(st.time * 0.055) * 12 : 0;
        const driftY = field.driftEnabled ? Math.sin(st.time * 0.089) * 7 : 0;
        const cx = w * 0.5 + driftX;
        const cy = h * 0.5 + driftY;
        const side = field.refSide > 0 ? field.refSide : Math.min(w, h);
        const unit = side / 600;
        const restNucleusR = side * field.nucleusRatio;

        // 1. Core radial bloom (single cached GPU texture).
        coreBloom.x = cx - 100;
        coreBloom.y = cy - 100;
        coreBloom.scale = restNucleusR * (4.2 + 0.45 * breath + 0.7 * st.swell + 4.0 * kick) / 100;
        coreBloom.opacity = Math.min(1, 0.34 + 0.10 * breath + 0.38 * st.glow + 0.60 * kick);

        // 2. 3D perspective starfield + razor-sharp radial warp streaks on kick.
        const starSpeed = 0.042 + 0.14 * st.energyEase + 0.65 * kick;
        const halfW = w * 0.55;
        const halfH = h * 0.55;
        for (let i = 0; i < st.stars.length; i++) {
            const star = st.stars[i];
            star.z -= dt * starSpeed;
            if (star.z < 0.08) {
                star.x = (Math.random() * 2 - 1) * 1.35;
                star.y = (Math.random() * 2 - 1) * 1.15;
                star.z = 0.96 + Math.random() * 0.08;
                star.size = 0.8 + Math.random() * 1.6;
            }
            const item = starPool.itemAt(i);
            if (!item)
                continue;
            const invZ = 1 / Math.max(0.08, star.z);
            const sx = cx + star.x * halfW * 0.34 * invZ;
            const sy = cy + star.y * halfH * 0.34 * invZ;
            if (sx < -24 || sx > w + 24 || sy < -24 || sy > h + 24) {
                if (item.visible)
                    item.visible = false;
                continue;
            }
            const fadeFar = Math.min(1, (1 - star.z) / 0.22);
            const fadeNear = Math.min(1, (star.z - 0.08) / 0.14);
            const twinkle = 0.72 + 0.28 * Math.sin(st.time * 1.6 + star.phase);
            const alpha = Math.max(0, Math.min(0.66, 0.44 * fadeFar * fadeNear * twinkle + 0.28 * kick));
            const dia = Math.max(1.4, 2 * star.size * (0.45 + 0.7 * (1 - star.z)) * unit);

            if (!item.visible)
                item.visible = true;
            item.opacity = alpha;
            if (kick > 0.12) {
                const prevInvZ = 1 / (star.z + 0.065 * kick);
                const px = cx + star.x * halfW * 0.34 * prevInvZ;
                const py = cy + star.y * halfH * 0.34 * prevInvZ;
                const dx = sx - px;
                const dy = sy - py;
                const streakH = Math.min(1.8, Math.max(1.0, dia * 0.52));
                const len = Math.max(dia, Math.hypot(dx, dy));
                item.height = streakH;
                item.x = px;
                item.y = py - streakH * 0.5;
                item.width = len;
                item.rotation = Math.atan2(dy, dx) * 180 / Math.PI;
            } else {
                item.height = dia;
                item.x = sx - dia * 0.5;
                item.y = sy - dia * 0.5;
                item.width = dia;
                if (item.rotation !== 0)
                    item.rotation = 0;
            }
        }

        // 3. Expanding harmonic ripple rings (pooled GPU Rectangle borders).
        if (kick > 0.26 && st.time - st.lastKickRipple > 0.26) {
            st.lastKickRipple = st.time;
            const rp = st.ripples[st.nextRipple];
            st.nextRipple = (st.nextRipple + 1) % field.rippleCount;
            rp.active = true;
            rp.progress = 0;
            rp.strength = 0.48 + 0.52 * kick;
            rp.speed = 0.74 + 0.35 * kick;
        } else if (!field.playing && st.time - st.lastIdleRipple > 5.4) {
            st.lastIdleRipple = st.time;
            const rp = st.ripples[st.nextRipple];
            st.nextRipple = (st.nextRipple + 1) % field.rippleCount;
            rp.active = true;
            rp.progress = 0;
            rp.strength = 0.34;
            rp.speed = 0.24;
        }

        for (let i = 0; i < field.rippleCount; i++) {
            const rp = st.ripples[i];
            const item = ripplePool.itemAt(i);
            if (!item)
                continue;
            if (!rp.active) {
                if (item.visible)
                    item.visible = false;
                continue;
            }
            rp.progress += dt * rp.speed;
            if (rp.progress >= 1) {
                rp.active = false;
                item.visible = false;
                continue;
            }
            const eased = 1 - Math.pow(1 - rp.progress, 2.2);
            const rr = side * (0.056 + 0.48 * eased);
            const fade = Math.pow(1 - rp.progress, 1.8) * rp.strength;
            if (!item.visible)
                item.visible = true;
            item.x = cx - 100;
            item.y = cy - 100;
            item.scale = rr / 100;
            item.opacity = fade * 0.44;
        }

        // 4. Precessing 3D gyroscopic orbital shells + electrons.
        for (let i = 0; i < st.shells.length; i++) {
            const sh = st.shells[i];
            const blow = kick * Math.pow(0.66, i);
            sh.shine += (bandValue(field.levels, i, false) * quiet - sh.shine) * ease;
            sh.spark += (bandValue(field.peaks, i, true) * quiet - sh.spark) * ease;
            sh.spin = (sh.spin + 2 * Math.PI * dt / sh.period) % (Math.PI * 2);
            const angular = sh.dir * dt * ((0.22 + 1.65 * sh.shine) * (1 - 0.05 * i) + 14 * blow);
            sh.angle = (sh.angle + angular + Math.PI * 2) % (Math.PI * 2);

            const p = sh.start;
            const a = turn3([p.ux, p.uy, 0], sh.axis, sh.spin);
            const b = turn3([p.vx, p.vy, p.vz], sh.axis, sh.spin);
            const sq = cross3(a, b);
            const lean = Math.hypot(sq[0], sq[1]);
            const ux = lean > 1e-09 ? -sq[1] / lean : 1;
            const uy = lean > 1e-09 ? sq[0] / lean : 0;
            const minorScale = Math.abs(sq[2]) < 0.025 ? (sq[2] < 0 ? -0.025 : 0.025) : sq[2];
            const angleDeg = Math.atan2(uy, ux) * 180 / Math.PI;
            const radius = side * sh.radiusFactor * (1 + 0.05 * sh.shine + 0.26 * blow);
            const backDim = Math.max(0.38, 1 - 0.36 * Math.abs(lean));
            const frontOpacity = Math.min(1, (0.28 + 0.65 * sh.shine) * (1 - 0.055 * i) + 0.55 * blow);
            const backOpacity = Math.min(1, (0.28 + 0.65 * sh.shine) * (1 - 0.055 * i) * backDim + 0.55 * blow);

            updateShellHalf(backShellPool.itemAt(i), cx, cy, radius, angleDeg, minorScale, backOpacity);
            updateShellHalf(frontShellPool.itemAt(i), cx, cy, radius, angleDeg, minorScale, frontOpacity);
            updateShellElectron(electronPool, i, cx, cy, unit, radius, a, b, sh, blow);
        }

        // 5. Inner dark-glass singularity nucleus (unified size at rest, swells on beat).
        nucleus.x = cx - 100;
        nucleus.y = cy - 100;
        nucleus.scale = restNucleusR * (1 + 0.03 * breath + 0.08 * st.swell + 0.95 * kick) / 100;
        nucleus.warmOpacity = Math.min(1, 0.18 + 0.07 * breath + 0.48 * st.glow + 0.82 * kick);

        // 6. 4D Hypercube: frequency-coupled multi-plane rotation, bass-punch
        // 4D perspective telescoping, and per-vertex radial elastic displacement.
        st.aXW = (st.aXW + dt * (0.36 + 0.95 * subBass + 3.2 * kick)) % (Math.PI * 2);
        st.aYZ = (st.aYZ + dt * (0.21 + 0.72 * lowMid + 1.5 * kick)) % (Math.PI * 2);
        st.aZW = (st.aZW + dt * (0.15 + 0.64 * midBand + 1.2 * kick)) % (Math.PI * 2);
        st.aXY = (st.aXY + dt * (0.09 + 0.48 * highBand + 0.5 * kick)) % (Math.PI * 2);

        const wDist = Math.max(1.62, 2.45 - 0.12 * breath - 0.22 * st.swell - 0.52 * kick);
        const zDist = 3.6;
        const cubeScale = side * 0.215 * (1 + 0.035 * breath + 0.14 * st.swell + 0.30 * kick);

        const sparkDecay = Math.exp(-dt * 4.5);
        const kickRising = kick > 0.30 && kick > st.prevKick + 0.06;
        st.prevKick = kick;

        for (let i = 0; i < 16; i++) {
            const vBand = 0.5 * (st.edgeBand[i * 2] + st.edgeBand[i * 2 + 1]);
            const vPeak = Math.max(st.edgePeak[i * 2], st.edgePeak[i * 2 + 1]);
            const flex = 1 + 0.18 * vBand + 0.14 * kick * (0.6 + 0.4 * vPeak);
            rotate4D(st.vertices[i], st.rot4[i], st.aXW, st.aYZ, st.aZW, st.aXY, flex);
            project4D(st.rot4[i], st.proj[i], cx, cy, cubeScale, wDist, zDist);

            st.vertexSpark[i] *= sparkDecay;
            if (kickRising)
                st.vertexSpark[i] = Math.min(1, st.vertexSpark[i] + kick * (0.35 + 0.55 * vPeak));
        }

        // 6a. 32 hypercube edges mapped 1-to-1 to Musica's 32 spectrum bands.
        for (let i = 0; i < st.edges.length; i++) {
            const e = st.edges[i];
            const pa = st.proj[e.a];
            const pb = st.proj[e.b];
            const item = edgePool.itemAt(i);
            if (!item)
                continue;
            const dx = pb.x - pa.x;
            const dy = pb.y - pa.y;
            const len = Math.hypot(dx, dy);
            const near = (pa.near + pb.near) * 0.5;
            const eb = st.edgeBand[i];
            const ep = st.edgePeak[i];
            const boost = (e.hyper ? 1.08 : 1.0) * (1 + 0.40 * st.glow + 0.65 * kick);
            const lineW = Math.max(0.9, (0.9 + 1.45 * near + 1.75 * eb + 1.35 * kick) * unit);

            item.x = pa.x;
            item.y = pa.y;
            item.width = len;
            item.rotation = Math.atan2(dy, dx) * 180 / Math.PI;
            item.coreWidth = lineW;
            item.haloOpacity = Math.min(0.36, (0.045 + 0.10 * near + 0.16 * ep) * boost);
            item.coreOpacity = Math.min(1, (0.20 + 0.72 * near + 0.42 * eb) * boost);
        }

        // 6b. 8 autonomous edge-hopping energy pulses surging with highs & kicks.
        const pulseBoost = 1 + 1.5 * st.energyEase + 1.2 * highBand + 5.0 * kick;
        const interp = [0, 0, 0, 0];
        const pp = { x: 0, y: 0, z3: 0, w: 0, depth: 0, near: 0.5 };
        for (let i = 0; i < st.pulses.length; i++) {
            const pulse = st.pulses[i];
            pulse.t += dt * pulse.speed * pulseBoost;
            if (pulse.t >= 1) {
                pulse.t -= 1;
                const arrived = pulse.to;
                st.vertexSpark[arrived] = Math.min(1, st.vertexSpark[arrived] + 0.85);
                const choices = st.adj[arrived];
                let next = choices[Math.floor(Math.random() * choices.length)];
                if (next === pulse.from)
                    next = choices[(choices.indexOf(next) + 1) % choices.length];
                pulse.from = arrived;
                pulse.to = next;
            }
            const va = st.rot4[pulse.from];
            const vb = st.rot4[pulse.to];
            for (let s = 0; s < field.pulseTrail; s++) {
                const dot = pulsePool.itemAt(i * field.pulseTrail + s);
                if (!dot)
                    continue;
                const u = Math.max(0, pulse.t - s * 0.052);
                interp[0] = va[0] + (vb[0] - va[0]) * u;
                interp[1] = va[1] + (vb[1] - va[1]) * u;
                interp[2] = va[2] + (vb[2] - va[2]) * u;
                interp[3] = va[3] + (vb[3] - va[3]) * u;
                project4D(interp, pp, cx, cy, cubeScale, wDist, zDist);
                const frac = 1 - s / field.pulseTrail;
                const dia = Math.max(2.0, 2 * (1.1 + 2.1 * frac * (0.6 + 0.4 * pp.near) + 1.7 * kick * frac) * unit);
                const alpha = Math.min(1, (0.30 + 0.70 * frac * frac) * (0.45 + 0.55 * pp.near));

                dot.x = pp.x;
                dot.y = pp.y;
                dot.dotSize = dia;
                dot.opacity = alpha;
            }
        }

        // 6c. 16 luminous glass vertices responding to paired bands, sparks, and kicks.
        for (let i = 0; i < 16; i++) {
            const p = st.proj[i];
            const item = vertexPool.itemAt(i);
            if (!item)
                continue;
            const spark = st.vertexSpark[i];
            const vBand = 0.5 * (st.edgeBand[i * 2] + st.edgeBand[i * 2 + 1]);
            const vr = Math.max(1.8, (2.0 + 2.3 * p.near + 2.0 * vBand + 2.2 * spark + 2.4 * kick) * unit);
            const alpha = Math.min(1, 0.38 + 0.62 * p.near + 0.35 * vBand + 0.4 * spark + 0.38 * kick);

            item.x = p.x;
            item.y = p.y;
            item.coreSize = vr * 2;
            item.haloScale = (vr * (3.2 + 1.4 * spark + 1.5 * kick)) / 32;
            item.opacity = alpha;
        }
    }

    FrameAnimation {
        running: field.visible && field.width > 0 && field.height > 0
        onTriggered: field.step(frameTime)
    }

    component ShellHalf: Item {
        id: shItem

        property bool front: true
        property real majorAngle: 0
        property real scaleX: 1
        property real scaleY: 1

        transform: [
            Scale {
                xScale: shItem.scaleX
                yScale: shItem.scaleY
            },
            Rotation {
                angle: shItem.majorAngle
            }
        ]

        Image {
            x: -120
            y: -120
            width: 240
            height: 240
            source: shItem.front ? field.frontArcSprite : field.backArcSprite
            sourceSize: Qt.size(512, 512)
            smooth: true
            mipmap: true
            cache: true
        }
    }

    component GlowDot: Item {
        id: gd

        property bool hasHalo: false
        property real dotSize: 4
        property real haloFactor: 3.4
        property color dotColor: field.warm

        Image {
            visible: gd.hasHalo
            x: -32
            y: -32
            width: 64
            height: 64
            scale: (gd.dotSize * 0.5 * gd.haloFactor) / 32
            source: field.glowSprite
            sourceSize: Qt.size(64, 64)
            smooth: true
            cache: true
        }

        Rectangle {
            x: -gd.dotSize * 0.5
            y: -gd.dotSize * 0.5
            width: gd.dotSize
            height: gd.dotSize
            radius: gd.dotSize * 0.5
            color: gd.dotColor
            antialiasing: true
        }
    }

    // 1. Warm radial core bloom behind the entire orrery.
    Image {
        id: coreBloom

        z: -30
        width: 200
        height: 200
        source: field.bloomSprite
        sourceSize: Qt.size(256, 256)
        smooth: true
        cache: true
    }

    // 2. 3D perspective starfield pool.
    Repeater {
        id: starPool

        model: field.starCount

        Rectangle {
            required property int index

            z: -25
            visible: false
            width: 2
            height: 2
            radius: height * 0.5
            transformOrigin: Item.Left
            color: index % 2 === 0 ? field.warm : field.cool
            antialiasing: true
        }
    }

    // 3. Expanding harmonic ripple rings pool (pure GPU bordered circles).
    Repeater {
        id: ripplePool

        model: field.rippleCount

        Rectangle {
            z: -20
            visible: false
            width: 200
            height: 200
            radius: 100
            color: "transparent"
            border.width: 1.2
            border.color: field.cool
            antialiasing: true
        }
    }

    // 4a. Back halves of the 6 precessing 3D orbital shells.
    Repeater {
        id: backShellPool

        model: field.shellCount

        ShellHalf {
            z: -10
            front: false
        }
    }

    // 4b. Front halves of the 6 precessing 3D orbital shells.
    Repeater {
        id: frontShellPool

        model: field.shellCount

        ShellHalf {
            z: 40
            front: true
        }
    }

    // 4c. Orbiting electrons & 5-dot comet trails.
    Repeater {
        id: electronPool

        model: field.shellCount * field.electronTrail

        GlowDot {
            required property int index

            hasHalo: (index % field.electronTrail) === 0
            haloFactor: 3.6
            dotColor: (index % field.electronTrail) === 0 ? field.warm : field.cool
        }
    }

    // 5. Inner dark-glass singularity nucleus.
    Item {
        id: nucleus

        property real warmOpacity: 0.24

        z: 14
        width: 200
        height: 200

        Image {
            x: -55
            y: -55
            width: 310
            height: 310
            source: field.glowSprite
            sourceSize: Qt.size(64, 64)
            opacity: 0.28
            smooth: true
            cache: true
        }

        Rectangle {
            anchors.fill: parent
            radius: 100
            color: Qt.rgba(0.012, 0.012, 0.016, 0.92)
            border.width: 2.2
            border.color: Qt.rgba(field.cool.r, field.cool.g, field.cool.b, 0.58)
            antialiasing: true
        }

        Image {
            anchors.fill: parent
            source: field.nucleusGlowSprite
            sourceSize: Qt.size(128, 128)
            opacity: nucleus.warmOpacity
            smooth: true
            cache: true
        }
    }

    // 6a. 32 4D hypercube edges (batched GPU quads, opacity-only modulation).
    Repeater {
        id: edgePool

        model: field.edgeCount

        Item {
            id: edgeItem

            required property int index
            property real coreWidth: 1.4
            property real haloOpacity: 0.08
            property real coreOpacity: 0.65

            z: 20
            height: 0
            transformOrigin: Item.Left

            Rectangle {
                anchors.left: parent.left
                anchors.right: parent.right
                anchors.verticalCenter: parent.verticalCenter
                height: edgeItem.coreWidth * 4.2
                radius: height * 0.5
                color: field.edgeTint
                opacity: edgeItem.haloOpacity
                antialiasing: true
            }

            Rectangle {
                anchors.left: parent.left
                anchors.right: parent.right
                anchors.verticalCenter: parent.verticalCenter
                height: edgeItem.coreWidth
                radius: height * 0.5
                color: (edgeItem.index % 4 === 3) ? field.warm : field.edgeTint
                opacity: edgeItem.coreOpacity
                antialiasing: true
            }
        }
    }

    // 6b. 8 autonomous edge-hopping energy pulses with 5-dot comet trails.
    Repeater {
        id: pulsePool

        model: field.pulseCount * field.pulseTrail

        GlowDot {
            required property int index

            z: 28
            hasHalo: (index % field.pulseTrail) === 0
            haloFactor: 3.8
            dotColor: Math.floor(index / field.pulseTrail) % 2 === 0 ? field.warm : field.cool
        }
    }

    // 6c. 16 luminous glass vertices of the 4D hypercube.
    Repeater {
        id: vertexPool

        model: field.vertexCount

        Item {
            id: vItem

            property real coreSize: 4
            property real haloScale: 0.4

            z: 32

            Image {
                x: -32
                y: -32
                width: 64
                height: 64
                scale: vItem.haloScale
                source: field.glowSprite
                sourceSize: Qt.size(64, 64)
                smooth: true
                cache: true
            }

            Rectangle {
                x: -vItem.coreSize * 0.5
                y: -vItem.coreSize * 0.5
                width: vItem.coreSize
                height: vItem.coreSize
                radius: vItem.coreSize * 0.5
                color: field.warm
                antialiasing: true
            }
        }
    }
}
