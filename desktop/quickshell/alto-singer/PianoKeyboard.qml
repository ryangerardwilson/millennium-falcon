import QtQuick

Item {
    id: piano

    property int tonicPc: 0
    property var steps: []
    property int playIndex: -1
    property string handMode: "rh"
    property bool playing: false
    property real pulse: 0
    property int geomToken: 0
    property var whiteKeys: []
    property var blackKeys: []
    readonly property var activeStep: (playIndex >= 0 && playIndex < steps.length) ? steps[playIndex] : null
    property real whiteW: 28
    property real whiteH: 180
    property real keyboardY: 58
    property real keyboardH: 188
    readonly property int startMidi: 53
    readonly property int endMidi: 77
    readonly property color ink: "#ffffff"
    readonly property color dim: "#8a8a8a"
    readonly property color faint: Qt.rgba(1, 1, 1, 0.14)

    signal stepClicked(int index)

    function isBlackMidi(midi) {
        const pc = ((midi % 12) + 12) % 12;
        return pc === 1 || pc === 3 || pc === 6 || pc === 8 || pc === 10;
    }

    function midiOf(step) {
        if (!step)
            return -1;
        const midi = Number(step.midi || 0);
        if (midi > 0)
            return midi;
        return piano.startMidi + Number(step.offset || 0);
    }

    function midiForOffset(offset) {
        return piano.startMidi + offset;
    }

    function stepIndexForMidi(midi) {
        for (let i = 0; i < piano.steps.length; i++) {
            if (piano.midiOf(piano.steps[i]) === midi)
                return i;
        }
        return -1;
    }

    function inScale(midi) {
        return piano.stepIndexForMidi(midi) >= 0;
    }

    function currentMidi() {
        return piano.midiOf(piano.activeStep);
    }

    function keyCenterX(midi) {
        const whites = piano.whiteKeys;
        for (let i = 0; i < whites.length; i++) {
            if (whites[i].midi === midi)
                return whites[i].x + piano.whiteW * 0.5;
        }
        const blacks = piano.blackKeys;
        for (let i = 0; i < blacks.length; i++) {
            if (blacks[i].midi === midi)
                return blacks[i].x + blacks[i].w * 0.5;
        }
        return piano.width * 0.5;
    }

    function rebuild() {
        const start = piano.startMidi;
        const end = piano.endMidi;
        const whites = [];
        const blacks = [];
        for (let midi = start; midi <= end; midi++) {
            if (!piano.isBlackMidi(midi))
                whites.push({ midi: midi, pc: ((midi % 12) + 12) % 12 });
        }
        const count = Math.max(1, whites.length);
        const w = piano.width / count;
        piano.whiteW = w;
        piano.whiteH = Math.max(132, Math.min(210, piano.height * 0.58));
        piano.keyboardY = Math.max(52, piano.height * 0.18);
        piano.keyboardH = piano.whiteH;
        for (let i = 0; i < whites.length; i++) {
            whites[i].x = i * w;
            whites[i].w = w - 1;
        }
        for (let i = 0; i < whites.length; i++) {
            const midi = whites[i].midi;
            if (midi >= end)
                continue;
            if (!piano.isBlackMidi(midi + 1))
                continue;
            const bw = w * 0.62;
            blacks.push({
                midi: midi + 1,
                pc: ((midi + 1) % 12 + 12) % 12,
                x: whites[i].x + w - bw * 0.5,
                w: bw,
                h: piano.whiteH * 0.62
            });
        }
        piano.whiteKeys = whites;
        piano.blackKeys = blacks;
        piano.geomToken += 1;
    }

    function fingerX(hand, finger, keyX) {
        const span = Math.max(18, piano.whiteW * 0.78);
        if (hand === "rh")
            return keyX + (finger - piano.activeFinger(hand)) * span;
        return keyX + (piano.activeFinger(hand) - finger) * span;
    }

    function activeFinger(hand) {
        if (!piano.activeStep)
            return hand === "rh" ? 1 : 5;
        const value = hand === "rh" ? piano.activeStep.rh : piano.activeStep.lh;
        const n = Number(value);
        return n >= 1 && n <= 5 ? n : 1;
    }

    function showHand(hand) {
        return piano.handMode === "both" || piano.handMode === hand;
    }

    onTonicPcChanged: rebuild()
    onWidthChanged: rebuild()
    onHeightChanged: rebuild()
    onStepsChanged: rebuild()
    Component.onCompleted: rebuild()

    Repeater {
        model: piano.geomToken > 0 ? piano.whiteKeys : []

        Rectangle {
            required property var modelData
            x: modelData.x
            y: piano.keyboardY
            width: modelData.w
            height: piano.whiteH
            color: {
                const midi = modelData.midi;
                if (midi === piano.currentMidi())
                    return "#ffffff";
                if (piano.inScale(midi))
                    return Qt.rgba(1, 1, 1, 0.82);
                return Qt.rgba(1, 1, 1, 0.07);
            }
            border.width: 1
            border.color: modelData.midi === piano.currentMidi() ? "#ffffff" : piano.faint
            opacity: modelData.midi === piano.currentMidi() ? 1 : 0.96

            Rectangle {
                anchors.left: parent.left
                anchors.right: parent.right
                anchors.top: parent.top
                height: 3
                visible: parent.modelData.midi === piano.currentMidi()
                color: "#ffffff"
            }

            Text {
                anchors.horizontalCenter: parent.horizontalCenter
                anchors.bottom: parent.bottom
                anchors.bottomMargin: 10
                text: piano.showHand("lh") && piano.inScale(parent.modelData.midi) ? String(piano.steps[Math.max(0, piano.stepIndexForMidi(parent.modelData.midi))].lh || "") : ""
                color: parent.modelData.midi === piano.currentMidi() ? "#111111" : piano.ink
                font.family: "JetBrainsMono Nerd Font"
                font.pixelSize: 13
                font.weight: Font.Bold
                visible: !piano.isBlackMidi(parent.modelData.midi) && piano.showHand("lh") && piano.inScale(parent.modelData.midi)
            }

            Text {
                anchors.horizontalCenter: parent.horizontalCenter
                anchors.top: parent.top
                anchors.topMargin: piano.whiteH * 0.64
                text: piano.showHand("rh") && piano.inScale(parent.modelData.midi) && !piano.isBlackMidi(parent.modelData.midi) ? String(piano.steps[Math.max(0, piano.stepIndexForMidi(parent.modelData.midi))].rh || "") : ""
                color: parent.modelData.midi === piano.currentMidi() ? "#111111" : piano.ink
                font.family: "JetBrainsMono Nerd Font"
                font.pixelSize: 16
                font.weight: Font.Bold
                visible: piano.showHand("rh") && piano.inScale(parent.modelData.midi) && !piano.isBlackMidi(parent.modelData.midi)
            }

            MouseArea {
                anchors.fill: parent
                onClicked: {
                    const idx = piano.stepIndexForMidi(modelData.midi);
                    if (idx >= 0)
                        piano.stepClicked(idx);
                }
            }
        }
    }

    Repeater {
        model: piano.geomToken > 0 ? piano.blackKeys : []

        Rectangle {
            required property var modelData
            x: modelData.x
            y: piano.keyboardY
            width: modelData.w
            height: modelData.h
            z: 4
            color: {
                const midi = modelData.midi;
                if (midi === piano.currentMidi())
                    return "#f5f5f5";
                if (piano.inScale(midi))
                    return "#c8c8c8";
                return "#0a0a0a";
            }
            border.width: 1
            border.color: Qt.rgba(1, 1, 1, 0.22)

            Rectangle {
                anchors.left: parent.left
                anchors.right: parent.right
                anchors.top: parent.top
                height: 4
                color: Qt.rgba(1, 1, 1, parent.modelData.midi === piano.currentMidi() || piano.inScale(parent.modelData.midi) ? 0.55 : 0.12)
            }

            Column {
                anchors.horizontalCenter: parent.horizontalCenter
                anchors.bottom: parent.bottom
                anchors.bottomMargin: 8
                spacing: 2

                Text {
                    anchors.horizontalCenter: parent.horizontalCenter
                    visible: piano.showHand("rh") && piano.inScale(modelData.midi)
                    text: piano.inScale(modelData.midi) ? String(piano.steps[Math.max(0, piano.stepIndexForMidi(modelData.midi))].rh || "") : ""
                    color: (modelData.midi === piano.currentMidi() || piano.inScale(modelData.midi)) ? "#111111" : piano.ink
                    font.family: "JetBrainsMono Nerd Font"
                    font.pixelSize: 12
                    font.weight: Font.Bold
                }

                Text {
                    anchors.horizontalCenter: parent.horizontalCenter
                    visible: piano.showHand("lh") && piano.inScale(modelData.midi)
                    text: piano.inScale(modelData.midi) ? String(piano.steps[Math.max(0, piano.stepIndexForMidi(modelData.midi))].lh || "") : ""
                    color: (modelData.midi === piano.currentMidi() || piano.inScale(modelData.midi)) ? "#111111" : piano.dim
                    font.family: "JetBrainsMono Nerd Font"
                    font.pixelSize: 10
                    font.weight: Font.Bold
                }
            }

            MouseArea {
                anchors.fill: parent
                onClicked: {
                    const idx = piano.stepIndexForMidi(modelData.midi);
                    if (idx >= 0)
                        piano.stepClicked(idx);
                }
            }
        }
    }

    Item {
        id: rhHand
        visible: piano.showHand("rh") && piano.activeStep
        y: Math.max(0, piano.keyboardY - 48)
        height: 44
        width: parent.width
        z: 6

        Repeater {
            model: 5
            Rectangle {
                required property int index
                width: Math.max(16, piano.whiteW * 0.52)
                height: index === piano.activeFinger("rh") - 1 ? 38 : 26
                radius: width * 0.5
                y: index === piano.activeFinger("rh") - 1 ? 0 : 10
                x: piano.fingerX("rh", index + 1, piano.keyCenterX(piano.currentMidi())) - width * 0.5
                color: index === piano.activeFinger("rh") - 1 ? piano.ink : Qt.rgba(1, 1, 1, 0.16)
                border.width: 1
                border.color: Qt.rgba(1, 1, 1, 0.4)
                opacity: index === piano.activeFinger("rh") - 1 ? 0.88 + piano.pulse * 0.12 : 0.7
                Behavior on x { NumberAnimation { duration: 170; easing.type: Easing.OutCubic } }
                Behavior on height { NumberAnimation { duration: 120 } }

                Text {
                    anchors.centerIn: parent
                    text: String(index + 1)
                    color: index === piano.activeFinger("rh") - 1 ? "#111111" : piano.ink
                    font.family: "JetBrainsMono Nerd Font"
                    font.pixelSize: 11
                    font.weight: Font.Bold
                }
            }
        }
    }

    Item {
        id: lhHand
        visible: piano.showHand("lh") && piano.activeStep
        y: piano.keyboardY + piano.whiteH + 8
        height: 44
        width: parent.width
        z: 6

        Repeater {
            model: 5
            Rectangle {
                required property int index
                width: Math.max(16, piano.whiteW * 0.52)
                height: index === piano.activeFinger("lh") - 1 ? 38 : 26
                radius: width * 0.5
                y: index === piano.activeFinger("lh") - 1 ? 0 : 10
                x: piano.fingerX("lh", index + 1, piano.keyCenterX(piano.currentMidi())) - width * 0.5
                color: index === piano.activeFinger("lh") - 1 ? piano.ink : Qt.rgba(1, 1, 1, 0.16)
                border.width: 1
                border.color: Qt.rgba(1, 1, 1, 0.4)
                opacity: index === piano.activeFinger("lh") - 1 ? 0.88 + piano.pulse * 0.12 : 0.7
                Behavior on x { NumberAnimation { duration: 170; easing.type: Easing.OutCubic } }

                Text {
                    anchors.centerIn: parent
                    text: String(index + 1)
                    color: index === piano.activeFinger("lh") - 1 ? "#111111" : piano.ink
                    font.family: "JetBrainsMono Nerd Font"
                    font.pixelSize: 11
                    font.weight: Font.Bold
                }
            }
        }
    }

    Text {
        anchors.left: parent.left
        y: Math.max(8, piano.keyboardY - 72)
        text: piano.showHand("rh") ? "RH" : ""
        color: piano.dim
        font.family: "JetBrainsMono Nerd Font"
        font.pixelSize: 11
        font.weight: Font.Bold
        visible: piano.showHand("rh")
    }

    Text {
        anchors.left: parent.left
        y: piano.keyboardY + piano.whiteH + 18
        text: piano.showHand("lh") ? "LH" : ""
        color: piano.dim
        font.family: "JetBrainsMono Nerd Font"
        font.pixelSize: 11
        font.weight: Font.Bold
        visible: piano.showHand("lh")
    }
}
