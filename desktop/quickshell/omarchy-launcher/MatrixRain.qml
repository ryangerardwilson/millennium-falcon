pragma ComponentBehavior: Bound
import QtQuick

// GPU-accelerated MatrixRain: translates cached glyph-atlas columns smoothly
// at monitor refresh rate with fixed text colors and zero per-frame Canvas
// uploads or color rebuilds.
Item {
    id: rain

    property string glyphs: "01ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
    property int cell: 19
    property int interval: 48
    property real minSpeed: 0.22
    property real maxSpeed: 0.76
    property real tailRatio: 0.34
    property real headAlpha: 0.38
    property real tailAlpha: 0.16
    property real drive: 0
    property bool animating: true

    readonly property int columnCount: Math.max(1, Math.min(96, Math.ceil(width / Math.max(12, cell)) + 1))
    readonly property int fontSize: Math.max(7, cell - 3)
    readonly property real headOpacity: Math.min(1, rain.headAlpha * (1 + 1.6 * rain.drive))
    readonly property real midOpacity: Math.min(1, rain.tailAlpha * (1 + 1.4 * rain.drive))
    readonly property real farOpacity: Math.min(1, rain.tailAlpha * 0.42 * (1 + 1.4 * rain.drive))
    readonly property real stretchFactor: 1 + 0.55 * rain.drive

    property var colState: []
    property int glyphCursor: 0
    clip: true

    function randomGlyph() {
        return rain.glyphs.charAt(Math.floor(Math.random() * rain.glyphs.length));
    }

    function makeStrip(lines) {
        let out = "";
        for (let i = 0; i < lines; i++) {
            if (i > 0)
                out += "\n";
            out += randomGlyph();
        }
        return out;
    }

    function ensureState() {
        const count = rain.columnCount;
        if (rain.colState.length === count)
            return;

        const next = [];
        const h = Math.max(400, rain.height);
        for (let i = 0; i < count; i++) {
            next.push({
                y: -Math.random() * h * 1.4,
                speed: (rain.minSpeed + Math.random() * Math.max(0.05, rain.maxSpeed - rain.minSpeed)) * rain.cell * 20.0
            });
            const item = colPool.itemAt(i);
            if (item)
                item.x = i * rain.cell;
        }
        rain.colState = next;
    }

    function syncVisuals(dt) {
        const w = rain.width;
        const h = rain.height;
        if (w <= 0 || h <= 0)
            return;
        ensureState();

        const push = 1 + 6.5 * rain.drive;
        const stretch = rain.stretchFactor;

        for (let i = 0; i < rain.colState.length; i++) {
            const st = rain.colState[i];
            const item = colPool.itemAt(i);
            if (!item)
                continue;
            st.y += st.speed * push * dt;
            if (st.y - item.height * stretch > h + rain.cell * 2) {
                st.y = -Math.random() * h * 0.55;
                st.speed = (rain.minSpeed + Math.random() * Math.max(0.05, rain.maxSpeed - rain.minSpeed)) * rain.cell * 20.0;
            }
            item.y = st.y - item.height;
        }
    }

    FrameAnimation {
        running: rain.animating && rain.visible && rain.width > 0 && rain.height > 0
        onTriggered: rain.syncVisuals(Math.min(0.05, Math.max(0.001, frameTime)))
    }

    Timer {
        interval: 110
        repeat: true
        running: rain.animating && rain.visible && rain.width > 0 && rain.height > 0
        onTriggered: {
            const count = rain.columnCount;
            if (count <= 0)
                return;
            const batch = Math.max(3, Math.floor(count / 10));
            for (let k = 0; k < batch; k++) {
                const idx = (rain.glyphCursor + k) % count;
                const item = colPool.itemAt(idx);
                if (!item)
                    continue;
                item.headGlyph = rain.randomGlyph();
                if ((idx + rain.glyphCursor) % 3 === 0)
                    item.midText = rain.makeStrip(5);
                if ((idx + rain.glyphCursor) % 5 === 0)
                    item.farText = rain.makeStrip(6);
            }
            rain.glyphCursor = (rain.glyphCursor + batch) % count;
        }
    }

    Repeater {
        id: colPool

        model: rain.columnCount

        Column {
            id: col

            required property int index
            property string farText: rain.makeStrip(6)
            property string midText: rain.makeStrip(5)
            property string headGlyph: rain.randomGlyph()

            x: col.index * rain.cell
            width: rain.cell
            spacing: 0
            transform: Scale {
                yScale: rain.stretchFactor
                origin.y: col.height
            }

            Text {
                width: parent.width
                horizontalAlignment: Text.AlignHCenter
                text: col.farText
                color: "#d0d0d0"
                opacity: rain.farOpacity
                font.family: "JetBrainsMono Nerd Font"
                font.pixelSize: rain.fontSize
                font.weight: Font.Bold
                lineHeight: 1.15
            }

            Text {
                width: parent.width
                horizontalAlignment: Text.AlignHCenter
                text: col.midText
                color: "#dcdcdc"
                opacity: rain.midOpacity
                font.family: "JetBrainsMono Nerd Font"
                font.pixelSize: rain.fontSize
                font.weight: Font.Bold
                lineHeight: 1.15
            }

            Text {
                width: parent.width
                horizontalAlignment: Text.AlignHCenter
                text: col.headGlyph
                color: "#ffffff"
                opacity: rain.headOpacity
                font.family: "JetBrainsMono Nerd Font"
                font.pixelSize: rain.fontSize
                font.weight: Font.Bold
                lineHeight: 1.15
            }
        }
    }
}
