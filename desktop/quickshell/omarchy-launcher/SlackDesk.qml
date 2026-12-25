import QtQuick
import Quickshell
import Quickshell.Io

Item {
    id: desk

    signal closeRequested()

    property var workspaces: []
    property int workspaceIndex: 0
    property int rowIndex: 0
    property var rows: []
    property string errorText: ""
    property int openCode: -1
    property bool openExited: false
    property bool openStreamDone: false
    property bool powersaver: false
    property string refreshedAt: ""
    property string sinceText: ""
    property var dms: []
    property var tagged: []
    property var aware: []
    readonly property int widgetCardGutter: 72
    readonly property int widgetCardMaxWidth: 1280
    readonly property int widgetCardMaxHeight: 820
    readonly property int rowHeight: 28
    readonly property color ink: "#ffffff"
    readonly property color dim: "#8a8a8a"
    readonly property color warning: "#d6b56f"
    readonly property string fontFamily: "JetBrainsMono Nerd Font"
    readonly property int itemCount: desk.dms.length + desk.tagged.length + desk.aware.length

    function currentWorkspace() {
        if (desk.workspaceIndex < 0 || desk.workspaceIndex >= desk.workspaces.length)
            return null;
        return desk.workspaces[desk.workspaceIndex];
    }

    function selectable() {
        var ids = [];
        for (var i = 0; i < desk.rows.length; i++) {
            if (desk.rows[i] && desk.rows[i].kind === "item")
                ids.push(i);
        }
        return ids;
    }

    function nearestItem(index) {
        var ids = desk.selectable();
        if (ids.length === 0)
            return 0;
        var pos = 0;
        for (var i = 0; i < ids.length; i++) {
            if (ids[i] >= index)
                return ids[i];
            pos = i;
        }
        return ids[pos];
    }

    function selectedItem() {
        if (desk.rowIndex < 0 || desk.rowIndex >= desk.rows.length)
            return null;
        var row = desk.rows[desk.rowIndex];
        if (!row || row.kind !== "item")
            return null;
        return row.item;
    }

    function clampRow() {
        var ids = desk.selectable();
        if (ids.length === 0) {
            desk.rowIndex = 0;
            return;
        }
        var exact = false;
        for (var i = 0; i < ids.length; i++) {
            if (ids[i] === desk.rowIndex)
                exact = true;
        }
        if (!exact)
            desk.rowIndex = desk.nearestItem(desk.rowIndex);
    }

    function syncList() {
        var ws = desk.currentWorkspace();
        desk.dms = ws && ws.dms ? ws.dms : [];
        desk.tagged = ws && ws.tagged ? ws.tagged : [];
        desk.aware = ws && ws.aware ? ws.aware : [];
        var out = [];
        function pushBucket(label, items) {
            out.push({kind: "head", label: label + "  " + items.length, item: null});
            for (var i = 0; i < items.length; i++)
                out.push({kind: "item", label: label, item: items[i]});
        }
        pushBucket("DMS", desk.dms);
        pushBucket("TAGGED", desk.tagged);
        pushBucket("SHOULD KNOW", desk.aware);
        desk.rows = out;
        desk.clampRow();
        desk.revealRow();
    }

    function revealRow() {
        var y = desk.rowIndex * desk.rowHeight;
        if (y < listFlick.contentY)
            listFlick.contentY = y;
        else if (y + desk.rowHeight > listFlick.contentY + listFlick.height)
            listFlick.contentY = Math.max(0, y + desk.rowHeight - listFlick.height);
    }

    function lineText(item) {
        if (!item)
            return "";
        var when = String(item.date || "").replace(/\s+/g, " ").trim();
        var who = String(item.sender || item.conversation || "").replace(/\s+/g, " ").trim();
        var body = String(item.why || item.text || "").replace(/\s+/g, " ").trim();
        var parts = [];
        if (when.length > 0)
            parts.push(when);
        if (who.length > 0)
            parts.push(who);
        if (body.length > 0)
            parts.push(body);
        return parts.join("  ");
    }

    function applyShow(raw) {
        var text = String(raw || "").trim();
        if (text.length === 0)
            return;
        var payload = null;
        try {
            payload = JSON.parse(text);
        } catch (error) {
            desk.errorText = "DESK RETURNED UNREADABLE DATA";
            return;
        }
        desk.workspaces = payload.workspaces || [];
        desk.refreshedAt = String(payload.refreshed_at || "");
        desk.sinceText = String(payload.since || "");
        desk.errorText = String(payload.error || "");
        if (desk.workspaceIndex >= desk.workspaces.length)
            desk.workspaceIndex = 0;
        var ws = desk.currentWorkspace();
        if (ws && ws.error)
            desk.errorText = String(ws.error);
        desk.syncList();
    }

    function reload() {
        if (showProc.running)
            return;
        showProc.command = ["@HOME@/.local/bin/mf", "slack", "show"];
        showProc.running = true;
    }

    function moveWorkspace(step) {
        if (desk.workspaces.length === 0)
            return;
        var count = desk.workspaces.length;
        desk.workspaceIndex = (desk.workspaceIndex + step + count) % count;
        desk.rowIndex = 0;
        var ws = desk.currentWorkspace();
        desk.errorText = ws && ws.error ? String(ws.error) : "";
        desk.syncList();
    }

    function moveRow(step) {
        var ids = desk.selectable();
        if (ids.length === 0)
            return;
        var current = -1;
        for (var i = 0; i < ids.length; i++) {
            if (ids[i] === desk.rowIndex) {
                current = i;
                break;
            }
        }
        if (current < 0) {
            desk.rowIndex = desk.nearestItem(desk.rowIndex);
            desk.revealRow();
            return;
        }
        var next = current + step;
        if (next < 0)
            next = 0;
        if (next >= ids.length)
            next = ids.length - 1;
        desk.rowIndex = ids[next];
        desk.revealRow();
    }

    function firstItem() {
        var ids = desk.selectable();
        desk.rowIndex = ids.length ? ids[0] : 0;
        desk.revealRow();
    }

    function lastItem() {
        var ids = desk.selectable();
        desk.rowIndex = ids.length ? ids[ids.length - 1] : 0;
        desk.revealRow();
    }

    function isEnter(event) {
        if (event.key === Qt.Key_Return || event.key === Qt.Key_Enter)
            return true;
        return event.key === Qt.Key_M && (event.modifiers & Qt.ControlModifier);
    }

    function openSlack() {
        var item = desk.selectedItem();
        var ws = desk.currentWorkspace();
        if (!item || !ws || openProc.running)
            return;
        desk.openCode = -1;
        desk.openExited = false;
        desk.openStreamDone = false;
        desk.errorText = "";
        openProc.command = ["@HOME@/.local/bin/mf", "slack", "open", String(ws.preset), String(item.message_id)];
        openProc.running = true;
    }

    function finishOpen() {
        if (!desk.openExited || !desk.openStreamDone)
            return;
        if (desk.openCode === 0 && desk.errorText.length === 0)
            desk.closeRequested();
    }

    function markRead() {
        var item = desk.selectedItem();
        var ws = desk.currentWorkspace();
        if (!item || !ws || readProc.running)
            return;
        readProc.command = ["@HOME@/.local/bin/mf", "slack", "read", String(ws.preset), String(item.message_id)];
        readProc.running = true;
    }

    function handleKey(event) {
        if (event.key === Qt.Key_Escape || event.key === Qt.Key_Q || event.key === Qt.Key_Tab || event.key === Qt.Key_Backtab)
            return ;
        else if (event.key === Qt.Key_H)
            desk.moveWorkspace(-1);
        else if (event.key === Qt.Key_L)
            desk.moveWorkspace(1);
        else if (event.key === Qt.Key_J || event.key === Qt.Key_Down)
            desk.moveRow(1);
        else if (event.key === Qt.Key_K || event.key === Qt.Key_Up)
            desk.moveRow(-1);
        else if (event.key === Qt.Key_G) {
            if (event.modifiers & Qt.ShiftModifier)
                desk.lastItem();
            else
                desk.firstItem();
        } else if (desk.isEnter(event))
            desk.openSlack();
        else if (event.key === Qt.Key_R)
            desk.markRead();
        else
            return;
        event.accepted = true;
    }

    Process {
        id: showProc
        stdout: StdioCollector {
            id: showOut
            waitForEnd: true
            onStreamFinished: desk.applyShow(showOut.text)
        }
    }

    Process {
        id: openProc
        stderr: StdioCollector {
            id: openErr
            waitForEnd: true
            onStreamFinished: {
                var text = String(openErr.text || "").trim();
                if (text.length > 0)
                    desk.errorText = text;
                desk.openStreamDone = true;
                desk.finishOpen();
            }
        }
        onExited: function(code) {
            desk.openCode = code;
            desk.openExited = true;
            desk.finishOpen();
        }
    }

    Process {
        id: readProc
        stderr: StdioCollector {
            id: readErr
            waitForEnd: true
            onStreamFinished: {
                var text = String(readErr.text || "").trim();
                if (text.length > 0)
                    desk.errorText = text;
            }
        }
        onExited: function(code) {
            if (code === 0)
                desk.reload();
        }
    }

    Component.onCompleted: desk.reload()

        Rectangle {
            anchors.fill: parent
            color: Qt.rgba(0, 0, 0, 0.72)
        }

        MatrixRain {
            anchors.fill: parent
            visible: !desk.powersaver
            animating: !desk.powersaver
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
            width: Math.min(parent.width - desk.widgetCardGutter, desk.widgetCardMaxWidth)
            height: Math.min(parent.height - desk.widgetCardGutter, desk.widgetCardMaxHeight)
            anchors.centerIn: parent
            color: Qt.rgba(0, 0, 0, 0.52)
            border.width: 1
            border.color: Qt.rgba(1, 1, 1, 0.08)

            CornerTicks { anchors.fill: parent }

            Column {
                id: header
                x: 22
                y: 18
                width: parent.width - 44
                spacing: 6

                Row {
                    width: parent.width
                    spacing: 18

                    Text {
                        text: "SLK"
                        color: desk.ink
                        font.family: desk.fontFamily
                        font.pixelSize: 16
                        font.weight: Font.Bold
                    }

                    Repeater {
                        model: desk.workspaces
                        delegate: Text {
                            required property int index
                            required property var modelData
                            text: String(modelData.name || modelData.preset || "")
                            color: index === desk.workspaceIndex ? desk.ink : desk.dim
                            font.family: desk.fontFamily
                            font.pixelSize: 14
                            font.weight: index === desk.workspaceIndex ? Font.Bold : Font.Normal
                        }
                    }
                }

                Text {
                    width: parent.width
                    text: desk.errorText.length > 0 ? desk.errorText.toUpperCase() : (desk.refreshedAt.length > 0 ? desk.refreshedAt : "NO BRIEF YET")
                    color: desk.errorText.length > 0 ? desk.warning : desk.dim
                    font.family: desk.fontFamily
                    font.pixelSize: 11
                    elide: Text.ElideRight
                }
            }

            Item {
                id: list
                anchors.left: parent.left
                anchors.right: parent.right
                anchors.top: header.bottom
                anchors.bottom: footer.top
                anchors.leftMargin: 22
                anchors.rightMargin: 22
                anchors.topMargin: 14
                anchors.bottomMargin: 8

                Flickable {
                    id: listFlick
                    anchors.fill: parent
                    contentWidth: width
                    contentHeight: listCol.height
                    clip: true

                    Column {
                        id: listCol
                        width: listFlick.width

                        Repeater {
                            model: desk.rows
                            delegate: Rectangle {
                                required property int index
                                required property var modelData
                                width: listCol.width
                                height: desk.rowHeight
                                color: modelData.kind === "item" && index === desk.rowIndex ? Qt.rgba(1, 1, 1, 0.12) : "transparent"

                                Rectangle {
                                    visible: modelData.kind === "item" && index === desk.rowIndex
                                    width: 2
                                    height: parent.height
                                    color: desk.ink
                                }

                                Text {
                                    anchors.fill: parent
                                    anchors.leftMargin: modelData.kind === "item" ? 10 : 0
                                    verticalAlignment: Text.AlignVCenter
                                    text: modelData.kind === "item" ? desk.lineText(modelData.item) : String(modelData.label || "")
                                    color: modelData.kind === "item" && index === desk.rowIndex ? desk.ink : desk.dim
                                    font.family: desk.fontFamily
                                    font.pixelSize: 12
                                    font.weight: modelData.kind === "head" ? Font.Bold : Font.Normal
                                    elide: Text.ElideRight
                                }

                                MouseArea {
                                    anchors.fill: parent
                                    enabled: modelData.kind === "item"
                                    onClicked: desk.rowIndex = index
                                }
                            }
                        }
                    }
                }

                Text {
                    anchors.centerIn: parent
                    visible: desk.itemCount === 0
                    text: desk.sinceText.length > 0 ? "WATCHING AFTER  " + desk.sinceText : "NO ITEMS"
                    color: desk.dim
                    font.family: desk.fontFamily
                    font.pixelSize: 14
                    font.weight: Font.Bold
                }
            }

            Text {
                id: footer
                anchors.left: parent.left
                anchors.right: parent.right
                anchors.bottom: parent.bottom
                anchors.margins: 16
                text: "H L WORKSPACE    J K MOVE    ENTER OPENS    R READ    ESC CLOSE"
                color: desk.dim
                font.family: desk.fontFamily
                font.pixelSize: 10
                elide: Text.ElideRight
            }
        }
}
