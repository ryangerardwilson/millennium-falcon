import QtQuick

// SpaceBody is one workspace as a clean floating 4D rotating tesseract
// hypercube with its number centered inside: large and warm at center stage,
// compact and cool on either side, rotating directionally through 4D as the
// workspace selection moves, with no planetary spheres or orbital rings.
Item {
    id: body

    required property var space
    required property var pose
    required property bool active
    property real breath: 0
    property real bloom: 0
    property real sway: 0
    property real phase: 0
    property real turn: 0
    property color warm: "white"
    property color cool: "white"
    readonly property real core: pose.hold * pose.hold * pose.seen

    readonly property string scrimSprite: "data:image/svg+xml;base64,PHN2ZyB4bWxucz0naHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmcnIHZpZXdCb3g9JzAgMCAxNjAgMTYwJz48ZGVmcz48cmFkaWFsR3JhZGllbnQgaWQ9J3MnPjxzdG9wIG9mZnNldD0nMCUnIHN0b3AtY29sb3I9JyMwMDAwMDAnIHN0b3Atb3BhY2l0eT0nMC42OCcvPjxzdG9wIG9mZnNldD0nNDUlJyBzdG9wLWNvbG9yPScjMDAwMDAwJyBzdG9wLW9wYWNpdHk9JzAuMzQnLz48c3RvcCBvZmZzZXQ9JzEwMCUnIHN0b3AtY29sb3I9JyMwMDAwMDAnIHN0b3Atb3BhY2l0eT0nMCcvPjwvcmFkaWFsR3JhZGllbnQ+PC9kZWZzPjxjaXJjbGUgY3g9JzgwJyBjeT0nODAnIHI9JzgwJyBmaWxsPSd1cmwoI3MpJy8+PC9zdmc+"

    x: pose.x
    y: pose.y
    z: -pose.depth

    // Soft ambient warm bloom behind the focused workspace hypercube.
    SpaceGlow {
        radius: body.pose.radius * (2.25 + 0.16 * body.breath + 0.55 * body.bloom)
        strength: (0.12 + 0.06 * body.breath + 0.18 * body.bloom) * body.core
        plateau: 0.12
        color: body.warm
    }

    SpaceSphere {
        opacity: body.pose.seen
        visible: opacity > 0.004
        radius: body.pose.radius
        light: body.pose.light
        glow: body.pose.hold * (1 + 0.45 * body.bloom)
        phase: body.phase
        turn: body.turn
        seed: (Number(body.space.id) || 1) * 1.17
        core: body.warm
        rim: body.cool

        // Soft edge-free scrim strictly behind the workspace number so it stays
        // legible over bright windows in clear-void follow mode.
        Image {
            anchors.centerIn: parent
            width: 156
            height: 156
            source: body.scrimSprite
            sourceSize: Qt.size(160, 160)
            opacity: 0.72
            smooth: true
            cache: true
        }

        Text {
            anchors.centerIn: parent
            width: 172
            horizontalAlignment: Text.AlignHCenter
            text: String(body.space.name || body.space.id)
            textFormat: Text.PlainText
            renderType: Text.CurveRendering
            elide: Text.ElideRight
            maximumLineCount: 1
            color: Qt.rgba(1, 1, 1, 0.58 + 0.42 * body.pose.light)
            font.family: "JetBrainsMono Nerd Font"
            font.pixelSize: 74
            font.weight: Font.Bold
        }

        // Geometric diamond active workspace marker.
        Rectangle {
            readonly property real size: Math.max(12, 5 * 100 / Math.max(1, body.pose.radius))

            visible: body.active
            x: 168 - size / 2
            y: 30 - size / 2
            width: size
            height: size
            rotation: 45
            antialiasing: true
            color: "#ffffff"
            opacity: 0.55 + 0.45 * body.pose.light
        }
    }
}
