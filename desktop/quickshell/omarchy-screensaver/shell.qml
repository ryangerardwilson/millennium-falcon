import QtQuick
import Quickshell
import Quickshell.Io
import Quickshell.Wayland

ShellRoot {
    id: root

    property date now: new Date()
    property bool armed: false
    property int cpu: 0
    property int memory: 0
    property int storage: 0
    property int battery: -1
    property string batteryStatus: "AC"
    property int aiWorking: 0
    property int aiTotal: 0
    readonly property string timeText: Qt.formatDateTime(now, "HH:mm")
    readonly property string dateText: Qt.formatDateTime(now, "ddd dd MMM").toUpperCase()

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
            root.aiWorking = Number(parsed.ai_working || 0);
            root.aiTotal = Number(parsed.ai_total || 0);
        } catch (error) {
            console.warn("Unable to parse screensaver status:", error);
        }
    }

    component Meter: Item {
        id: meter

        property string label: ""
        property int value: 0
        property bool active: false
        property real size: 78

        width: size
        height: size

        Canvas {
            id: meterCanvas

            anchors.fill: parent
            antialiasing: true
            onPaint: {
                const ctx = getContext("2d");
                const center = width / 2;
                const radius = width / 2 - 5;
                const progress = Math.max(0, Math.min(1, meter.value / 100));
                ctx.reset();
                ctx.lineCap = "round";
                ctx.lineWidth = 3;
                ctx.strokeStyle = "rgba(255, 255, 255, 0.16)";
                ctx.beginPath();
                ctx.arc(center, center, radius, 0, Math.PI * 2);
                ctx.stroke();
                ctx.strokeStyle = meter.active ? "rgba(255, 255, 255, 1)" : "rgba(255, 255, 255, 0.68)";
                ctx.beginPath();
                ctx.arc(center, center, radius, -Math.PI / 2, -Math.PI / 2 + Math.PI * 2 * progress);
                ctx.stroke();
            }

            Connections {
                function onValueChanged() {
                    meterCanvas.requestPaint();
                }

                function onActiveChanged() {
                    meterCanvas.requestPaint();
                }

                target: meter
            }

        }

        Text {
            anchors.centerIn: parent
            text: meter.label
            color: meter.active ? "#ffffff" : "#bdbdbd"
            font.family: "JetBrainsMono Nerd Font"
            font.pixelSize: 11
            font.weight: Font.Bold
        }

        Text {
            anchors.horizontalCenter: parent.horizontalCenter
            anchors.top: parent.verticalCenter
            anchors.topMargin: 12
            text: meter.value >= 0 ? String(meter.value) : "--"
            color: "#707070"
            font.family: "JetBrainsMono Nerd Font"
            font.pixelSize: 9
            font.weight: Font.Bold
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

    PanelWindow {
        id: panel

        exclusiveZone: 0
        color: "transparent"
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

            anchors {
                top: parent.top
                bottom: parent.bottom
                left: parent.left
                right: parent.right
                topMargin: 12
            }
            focus: true
            Keys.onPressed: (event) => {
                event.accepted = true;
                root.quitIfArmed();
            }
            Component.onCompleted: forceActiveFocus()

            Image {
                anchors.fill: parent
                source: "file://@HOME@/.config/omarchy/current/background"
                fillMode: Image.PreserveAspectCrop
                asynchronous: true
                smooth: true
                cache: false
            }

            Rectangle {
                anchors.fill: parent
                color: Qt.rgba(0, 0, 0, 0.66)
            }

            MatrixRain {
                id: matrixRain

                anchors.fill: parent
                opacity: 0.28
                cell: 19
                interval: 48
                minSpeed: 0.22
                maxSpeed: 0.76
                tailRatio: 0.34
                headAlpha: 0.38
                tailAlpha: 0.16

            }

            Rectangle {
                id: centralPlate

                width: Math.min(parent.width, parent.height) * 0.52
                height: width
                radius: width / 2
                anchors.centerIn: parent
                color: Qt.rgba(0, 0, 0, 0.62)
                border.color: Qt.rgba(1, 1, 1, 0.09)
                border.width: 1
            }

            Canvas {
                id: clockFace

                width: centralPlate.width
                height: width
                anchors.centerIn: centralPlate
                antialiasing: true
                onPaint: {
                    const ctx = getContext("2d");
                    const center = width / 2;
                    const outer = width / 2 - 10;
                    const inner = outer - 24;
                    ctx.reset();
                    ctx.lineCap = "round";
                    ctx.strokeStyle = "rgba(255, 255, 255, 0.11)";
                    ctx.lineWidth = 2;
                    ctx.beginPath();
                    ctx.arc(center, center, outer, 0, Math.PI * 2);
                    ctx.stroke();
                    ctx.strokeStyle = "rgba(255, 255, 255, 0.18)";
                    ctx.lineWidth = 1;
                    for (let i = 0; i < 60; i += 5) {
                        const angle = -Math.PI / 2 + (Math.PI * 2 * i) / 60;
                        ctx.beginPath();
                        ctx.moveTo(center + Math.cos(angle) * inner, center + Math.sin(angle) * inner);
                        ctx.lineTo(center + Math.cos(angle) * (inner + 9), center + Math.sin(angle) * (inner + 9));
                        ctx.stroke();
                    }
                }

            }

            Item {
                id: secondSweep

                property date startedAt: new Date()
                property real startAngle: (startedAt.getSeconds() + startedAt.getMilliseconds() / 1000) * 6

                width: clockFace.width
                height: width
                anchors.centerIn: clockFace
                rotation: startAngle
                layer.enabled: true
                layer.smooth: true

                Rectangle {
                    width: 3
                    height: Math.max(18, parent.width * 0.055)
                    radius: width / 2
                    anchors.horizontalCenter: parent.horizontalCenter
                    y: 15
                    color: Qt.rgba(1, 1, 1, 0.46)
                }

                Rectangle {
                    width: 7
                    height: width
                    radius: width / 2
                    anchors.horizontalCenter: parent.horizontalCenter
                    y: 8
                    color: Qt.rgba(1, 1, 1, 0.82)
                }

                RotationAnimator on rotation {
                    from: secondSweep.startAngle
                    to: secondSweep.startAngle + 360
                    duration: 60000
                    loops: Animation.Infinite
                    running: true
                    easing.type: Easing.Linear
                }

            }

            Column {
                anchors.centerIn: centralPlate
                spacing: 8

                Text {
                    width: centralPlate.width * 0.7
                    horizontalAlignment: Text.AlignHCenter
                    text: root.timeText
                    color: "#ffffff"
                    font.family: "JetBrainsMono Nerd Font"
                    font.pixelSize: Math.max(52, Math.min(118, centralPlate.width * 0.2))
                    font.weight: Font.Bold
                }

                Rectangle {
                    width: 90
                    height: 2
                    anchors.horizontalCenter: parent.horizontalCenter
                    color: Qt.rgba(1, 1, 1, 0.76)
                }

                Text {
                    width: centralPlate.width * 0.7
                    horizontalAlignment: Text.AlignHCenter
                    text: root.dateText
                    color: "#8e8e8e"
                    font.family: "JetBrainsMono Nerd Font"
                    font.pixelSize: 13
                    font.weight: Font.Bold
                }

                Text {
                    width: centralPlate.width * 0.7
                    horizontalAlignment: Text.AlignHCenter
                    text: root.aiWorking > 0 ? "AI " + root.aiWorking + "/" + root.aiTotal : "AI " + root.aiTotal
                    color: root.aiWorking > 0 ? "#ffffff" : "#5f5f5f"
                    font.family: "JetBrainsMono Nerd Font"
                    font.pixelSize: 11
                    font.weight: Font.Bold
                }

            }

            Row {
                spacing: 28
                anchors.horizontalCenter: parent.horizontalCenter
                anchors.bottom: parent.bottom
                anchors.bottomMargin: Math.max(44, parent.height * 0.08)

                Meter {
                    label: "CPU"
                    value: root.cpu
                    active: root.cpu >= 70
                }

                Meter {
                    label: "MEM"
                    value: root.memory
                    active: root.memory >= 75
                }

                Meter {
                    label: "DSK"
                    value: root.storage
                    active: root.storage >= 82
                }

                Meter {
                    label: "BAT"
                    value: root.battery >= 0 ? root.battery : 100
                    active: root.battery >= 0 && root.battery <= 25
                }

            }

            MouseArea {
                anchors.fill: parent
                hoverEnabled: true
                acceptedButtons: Qt.AllButtons
                onPositionChanged: root.quitIfArmed()
                onPressed: root.quitIfArmed()
                onWheel: root.quitIfArmed()
            }

        }

    }

}
