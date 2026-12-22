import QtQuick

Item {
    id: ticks

    property color tickColor: "#f5f5f5"
    property int bar: 46
    property int stem: 28
    property int thickness: 2

    Rectangle {
        x: 0
        y: 0
        width: ticks.bar
        height: ticks.thickness
        color: ticks.tickColor
    }

    Rectangle {
        x: 0
        y: 0
        width: ticks.thickness
        height: ticks.stem
        color: ticks.tickColor
    }

    Rectangle {
        anchors.right: parent.right
        anchors.bottom: parent.bottom
        width: ticks.bar
        height: ticks.thickness
        color: ticks.tickColor
    }

    Rectangle {
        anchors.right: parent.right
        anchors.bottom: parent.bottom
        width: ticks.thickness
        height: ticks.stem
        color: ticks.tickColor
    }
}
