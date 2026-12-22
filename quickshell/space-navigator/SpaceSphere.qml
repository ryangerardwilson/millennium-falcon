pragma ComponentBehavior: Bound
import QtQuick

// SpaceSphere renders a workspace node as a GPU-batched 4D rotating tesseract
// (16 vertices, 32 dual-pass luminous edges, 4D->3D->2D double perspective
// projection) matching TesseractField's monochrome aesthetic, with no dark
// planet sphere or software Canvas. Children placed in `content` are laid out
// on a centered 200x200 coordinate face scaled to `radius`.
Item {
    id: sphere

    property real radius: 40
    property real light: 1
    property real glow: 0
    property real phase: 0
    property real turn: 0
    property real seed: 0
    property color core: Qt.rgba(1, 0.955, 0.9, 1)
    property color rim: Qt.rgba(0.87, 0.925, 1, 1)
    default property alias content: face.data

    readonly property int edgeCount: 32
    readonly property int vertexCount: 16
    readonly property string glowSprite: "data:image/svg+xml;base64,PHN2ZyB4bWxucz0naHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmcnIHZpZXdCb3g9JzAgMCA2NCA2NCc+PGRlZnM+PHJhZGlhbEdyYWRpZW50IGlkPSdnJz48c3RvcCBvZmZzZXQ9JzAlJyBzdG9wLWNvbG9yPScjZmZmNGU2JyBzdG9wLW9wYWNpdHk9JzAuNjgnLz48c3RvcCBvZmZzZXQ9JzQwJScgc3RvcC1jb2xvcj0nI2ZmZjRlNicgc3RvcC1vcGFjaXR5PScwLjIwJy8+PHN0b3Agb2Zmc2V0PSc3NCUnIHN0b3AtY29sb3I9JyNkZWVjZmYnIHN0b3Atb3BhY2l0eT0nMC4wNCcvPjxzdG9wIG9mZnNldD0nMTAwJScgc3RvcC1jb2xvcj0nI2RlZWNmZicgc3RvcC1vcGFjaXR5PScwJy8+PC9yYWRpYWxHcmFkaWVudD48L2RlZnM+PGNpcmNsZSBjeD0nMzInIGN5PSczMicgcj0nMzInIGZpbGw9J3VybCgjZyknLz48L3N2Zz4="

    property var sim: null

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
        for (let i = 0; i < 16; i++) {
            for (let b = 0; b < 4; b++) {
                const j = i ^ (1 << b);
                if (i < j) {
                    edges.push({
                        a: i,
                        b: j,
                        hyper: b === 3
                    });
                }
            }
        }
        const rot4 = [];
        const proj = [];
        for (let i = 0; i < 16; i++) {
            rot4.push([0, 0, 0, 0]);
            proj.push({ x: 0, y: 0, near: 0.5 });
        }
        sphere.sim = {
            vertices: vertices,
            edges: edges,
            rot4: rot4,
            proj: proj
        };
    }

    function rotate4D(v, out, aXW, aYZ, aZW, aXY) {
        let x = v[0];
        let y = v[1];
        let z = v[2];
        let w = v[3];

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

    function project4D(r4, out, cubeScale, wDist, zDist) {
        const s4 = wDist / Math.max(0.5, wDist - r4[3]);
        const x3 = r4[0] * s4;
        const y3 = r4[1] * s4;
        const z3 = r4[2] * s4;
        const s3 = zDist / Math.max(0.7, zDist - z3);
        const depth = z3 + 0.55 * r4[3];
        out.x = x3 * s3 * cubeScale;
        out.y = y3 * s3 * cubeScale;
        out.near = Math.max(0, Math.min(1, (depth + 1.55) / 3.1));
    }

    function updateGeometry() {
        if (!sphere.visible || sphere.radius <= 1.5 || sphere.opacity <= 0.004)
            return;
        if (!sphere.sim)
            initSim();

        const st = sphere.sim;
        const t = sphere.phase + sphere.seed;
        const focus = Math.max(0, Math.min(1.5, sphere.glow));
        const bloom = Math.max(0, focus - 1);
        const stepTurn = sphere.turn;
        // Directional 4D rotation driven by workspace moves (+pi/2 XW eversion
        // per workspace step right, -pi/2 left) with a calm continuous drift.
        const aXW = 0.52 + t * 0.18 + stepTurn * 1.5708 + bloom * 0.25;
        const aYZ = 0.64 + t * 0.11 + stepTurn * 1.12;
        const aZW = 0.30 + t * 0.08 + stepTurn * 0.84;
        const aXY = 0.16 + t * 0.05 + stepTurn * 0.42;

        const wDist = 2.48 - 0.30 * Math.min(1, focus * 0.55) - 0.32 * bloom;
        const zDist = 3.6;
        const cubeScale = sphere.radius * (0.78 + 0.06 * Math.min(1, focus) + 0.12 * bloom);
        const unit = Math.max(0.35, sphere.radius / 90);
        const lit = Math.max(0.15, Math.min(1.2, sphere.light));

        for (let i = 0; i < 16; i++) {
            rotate4D(st.vertices[i], st.rot4[i], aXW, aYZ, aZW, aXY);
            project4D(st.rot4[i], st.proj[i], cubeScale, wDist, zDist);
        }

        const warmMix = Math.min(1, focus);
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
            const boost = (e.hyper ? 1.08 : 1.0) * (0.68 + 0.32 * warmMix + 0.42 * bloom) * lit;
            const lineW = Math.max(0.75, (0.85 + 1.25 * near + 0.45 * warmMix + 0.6 * bloom) * unit);

            item.x = pa.x;
            item.y = pa.y;
            item.width = len;
            item.rotation = Math.atan2(dy, dx) * 180 / Math.PI;
            item.coreWidth = lineW;
            item.haloOpacity = Math.min(0.28, (0.04 + 0.11 * near) * boost);
            item.coreOpacity = Math.min(1, (0.22 + 0.72 * near) * boost);
        }

        const showHalos = focus > 0.25;
        for (let i = 0; i < 16; i++) {
            const p = st.proj[i];
            const item = vertexPool.itemAt(i);
            if (!item)
                continue;
            const vr = Math.max(1.1, (1.5 + 1.8 * p.near + 0.65 * warmMix + 1.1 * bloom) * unit);
            const alpha = Math.min(1, (0.34 + 0.66 * p.near + 0.25 * bloom) * lit);

            item.x = p.x;
            item.y = p.y;
            item.coreSize = vr * 2;
            item.showHalo = showHalos;
            item.haloScale = (vr * (3.0 + 1.1 * bloom)) / 32;
            item.opacity = alpha;
        }
    }

    onPhaseChanged: updateGeometry()
    onTurnChanged: updateGeometry()
    onRadiusChanged: updateGeometry()
    onLightChanged: updateGeometry()
    onGlowChanged: updateGeometry()
    onVisibleChanged: updateGeometry()
    Component.onCompleted: updateGeometry()

    Item {
        id: hypercube

        z: 10
        visible: sphere.radius > 1.5

        Repeater {
            id: edgePool

            model: sphere.edgeCount

            Item {
                id: edgeItem

                required property int index
                property real coreWidth: 1.2
                property real haloOpacity: 0.08
                property real coreOpacity: 0.65

                height: 0
                transformOrigin: Item.Left

                Rectangle {
                    anchors.left: parent.left
                    anchors.right: parent.right
                    anchors.verticalCenter: parent.verticalCenter
                    height: edgeItem.coreWidth * 4.0
                    radius: height * 0.5
                    color: sphere.rim
                    opacity: edgeItem.haloOpacity
                    antialiasing: true
                }

                Rectangle {
                    anchors.left: parent.left
                    anchors.right: parent.right
                    anchors.verticalCenter: parent.verticalCenter
                    height: edgeItem.coreWidth
                    radius: height * 0.5
                    color: (edgeItem.index % 4 === 3) ? sphere.core : sphere.rim
                    opacity: edgeItem.coreOpacity
                    antialiasing: true
                }
            }
        }

        Repeater {
            id: vertexPool

            model: sphere.vertexCount

            Item {
                id: vItem

                property real coreSize: 3.4
                property real haloScale: 0.35
                property bool showHalo: false

                z: 15

                Image {
                    visible: vItem.showHalo
                    x: -32
                    y: -32
                    width: 64
                    height: 64
                    scale: vItem.haloScale
                    source: sphere.glowSprite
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
                    color: sphere.core
                    antialiasing: true
                }
            }
        }
    }

    Item {
        id: face

        x: -100
        y: -100
        width: 200
        height: 200
        z: 25
        scale: sphere.radius / 100
        visible: sphere.radius > 0.3
    }
}
