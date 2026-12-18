import QtQuick
import "WorldTime.js" as WorldTime

Item {
    id: clock

    property var zones: []
    property color accent: "#ffffff"
    property real columnWidth: 64
    property double nowMs: Date.now()

    width: clockRow.width
    height: clockRow.height

    Timer {
        interval: 1000
        repeat: true
        running: clock.visible
        triggeredOnStart: true
        onTriggered: clock.nowMs = Date.now()
    }

    Row {
        id: clockRow

        spacing: 7

        Repeater {
            model: clock.zones

            Row {
                id: cell

                required property var modelData
                required property int index
                readonly property var reading: WorldTime.at(modelData.zone, clock.nowMs)

                spacing: clockRow.spacing

                Rectangle {
                    visible: cell.index > 0
                    width: 1
                    height: cityColumn.height
                    color: Qt.rgba(1, 1, 1, 0.15)
                }

                Column {
                    id: cityColumn

                    width: clock.columnWidth
                    spacing: 1

                    Text {
                        width: parent.width
                        horizontalAlignment: Text.AlignHCenter
                        text: cell.modelData.city
                        color: "#707070"
                        font.family: "JetBrainsMono Nerd Font"
                        font.pixelSize: 9
                        font.capitalization: Font.SmallCaps
                        font.letterSpacing: 1
                    }

                    Row {
                        anchors.horizontalCenter: parent.horizontalCenter

                        Text {
                            id: hoursMinutes

                            text: cell.reading.time
                            color: clock.accent
                            font.family: "JetBrainsMono Nerd Font"
                            font.pixelSize: 13
                            font.features: {
                                "tnum": 1
                            }
                        }

                        Text {
                            anchors.baseline: hoursMinutes.baseline
                            text: ":" + cell.reading.seconds
                            color: "#707070"
                            font.family: "JetBrainsMono Nerd Font"
                            font.pixelSize: 9
                            font.features: {
                                "tnum": 1
                            }
                        }

                    }

                    Text {
                        width: parent.width
                        horizontalAlignment: Text.AlignHCenter
                        text: cell.reading.abbr
                        color: "#707070"
                        font.family: "JetBrainsMono Nerd Font"
                        font.pixelSize: 9
                        font.letterSpacing: 1
                    }

                }

            }

        }

    }

}
