pragma ComponentBehavior: Bound
import QtQuick
import QtQuick.Shapes

// MusicaOrbit is the Musica center's picture, in the space navigator's
// language: a glass nucleus with a warm glow behind it, eight shells, each a
// circle in a plane of its own, their far halves behind the nucleus and their
// near halves in front of it, and one electron on each shell. Shell i follows
// bands 4i to 4i+3 of Musica's 32, and the kick strikes from the core: on the
// frame it comes the nucleus more than doubles and its glow flares, the inner
// rings are thrown outward and their electrons forward, and each shell out
// takes less of it. Each plane turns steadily about an axis of its own, once
// in six to eleven seconds, and its electron circles inside it as it turns.
// The planes, the axes, and the rates are chosen when the picture is made and
// kept while it lives. Each frame lays the rings out again in the planes as they
// stand, so the far halves stay behind the nucleus and the near ones in front.
Item {
    id: orbit

    // Musica's 32 band levels and peaks, from 0 to 1, as the last frame gave
    // them, and its bass and energy.
    property var levels: []
    property var peaks: []
    property real bass: 0
    property real energy: 0
    // The kick, from 0 to 1, as the center lifts it on a frame's thump and
    // lets it fall. It is read as it is, not eased: a whole kick more than
    // doubles the nucleus and flares its glow to full on the frame it comes,
    // throws the inner ring out by half and its electron forward by over a
    // radian, and brightens the inner rings, each shell out taking 0.62 of
    // the one inside. The slow band light is not the kick.
    property real kick: 0
    // A track is playing. Paused or idle, the levels sink and the electrons
    // drift.
    property bool playing: false
    // The light is white, a little warmer toward the core and cooler toward
    // the rim.
    readonly property color warm: Qt.rgba(1, 0.955, 0.9, 1)
    readonly property color cool: Qt.rgba(0.87, 0.925, 1, 1)
    readonly property int shellCount: 8
    readonly property int trailCount: 4
    // Each shell's plane as the picture is made, from choosePlanes, the axis
    // that plane turns about, from chooseAxes, and the seconds a full turn
    // takes, from choosePeriods. These bindings read nothing that changes, so
    // they run once, when the picture is made: no frame and no resize chooses
    // again.
    readonly property var startPlanes: orbit.choosePlanes()
    readonly property var axes: orbit.chooseAxes(orbit.startPlanes)
    readonly property var periods: orbit.choosePeriods()
    // How far each plane has turned about its axis, and the planes as they
    // stand after those turns.
    property var spins: orbit.zeros()
    readonly property var planes: orbit.planesAt(orbit.spins)
    readonly property var reach: orbit.reachOf(orbit.startPlanes, orbit.axes)
    // The system's size: every shell, at the widest it reaches through a
    // whole turn, fits the width and the height.
    readonly property real side: Math.max(1, Math.min(width / (2 * orbit.reach.across), height / (2 * orbit.reach.up)))
    readonly property real unit: side / 600
    readonly property real nucleusRadius: 0.074 * side
    readonly property var rings: orbit.layoutRings(width, height, side, planes)
    // The eased signal: each shell's light and its peak, the nucleus's swell
    // and glow, and where each electron is round its shell.
    property var shine: orbit.zeros()
    property var spark: orbit.zeros()
    property var angles: orbit.startAngles()
    property real swell: 0
    property real glow: 0
    property real breath: 0

    function zeros() {
        const out = [];
        for (let i = 0; i < orbit.shellCount; i++)
            out.push(0);
        return out;
    }

    function startAngles() {
        const out = [];
        for (let i = 0; i < orbit.shellCount; i++)
            out.push(0.6 + i * 2.39996);
        return out;
    }

    function shellRadius(index) {
        return orbit.side * (0.155 + 0.043 * index);
    }

    // blow is the share of the kick shell index takes: all of it at the
    // core and less each shell out, so a kick reads as a blow from the core.
    function blow(index) {
        return orbit.kick * Math.pow(0.62, index);
    }

    // swellOf is how far shell index and its electron stand out past their
    // rest: a little with the shell's bands, and by half at the core on a
    // whole kick.
    function swellOf(index) {
        return 1 + 0.06 * orbit.shine[index] + 0.5 * orbit.blow(index);
    }

    // choosePlanes gives each shell the plane its turn starts from. The long
    // axes on screen stand an eighth of a half turn apart, give or take a
    // little, from a random start, and the tilts away from facing the eye
    // alternate between steep, 60 to 70 degrees, and shallow, 34 to 46, so
    // neighbours differ in both and no plane starts edge-on or flat. Shells
    // take the planes in a random order, and a coin decides which half of
    // each ring starts near.
    function choosePlanes() {
        const count = orbit.shellCount;
        const start = Math.random() * Math.PI;
        const slots = [];
        for (let i = 0; i < count; i++)
            slots.push(i);
        for (let i = count - 1; i > 0; i--) {
            const pick = Math.floor(Math.random() * (i + 1));
            const slot = slots[i];
            slots[i] = slots[pick];
            slots[pick] = slot;
        }
        const out = [];
        for (let shell = 0; shell < count; shell++) {
            const slot = slots[shell];
            const tilt = (slot % 2 === 0 ? 60 + 10 * Math.random() : 34 + 12 * Math.random()) * Math.PI / 180;
            const turn = start + (slot + 0.3 * (Math.random() - 0.5)) * Math.PI / count + (Math.random() < 0.5 ? Math.PI : 0);
            out.push(orbit.plane(tilt, turn));
        }
        return out;
    }

    // plane is a shell's circle as two unit axes on the stage, x to the right
    // and y down: u, the long axis, lies in the screen, and v, the short one,
    // leans into depth, vz being its part toward the eye. The point at angle a
    // round the shell is u cos a + v sin a, and sin a > 0 is the near half.
    function plane(tilt, turn) {
        return {
            "ux": Math.cos(turn),
            "uy": Math.sin(turn),
            "vx": -Math.cos(tilt) * Math.sin(turn),
            "vy": Math.cos(tilt) * Math.cos(turn),
            "vz": Math.sin(tilt)
        };
    }

    // chooseAxes gives each shell the axis its plane turns about: a random
    // direction, drawn again while it stands within 40 degrees of the line
    // square to the plane, where a turn would spin the circle in place and
    // the plane would hardly move.
    function chooseAxes(planes) {
        const most = Math.cos(40 * Math.PI / 180);
        const out = [];
        for (let i = 0; i < planes.length; i++) {
            const square = orbit.normalOf(planes[i]);
            let axis = null;
            while (axis === null) {
                const z = 2 * Math.random() - 1;
                const around = 2 * Math.PI * Math.random();
                const flat = Math.sqrt(1 - z * z);
                const pick = [flat * Math.cos(around), flat * Math.sin(around), z];
                if (Math.abs(orbit.dot(pick, square)) <= most)
                    axis = pick;
            }
            out.push(axis);
        }
        return out;
    }

    // choosePeriods gives each shell the seconds its plane takes to turn
    // once: six at the core and seven tenths more each shell out, give or
    // take a little, so no two turn at one rate.
    function choosePeriods() {
        const out = [];
        for (let i = 0; i < orbit.shellCount; i++)
            out.push(6 + 0.7 * i + 0.3 * (Math.random() - 0.5));
        return out;
    }

    // planesAt is each shell's plane turned by spins about its axis. It
    // carries a and b, the shell's own two axes, which the electron rides,
    // and gives the circle as plane does, u in the screen and v leaning
    // toward the eye, so it splits into its far and near halves where it
    // crosses the screen. A plane that faces the eye may split anywhere.
    function planesAt(spins) {
        const out = [];
        for (let i = 0; i < orbit.startPlanes.length; i++) {
            const p = orbit.startPlanes[i];
            const a = orbit.turned([p.ux, p.uy, 0], orbit.axes[i], spins[i]);
            const b = orbit.turned([p.vx, p.vy, p.vz], orbit.axes[i], spins[i]);
            const square = orbit.cross(a, b);
            const lean = Math.hypot(square[0], square[1]);
            const ux = lean > 1e-09 ? -square[1] / lean : 1;
            const uy = lean > 1e-09 ? square[0] / lean : 0;
            out.push({
                "ux": ux,
                "uy": uy,
                "vx": -square[2] * uy,
                "vy": square[2] * ux,
                "vz": square[0] * uy - square[1] * ux,
                "a": a,
                "b": b
            });
        }
        return out;
    }

    // normalOf is the line square to a plane, u x v.
    function normalOf(p) {
        return orbit.cross([p.ux, p.uy, 0], [p.vx, p.vy, p.vz]);
    }

    // turned is v turned by angle about the unit axis k.
    function turned(v, k, angle) {
        const c = Math.cos(angle);
        const s = Math.sin(angle);
        const along = orbit.dot(k, v) * (1 - c);
        const swing = orbit.cross(k, v);
        return [v[0] * c + swing[0] * s + k[0] * along, v[1] * c + swing[1] * s + k[1] * along, v[2] * c + swing[2] * s + k[2] * along];
    }

    function cross(a, b) {
        return [a[1] * b[2] - a[2] * b[1], a[2] * b[0] - a[0] * b[2], a[0] * b[1] - a[1] * b[0]];
    }

    function dot(a, b) {
        return a[0] * b[0] + a[1] * b[1] + a[2] * b[2];
    }

    // reachOf is how far the shells reach from the center, across and up, as
    // shares of side, through a whole turn. A turn sweeps a shell's circle
    // over the band of its sphere within lean of the axis's equator, lean
    // being how far the line square to the plane stands from the axis. Along
    // a screen direction inside that band the shell reaches its whole radius;
    // further out, less. Each shell is taken as far as the music and the kick
    // swell it, with room for an electron beyond.
    function reachOf(planes, axes) {
        let across = 0;
        let up = 0;
        for (let i = 0; i < planes.length; i++) {
            const k = axes[i];
            const lean = Math.acos(Math.min(1, Math.abs(orbit.dot(k, orbit.normalOf(planes[i])))));
            const radius = (1.06 + 0.5 * Math.pow(0.62, i)) * (0.155 + 0.043 * i);
            across = Math.max(across, radius * Math.cos(Math.max(0, Math.asin(Math.min(1, Math.abs(k[0]))) - lean)));
            up = Math.max(up, radius * Math.cos(Math.max(0, Math.asin(Math.min(1, Math.abs(k[1]))) - lean)));
        }
        return {
            "across": across + 0.012,
            "up": up + 0.012
        };
    }

    // A shell is warmer near the core and cooler further out.
    function tint(index) {
        const t = index / (orbit.shellCount - 1);
        return Qt.rgba(orbit.warm.r + (orbit.cool.r - orbit.warm.r) * t, orbit.warm.g + (orbit.cool.g - orbit.warm.g) * t, orbit.warm.b + (orbit.cool.b - orbit.warm.b) * t, 1);
    }

    // layoutRings is each shell's far and near half as stage points, in the
    // planes as they stand, so it runs again on every frame they turn.
    function layoutRings(w, h, side, planes) {
        const out = [];
        for (let index = 0; index < planes.length; index++) {
            const p = planes[index];
            const radius = side * (0.155 + 0.043 * index);
            const back = [];
            const front = [];
            for (let step = 0; step <= 48; step++) {
                const turn = Math.PI * step / 48;
                const x = radius * (p.ux * Math.cos(turn) + p.vx * Math.sin(turn));
                const y = radius * (p.uy * Math.cos(turn) + p.vy * Math.sin(turn));
                front.push(Qt.point(w / 2 + x, h / 2 + y));
                back.push(Qt.point(w / 2 - x, h / 2 - y));
            }
            out.push({
                "back": back,
                "front": front
            });
        }
        return out;
    }

    // band is the mean of shell index's four levels, or the largest of its
    // four peaks.
    function band(values, index, peak) {
        let total = 0;
        let top = 0;
        for (let i = index * 4; i < index * 4 + 4; i++) {
            const value = Number(values[i]) || 0;
            total += value;
            top = Math.max(top, value);
        }
        return peak ? top : total / 4;
    }

    // step eases the picture toward the last frame, turns each plane about
    // its axis at its own steady rate, and turns the electrons: even shells
    // one way and odd shells the other, faster as their bands rise, and a
    // kick throws the inner ones forward, the core's by over a radian in a
    // whole kick's 120 ms.
    function step(seconds) {
        const dt = Math.min(0.1, Math.max(0, seconds));
        const ease = 1 - Math.exp(-dt * 9);
        const quiet = orbit.playing ? 1 : 0.12;
        const shine = orbit.shine.slice();
        const spark = orbit.spark.slice();
        const angles = orbit.angles.slice();
        const spins = orbit.spins.slice();
        for (let i = 0; i < orbit.shellCount; i++) {
            shine[i] += (orbit.band(orbit.levels, i, false) * quiet - shine[i]) * ease;
            spark[i] += (orbit.band(orbit.peaks, i, true) * quiet - spark[i]) * ease;
            const turn = (i % 2 === 0 ? 1 : -1) * dt * ((0.14 + 1.9 * shine[i]) * (1 - 0.05 * i) + 20 * orbit.blow(i));
            angles[i] = (angles[i] + turn + 2 * Math.PI) % (2 * Math.PI);
            spins[i] = (spins[i] + 2 * Math.PI * dt / orbit.periods[i]) % (2 * Math.PI);
        }
        orbit.shine = shine;
        orbit.spark = spark;
        orbit.angles = angles;
        orbit.spins = spins;
        orbit.swell += (orbit.bass * quiet - orbit.swell) * ease;
        orbit.glow += ((0.6 * orbit.bass + 0.4 * orbit.energy) * quiet - orbit.glow) * ease;
    }

    // electronAt is where shell index's electron, or a trail dot `behind` of a
    // step back, stands on the stage, and how near the eye it is, from -1 to 1.
    // It rides the shell's own axes, so it circles inside the plane as the
    // plane turns.
    function electronAt(index, behind) {
        const angle = orbit.angles[index] - (index % 2 === 0 ? 1 : -1) * behind * (0.05 + 0.1 * orbit.shine[index] + 0.3 * orbit.blow(index));
        const radius = orbit.shellRadius(index) * orbit.swellOf(index);
        const p = orbit.planes[index];
        const cos = Math.cos(angle);
        const sin = Math.sin(angle);
        return {
            "x": orbit.width / 2 + radius * (p.a[0] * cos + p.b[0] * sin),
            "y": orbit.height / 2 + radius * (p.a[1] * cos + p.b[1] * sin),
            "near": p.a[2] * cos + p.b[2] * sin
        };
    }

    FrameAnimation {
        running: orbit.visible
        onTriggered: orbit.step(frameTime)
    }

    SequentialAnimation on breath {
        loops: Animation.Infinite
        running: orbit.visible

        NumberAnimation {
            from: 0
            to: 1
            duration: 2600
            easing.type: Easing.InOutSine
        }

        NumberAnimation {
            from: 1
            to: 0
            duration: 2600
            easing.type: Easing.InOutSine
        }

    }

    // A shell half: a soft band of light under a hairline.
    component Ring: Shape {
        id: ring

        property var points: []
        property color tint: "white"
        property real weight: 1

        anchors.fill: parent
        preferredRendererType: Shape.CurveRenderer

        ShapePath {
            strokeColor: Qt.rgba(ring.tint.r, ring.tint.g, ring.tint.b, 0.06)
            strokeWidth: 9 * orbit.unit
            fillColor: "transparent"
            capStyle: ShapePath.FlatCap
            joinStyle: ShapePath.RoundJoin

            PathPolyline {
                path: ring.points
            }

        }

        ShapePath {
            strokeColor: Qt.rgba(ring.tint.r, ring.tint.g, ring.tint.b, 0.7)
            strokeWidth: ring.weight * orbit.unit
            fillColor: "transparent"
            capStyle: ShapePath.FlatCap
            joinStyle: ShapePath.RoundJoin

            PathPolyline {
                path: ring.points
            }

        }

    }

    // The warm glow behind the nucleus: a soft disc of light that flares to
    // full and twice its size on a whole kick.
    Shape {
        x: orbit.width / 2 - 100
        y: orbit.height / 2 - 100
        z: -2
        width: 200
        height: 200
        scale: orbit.nucleusRadius * (4.2 + 0.5 * orbit.swell + 4.2 * orbit.kick) / 100
        opacity: Math.min(1, 0.32 + 0.08 * orbit.breath + 0.4 * orbit.glow + 0.68 * orbit.kick)
        preferredRendererType: Shape.CurveRenderer

        ShapePath {
            strokeColor: "transparent"

            fillGradient: RadialGradient {
                centerX: 100
                centerY: 100
                centerRadius: 100
                focalX: 100
                focalY: 100

                GradientStop {
                    position: 0
                    color: Qt.rgba(orbit.warm.r, orbit.warm.g, orbit.warm.b, 0.16)
                }

                GradientStop {
                    position: 0.3
                    color: Qt.rgba(orbit.warm.r, orbit.warm.g, orbit.warm.b, 0.07)
                }

                GradientStop {
                    position: 0.65
                    color: Qt.rgba(orbit.warm.r, orbit.warm.g, orbit.warm.b, 0.016)
                }

                GradientStop {
                    position: 1
                    color: Qt.rgba(orbit.warm.r, orbit.warm.g, orbit.warm.b, 0)
                }

            }

            PathAngleArc {
                centerX: 100
                centerY: 100
                radiusX: 100
                radiusY: 100
                startAngle: 0
                sweepAngle: 360
            }

        }

    }

    // The far halves, under the nucleus, dimmer the more their plane leans
    // away from the eye.
    Repeater {
        model: orbit.shellCount

        Ring {
            required property int index

            z: -1
            points: orbit.rings[index].back
            tint: orbit.tint(index)
            weight: 1 + 0.6 * orbit.spark[index] + 2.2 * orbit.blow(index)
            scale: orbit.swellOf(index)
            opacity: Math.min(1, (0.22 + 0.78 * orbit.shine[index]) * (1 - 0.06 * index) * (1 - 0.35 * orbit.planes[index].vz) + 0.7 * orbit.blow(index))
        }

    }

    // The nucleus: a dark glass body that hides what passes behind it, a cool
    // rim, and a warm light inside that rises with the bass. A whole kick
    // more than doubles it and flares the light to full on the frame it
    // comes; a held tone leaves it be.
    Item {
        x: orbit.width / 2 - 100
        y: orbit.height / 2 - 100
        z: 1
        width: 200
        height: 200
        scale: orbit.nucleusRadius * (1 + 1.2 * orbit.kick) / 100

        Shape {
            anchors.fill: parent
            preferredRendererType: Shape.CurveRenderer

            ShapePath {
                strokeColor: "transparent"

                fillGradient: RadialGradient {
                    centerX: 100
                    centerY: 100
                    centerRadius: 150
                    focalX: 100
                    focalY: 100

                    GradientStop {
                        position: 0.62
                        color: Qt.rgba(orbit.cool.r, orbit.cool.g, orbit.cool.b, 0.12)
                    }

                    GradientStop {
                        position: 0.78
                        color: Qt.rgba(orbit.cool.r, orbit.cool.g, orbit.cool.b, 0.035)
                    }

                    GradientStop {
                        position: 1
                        color: Qt.rgba(orbit.cool.r, orbit.cool.g, orbit.cool.b, 0)
                    }

                }

                PathAngleArc {
                    centerX: 100
                    centerY: 100
                    radiusX: 150
                    radiusY: 150
                    startAngle: 0
                    sweepAngle: 360
                }

            }

            ShapePath {
                strokeColor: Qt.rgba(orbit.cool.r, orbit.cool.g, orbit.cool.b, 0.55)
                strokeWidth: 2
                fillColor: Qt.rgba(0.012, 0.012, 0.016, 0.92)

                PathAngleArc {
                    centerX: 100
                    centerY: 100
                    radiusX: 99
                    radiusY: 99
                    startAngle: 0
                    sweepAngle: 360
                }

            }

        }

        Shape {
            anchors.fill: parent
            opacity: Math.min(1, 0.16 + 0.06 * orbit.breath + 0.5 * orbit.glow + 0.84 * orbit.kick)
            preferredRendererType: Shape.CurveRenderer

            ShapePath {
                strokeColor: "transparent"

                fillGradient: RadialGradient {
                    centerX: 100
                    centerY: 108
                    centerRadius: 100
                    focalX: 100
                    focalY: 108

                    GradientStop {
                        position: 0
                        color: Qt.rgba(orbit.warm.r, orbit.warm.g, orbit.warm.b, 0.55)
                    }

                    GradientStop {
                        position: 0.45
                        color: Qt.rgba(orbit.warm.r, orbit.warm.g, orbit.warm.b, 0.22)
                    }

                    GradientStop {
                        position: 0.85
                        color: Qt.rgba(orbit.warm.r, orbit.warm.g, orbit.warm.b, 0.05)
                    }

                    GradientStop {
                        position: 1
                        color: Qt.rgba(orbit.warm.r, orbit.warm.g, orbit.warm.b, 0)
                    }

                }

                PathAngleArc {
                    centerX: 100
                    centerY: 100
                    radiusX: 99
                    radiusY: 99
                    startAngle: 0
                    sweepAngle: 360
                }

            }

        }

    }

    Repeater {
        model: orbit.shellCount

        Ring {
            required property int index

            z: 2
            points: orbit.rings[index].front
            tint: orbit.tint(index)
            weight: 1 + 0.6 * orbit.spark[index] + 2.2 * orbit.blow(index)
            scale: orbit.swellOf(index)
            opacity: Math.min(1, (0.22 + 0.78 * orbit.shine[index]) * (1 - 0.06 * index) + 0.7 * orbit.blow(index))
        }

    }

    // Each shell's electron and the short trail it leaves: dots that fade
    // and shrink behind it. Behind the nucleus they pass under it.
    Repeater {
        model: orbit.shellCount * orbit.trailCount

        Rectangle {
            id: dot

            required property int index
            readonly property int shell: Math.floor(index / orbit.trailCount)
            readonly property int behind: index % orbit.trailCount
            readonly property var spot: orbit.electronAt(shell, behind)
            readonly property real size: orbit.unit * (4.2 + 4.6 * orbit.shine[shell] + 7 * orbit.blow(shell)) * (1 - 0.2 * behind) * (0.86 + 0.14 * spot.near)

            x: spot.x - width / 2
            y: spot.y - height / 2
            z: spot.near >= 0 ? 3 : 0
            width: size
            height: size
            radius: size / 2
            antialiasing: true
            color: behind === 0 ? orbit.warm : orbit.cool
            opacity: Math.min(1, 0.4 + 0.6 * orbit.shine[shell] + 0.5 * orbit.blow(shell)) * (behind === 0 ? 1 : 0.42 / behind)
        }

    }

}
