import QtQuick

// SpaceBody is one workspace as a 4D rotating tesseract hypercube with its
// number centered cleanly inside: large, warm, and framed by precessing
// gyroscopic orbital hairlines at center stage, or a compact cool hypercube
// node on the orbital track.
Item {
    id: body

    required property var space
    required property var pose
    required property bool active
    property real breath: 0
    property real bloom: 0
    property real sway: 0
    property real phase: 0
    property color warm: "white"
    property color cool: "white"
    readonly property real core: pose.hold * pose.hold * pose.seen

    readonly property string orbitalRingSprite: "data:image/svg+xml;base64,PHN2ZyB4bWxucz0naHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmcnIHZpZXdCb3g9JzAgMCAyNDAgMjQwJz48Y2lyY2xlIGN4PScxMjAnIGN5PScxMjAnIHI9JzEwMCcgZmlsbD0nbm9uZScgc3Ryb2tlPScjZGVlY2ZmJyBzdHJva2Utb3BhY2l0eT0nMC4xMicgc3Ryb2tlLXdpZHRoPSc1Jy8+PGNpcmNsZSBjeD0nMTIwJyBjeT0nMTIwJyByPScxMDAnIGZpbGw9J25vbmUnIHN0cm9rZT0nI2Y0ZjdmZicgc3Ryb2tlLW9wYWNpdHk9JzAuNzInIHN0cm9rZS13aWR0aD0nMS4xJy8+PC9zdmc+"
    readonly property string scrimSprite: "data:image/svg+xml;base64,PHN2ZyB4bWxucz0naHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmcnIHZpZXdCb3g9JzAgMCAxNjAgMTYwJz48ZGVmcz48cmFkaWFsR3JhZGllbnQgaWQ9J3MnPjxzdG9wIG9mZnNldD0nMCUnIHN0b3AtY29sb3I9JyMwMDAwMDAnIHN0b3Atb3BhY2l0eT0nMC42OCcvPjxzdG9wIG9mZnNldD0nNDUlJyBzdG9wLWNvbG9yPScjMDAwMDAwJyBzdG9wLW9wYWNpdHk9JzAuMzQnLz48c3RvcCBvZmZzZXQ9JzEwMCUnIHN0b3AtY29sb3I9JyMwMDAwMDAnIHN0b3Atb3BhY2l0eT0nMCcvPjwvcmFkaWFsR3JhZGllbnQ+PC9kZWZzPjxjaXJjbGUgY3g9JzgwJyBjeT0nODAnIHI9JzgwJyBmaWxsPSd1cmwoI3MpJy8+PC9zdmc+"

    x: pose.x
    y: pose.y
    z: -pose.depth

    // Soft ambient warm bloom behind the focused workspace hypercube (no hard circle).
    SpaceGlow {
        radius: body.pose.radius * (2.25 + 0.16 * body.breath + 0.55 * body.bloom)
        strength: (0.12 + 0.06 * body.breath + 0.18 * body.bloom) * body.core
        plateau: 0.12
        color: body.warm
    }

    // Two precessing 3D gyroscopic orbital hairlines framing the focused hypercube.
    Item {
        visible: body.core > 0.01
        opacity: body.core * (0.34 + 0.14 * body.breath + 0.42 * body.bloom)
        transform: [
            Scale {
                xScale: body.pose.radius * (1.36 + 0.10 * body.bloom) / 100
                yScale: body.pose.radius * (1.36 + 0.10 * body.bloom) / 100 * (0.42 + 0.16 * Math.sin(body.phase * 0.55 + 0.4))
            },
            Rotation {
                angle: -28 + body.phase * 14 + 10 * body.sway
            }
        ]

        Image {
            x: -120
            y: -120
            width: 240
            height: 240
            source: body.orbitalRingSprite
            sourceSize: Qt.size(512, 512)
            smooth: true
            mipmap: true
            cache: true
        }
    }

    Item {
        visible: body.core > 0.01
        opacity: body.core * (0.28 + 0.14 * (1 - body.breath) + 0.36 * body.bloom)
        transform: [
            Scale {
                xScale: body.pose.radius * (1.52 + 0.12 * body.bloom) / 100
                yScale: body.pose.radius * (1.52 + 0.12 * body.bloom) / 100 * (0.36 + 0.18 * Math.cos(body.phase * 0.43 + 1.1))
            },
            Rotation {
                angle: 54 - body.phase * 11 - 8 * body.sway
            }
        ]

        Image {
            x: -120
            y: -120
            width: 240
            height: 240
            source: body.orbitalRingSprite
            sourceSize: Qt.size(512, 512)
            smooth: true
            mipmap: true
            cache: true
        }
    }

    SpaceSphere {
        opacity: body.pose.seen
        visible: opacity > 0.004
        radius: body.pose.radius
        light: body.pose.light
        glow: body.pose.hold * (1 + 0.45 * body.bloom)
        phase: body.phase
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
