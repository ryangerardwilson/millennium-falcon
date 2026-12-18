import QtQuick
import Quickshell

Item {
    id: dial

    property string title: ""
    property var entry: ({})
    property string link: ""
    property var outerEntry: ({})
    property string outerTitle: ""
    property string outerLink: ""
    property string centerMark: ""
    property string outerCenterMark: ""
    property real ringSize: 96
    property bool closed: false
    property real fetchPhase: 0

    readonly property bool entryAbsent: !!(entry && entry.absent)
    readonly property bool outerAbsent: !!(outerEntry && outerEntry.absent)
    // A plan with no inner window shows the outer window as the only ring.
    readonly property bool promoteOuter: entryAbsent && hasOuter && !outerAbsent
    readonly property bool showNested: hasOuter && !promoteOuter && !outerAbsent
    readonly property bool fetching: !closed && ((promoteOuter ? !outerReady : (!ready && !entryAbsent)) || (showNested && !outerReady))

    readonly property bool hasOuter: {
        if (outerTitle && outerTitle.length)
            return true;
        return !!(outerEntry && (outerEntry.ok || outerEntry.remaining !== undefined));
    }
    readonly property bool ready: promoteOuter ? outerReady : !!(entry && entry.ok)
    readonly property bool outerReady: !!(outerEntry && outerEntry.ok)
    readonly property string activeMark: promoteOuter ? outerCenterMark : centerMark
    readonly property real remaining: {
        const parsed = Number(entry && entry.remaining);
        if (Number.isNaN(parsed))
            return 0;
        return Math.max(0, Math.min(100, parsed));
    }
    readonly property real outerRemaining: {
        const parsed = Number(outerEntry && outerEntry.remaining);
        if (Number.isNaN(parsed))
            return 0;
        return Math.max(0, Math.min(100, parsed));
    }
    readonly property bool exhausted: ready && remaining <= 0
    readonly property bool outerExhausted: outerReady && outerRemaining <= 0
    readonly property string resetPhrase: phraseFor(promoteOuter ? outerEntry : entry, ready)
    readonly property string outerResetPhrase: phraseFor(outerEntry, outerReady)

    function remainingMark(isReady, isExhausted, value) {
        if (!isReady)
            return "";
        if (isExhausted && !dial.hasOuter)
            return "X";
        return String(Math.round(value));
    }

    function windowCaption(item) {
        const explicit = String(item && item.window_label || "");
        if (explicit.length)
            return explicit;
        const mark = String(item && item.mark || "");
        const hours = /^(\d+)H$/.exec(mark);
        if (!hours)
            return "";
        return hours[1] === "1" ? "1 hour" : hours[1] + " hours";
    }

    function phraseFor(item, isReady) {
        if (!isReady)
            return "fetching";
        const resetAt = Number(item && item.reset_at || 0);
        if (!resetAt)
            return "no reset";
        const delta = resetAt - (Date.now() / 1000);
        if (delta <= 0)
            return "resets now";
        const days = Math.floor(delta / 86400);
        const hours = Math.floor((delta % 86400) / 3600);
        const minutes = Math.floor((delta % 3600) / 60);
        // The 5H mark names the window. The caption is the time still left.
        if (windowCaption(item).length) {
            if (hours >= 1)
                return minutes > 0 ? (hours + "h " + minutes + "m left") : (hours + "h left");
            if (minutes >= 1)
                return minutes + "m left";
            return Math.max(1, Math.floor(delta)) + "s left";
        }
        if (days >= 2)
            return days + " days left";
        if (days === 1)
            return hours > 0 ? "1 day " + hours + "h left" : "1 day left";
        if (hours >= 2)
            return hours + " hours left";
        if (hours === 1)
            return "1 hour left";
        return Math.max(1, Math.floor(delta / 60)) + "m left";
    }

    width: hasOuter ? 148 : 128
    height: hasOuter ? 196 : 168
    opacity: closed || ready || outerReady ? 1 : 0.86

    NumberAnimation on fetchPhase {
        from: 0
        to: 1
        duration: 1600
        loops: Animation.Infinite
        running: dial.fetching && dial.visible
    }

    Text {
        anchors.horizontalCenter: parent.horizontalCenter
        y: 0
        text: dial.title
        color: "#ffffff"
        font.family: "JetBrainsMono Nerd Font"
        font.pixelSize: 11
        font.weight: Font.Black
        font.letterSpacing: 2
    }

    Item {
        id: ringHost
        width: dial.ringSize
        height: dial.ringSize
        anchors.horizontalCenter: parent.horizontalCenter
        anchors.top: parent.top
        anchors.topMargin: 18

        Canvas {
            id: ring
            anchors.fill: parent
            antialiasing: true

            onPaint: {
                const ctx = getContext("2d");
                const cx = width / 2;
                const cy = height / 2;
                const nested = dial.showNested;
                const outerRadius = Math.min(width, height) / 2 - 7;
                const innerRadius = nested ? outerRadius - 14 : outerRadius;
                const ringRemaining = dial.promoteOuter ? dial.outerRemaining : dial.remaining;
                const ringExhausted = dial.promoteOuter ? dial.outerExhausted : dial.exhausted;
                const innerProgress = (dial.closed || ringExhausted) ? 0 : ringRemaining / 100;
                const outerProgress = (dial.closed || dial.outerExhausted) ? 0 : dial.outerRemaining / 100;
                const sweep = dial.fetchPhase * Math.PI * 2;
                ctx.reset();
                ctx.lineCap = "round";
                function track(radius, width, alpha) {
                    ctx.strokeStyle = Qt.rgba(1, 1, 1, alpha);
                    ctx.lineWidth = width;
                    ctx.beginPath();
                    ctx.arc(cx, cy, radius, 0, Math.PI * 2);
                    ctx.stroke();
                }
                function travel(radius, width) {
                    const span = Math.PI * 0.85;
                    const start = -Math.PI / 2 + sweep;
                    ctx.strokeStyle = Qt.rgba(1, 1, 1, 0.9);
                    ctx.lineWidth = width;
                    ctx.beginPath();
                    ctx.arc(cx, cy, radius, start, start + span);
                    ctx.stroke();
                }
                if (nested) {
                    track(outerRadius, 5, dial.outerReady ? 0.10 : 0.16);
                    if (!dial.closed && !dial.outerReady)
                        travel(outerRadius, 5);
                    else if (outerProgress > 0) {
                        ctx.strokeStyle = Qt.rgba(1, 1, 1, 0.62);
                        ctx.lineWidth = 5;
                        ctx.beginPath();
                        ctx.arc(cx, cy, outerRadius, -Math.PI / 2, -Math.PI / 2 + (Math.PI * 2 * outerProgress));
                        ctx.stroke();
                    }
                }
                track(innerRadius, nested ? 6 : 7, dial.ready ? 0.12 : 0.16);
                if (!dial.closed && !dial.ready && !dial.entryAbsent)
                    travel(innerRadius, nested ? 6 : 7);
                else if (innerProgress > 0) {
                    ctx.strokeStyle = "#ffffff";
                    ctx.lineWidth = nested ? 6 : 7;
                    ctx.beginPath();
                    ctx.arc(cx, cy, innerRadius, -Math.PI / 2, -Math.PI / 2 + (Math.PI * 2 * innerProgress));
                    ctx.stroke();
                }
            }
        }

        Text {
            visible: dial.closed || !dial.showNested
            anchors.centerIn: parent
            text: dial.closed ? "X" : dial.remainingMark(dial.ready, dial.promoteOuter ? dial.outerExhausted : dial.exhausted, dial.promoteOuter ? dial.outerRemaining : dial.remaining)
            color: "#ffffff"
            font.family: "JetBrainsMono Nerd Font"
            font.pixelSize: 22
            font.weight: Font.Bold
        }

        Column {
            visible: dial.hasOuter && !dial.closed && !dial.promoteOuter && !dial.outerAbsent
            anchors.centerIn: parent
            spacing: 1

            Row {
                spacing: 5
                anchors.horizontalCenter: parent.horizontalCenter
                Text {
                    text: dial.centerMark
                    color: Qt.rgba(1, 1, 1, 0.42)
                    font.family: "JetBrainsMono Nerd Font"
                    font.pixelSize: 9
                    font.weight: Font.Bold
                    anchors.verticalCenter: parent.verticalCenter
                }
                Text {
                    text: dial.remainingMark(dial.ready, dial.exhausted, dial.remaining)
                    color: "#ffffff"
                    font.family: "JetBrainsMono Nerd Font"
                    font.pixelSize: 15
                    font.weight: Font.Bold
                    anchors.verticalCenter: parent.verticalCenter
                }
            }

            Row {
                spacing: 5
                anchors.horizontalCenter: parent.horizontalCenter
                Text {
                    text: dial.outerCenterMark
                    color: Qt.rgba(1, 1, 1, 0.38)
                    font.family: "JetBrainsMono Nerd Font"
                    font.pixelSize: 9
                    font.weight: Font.Bold
                    anchors.verticalCenter: parent.verticalCenter
                }
                Text {
                    text: dial.remainingMark(dial.outerReady, dial.outerExhausted, dial.outerRemaining)
                    color: Qt.rgba(1, 1, 1, 0.78)
                    font.family: "JetBrainsMono Nerd Font"
                    font.pixelSize: 15
                    font.weight: Font.Bold
                    anchors.verticalCenter: parent.verticalCenter
                }
            }
        }
    }

    Column {
        anchors.horizontalCenter: parent.horizontalCenter
        anchors.top: ringHost.bottom
        anchors.topMargin: 8
        spacing: 2

        Text {
            visible: !dial.closed
            anchors.horizontalCenter: parent.horizontalCenter
            text: dial.ready ? ((dial.showNested || dial.promoteOuter) && dial.activeMark.length ? (dial.activeMark + "  " + dial.resetPhrase) : dial.resetPhrase) : "fetching"
            color: Qt.rgba(1, 1, 1, dial.ready ? 0.78 : (0.34 + 0.28 * Math.abs(Math.sin(dial.fetchPhase * Math.PI * 2))))
            font.family: "JetBrainsMono Nerd Font"
            font.pixelSize: 10
            font.weight: Font.DemiBold
        }

        Text {
            visible: dial.hasOuter && !dial.closed && !dial.promoteOuter && !dial.outerAbsent
            anchors.horizontalCenter: parent.horizontalCenter
            text: dial.outerReady ? (dial.outerCenterMark.length ? (dial.outerCenterMark + "  " + dial.outerResetPhrase) : dial.outerResetPhrase) : "fetching"
            color: Qt.rgba(1, 1, 1, dial.outerReady ? 0.62 : (0.28 + 0.24 * Math.abs(Math.sin(dial.fetchPhase * Math.PI * 2))))
            font.family: "JetBrainsMono Nerd Font"
            font.pixelSize: 10
            font.weight: Font.DemiBold
        }
    }

    MouseArea {
        anchors.fill: parent
        cursorShape: Qt.PointingHandCursor
        onClicked: {
            if (dial.link)
                Quickshell.execDetached(["xdg-open", dial.link]);
        }
    }

    Connections {
        target: dial
        function onRemainingChanged() { ring.requestPaint(); }
        function onOuterRemainingChanged() { ring.requestPaint(); }
        function onReadyChanged() { ring.requestPaint(); }
        function onOuterReadyChanged() { ring.requestPaint(); }
        function onExhaustedChanged() { ring.requestPaint(); }
        function onOuterExhaustedChanged() { ring.requestPaint(); }
        function onHasOuterChanged() { ring.requestPaint(); }
        function onRingSizeChanged() { ring.requestPaint(); }
        function onFetchPhaseChanged() { ring.requestPaint(); }
        function onVisibleChanged() { if (visible) ring.requestPaint(); }
    }
}
