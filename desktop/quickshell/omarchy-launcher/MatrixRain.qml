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
    // How hard music pushes the rain, from 0 to 1. Musica sets it from its
    // kick, which lasts about two ticks: a whole one throws every drop
    // forward by several cells, stretches the tails to more than twice
    // their length, and brightens heads and tails, so the columns streak,
    // and the rain is back at its own pace once the kick is gone.
    property real drive: 0
    // How many cells long a drop's tail is, stretched while music pushes.
    readonly property int tailCells: Math.max(2, Math.ceil(height / cell * tailRatio * (1 + 1.4 * drive)))
    property int tick: 0
    property var drops: []
    property var speeds: []
    property var offsets: []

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
        running: rain.visible && rain.width > 0 && rain.height > 0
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
        const tail = tailCells;
        const push = 1 + 8 * drive;
        const head = Math.min(1, headAlpha * (1 + 1.6 * drive));
        const trail = Math.min(1, tailAlpha * (1 + 1.4 * drive));
        ctx.reset();
        ctx.clearRect(0, 0, w, h);
        ctx.textAlign = "center";
        ctx.textBaseline = "middle";
        ctx.font = "700 " + leadSize + "px JetBrainsMono Nerd Font, monospace";

        for (let column = 0; column < drops.length; column++) {
            const x = column * cell + cell * 0.5;
            drops[column] += speeds[column] * push;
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
                const alpha = step === 0 ? head : trail * fade * fade;
                ctx.fillStyle = step === 0 ? "rgba(255, 255, 255, " + head.toFixed(3) + ")" : "rgba(210, 210, 210, " + alpha.toFixed(3) + ")";
                ctx.fillText(glyphs.charAt(index), x, y);
            }
        }
    }
}
