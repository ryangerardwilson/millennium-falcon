import QtQuick

Item {
    id: tile

    property string title: ""
    property string domain: ""
    property color accent: "#ffffff"
    property bool selected: false
    property bool active: false
    property bool showLabel: true
    property real tileSize: 88

    function letter() {
        const source = domain.length > 0 ? domain : title;
        const cleaned = source.replace(/^www\./, "").replace(/^[^A-Za-z0-9]+/, "");
        return cleaned.length > 0 ? cleaned.charAt(0).toUpperCase() : "?";
    }

    function label() {
        if (domain.length > 0)
            return domain.replace(/^www\./, "").split(".")[0].toUpperCase();

        return title.toUpperCase();
    }

    width: tileSize + 28
    height: tileSize + (showLabel ? 42 : 16)
    scale: selected ? 1.1 : 1
    opacity: selected ? 1 : (active ? 0.88 : 0.68)

    Rectangle {
        id: halo

        anchors.horizontalCenter: parent.horizontalCenter
        anchors.top: parent.top
        width: tile.tileSize + 16
        height: width
        radius: width / 2
        color: "transparent"
        border.width: tile.selected ? 2 : 1
        border.color: tile.selected || tile.active ? tile.accent : Qt.rgba(1, 1, 1, 0.2)
        opacity: tile.selected ? 0.82 : (tile.active ? 0.64 : 0.42)
    }

    Item {
        id: activeOrbit

        anchors.centerIn: halo
        width: halo.width + 10
        height: width
        visible: tile.active
        opacity: tile.selected ? 1 : 0.58

        Canvas {
            anchors.fill: parent
            antialiasing: true
            onPaint: {
                const ctx = getContext("2d");
                ctx.reset();
                ctx.translate(width / 2, height / 2);
                ctx.strokeStyle = tile.accent;
                ctx.lineWidth = 2;
                ctx.lineCap = "square";
                ctx.setLineDash([]);
                const radius = width / 2 - 2;
                ctx.beginPath();
                ctx.arc(0, 0, radius, -Math.PI / 2 - 0.36, -Math.PI / 2 + 0.36);
                ctx.stroke();
            }
        }

        RotationAnimator on rotation {
            from: 0
            to: 360
            duration: 2600
            loops: Animation.Infinite
            running: activeOrbit.visible
        }

    }

    Rectangle {
        id: button

        anchors.centerIn: halo
        width: tile.tileSize
        height: width
        radius: width / 2
        color: tile.selected ? Qt.rgba(1, 1, 1, 0.08) : Qt.rgba(0, 0, 0, 0.48)
        border.width: 1
        border.color: tile.selected ? tile.accent : Qt.rgba(1, 1, 1, 0.22)
    }

    Rectangle {
        anchors.horizontalCenter: button.horizontalCenter
        anchors.top: button.top
        anchors.topMargin: -2
        width: tile.active ? Math.min(34, tile.tileSize * 0.46) : Math.min(22, tile.tileSize * 0.34)
        height: Math.max(2, tile.tileSize * 0.035)
        color: tile.accent
        opacity: tile.selected || tile.active ? 1 : 0.36
    }

    Text {
        anchors.centerIn: button
        text: tile.letter()
        color: tile.selected ? tile.accent : "#ffffff"
        font.family: "JetBrainsMono Nerd Font"
        font.pixelSize: tile.tileSize * 0.36
        font.weight: Font.Bold
    }

    Text {
        anchors.horizontalCenter: button.horizontalCenter
        anchors.top: button.bottom
        anchors.topMargin: 10
        visible: tile.showLabel
        width: parent.width
        horizontalAlignment: Text.AlignHCenter
        text: tile.label()
        color: tile.selected ? "#ffffff" : "#8d8d8d"
        elide: Text.ElideRight
        font.family: "JetBrainsMono Nerd Font"
        font.pixelSize: 10
        font.weight: Font.Bold
    }

    Behavior on scale {
        NumberAnimation {
            duration: 160
            easing.type: Easing.OutCubic
        }

    }

    Behavior on opacity {
        NumberAnimation {
            duration: 160
        }

    }

}
