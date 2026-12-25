import QtQuick
import Quickshell
import Quickshell.Io
import Quickshell.Wayland

// OmarchyScreensaver fills every connected screen with the 4D Tesseract
// orrery over music-reactive Matrix rain and borderless floating telemetry.
// It passively watches musica serve for live frames and kicks, never sends
// playback keys, and never starts or stops a musica session.
ShellRoot {
    id: root

    property date now: new Date()
    property bool armed: false
    property int cpu: 0
    property int memory: 0
    property int storage: 0
    property int battery: -1
    property string batteryStatus: "AC"
    property bool onAC: true
    property bool powersaver: false
    property bool animationsEnabled: true
    property int aiWorking: 0
    property int aiTotal: 0

    property var frame: null
    readonly property bool playing: root.frame !== null && root.frame.state === "playing"
    readonly property string trackTitle: root.frame !== null && root.frame.title ? String(root.frame.title) : ""
    property real kick: 0
    property real kickPeak: 0
    property real kickAt: 0
    property bool reached: false
    readonly property string runtimeDir: Quickshell.env("XDG_RUNTIME_DIR") || "/tmp"

    readonly property string timeText: Qt.formatDateTime(now, "HH:mm")
    readonly property string secondsText: Qt.formatDateTime(now, "ss")
    readonly property string dateText: Qt.formatDateTime(now, "ddd dd MMM").toUpperCase()
    readonly property bool batCharging: root.battery >= 0 && root.batteryStatus === "CHARGING"

    function quitIfArmed() {
        if (root.armed)
            Qt.quit();
    }

    function applyStatus(text) {
        try {
            const parsed = JSON.parse(text);
            root.cpu = Number(parsed.cpu || 0);
            root.memory = Number(parsed.memory || 0);
            root.storage = Number(parsed.storage || 0);
            root.battery = parsed.battery === null || parsed.battery === undefined ? -1 : Number(parsed.battery);
            root.batteryStatus = String(parsed.battery_status || "AC");
            root.onAC = parsed.on_ac !== false;
            root.powersaver = parsed.powersaver === true;
            root.animationsEnabled = parsed.animations_enabled !== undefined ? parsed.animations_enabled !== false : (root.onAC && !root.powersaver);
            root.aiWorking = Number(parsed.ai_working || 0);
            root.aiTotal = Number(parsed.ai_total || 0);
        } catch (error) {
            console.warn("Unable to parse screensaver status:", error);
        }
    }

    function attach() {
        socket.connected = true;
    }

    function applyLine(line) {
        let message = null;
        try {
            message = JSON.parse(line);
        } catch (error) {
            root.quiet();
            return;
        }
        if (message.type !== "frame") {
            if (message.type === "ended")
                root.frame = null;
            return;
        }
        frameWait.stop();
        retry.interval = 400;
        root.frame = message;
        root.hit(Number(message.thump) || 0);
    }

    function hit(thump) {
        if (!root.playing)
            return;

        const lift = Math.min(1, Math.max(0, thump) / 0.5);
        if (lift <= root.kick)
            return;

        root.kickPeak = lift;
        root.kickAt = Date.now();
        root.kick = lift;
    }

    // Closing a socket inside its own error handler crashes Quickshell; defer it.
    function quiet() {
        frameWait.stop();
        root.frame = null;
        root.reached = false;
        retry.interval = 2000;
        Qt.callLater(root.drop);
    }

    function drop() {
        socket.connected = false;
        retry.restart();
    }

    Component.onCompleted: root.attach()

    component VitalColumn: Column {
        id: col

        property string label: ""
        property int value: 0
        property bool available: true
        property bool active: false
        property bool charging: false

        width: 56
        spacing: 3
        opacity: col.available ? 1 : 0.38

        Text {
            width: parent.width
            horizontalAlignment: Text.AlignHCenter
            text: col.label
            color: "#707070"
            font.family: "JetBrainsMono Nerd Font"
            font.pixelSize: 9
            font.capitalization: Font.SmallCaps
            font.letterSpacing: 1
        }

        Row {
            anchors.horizontalCenter: parent.horizontalCenter

            Text {
                id: reading

                text: col.available ? String(col.value) : "—"
                color: col.active ? "#ffffff" : "#d8d8d8"
                font.family: "JetBrainsMono Nerd Font"
                font.pixelSize: 15
                font.weight: Font.Bold
                font.features: {
                    "tnum": 1
                }
            }

            Text {
                visible: col.available
                anchors.baseline: reading.baseline
                text: col.charging ? "%+" : "%"
                color: "#707070"
                font.family: "JetBrainsMono Nerd Font"
                font.pixelSize: 9
                font.features: {
                    "tnum": 1
                }
            }
        }

        Item {
            width: 40
            height: 2
            anchors.horizontalCenter: parent.horizontalCenter

            Rectangle {
                anchors.fill: parent
                color: Qt.rgba(1, 1, 1, 0.14)
            }

            Rectangle {
                height: parent.height
                width: col.available ? parent.width * Math.max(0, Math.min(1, col.value / 100)) : 0
                color: col.active ? "#ffffff" : Qt.rgba(1, 1, 1, 0.58)
            }
        }
    }

    Process {
        id: statusLoader

        running: true
        command: [Quickshell.shellDir + "/status.sh"]

        stdout: StdioCollector {
            onStreamFinished: root.applyStatus(this.text)
        }
    }

    Timer {
        interval: 1000
        repeat: true
        running: true
        onTriggered: {
            root.now = new Date();
        }
    }

    Timer {
        interval: 2400
        repeat: true
        running: true
        onTriggered: {
            if (!statusLoader.running)
                statusLoader.running = true;
        }
    }

    Timer {
        interval: 700
        running: true
        onTriggered: root.armed = true
    }

    Socket {
        id: socket

        path: root.runtimeDir + "/musica/control.sock"
        onConnectionStateChanged: {
            if (socket.connected) {
                root.reached = true;
                socket.write("watch\n");
                socket.flush();
                frameWait.restart();
            } else {
                root.reached = false;
                root.frame = null;
                retry.restart();
            }
        }
        onError: root.quiet()

        parser: SplitParser {
            onRead: line => root.applyLine(line)
        }
    }

    Timer {
        id: frameWait

        interval: 3000
        onTriggered: root.quiet()
    }

    Timer {
        id: retry

        interval: 400
        onTriggered: root.attach()
    }

    FrameAnimation {
        running: root.animationsEnabled && root.kick > 0
        onTriggered: {
            const t = Math.min(1, (Date.now() - root.kickAt) / 120);
            root.kick = root.kickPeak * (1 - t) * (1 - t) * (1 + 2 * t);
        }
    }

    Variants {
        model: Quickshell.screens

        delegate: Component {
            PanelWindow {
                id: panel

                required property var modelData

                screen: modelData
                exclusiveZone: 0
                exclusionMode: ExclusionMode.Ignore
                color: "#000000"
                WlrLayershell.layer: WlrLayer.Top
                WlrLayershell.keyboardFocus: WlrKeyboardFocus.Exclusive
                WlrLayershell.namespace: "omarchy-screensaver"

                anchors {
                    top: true
                    bottom: true
                    left: true
                    right: true
                }

                Item {
                    id: surface

                    anchors.fill: parent
                    focus: true
                    Keys.onPressed: (event) => {
                        event.accepted = true;
                        root.quitIfArmed();
                    }
                    Component.onCompleted: forceActiveFocus()

                    Rectangle {
                        anchors.fill: parent
                        color: "#000000"
                    }

                    Image {
                        id: backdrop

                        anchors.fill: parent
                        source: "file://@HOME@/.config/omarchy/current/background"
                        sourceSize.width: Math.max(640, Math.round(surface.width))
                        sourceSize.height: Math.max(360, Math.round(surface.height))
                        fillMode: Image.PreserveAspectCrop
                        asynchronous: true
                        smooth: true
                        cache: false
                        opacity: 0.22

                        SequentialAnimation on opacity {
                            loops: Animation.Infinite
                            running: surface.visible && root.animationsEnabled

                            NumberAnimation {
                                from: 0.16
                                to: 0.28
                                duration: 4800
                                easing.type: Easing.InOutSine
                            }

                            NumberAnimation {
                                from: 0.28
                                to: 0.16
                                duration: 4800
                                easing.type: Easing.InOutSine
                            }
                        }
                    }

                    MatrixRain {
                        id: matrixRain

                        anchors.fill: parent
                        visible: root.animationsEnabled
                        animating: root.animationsEnabled
                        opacity: 0.42
                        cell: 19
                        interval: 48
                        minSpeed: 0.22
                        maxSpeed: 0.76
                        tailRatio: 0.34
                        headAlpha: 0.38
                        tailAlpha: 0.16
                        drive: root.playing ? root.kick : 0
                    }

                    TesseractField {
                        id: tesseractField

                        anchors.fill: parent
                        visible: root.animationsEnabled
                        animating: root.animationsEnabled
                        levels: root.frame !== null ? root.frame.levels : []
                        peaks: root.frame !== null ? root.frame.peaks : []
                        bass: root.frame !== null ? root.frame.bass : 0
                        energy: root.frame !== null ? root.frame.energy : 0
                        kick: root.playing ? root.kick : 0
                        playing: root.playing
                    }

                    CornerTicks {
                        anchors.fill: parent
                        anchors.margins: 26
                        opacity: Math.min(0.65, 0.20 + 0.34 * (root.playing ? root.kick : 0))
                        bar: 38
                        stem: 22
                        thickness: 1
                        tickColor: "#f5f5f5"
                    }

                    // Soft bottom scrim keeps floating typography crisp during bright MatrixRain kicks.
                    Rectangle {
                        anchors.left: parent.left
                        anchors.right: parent.right
                        anchors.bottom: parent.bottom
                        height: 150
                        gradient: Gradient {
                            GradientStop { position: 0.0; color: Qt.rgba(0, 0, 0, 0) }
                            GradientStop { position: 0.55; color: Qt.rgba(0, 0, 0, 0.38) }
                            GradientStop { position: 1.0; color: Qt.rgba(0, 0, 0, 0.72) }
                        }
                    }

                    // Bottom-left floating typographic clock, date, AI activity, and track.
                    Column {
                        anchors.left: parent.left
                        anchors.bottom: parent.bottom
                        anchors.leftMargin: 42
                        anchors.bottomMargin: 38
                        spacing: 6

                        Row {
                            spacing: 2

                            Text {
                                id: clockHours

                                text: root.timeText
                                color: "#ffffff"
                                font.family: "JetBrainsMono Nerd Font"
                                font.pixelSize: 48
                                font.weight: Font.Bold
                                font.features: {
                                    "tnum": 1
                                }
                            }

                            Text {
                                anchors.baseline: clockHours.baseline
                                text: ":" + root.secondsText
                                color: "#707070"
                                font.family: "JetBrainsMono Nerd Font"
                                font.pixelSize: 20
                                font.weight: Font.Bold
                                font.features: {
                                    "tnum": 1
                                }
                            }
                        }

                        Rectangle {
                            width: 112
                            height: 1
                            color: Qt.rgba(1, 1, 1, Math.min(0.9, 0.32 + 0.50 * (root.playing ? root.kick : 0)))
                        }

                        Row {
                            spacing: 12

                            Text {
                                text: root.dateText
                                color: "#8e8e8e"
                                font.family: "JetBrainsMono Nerd Font"
                                font.pixelSize: 11
                                font.weight: Font.Bold
                                font.letterSpacing: 1.2
                            }

                            Text {
                                text: "·"
                                color: "#4a4a4a"
                                font.family: "JetBrainsMono Nerd Font"
                                font.pixelSize: 11
                                font.weight: Font.Bold
                            }

                            Text {
                                text: root.aiWorking > 0 ? "AI " + root.aiWorking + "/" + root.aiTotal : "AI " + root.aiTotal
                                color: root.aiWorking > 0 ? "#ffffff" : "#6a6a6a"
                                font.family: "JetBrainsMono Nerd Font"
                                font.pixelSize: 11
                                font.weight: Font.Bold
                                font.letterSpacing: 1.0
                            }
                        }

                        Text {
                            visible: root.playing && root.trackTitle.length > 0
                            width: Math.min(360, surface.width * 0.36)
                            elide: Text.ElideRight
                            text: "♪  " + root.trackTitle
                            color: "#bdbdbd"
                            font.family: "JetBrainsMono Nerd Font"
                            font.pixelSize: 11
                            font.letterSpacing: 0.6
                        }
                    }

                    // Bottom-right borderless vitals strip matching WorldClock/SystemVitals.
                    Row {
                        id: vitalsRow

                        anchors.right: parent.right
                        anchors.bottom: parent.bottom
                        anchors.rightMargin: 42
                        anchors.bottomMargin: 40
                        spacing: 9

                        VitalColumn {
                            id: cpuCol

                            label: "Cpu"
                            value: root.cpu
                            active: root.cpu >= 70
                        }

                        Rectangle {
                            width: 1
                            height: cpuCol.height
                            color: Qt.rgba(1, 1, 1, 0.15)
                        }

                        VitalColumn {
                            label: "Mem"
                            value: root.memory
                            active: root.memory >= 75
                        }

                        Rectangle {
                            width: 1
                            height: cpuCol.height
                            color: Qt.rgba(1, 1, 1, 0.15)
                        }

                        VitalColumn {
                            label: "Disk"
                            value: root.storage
                            active: root.storage >= 82
                        }

                        Rectangle {
                            width: 1
                            height: cpuCol.height
                            color: Qt.rgba(1, 1, 1, 0.15)
                        }

                        VitalColumn {
                            label: "Bat"
                            value: root.battery >= 0 ? root.battery : 0
                            available: root.battery >= 0
                            active: root.battery >= 0 && root.battery <= 25
                            charging: root.batCharging
                        }
                    }

                    MouseArea {
                        anchors.fill: parent
                        hoverEnabled: true
                        acceptedButtons: Qt.AllButtons
                        cursorShape: Qt.BlankCursor
                        onPositionChanged: root.quitIfArmed()
                        onPressed: root.quitIfArmed()
                        onWheel: root.quitIfArmed()
                    }
                }
            }
        }
    }
}
