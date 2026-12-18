import QtQuick
import Quickshell
import Quickshell.Io
import Quickshell.Wayland
import qs.Commons
import qs.Ui

Item {
    id: root

    property var shell: null
    property var manifest: null
    property bool opened: false
    readonly property int widgetCardGutter: 72
    readonly property int widgetCardMaxWidth: 1280
    readonly property int widgetCardMaxHeight: 820

    property var catalog: ({ keys: [], types: [] })
    property var keys: []
    property var types: []
    property int keyIndex: 0
    property int typeIndex: 0
    property string handMode: "rh"
    property var steps: []
    property int playIndex: 0
    property bool playing: false
    property bool muted: false
    property real pulse: 0
    property string errorText: ""
    property bool ready: false
    readonly property string pluginDir: {
        var dir = "";
        if (root.manifest && root.manifest.__sourceDir)
            dir = String(root.manifest.__sourceDir);
        if (dir.indexOf("file://") === 0)
            dir = dir.slice(7);
        if (!dir) {
            var url = String(Qt.resolvedUrl("."));
            dir = url.indexOf("file://") === 0 ? url.slice(7) : url;
        }
        if (dir.length > 1 && dir.charAt(dir.length - 1) === "/")
            dir = dir.slice(0, -1);
        return dir;
    }
    readonly property var currentKey: keys.length > 0 ? keys[Math.max(0, Math.min(keys.length - 1, keyIndex))] : null
    readonly property var currentType: types.length > 0 ? types[Math.max(0, Math.min(types.length - 1, typeIndex))] : null
    readonly property var currentEntry: root.lookupEntry()
    readonly property var currentStep: steps.length > 0 ? steps[Math.max(0, Math.min(steps.length - 1, playIndex))] : null
    readonly property color ink: Color.menu.text
    readonly property color dim: Color.muted
    readonly property color faint: Qt.rgba(1, 1, 1, 0.14)
    readonly property string fontFamily: Style.font.family
    readonly property var handModes: ["rh", "lh", "both"]

    function lookupEntry() {
        if (!root.currentType || !root.currentKey)
            return null;
        const table = root.currentType.keys || {};
        return table[root.currentKey.id] || null;
    }

    function zipSteps(names, offsets, rh, lh, dir) {
        const steps = [];
        const n = Math.min(names.length, offsets.length, rh.length, lh.length);
        for (let i = 0; i < n; i++) {
            steps.push({
                name: String(names[i] || ""),
                offset: Number(offsets[i] || 0),
                rh: Number(rh[i] || 0),
                lh: Number(lh[i] || 0),
                dir: dir
            });
        }
        return steps;
    }

    function reverseSteps(items) {
        const out = [];
        for (let i = items.length - 1; i >= 0; i--) {
            const step = items[i];
            out.push({
                name: step.name,
                offset: step.offset,
                rh: step.rh,
                lh: step.lh,
                dir: "down"
            });
        }
        return out;
    }

    function rebuildSteps() {
        const entry = root.currentEntry;
        if (!entry) {
            root.steps = [];
            root.playIndex = 0;
            root.playing = false;
            return;
        }
        const up = root.zipSteps(entry.names || [], entry.offsets || [], entry.rh || [], entry.lh || [], "up");
        let down;
        if (entry.descOffsets && entry.descNames)
            down = root.zipSteps(entry.descNames, entry.descOffsets, entry.descRh || [], entry.descLh || [], "down");
        else
            down = root.reverseSteps(up);
        const sequence = up.concat(down.length > 0 ? down.slice(1) : []);
        root.steps = sequence;
        root.playIndex = 0;
        if (root.playing)
            root.playCurrentNote();
    }

    function applyCatalog(payload) {
        const raw = String(payload || "").trim();
        if (!raw) {
            root.errorText = "SCALE DATA FAILED";
            root.ready = false;
            return;
        }
        try {
            const data = JSON.parse(raw);
            root.catalog = data;
            root.keys = data.keys || [];
            root.types = data.types || [];
            root.errorText = "";
            root.ready = root.keys.length > 0 && root.types.length > 0;
            root.rebuildSteps();
            if (root.opened && root.steps.length > 0) {
                root.playing = true;
                root.playCurrentNote();
            }
        } catch (error) {
            root.errorText = "SCALE DATA FAILED";
            root.ready = false;
        }
    }

    function cycleKey(delta) {
        if (root.keys.length === 0)
            return;
        root.keyIndex = (root.keyIndex + delta + root.keys.length) % root.keys.length;
        root.rebuildSteps();
    }

    function cycleType(delta) {
        if (root.types.length === 0)
            return;
        root.typeIndex = (root.typeIndex + delta + root.types.length) % root.types.length;
        root.rebuildSteps();
    }

    function selectKey(index) {
        root.keyIndex = index;
        root.rebuildSteps();
    }

    function selectType(index) {
        root.typeIndex = index;
        root.rebuildSteps();
    }

    function cycleHand() {
        const idx = Math.max(0, root.handModes.indexOf(root.handMode));
        root.handMode = root.handModes[(idx + 1) % root.handModes.length];
    }

    function setHand(mode) {
        root.handMode = mode;
    }

    function togglePlay() {
        if (root.steps.length === 0)
            return;
        root.playing = !root.playing;
        if (root.playing)
            root.playCurrentNote();
    }

    function toggleMute() {
        root.muted = !root.muted;
    }

    function currentMidi() {
        const step = root.currentStep;
        if (!step)
            return -1;
        const tonic = root.currentKey ? Number(root.currentKey.pc || 0) : 0;
        const pc = ((tonic % 12) + 12) % 12;
        return 60 + pc + Number(step.offset || 0);
    }

    function playCurrentNote() {
        const midi = root.currentMidi();
        if (root.muted || midi < 0)
            return;
        root.playMidi(midi);
    }

    function playMidi(midi) {
        if (root.muted || midi < 0 || midi > 127)
            return;
        notePlayer.running = false;
        notePlayer.command = ["/usr/bin/bash", root.pluginDir + "/play-note.sh", String(midi)];
        notePlayer.running = true;
    }

    function advancePlay() {
        if (root.steps.length === 0)
            return;
        root.playIndex = (root.playIndex + 1) % root.steps.length;
        root.playCurrentNote();
    }

    function jumpTo(index) {
        if (index < 0 || index >= root.steps.length)
            return;
        root.playIndex = index;
        root.playCurrentNote();
    }

    function isEscapeKey(event) {
        return event.key === Qt.Key_Escape || (event.key === Qt.Key_BracketLeft && (event.modifiers & Qt.ControlModifier));
    }

    function handleKey(event) {
        if (event.key === Qt.Key_Q || root.isEscapeKey(event)) {
            root.dismiss();
            event.accepted = true;
        } else if (event.key === Qt.Key_Space || event.key === Qt.Key_Return || event.key === Qt.Key_Enter) {
            root.togglePlay();
            event.accepted = true;
        } else if (event.key === Qt.Key_H || event.key === Qt.Key_Left) {
            root.cycleKey(-1);
            event.accepted = true;
        } else if (event.key === Qt.Key_L || event.key === Qt.Key_Right) {
            root.cycleKey(1);
            event.accepted = true;
        } else if (event.key === Qt.Key_K || event.key === Qt.Key_Up) {
            root.cycleType(-1);
            event.accepted = true;
        } else if (event.key === Qt.Key_J || event.key === Qt.Key_Down) {
            root.cycleType(1);
            event.accepted = true;
        } else if (event.key === Qt.Key_Tab) {
            root.cycleHand();
            event.accepted = true;
        } else if (event.key === Qt.Key_R) {
            root.setHand("rh");
            event.accepted = true;
        } else if (event.key === Qt.Key_F) {
            root.setHand("lh");
            event.accepted = true;
        } else if (event.key === Qt.Key_B) {
            root.setHand("both");
            event.accepted = true;
        } else if (event.key === Qt.Key_M) {
            root.toggleMute();
            event.accepted = true;
        } else if (event.key >= Qt.Key_1 && event.key <= Qt.Key_8) {
            const idx = event.key - Qt.Key_1;
            if (idx < root.types.length)
                root.selectType(idx);
            event.accepted = true;
        }
    }

    function titleText() {
        const key = root.currentKey ? String(root.currentKey.label || root.currentKey.id) : "";
        const type = root.currentType ? String(root.currentType.label || "") : "";
        return (key + "  " + type).toUpperCase();
    }

    function handLabel(mode) {
        if (mode === "lh")
            return "LH";
        if (mode === "both")
            return "BOTH";
        return "RH";
    }

    function fingerFor(step) {
        if (!step)
            return "";
        if (root.handMode === "lh")
            return String(step.lh);
        if (root.handMode === "both")
            return String(step.rh) + "/" + String(step.lh);
        return String(step.rh);
    }

    FileView {
        id: scalesFile
        path: root.pluginDir.length > 0 ? (root.pluginDir + "/scales.json") : ""
        watchChanges: true
        printErrors: false
        onLoaded: {
            const body = text();
            if (body && body.length > 0)
                root.applyCatalog(body);
            else
                root.errorText = "SCALE DATA FAILED";
        }
        onLoadFailed: function(error) {
            root.errorText = "SCALE DATA FAILED";
            root.ready = false;
        }
    }

    function open(payloadJson) {
        root.opened = true;
        if (root.steps.length > 0) {
            root.playing = true;
            root.playCurrentNote();
        }
        Qt.callLater(function() {
            if (keyCatcher)
                keyCatcher.forceActiveFocus();
        });
    }

    function close() {
        root.playing = false;
        root.opened = false;
    }

    function dismiss() {
        root.close();
        if (root.shell && typeof root.shell.hide === "function")
            root.shell.hide((root.manifest && root.manifest.id) || "piano-scales");
    }

    function toggle() {
        if (root.opened)
            root.dismiss();
        else
            root.open("{}");
    }

    Process {
        id: notePlayer
        running: false
    }

    Process {
        id: toneWarm
        running: false
    }

    onPluginDirChanged: {
        if (root.pluginDir.length === 0)
            return;
        toneWarm.running = false;
        toneWarm.command = ["/usr/bin/bash", root.pluginDir + "/play-note.sh", "warm"];
        toneWarm.running = true;
    }

    Timer {
        interval: 280
        repeat: true
        running: root.playing
        onTriggered: root.advancePlay()
    }

    Timer {
        interval: 70
        repeat: true
        running: true
        onTriggered: root.pulse = 0.5 + 0.5 * Math.sin(Date.now() / 220)
    }

    PanelWindow {
        id: panel
        visible: root.opened
        exclusiveZone: 0
        color: "transparent"
        exclusionMode: ExclusionMode.Ignore
        WlrLayershell.layer: WlrLayer.Overlay
        WlrLayershell.keyboardFocus: WlrKeyboardFocus.Exclusive
        WlrLayershell.namespace: "piano-scales"

        anchors {
            top: true
            bottom: true
            left: true
            right: true
        }

        Item {
            id: keyCatcher
            anchors.fill: parent
            focus: true
            Keys.priority: Keys.BeforeItem
            Keys.onPressed: (event) => root.handleKey(event)
        }

        Rectangle {
            anchors.fill: parent
            color: Color.menu.scrim
        }

        MatrixRain {
            anchors.fill: parent
            opacity: 0.5
            cell: 19
            interval: 48
            minSpeed: 0.22
            maxSpeed: 0.76
            tailRatio: 0.34
            headAlpha: 0.38
            tailAlpha: 0.16
        }

        Rectangle {
            id: stage
            width: Math.min(parent.width - root.widgetCardGutter, root.widgetCardMaxWidth)
            height: Math.min(parent.height - root.widgetCardGutter, root.widgetCardMaxHeight)
            anchors.centerIn: parent
            color: Qt.rgba(0, 0, 0, 0.58)
            border.width: 1
            border.color: Qt.rgba(1, 1, 1, 0.08)

            CornerTicks {
                anchors.fill: parent
                tickColor: root.ink
            }

            Column {
                anchors.fill: parent
                anchors.margins: 28
                spacing: 16

                Item {
                    width: parent.width
                    height: 44

                    Column {
                        id: brandCol
                        anchors.left: parent.left
                        anchors.verticalCenter: parent.verticalCenter
                        spacing: 2
                        Text {
                            text: "PIANO"
                            color: root.ink
                            font.family: root.fontFamily
                            font.pixelSize: 18
                            font.weight: Font.Bold
                        }
                        Text {
                            text: "SCALES · FINGERINGS"
                            color: root.dim
                            font.family: root.fontFamily
                            font.pixelSize: 10
                            font.weight: Font.Bold
                        }
                    }

                    Row {
                        id: handRow
                        anchors.right: parent.right
                        anchors.verticalCenter: parent.verticalCenter
                        spacing: 8
                        Repeater {
                            model: root.handModes
                            Rectangle {
                                required property var modelData
                                width: 64
                                height: 28
                                color: root.handMode === modelData ? root.ink : "transparent"
                                border.width: 1
                                border.color: Qt.rgba(1, 1, 1, 0.28)
                                Text {
                                    anchors.centerIn: parent
                                    text: root.handLabel(modelData)
                                    color: root.handMode === modelData ? "#111111" : root.ink
                                    font.family: root.fontFamily
                                    font.pixelSize: 11
                                    font.weight: Font.Bold
                                }
                                MouseArea {
                                    anchors.fill: parent
                                    onClicked: root.setHand(modelData)
                                }
                            }
                        }
                    }

                    Text {
                        anchors.left: brandCol.right
                        anchors.leftMargin: 42
                        anchors.right: handRow.left
                        anchors.rightMargin: 18
                        anchors.verticalCenter: parent.verticalCenter
                        text: root.errorText.length > 0 ? root.errorText : root.titleText()
                        color: root.ink
                        font.family: root.fontFamily
                        font.pixelSize: 22
                        font.weight: Font.Bold
                        elide: Text.ElideRight
                    }
                }

                Row {
                    spacing: 8
                    Repeater {
                        model: root.types
                        Rectangle {
                            required property int index
                            required property var modelData
                            height: 28
                            width: typeLabel.implicitWidth + 18
                            color: root.typeIndex === index ? root.ink : "transparent"
                            border.width: 1
                            border.color: Qt.rgba(1, 1, 1, 0.22)
                            Text {
                                id: typeLabel
                                anchors.centerIn: parent
                                text: String(modelData.label || "").toUpperCase()
                                color: root.typeIndex === index ? "#111111" : root.dim
                                font.family: root.fontFamily
                                font.pixelSize: 10
                                font.weight: Font.Bold
                            }
                            MouseArea {
                                anchors.fill: parent
                                onClicked: root.selectType(index)
                            }
                        }
                    }
                }

                Row {
                    spacing: 6
                    Repeater {
                        model: root.keys
                        Rectangle {
                            required property int index
                            required property var modelData
                            width: 46
                            height: 36
                            color: root.keyIndex === index ? root.ink : "transparent"
                            border.width: 1
                            border.color: Qt.rgba(1, 1, 1, root.keyIndex === index ? 0.9 : 0.18)
                            Text {
                                anchors.centerIn: parent
                                text: String(modelData.label || modelData.id)
                                color: root.keyIndex === index ? "#111111" : root.ink
                                font.family: root.fontFamily
                                font.pixelSize: 13
                                font.weight: Font.Bold
                            }
                            MouseArea {
                                anchors.fill: parent
                                onClicked: root.selectKey(index)
                            }
                        }
                    }
                }

                PianoKeyboard {
                    id: keyboard
                    width: parent.width
                    height: 360
                    tonicPc: root.currentKey ? Number(root.currentKey.pc || 0) : 0
                    steps: root.steps
                    playIndex: root.playIndex
                    handMode: root.handMode
                    playing: root.playing
                    pulse: root.pulse
                    onStepClicked: (index) => root.jumpTo(index)
                }

                Item {
                    width: parent.width
                    height: 72

                    Row {
                        id: strip
                        spacing: 4
                        height: parent.height
                        x: Math.min(0, (parent.width - width) / 2)

                        Repeater {
                            model: root.steps
                            Rectangle {
                                required property int index
                                required property var modelData
                                width: 34
                                height: 64
                                color: index === root.playIndex ? root.ink : Qt.rgba(1, 1, 1, 0.05)
                                border.width: 1
                                border.color: Qt.rgba(1, 1, 1, index === root.playIndex ? 1 : 0.12)

                                Column {
                                    anchors.centerIn: parent
                                    spacing: 2
                                    Text {
                                        anchors.horizontalCenter: parent.horizontalCenter
                                        text: root.fingerFor(modelData)
                                        color: index === root.playIndex ? "#111111" : root.ink
                                        font.family: root.fontFamily
                                        font.pixelSize: 13
                                        font.weight: Font.Bold
                                    }
                                    Text {
                                        anchors.horizontalCenter: parent.horizontalCenter
                                        text: String(modelData.name || "")
                                        color: index === root.playIndex ? "#111111" : root.dim
                                        font.family: root.fontFamily
                                        font.pixelSize: 8
                                    }
                                }

                                MouseArea {
                                    anchors.fill: parent
                                    onClicked: root.jumpTo(index)
                                }
                            }
                        }
                    }
                }

                Row {
                    width: parent.width
                    spacing: 22
                    Text {
                        text: root.playing ? "SPACE PAUSE" : "SPACE PLAY"
                        color: root.ink
                        font.family: root.fontFamily
                        font.pixelSize: 10
                        font.weight: Font.Bold
                    }
                    Text {
                        text: root.muted ? "M SOUND OFF" : "M MUTE"
                        color: root.muted ? root.ink : root.dim
                        font.family: root.fontFamily
                        font.pixelSize: 10
                        font.weight: Font.Bold
                    }
                    Text {
                        text: "H/L KEY   J/K SCALE   TAB HAND   ESC CLOSE"
                        color: root.dim
                        font.family: root.fontFamily
                        font.pixelSize: 10
                        font.weight: Font.Bold
                    }
                    Text {
                        visible: root.currentStep !== null
                        text: root.currentStep ? ((root.currentStep.dir || "up").toUpperCase() + "  " + root.currentStep.name + "  " + root.fingerFor(root.currentStep)) : ""
                        color: root.ink
                        font.family: root.fontFamily
                        font.pixelSize: 10
                        font.weight: Font.Bold
                    }
                }
            }
        }
    }
}
