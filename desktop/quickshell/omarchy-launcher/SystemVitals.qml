import QtQuick

Item {
    id: panel

    property var vitals: ({})
    property bool refreshing: false

    readonly property bool ready: !!(vitals && vitals.ok)
    readonly property var cpuEntry: (vitals && vitals.cpu) ? vitals.cpu : ({})
    readonly property var memEntry: (vitals && vitals.memory) ? vitals.memory : ({})
    readonly property var diskEntry: (vitals && vitals.disk) ? vitals.disk : ({})
    readonly property var batEntry: (vitals && vitals.battery) ? vitals.battery : ({})
    readonly property bool batCharging: !!(batEntry.present && batEntry.status === "Charging")
    readonly property bool batLow: !!(batEntry.present && batEntry.status === "Discharging" && Number(batEntry.percent) <= 15)
    readonly property string headerCaption: {
        if (!panel.ready)
            return "SAMPLING";
        if (panel.batCharging)
            return "LIVE // CHARGING";
        if (panel.batLow)
            return "LIVE // LOW BAT";
        return "HOST // TELEMETRY";
    }

    width: 304
    height: 150

    Rectangle {
        anchors.fill: parent
        color: Qt.rgba(0, 0, 0, 0.36)
        border.color: Qt.rgba(1, 1, 1, 0.15)
        border.width: 1
    }

    Rectangle {
        x: 0
        y: 0
        width: 42
        height: 2
        color: "#ffffff"
        opacity: 0.94
    }

    Rectangle {
        x: 0
        y: 0
        width: 2
        height: 24
        color: "#ffffff"
        opacity: 0.94
    }

    Rectangle {
        anchors.right: parent.right
        anchors.bottom: parent.bottom
        width: 42
        height: 2
        color: "#ffffff"
        opacity: 0.94
    }

    Rectangle {
        anchors.right: parent.right
        anchors.bottom: parent.bottom
        width: 2
        height: 24
        color: "#ffffff"
        opacity: 0.94
    }

    Text {
        x: 14
        y: 9
        text: "SYSTEM"
        color: "#ffffff"
        font.family: "JetBrainsMono Nerd Font"
        font.pixelSize: 11
        font.weight: Font.Black
        font.letterSpacing: 2
    }

    Row {
        anchors.right: parent.right
        anchors.rightMargin: 15
        y: 10
        spacing: 5

        Rectangle {
            width: 4
            height: 4
            radius: 2
            anchors.verticalCenter: parent.verticalCenter
            color: "#ffffff"
            opacity: panel.ready ? 0.85 : 0.4

            SequentialAnimation on opacity {
                running: panel.visible && (panel.refreshing || !panel.ready || panel.batCharging || panel.batLow)
                loops: Animation.Infinite

                NumberAnimation {
                    from: 0.25
                    to: 1
                    duration: panel.ready ? 720 : 440
                    easing.type: Easing.InOutSine
                }

                NumberAnimation {
                    from: 1
                    to: 0.25
                    duration: panel.ready ? 720 : 440
                    easing.type: Easing.InOutSine
                }
            }
        }

        Text {
            text: panel.headerCaption
            color: Qt.rgba(1, 1, 1, (!panel.ready || panel.batLow) ? 0.82 : 0.48)
            font.family: "JetBrainsMono Nerd Font"
            font.pixelSize: 7
            font.weight: Font.DemiBold
            font.letterSpacing: 0.7
        }
    }

    Column {
        x: 14
        y: 30
        width: panel.width - 28
        spacing: 6

        VitalRow {
            width: parent.width
            label: "CPU"
            entry: panel.cpuEntry
        }

        VitalRow {
            width: parent.width
            label: "MEM"
            entry: panel.memEntry
        }

        VitalRow {
            width: parent.width
            label: "DISK"
            entry: panel.diskEntry
        }

        VitalRow {
            width: parent.width
            label: "BAT"
            entry: panel.batEntry
            isBattery: true
            charging: panel.batCharging
            alertPulse: panel.batLow
        }
    }

    Row {
        x: 14
        anchors.bottom: parent.bottom
        anchors.bottomMargin: 8
        spacing: 4

        Repeater {
            model: [46, 24, 10]

            Rectangle {
                required property var modelData
                width: modelData
                height: 2
                color: "#ffffff"
                opacity: 0.46
            }
        }
    }

    component VitalRow: Item {
        id: rowItem

        property string label: ""
        property var entry: ({})
        property bool isBattery: false
        property bool charging: false
        property bool alertPulse: false

        readonly property bool available: isBattery ? !!(entry && entry.ok && entry.present) : !!(entry && entry.ok)
        readonly property real pctValue: {
            const parsed = Number(entry && entry.percent);
            if (!available || Number.isNaN(parsed))
                return 0;
            return Math.max(0, Math.min(100, parsed));
        }
        readonly property string detailText: {
            if (entry && typeof entry.detail === "string" && entry.detail.length > 0)
                return entry.detail;
            return panel.ready ? "UNAVAILABLE" : "SAMPLING";
        }
        readonly property string percentText: available ? (Math.round(pctValue) + "%") : "—"

        height: 21
        opacity: available ? 1 : 0.38

        Item {
            width: parent.width
            height: 14

            Text {
                x: 0
                anchors.verticalCenter: parent.verticalCenter
                text: rowItem.label
                color: "#ffffff"
                font.family: "JetBrainsMono Nerd Font"
                font.pixelSize: 9
                font.weight: Font.Black
                font.letterSpacing: 1.5
            }

            Text {
                x: 42
                width: Math.max(0, parent.width - 84)
                anchors.verticalCenter: parent.verticalCenter
                text: rowItem.detailText
                elide: Text.ElideRight
                color: Qt.rgba(1, 1, 1, rowItem.available ? 0.68 : 0.45)
                font.family: "JetBrainsMono Nerd Font"
                font.pixelSize: 9
                font.weight: Font.DemiBold
                font.features: ({
                    "tnum": 1
                })
            }

            Text {
                anchors.right: parent.right
                anchors.verticalCenter: parent.verticalCenter
                text: rowItem.percentText
                color: "#ffffff"
                font.family: "JetBrainsMono Nerd Font"
                font.pixelSize: 11
                font.weight: Font.Bold
                font.features: ({
                    "tnum": 1
                })

                SequentialAnimation on opacity {
                    running: panel.visible && rowItem.alertPulse
                    loops: Animation.Infinite

                    NumberAnimation {
                        from: 1
                        to: 0.35
                        duration: 540
                        easing.type: Easing.InOutSine
                    }

                    NumberAnimation {
                        from: 0.35
                        to: 1
                        duration: 540
                        easing.type: Easing.InOutSine
                    }
                }
            }
        }

        Item {
            id: gauge

            y: 17
            width: parent.width
            height: 4

            Rectangle {
                y: 1
                width: parent.width
                height: 2
                color: Qt.rgba(1, 1, 1, 0.12)
            }

            Repeater {
                model: [0.25, 0.5, 0.75]

                Rectangle {
                    required property real modelData
                    x: Math.round(gauge.width * modelData)
                    y: 0
                    width: 1
                    height: 4
                    color: Qt.rgba(1, 1, 1, 0.16)
                }
            }

            Rectangle {
                id: fillBar

                y: 1
                width: rowItem.available ? Math.round(gauge.width * rowItem.pctValue / 100) : 0
                height: 2
                color: "#ffffff"
                opacity: rowItem.pctValue >= 85 && !rowItem.isBattery ? 1.0 : 0.86

                Behavior on width {
                    NumberAnimation {
                        duration: 260
                        easing.type: Easing.OutCubic
                    }
                }
            }

            Rectangle {
                x: Math.max(0, fillBar.width - 2)
                y: 0
                width: 2
                height: 4
                visible: rowItem.available && fillBar.width > 0
                color: "#ffffff"
                opacity: 0.96

                SequentialAnimation on opacity {
                    running: panel.visible && rowItem.charging
                    loops: Animation.Infinite

                    NumberAnimation {
                        from: 0.35
                        to: 1
                        duration: 680
                        easing.type: Easing.InOutSine
                    }

                    NumberAnimation {
                        from: 1
                        to: 0.35
                        duration: 680
                        easing.type: Easing.InOutSine
                    }
                }
            }
        }
    }
}
