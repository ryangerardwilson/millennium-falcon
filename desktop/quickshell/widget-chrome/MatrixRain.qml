import QtQuick

Canvas {
    id: rain

    property string glyphs: "01ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
    property int cell: 18
    property int interval: 42
    property real minSpeed: 0.34
    property real maxSpeed: 1.12
    property real tailRatio: 0.42
    property real headAlpha: 0.76
    property real tailAlpha: 0.38
    property int tick: 0
    property var drops: []
    property var speeds: []
    property var offsets: []
    property real holeX: 0
    property real holeY: 0
    property real holeW: 0
    property real holeH: 0
    property bool animating: true

    antialiasing: false

    function resetColumns() {
        drops = [];
        speeds = [];
        offsets = [];
    }

    function ensureColumns() {
        const count = Math.max(1, Math.ceil(width / cell) + 2);
        if (drops.length === count)
            return;

        drops = [];
        speeds = [];
        offsets = [];
        for (let i = 0; i < count; i++) {
            drops.push(-Math.random() * Math.max(6, height / cell));
            speeds.push(minSpeed + Math.random() * Math.max(0.01, maxSpeed - minSpeed));
            offsets.push(Math.floor(Math.random() * glyphs.length));
        }
    }

    onWidthChanged: resetColumns()
    onHeightChanged: resetColumns()

    Timer {
        interval: rain.interval
        repeat: true
        running: rain.animating && rain.visible && rain.width > 0 && rain.height > 0
        onTriggered: {
            rain.tick += 1;
            rain.requestPaint();
        }
    }

    onPaint: {
        ensureColumns();

        const ctx = getContext("2d");
        const w = width;
        const h = height;
        const leadSize = Math.max(7, cell - 3);
        const tail = Math.max(2, Math.ceil(h / cell * tailRatio));
        ctx.reset();
        ctx.clearRect(0, 0, w, h);
        ctx.textAlign = "center";
        ctx.textBaseline = "middle";
        ctx.font = "700 " + leadSize + "px JetBrainsMono Nerd Font, monospace";

        for (let column = 0; column < drops.length; column++) {
            const x = column * cell + cell * 0.5;
            drops[column] += speeds[column];
            if (drops[column] * cell > h + tail * cell) {
                drops[column] = -Math.random() * 18;
                speeds[column] = minSpeed + Math.random() * Math.max(0.01, maxSpeed - minSpeed);
                offsets[column] = Math.floor(Math.random() * glyphs.length);
            }

            for (let step = 0; step < tail; step++) {
                const y = (drops[column] - step) * cell;
                if (y < -cell || y > h + cell)
                    continue;

                const index = (offsets[column] + column * 11 + step * 17 + Math.floor(tick / 4)) % glyphs.length;
                const fade = Math.max(0, 1 - step / tail);
                const alpha = step === 0 ? headAlpha : tailAlpha * fade * fade;
                ctx.fillStyle = step === 0 ? "rgba(255, 255, 255, " + headAlpha.toFixed(3) + ")" : "rgba(210, 210, 210, " + alpha.toFixed(3) + ")";
                ctx.fillText(glyphs.charAt(index), x, y);
            }
        }

        if (holeW > 0 && holeH > 0)
            ctx.clearRect(holeX, holeY, holeW, holeH);
    }
}
