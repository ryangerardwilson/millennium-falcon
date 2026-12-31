import QtQuick

// DeskCounterPanel is the shared launcher counter panel used by ClickUpMatters
// and SlackNotifications so both render identical chrome and age formatting (UI-2).
Item {
    id: panel

    property string titleText: ""
    property string idleSubtitle: ""
    property var desks: []
    property bool refreshing: false
    property double nowEpoch: Date.now() / 1000

    function ageLabel(epoch) {
        const value = Number(epoch);
        if (!isFinite(value) || value <= 0)
            return "UNKNOWN";

        const seconds = Math.max(0, Math.floor(panel.nowEpoch - value));
        if (seconds < 5)
            return "JUST NOW";
        if (seconds < 60)
            return seconds + "S AGO";
        if (seconds < 3600)
            return Math.floor(seconds / 60) + "M AGO";
        if (seconds < 86400)
            return Math.floor(seconds / 3600) + "H AGO";
        return Math.floor(seconds / 86400) + "D AGO";
    }

    Timer {
        interval: 30000
        repeat: true
        running: panel.visible
        triggeredOnStart: true
        onTriggered: panel.nowEpoch = Date.now() / 1000
    }

    width: 304
    height: 108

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
        text: panel.titleText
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
            visible: panel.refreshing
            color: "#ffffff"

            SequentialAnimation on opacity {
                running: panel.refreshing
                loops: Animation.Infinite

                NumberAnimation {
                    from: 0.25
                    to: 1
                    duration: 440
                    easing.type: Easing.InOutSine
                }

                NumberAnimation {
                    from: 1
                    to: 0.25
                    duration: 440
                    easing.type: Easing.InOutSine
                }
            }
        }

        Text {
            text: panel.refreshing ? "FETCHING LATEST" : panel.idleSubtitle
            color: Qt.rgba(1, 1, 1, panel.refreshing ? 0.82 : 0.62)
            font.family: "JetBrainsMono Nerd Font"
            font.pixelSize: 7
            font.weight: Font.DemiBold
            font.letterSpacing: 0.7
        }
    }

    Rectangle {
        x: Math.round(parent.width / 2)
        y: 33
        width: 1
        height: 55
        color: Qt.rgba(1, 1, 1, 0.16)
    }

    Repeater {
        model: panel.desks

        Item {
            id: metric

            required property var modelData
            required property int index
            readonly property var metricEntry: modelData || ({})
            readonly property bool ready: !!(metricEntry.ok && typeof metricEntry.count === "number")
            readonly property bool stale: ready && !!metricEntry.stale
            readonly property double updatedAt: Number(metricEntry.updated_at || 0)
            readonly property int matterCount: ready ? Math.max(0, Math.round(Number(metricEntry.count))) : 0

            x: 14 + index * 151
            y: 31
            width: 137
            height: 63
            opacity: ready ? (stale ? 0.68 : 1) : 0.45

            Text {
                x: 0
                y: 0
                text: metric.modelData.title
                color: "#ffffff"
                font.family: "JetBrainsMono Nerd Font"
                font.pixelSize: 9
                font.weight: Font.Black
                font.letterSpacing: 1.6
            }

            Rectangle {
                id: liveDot

                anchors.right: parent.right
                anchors.rightMargin: 8
                y: 3
                width: 5
                height: 5
                radius: 3
                color: "#ffffff"
                opacity: metric.ready && !metric.stale ? 0.9 : 0.25

                SequentialAnimation on scale {
                    running: metric.visible && metric.ready && !metric.stale
                    loops: Animation.Infinite

                    NumberAnimation {
                        from: 0.72
                        to: 1.18
                        duration: 720
                        easing.type: Easing.InOutSine
                    }

                    NumberAnimation {
                        from: 1.18
                        to: 0.72
                        duration: 720
                        easing.type: Easing.InOutSine
                    }
                }
            }

            Text {
                x: 0
                y: 17
                text: metric.ready ? String(metric.matterCount) : "—"
                color: "#ffffff"
                font.family: "JetBrainsMono Nerd Font"
                font.pixelSize: metric.matterCount >= 100 ? 26 : 31
                font.weight: Font.Bold
            }

            Column {
                x: 58
                y: 22
                spacing: 1

                Text {
                    text: metric.ready ? "LAST UPDATED" : "DATA"
                    color: Qt.rgba(1, 1, 1, metric.ready && !metric.stale ? 0.84 : 0.56)
                    font.family: "JetBrainsMono Nerd Font"
                    font.pixelSize: 7
                    font.weight: Font.Bold
                    font.letterSpacing: 0.5
                }

                Text {
                    text: metric.ready ? ((metric.stale ? "CACHE · " : "") + panel.ageLabel(metric.updatedAt)) : "UNAVAILABLE"
                    color: Qt.rgba(1, 1, 1, metric.ready && !metric.stale ? 0.68 : 0.48)
                    font.family: "JetBrainsMono Nerd Font"
                    font.pixelSize: 7
                    font.weight: Font.DemiBold
                    font.letterSpacing: 0.4
                }
            }
        }
    }

    Row {
        x: 14
        anchors.bottom: parent.bottom
        anchors.bottomMargin: 10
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
}
