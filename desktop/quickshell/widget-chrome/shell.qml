import QtQuick
import Quickshell
import Quickshell.Io
import Quickshell.Wayland

ShellRoot {
    id: root

    property bool hasCrusade: false
    property bool hasMusica: false
    property bool hasNlp: false
    property bool hasSlack: false
    readonly property bool chromeActive: hasCrusade || hasMusica || hasNlp || hasSlack
    property bool powersaver: false
    readonly property int widgetCardGutter: 72
    readonly property int widgetCardMaxWidth: 1280
    readonly property int widgetCardMaxHeight: 820

    function ingestClients(text) {
        let crusade = false;
        let musica = false;
        let nlp = false;
        let slack = false;
        try {
            const clients = JSON.parse(text);
            for (let i = 0; i < clients.length; i++) {
                const client = clients[i];
                const cls = String(client.class || "");
                const mapped = client.mapped !== false;
                const hidden = String((client.workspace && (client.workspace.name || "")) || "").indexOf("musica-hidden") !== -1;
                if (!mapped || hidden)
                    continue;
                if (cls === "org.omarchy.crusade")
                    crusade = true;
                if (cls === "org.omarchy.musica")
                    musica = true;
                if (cls === "org.omarchy.nlp")
                    nlp = true;
                if (cls === "org.omarchy.slack")
                    slack = true;
            }
        } catch (error) {
            return;
        }
        root.hasCrusade = crusade;
        root.hasMusica = musica;
        root.hasNlp = nlp;
        root.hasSlack = slack;
    }

    function focusTui() {
        const cls = root.hasNlp ? "org.omarchy.nlp" : (root.hasSlack ? "org.omarchy.slack" : (root.hasMusica ? "org.omarchy.musica" : (root.hasCrusade ? "org.omarchy.crusade" : "")));
        if (!cls)
            return;
        focusProc.command = ["/usr/bin/hyprctl", "dispatch", "hl.dsp.focus({ window = \"class:" + cls + "\" })"];
        focusProc.running = true;
    }

    onHasNlpChanged: {
        if (root.hasNlp)
            focusTuiTimer.restart();
    }

    onHasSlackChanged: {
        if (root.hasSlack && !root.hasNlp)
            focusTuiTimer.restart();
    }

    onHasMusicaChanged: {
        if (root.hasMusica && !root.hasNlp && !root.hasSlack)
            focusTuiTimer.restart();
    }

    onHasCrusadeChanged: {
        if (root.hasCrusade && !root.hasMusica && !root.hasNlp && !root.hasSlack)
            focusTuiTimer.restart();
    }

    Timer {
        id: focusTuiTimer
        interval: 40
        repeat: false
        onTriggered: root.focusTui()
    }

    Process {
        id: focusProc
    }

    IpcHandler {
        target: "chrome"

        function ping() : string {
            return "ok";
        }

        function refresh() : string {
            powersaverProbe.running = false;
            powersaverProbe.running = true;
            return "ok";
        }
    }

    onChromeActiveChanged: {
        if (root.chromeActive) {
            powersaverProbe.running = false;
            powersaverProbe.running = true;
        }
    }

    Process {
        id: powersaverProbe
        running: true
        command: ["sh", "-c", "cat @HOME@/.mf/state/powersaver 2>/dev/null || echo off"]
        stdout: StdioCollector {
            onStreamFinished: root.powersaver = this.text.trim().toLowerCase() === "on"
        }
    }

    Timer {
        interval: 280
        running: true
        repeat: true
        onTriggered: clientProbe.running = true
    }

    Process {
        id: clientProbe
        running: true
        command: ["/usr/bin/hyprctl", "clients", "-j"]
        stdout: StdioCollector {
            onStreamFinished: root.ingestClients(this.text)
        }
    }

    PanelWindow {
        id: rain
        visible: root.chromeActive
        exclusiveZone: 0
        color: "transparent"
        exclusionMode: ExclusionMode.Ignore
        WlrLayershell.layer: WlrLayer.Bottom
        WlrLayershell.keyboardFocus: WlrKeyboardFocus.None
        WlrLayershell.namespace: "widget-chrome"

        anchors {
            top: true
            bottom: true
            left: true
            right: true
        }

        Rectangle {
            anchors.fill: parent
            visible: root.hasCrusade
            color: Qt.rgba(0, 0, 0, 0.5)
        }

        MatrixRain {
            anchors.fill: parent
            visible: !root.powersaver
            animating: !root.powersaver
            opacity: 0.5
            cell: 19
            interval: 48
            minSpeed: 0.22
            maxSpeed: 0.76
            tailRatio: 0.34
            headAlpha: 0.38
            tailAlpha: 0.16
        }
    }

    PanelWindow {
        id: rainFront
        visible: root.chromeActive
        exclusiveZone: 0
        color: "transparent"
        exclusionMode: ExclusionMode.Ignore
        WlrLayershell.layer: WlrLayer.Overlay
        WlrLayershell.keyboardFocus: WlrKeyboardFocus.None
        WlrLayershell.namespace: "widget-chrome-rain"

        anchors {
            top: true
            bottom: true
            left: true
            right: true
        }

        readonly property int cardWidth: Math.min(width - root.widgetCardGutter, root.widgetCardMaxWidth)
        readonly property int cardHeight: Math.min(height - root.widgetCardGutter, root.widgetCardMaxHeight)

        mask: Region {
            item: rainFull
            Region {
                item: rainCard
                intersection: Intersection.Subtract
            }
        }

        Item {
            id: rainFull
            anchors.fill: parent
        }

        Item {
            id: rainCard
            width: rainFront.cardWidth
            height: rainFront.cardHeight
            anchors.centerIn: parent
        }

        MouseArea {
            anchors.fill: parent
            onClicked: root.focusTui()
        }

        Rectangle {
            width: parent.width
            height: rainCard.y
            color: Qt.rgba(0, 0, 0, 0.5)
        }

        Rectangle {
            y: rainCard.y + rainCard.height
            width: parent.width
            height: parent.height - y
            color: Qt.rgba(0, 0, 0, 0.5)
        }

        Rectangle {
            y: rainCard.y
            width: rainCard.x
            height: rainCard.height
            color: Qt.rgba(0, 0, 0, 0.5)
        }

        Rectangle {
            x: rainCard.x + rainCard.width
            y: rainCard.y
            width: parent.width - x
            height: rainCard.height
            color: Qt.rgba(0, 0, 0, 0.5)
        }

        MatrixRain {
            anchors.fill: parent
            visible: !root.powersaver
            animating: !root.powersaver
            opacity: 0.5
            cell: 19
            interval: 48
            minSpeed: 0.22
            maxSpeed: 0.76
            tailRatio: 0.34
            headAlpha: 0.38
            tailAlpha: 0.16
            holeX: rainCard.x
            holeY: rainCard.y
            holeW: rainCard.width
            holeH: rainCard.height
        }
    }

    PanelWindow {
        id: ticks
        visible: root.chromeActive
        exclusiveZone: 0
        color: "transparent"
        exclusionMode: ExclusionMode.Ignore
        WlrLayershell.layer: WlrLayer.Overlay
        WlrLayershell.keyboardFocus: WlrKeyboardFocus.None
        WlrLayershell.namespace: "widget-chrome-ticks"

        anchors {
            top: true
            bottom: true
            left: true
            right: true
        }

        readonly property int cardWidth: Math.min(width - root.widgetCardGutter, root.widgetCardMaxWidth)
        readonly property int cardHeight: Math.min(height - root.widgetCardGutter, root.widgetCardMaxHeight)

        mask: Region {
            item: frame
            Region {
                item: hole
                intersection: Intersection.Subtract
            }
        }

        Item {
            id: frame
            width: ticks.cardWidth
            height: ticks.cardHeight
            anchors.centerIn: parent

            Rectangle {
                anchors.fill: parent
                color: "transparent"
                border.width: 1
                border.color: Qt.rgba(1, 1, 1, 0.08)
            }

            CornerTicks {
                anchors.fill: parent
                visible: !root.hasCrusade
            }

            Item {
                id: hole
                anchors.fill: parent
            }
        }
    }
}
