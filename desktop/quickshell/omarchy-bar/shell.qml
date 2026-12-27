import QtQuick
import Quickshell
import Quickshell.Hyprland
import Quickshell.Io
import Quickshell.Wayland

ShellRoot {
    id: root

    property var barData: ({ workspaces: [], system: {}, looptab: { running: false, count: 0, jobs: [] }, agents: { total: 0, working: 0, idle: 0, sessions: [] } })
    property string hourText: ""
    property string minuteText: ""
    property string dayText: ""
    property string dateText: ""
    property bool statusQueued: false
    property bool updateCheckQueued: false
    property bool updateAvailable: false
    property string updateMessage: ""
    property bool toastVisible: false
    property string toastTitle: ""
    property string toastBody: ""
    property string toastUrgency: "normal"
    property real looptabNowMs: Date.now()

    readonly property color ink: "#ffffff"
    readonly property color paper: "#000000"
    readonly property color muted: "#8a8a8a"
    readonly property color hairline: Qt.rgba(1, 1, 1, 0.18)
    readonly property var system: barData.system || ({})
    readonly property var looptab: barData.looptab || ({ running: false, count: 0, jobs: [] })
    readonly property var gmail: barData.gmail || ({ running: false, task: "", started_at: "" })
    readonly property var c3po: barData.c3po || ({ running: false, task: "", started_at: "" })
    readonly property var agents: barData.agents || ({ total: 0, working: 0, idle: 0, sessions: [] })
    readonly property var usage: barData.usage || ({})

    function runDetached(command) {
        action.command = ["bash", "-lc", "setsid -f " + command + " >/dev/null 2>&1"];
        action.running = true;
    }

    function clamp(value, fallback) {
        const parsed = Number(value);
        if (Number.isNaN(parsed))
            return fallback;
        return Math.max(0, Math.min(100, parsed));
    }

    function workspaceLabel(workspace) {
        return String(workspace.name || workspace.id);
    }

    function looptabActiveJobs() {
        const jobs = root.looptab.jobs || [];
        if (!Array.isArray(jobs))
            return [];

        return jobs.slice().sort((a, b) => {
            const aStart = String(a.started_at || "");
            const bStart = String(b.started_at || "");
            if (aStart !== bStart)
                return aStart < bStart ? -1 : 1;
            return String(a.job_id || "").localeCompare(String(b.job_id || ""));
        });
    }

    function looptabElapsedMillis(job) {
        const started = Date.parse(String(job.started_at || ""));
        if (!Number.isNaN(started))
            return Math.max(0, Math.floor(root.looptabNowMs - started));

        const duration = Number(job.duration_millis || 0);
        return Number.isNaN(duration) ? 0 : Math.max(0, Math.floor(duration));
    }

    function padNumber(value, width) {
        let text = String(Math.floor(Math.max(0, value)));
        while (text.length < width)
            text = "0" + text;
        return text;
    }

    function formatLooptabElapsed(ms) {
        const safeMs = Math.max(0, Math.floor(Number(ms) || 0));
        const millis = safeMs % 1000;
        const totalSeconds = Math.floor(safeMs / 1000);
        const seconds = totalSeconds % 60;
        const minutes = Math.floor(totalSeconds / 60) % 60;
        const hours = Math.floor(totalSeconds / 3600);

        if (hours > 0)
            return hours + ":" + root.padNumber(minutes, 2) + ":" + root.padNumber(seconds, 2) + "." + root.padNumber(millis, 3);
        if (totalSeconds >= 60)
            return Math.floor(totalSeconds / 60) + ":" + root.padNumber(seconds, 2) + "." + root.padNumber(millis, 3);
        return seconds + "." + root.padNumber(millis, 3) + "s";
    }

    function looptabProcessName(job, fallbackIndex) {
        if (!job || typeof job !== "object")
            return String(fallbackIndex);
        const cleanToken = (raw) => {
            const s = String(raw || "").trim().replace(/^@/, "");
            const slash = s.lastIndexOf("/");
            return slash >= 0 ? s.slice(slash + 1) : s;
        };
        const isSubcommand = (raw) => {
            const s = String(raw || "").trim();
            return s.length > 0 && s[0] !== "-" && s.indexOf("/") < 0;
        };
        if (Array.isArray(job.command) && job.command.length > 0) {
            const base = cleanToken(job.command[0]);
            if (base) {
                if (job.command.length > 1 && isSubcommand(job.command[1]))
                    return (base + " " + String(job.command[1]).trim()).slice(0, 24);
                return base.slice(0, 24);
            }
        }
        if (job.agent) {
            const ag = cleanToken(job.agent);
            if (ag)
                return ag.slice(0, 24);
        }
        if (job.action_display) {
            const head = String(job.action_display).split(/\s+(?:\?|:|&&)\s+/)[0].trim();
            const parts = head.split(/\s+/).filter(Boolean);
            if (parts.length > 0) {
                const base = cleanToken(parts[0]);
                if (parts.length > 1 && isSubcommand(parts[1]))
                    return (base + " " + parts[1]).slice(0, 24);
                return base.slice(0, 24);
            }
        }
        return String(job.job_id || fallbackIndex);
    }

    function looptabStatusText(jobs) {
        const activeJobs = jobs || root.looptabActiveJobs();
        const tokens = [];
        for (let i = 0; i < activeJobs.length; i++)
            tokens.push("[" + root.looptabProcessName(activeJobs[i], i) + ":" + root.formatLooptabElapsed(root.looptabElapsedMillis(activeJobs[i])) + "]");
        if (root.gmail && root.gmail.running === true) {
            const label = String(root.gmail.task || "gmail clean").trim() || "gmail clean";
            tokens.push("[" + label + ":" + root.formatLooptabElapsed(root.looptabElapsedMillis({ started_at: root.gmail.started_at })) + "]");
        }
        if (root.c3po && root.c3po.running === true) {
            const label = String(root.c3po.task || "c3po release").trim() || "c3po release";
            tokens.push("[" + label + ":" + root.formatLooptabElapsed(root.looptabElapsedMillis({ started_at: root.c3po.started_at })) + "]");
        }
        return tokens.join(" ");
    }

    function refreshStatus() {
        if (statusProc.running) {
            root.statusQueued = true;
            return;
        }

        statusProc.running = true;
    }

    function refreshStatusSoon(delay) {
        statusKick.interval = delay === undefined ? 25 : delay;
        statusKick.restart();
    }

    function refreshUpdateStatus() {
        if (updateProc.running) {
            root.updateCheckQueued = true;
            return;
        }

        updateProc.running = true;
    }

    function showToast(title, body, urgency) {
        root.toastTitle = String(title || "").trim();
        root.toastBody = String(body || "").trim();
        root.toastUrgency = String(urgency || "normal").toLowerCase();
        root.toastVisible = root.toastTitle.length > 0 || root.toastBody.length > 0;
        toastTimer.interval = root.toastUrgency === "critical" ? 9000 : 5200;
        toastTimer.restart();
    }

    IpcHandler {
        target: "bar"

        function notify(title: string, body: string, urgency: string) : string {
            root.showToast(title, body, urgency);
            return "ok";
        }
    }

    Process {
        id: statusProc
        running: false
        command: [Quickshell.shellDir + "/status.sh"]

        onExited: {
            if (root.statusQueued) {
                root.statusQueued = false;
                root.refreshStatusSoon(25);
            }
        }

        stdout: StdioCollector {
            onStreamFinished: {
                try {
                    root.barData = JSON.parse(this.text);
                } catch (error) {
                    console.warn("omarchy-bar status parse failed:", error);
                }
            }
        }
    }

    Process {
        id: action
        running: false
    }

    Process {
        id: looptabStatusProc
        running: true
        command: ["mf", "cockpit", "looptab", "status", "watch"]

        onExited: {
            looptabStatusRestart.restart();
        }

        stdout: SplitParser {
            splitMarker: "\n"

            function onRead(data) {
                const text = String(data || "").trim();
                if (text.length === 0)
                    return;

                try {
                    const current = root.barData || {};
                    root.barData = {
                        workspaces: current.workspaces || [],
                        activeWorkspace: current.activeWorkspace || 0,
                        system: current.system || {},
                        looptab: JSON.parse(text),
                        agents: current.agents || { total: 0, working: 0, idle: 0, sessions: [] }
                    };
                } catch (error) {
                    console.warn("omarchy-bar looptab status parse failed:", error);
                }
            }
        }
    }

    Process {
        id: updateProc
        running: false
        command: [Quickshell.shellDir + "/update-status.sh"]

        onExited: {
            if (root.updateCheckQueued) {
                root.updateCheckQueued = false;
                root.refreshUpdateStatus();
            }
        }

        stdout: StdioCollector {
            onStreamFinished: {
                const message = this.text.trim();
                root.updateMessage = message;
                root.updateAvailable = message.startsWith("Omarchy update available (");
            }
        }
    }

    Connections {
        target: Hyprland

        function onFocusedWorkspaceChanged() {
            root.refreshStatusSoon(0);
        }

        function onRawEvent(event) {
            const name = event.name || "";
            if (name.indexOf("workspace") !== -1 || name === "openwindow" || name === "closewindow" || name === "movewindow")
                root.refreshStatusSoon(25);
        }
    }

    Timer {
        id: statusKick
        interval: 25
        repeat: false
        onTriggered: root.refreshStatus()
    }

    Timer {
        interval: 2000
        repeat: true
        running: true
        triggeredOnStart: true
        onTriggered: root.refreshStatus()
    }

    Timer {
        interval: 500
        repeat: true
        running: Number(root.agents.working || 0) > 0
        onTriggered: root.refreshStatus()
    }

    Timer {
        id: looptabStatusRestart
        interval: 1000
        repeat: false
        onTriggered: looptabStatusProc.running = true
    }

    Timer {
        interval: 33
        repeat: true
        running: root.looptabActiveJobs().length > 0
        triggeredOnStart: true
        onTriggered: root.looptabNowMs = Date.now()
    }

    Timer {
        interval: 21600000
        repeat: true
        running: true
        triggeredOnStart: true
        onTriggered: root.refreshUpdateStatus()
    }

    Timer {
        interval: 1000
        repeat: true
        running: true
        triggeredOnStart: true

        onTriggered: {
            const now = new Date();
            root.hourText = Qt.formatDateTime(now, "HH");
            root.minuteText = Qt.formatDateTime(now, "mm");
            root.dayText = Qt.formatDateTime(now, "ddd").toUpperCase();
            root.dateText = Qt.formatDateTime(now, "MM.dd");
        }
    }

    Timer {
        id: toastTimer
        interval: 5200
        repeat: false
        onTriggered: root.toastVisible = false
    }

    PanelWindow {
        id: panel
        anchors {
            top: true
            left: true
            right: true
        }

        implicitHeight: 12
        exclusiveZone: 10
        color: "transparent"

        WlrLayershell.layer: WlrLayer.Top
        WlrLayershell.namespace: "omarchy-quickshell-bar"

        Item {
            anchors.fill: parent

            WorkspaceTrace {
                id: workspaceTraceItem

                anchors {
                    left: parent.left
                    leftMargin: 12
                    top: parent.top
                    topMargin: 1
                }
            }

            UsageTrace {
                id: usageTraceItem

                anchors {
                    left: workspaceTraceItem.right
                    leftMargin: 6
                    top: parent.top
                    topMargin: 1
                }
            }

            CodexActivityTrace {
                anchors {
                    left: usageTraceItem.right
                    leftMargin: 6
                    top: parent.top
                    topMargin: 1
                }
            }

            TimeTrace {
                anchors {
                    horizontalCenter: parent.horizontalCenter
                    top: parent.top
                    topMargin: 1
                }
            }

            MeterTrace {
                id: meterTrace

                anchors {
                    right: parent.right
                    rightMargin: root.updateAvailable ? 34 : 12
                    top: parent.top
                    topMargin: 1
                }
            }

            UpdateIndicator {
                anchors {
                    right: parent.right
                    rightMargin: 12
                    top: parent.top
                    topMargin: 1
                }
            }
        }
    }

    PanelWindow {
        id: toastPanel

        visible: root.toastVisible
        implicitWidth: 360
        implicitHeight: root.toastBody.length > 0 ? 58 : 38
        exclusiveZone: 0
        color: "transparent"

        WlrLayershell.layer: WlrLayer.Top
        WlrLayershell.namespace: "omarchy-quickshell-toast"

        anchors {
            top: true
            right: true
        }

        margins {
            top: 18
            right: 12
        }

        Rectangle {
            anchors.fill: parent
            radius: 3
            color: Qt.rgba(0, 0, 0, 0.76)
            border.width: 1
            border.color: root.toastUrgency === "critical" ? Qt.rgba(1, 1, 1, 0.72) : Qt.rgba(1, 1, 1, 0.18)
        }

        Rectangle {
            anchors {
                left: parent.left
                top: parent.top
                bottom: parent.bottom
            }
            width: 2
            color: root.toastUrgency === "critical" ? root.ink : Qt.rgba(1, 1, 1, 0.62)
        }

        Column {
            anchors {
                left: parent.left
                right: parent.right
                verticalCenter: parent.verticalCenter
                leftMargin: 14
                rightMargin: 14
            }
            spacing: 4

            Text {
                width: parent.width
                text: root.toastTitle
                color: root.ink
                elide: Text.ElideRight
                font.family: "JetBrainsMono Nerd Font"
                font.pixelSize: 9
                font.weight: Font.Bold
            }

            Text {
                visible: root.toastBody.length > 0
                width: parent.width
                text: root.toastBody
                color: "#9a9a9a"
                wrapMode: Text.WordWrap
                maximumLineCount: 2
                elide: Text.ElideRight
                font.family: "JetBrainsMono Nerd Font"
                font.pixelSize: 8
            }
        }

        MouseArea {
            anchors.fill: parent
            cursorShape: Qt.PointingHandCursor
            onClicked: root.toastVisible = false
        }
    }

    component UpdateIndicator: Item {
        id: updateIndicator

        visible: root.updateAvailable
        width: 14
        height: 10

        Text {
            anchors.centerIn: parent
            text: ""
            color: root.ink
            font.family: "JetBrainsMono Nerd Font"
            font.pixelSize: 8
            font.weight: Font.Bold
        }

        MouseArea {
            anchors.fill: parent
            cursorShape: Qt.PointingHandCursor
            onClicked: root.runDetached("omarchy-launch-floating-terminal-with-presentation omarchy-update")
        }
    }

    component WorkspaceTrace: Item {
        id: workspaceTrace

        property int activeId: Number(root.barData.activeWorkspace || 0)

        width: 24
        height: 10

        Text {
            anchors.centerIn: parent
            horizontalAlignment: Text.AlignHCenter
            verticalAlignment: Text.AlignVCenter
            text: workspaceTrace.activeId > 0 ? root.workspaceLabel({ id: workspaceTrace.activeId, name: String(workspaceTrace.activeId) }) : "-"
            color: root.ink
            font.family: "JetBrainsMono Nerd Font"
            font.pixelSize: 8
            font.weight: Font.Bold
        }
    }

    component TimeTrace: Item {
        id: timeTrace

        width: 43
        height: 10

        Text {
            anchors.centerIn: parent
            text: root.hourText + ":" + root.minuteText
            color: root.ink
            font.family: "JetBrainsMono Nerd Font"
            font.pixelSize: 8
            font.weight: Font.Bold
        }
    }

    component CodexActivityTrace: Item {
        id: codexTrace

        property var jobs: root.looptabActiveJobs()
        property int total: Number(root.agents.total || 0)
        property int working: Number(root.agents.working || 0)
        property int idle: Number(root.agents.idle || 0)
        property bool looptabActive: jobs.length > 0 || (root.gmail && root.gmail.running === true) || (root.c3po && root.c3po.running === true)
        property bool tmActive: working > 0
        property bool active: looptabActive || tmActive
        property string looptabStatus: root.looptabStatusText(jobs)
        property string status: "[TM:" + working + "/" + total + "]"
        property real phase: 0
        property real tmStatusWidth: tmActive ? tmStatusMetrics.advanceWidth : 0
        property real labelSpacing: looptabActive && tmActive ? 5 : 0
        property real looptabStatusWidth: looptabActive ? Math.min(loopStatusMetrics.advanceWidth, Math.max(0, 460 - tmStatusWidth - labelSpacing)) : 0
        property real labelsWidth: looptabStatusWidth + labelSpacing + tmStatusWidth

        visible: active
        width: visible ? 32 + labelsWidth : 0
        height: 10

        TextMetrics {
            id: loopStatusMetrics

            text: codexTrace.looptabStatus
            font.family: "JetBrainsMono Nerd Font"
            font.pixelSize: 7
            font.weight: Font.Bold
        }

        TextMetrics {
            id: tmStatusMetrics

            text: codexTrace.status
            font.family: "JetBrainsMono Nerd Font"
            font.pixelSize: 7
            font.weight: Font.Bold
        }

        NumberAnimation on phase {
            from: 0
            to: 1
            duration: 1100
            loops: Animation.Infinite
            running: codexTrace.visible
        }

        Canvas {
            id: codexPulse
            width: 28
            height: 9

            anchors {
                left: parent.left
                verticalCenter: parent.verticalCenter
            }

            onPaint: {
                const ctx = getContext("2d");
                ctx.reset();
                ctx.lineWidth = 1.1;
                ctx.lineCap = "round";

                for (let i = 0; i < 4; i++) {
                    const local = (codexTrace.phase + i * 0.22) % 1;
                    const alpha = 0.18 + 0.82 * Math.pow(1 - Math.abs(local - 0.5) * 2, 2);
                    const x = 4 + i * 6;
                    const lift = 1.5 * Math.sin((local * Math.PI * 2));
                    ctx.strokeStyle = "rgba(255, 255, 255, " + alpha + ")";
                    ctx.beginPath();
                    ctx.moveTo(x, 6.5 + lift);
                    ctx.lineTo(x + 3.2, 2.5 - lift);
                    ctx.stroke();
                }
            }

            Connections {
                target: codexTrace

                function onPhaseChanged() {
                    codexPulse.requestPaint();
                }

                function onActiveChanged() {
                    codexPulse.requestPaint();
                }

                function onTotalChanged() {
                    codexPulse.requestPaint();
                }
            }

            Component.onCompleted: requestPaint()
        }

        Row {
            anchors {
                left: codexPulse.right
                leftMargin: 4
                verticalCenter: parent.verticalCenter
            }

            height: parent.height
            spacing: codexTrace.labelSpacing

            Text {
                id: loopStatus

                visible: codexTrace.looptabActive
                width: visible ? codexTrace.looptabStatusWidth : 0
                anchors.verticalCenter: parent.verticalCenter
                text: codexTrace.looptabStatus
                color: root.ink
                elide: Text.ElideRight
                font.family: "JetBrainsMono Nerd Font"
                font.pixelSize: 7
                font.weight: Font.Bold

                MouseArea {
                    anchors.fill: parent
                    cursorShape: Qt.PointingHandCursor
                    onClicked: root.runDetached("omarchy-launch-floating-terminal-with-presentation mf cockpit looptab inspect")
                }
            }

            Text {
                id: tmStatus

                visible: codexTrace.tmActive
                width: visible ? codexTrace.tmStatusWidth : 0
                anchors.verticalCenter: parent.verticalCenter
                text: codexTrace.status
                color: root.ink
                elide: Text.ElideRight
                font.family: "JetBrainsMono Nerd Font"
                font.pixelSize: 7
                font.weight: Font.Bold

                MouseArea {
                    anchors.fill: parent
                    cursorShape: Qt.PointingHandCursor
                    onClicked: root.runDetached("mf open picker")
                }
            }
        }

        MouseArea {
            visible: codexTrace.active
            anchors {
                left: parent.left
                top: parent.top
                bottom: parent.bottom
            }
            width: codexPulse.width
            cursorShape: Qt.PointingHandCursor
            onClicked: {
                if (codexTrace.looptabActive)
                    root.runDetached("omarchy-launch-floating-terminal-with-presentation mf cockpit looptab inspect");
                else
                    root.runDetached("mf open picker");
            }
        }
    }

    component UsageTrace: Item {
        width: grokUsage.width + 6 + codexUsage.width
        height: 10

        Row {
            anchors.fill: parent
            spacing: 6

            UsageGauge {
                id: grokUsage
                label: "G"
                entry: root.usage.grok || ({})
                link: "https://grok.com"
            }

            UsageGauge {
                id: codexUsage
                label: "C"
                entry: root.usage.codex || ({})
                link: "https://chatgpt.com/codex/settings/usage"
            }
        }
    }

    component UsageGauge: Item {
        id: usageMeter

        property string label: ""
        property var entry: ({})
        property string link: ""
        readonly property bool ready: !!(entry && entry.ok)
        readonly property string resetText: ready && entry.reset_label ? entry.reset_label : "—"
        readonly property real remaining: root.clamp(entry && entry.remaining, 0)
        readonly property bool exhausted: ready && remaining <= 0

        width: usageCluster.width
        height: 10
        opacity: ready ? 1 : 0.32

        Row {
            id: usageCluster
            height: parent.height
            spacing: 2

            Text {
                anchors.verticalCenter: parent.verticalCenter
                text: "["
                color: root.ink
                font.family: "JetBrainsMono Nerd Font"
                font.pixelSize: 6
                font.weight: Font.Bold
            }

            Text {
                anchors.verticalCenter: parent.verticalCenter
                text: usageMeter.label
                color: root.ink
                font.family: "JetBrainsMono Nerd Font"
                font.pixelSize: 6
                font.weight: Font.Black
            }

            Text {
                visible: usageMeter.exhausted
                width: visible ? implicitWidth : 0
                anchors.verticalCenter: parent.verticalCenter
                text: "X"
                color: root.ink
                font.family: "JetBrainsMono Nerd Font"
                font.pixelSize: 6
                font.weight: Font.Bold
            }

            Canvas {
                id: usageRing
                visible: !usageMeter.exhausted
                width: visible ? 9 : 0
                height: 9
                anchors.verticalCenter: parent.verticalCenter

            onPaint: {
                const ctx = getContext("2d");
                const cx = width / 2;
                const cy = height / 2;
                const progress = Math.max(0, Math.min(100, usageMeter.remaining));
                ctx.reset();
                ctx.lineWidth = 1.15;
                ctx.lineCap = "round";
                const radius = 3.2;
                ctx.strokeStyle = "rgba(255, 255, 255, 0.14)";
                ctx.beginPath();
                ctx.arc(cx, cy, radius, 0, Math.PI * 2);
                ctx.stroke();
                ctx.strokeStyle = "#ffffff";
                ctx.beginPath();
                ctx.arc(cx, cy, radius, -Math.PI / 2, -Math.PI / 2 + (Math.PI * 2 * progress / 100));
                ctx.stroke();
            }

            Connections {
                target: usageMeter
                function onRemainingChanged() {
                    usageRing.requestPaint();
                }
                function onReadyChanged() {
                    usageRing.requestPaint();
                }
            }

            Component.onCompleted: requestPaint()
            }

            Text {
                anchors.verticalCenter: parent.verticalCenter
                text: usageMeter.resetText
                color: root.ink
                font.family: "JetBrainsMono Nerd Font"
                font.pixelSize: 6
                font.weight: Font.Bold
            }

            Text {
                anchors.verticalCenter: parent.verticalCenter
                text: "]"
                color: root.ink
                font.family: "JetBrainsMono Nerd Font"
                font.pixelSize: 6
                font.weight: Font.Bold
            }
        }

        TapHandler {
            enabled: usageMeter.link.length > 0
            onTapped: root.runDetached("xdg-open " + usageMeter.link)
        }
    }

    component MeterTrace: Item {
        width: 92
        height: 10

        Row {
            anchors.centerIn: parent
            spacing: 5

            GaugeDot {
                label: "C"
                value: root.clamp(root.system.cpu, 0)
            }

            GaugeDot {
                label: "M"
                value: root.clamp(root.system.mem, 0)
            }

            GaugeDot {
                label: "D"
                value: root.clamp(root.system.storage, 0)
            }

            GaugeDot {
                label: "B"
                value: root.clamp(root.system.batteryCapacity, 0)
                muted: !root.system.batteryCapacity
            }
        }
    }

    component GaugeDot: Item {
        id: meter

        property string label: ""
        property real value: 0
        property bool muted: false

        width: 18
        height: 10
        opacity: muted ? 0.32 : 1

        Text {
            anchors {
                left: parent.left
                verticalCenter: parent.verticalCenter
            }
            text: meter.label
            color: root.ink
            font.family: "JetBrainsMono Nerd Font"
            font.pixelSize: 6
            font.weight: Font.Black
        }

        Canvas {
            id: ring
            width: 9
            height: 9
            anchors {
                right: parent.right
                verticalCenter: parent.verticalCenter
            }

            onPaint: {
                const ctx = getContext("2d");
                const cx = width / 2;
                const cy = height / 2;
                const radius = 3.2;
                const progress = Math.max(0, Math.min(100, meter.value));
                ctx.reset();
                ctx.lineWidth = 1.15;
                ctx.lineCap = "round";
                ctx.strokeStyle = "rgba(255, 255, 255, 0.14)";
                ctx.beginPath();
                ctx.arc(cx, cy, radius, 0, Math.PI * 2);
                ctx.stroke();
                ctx.strokeStyle = "#ffffff";
                ctx.beginPath();
                ctx.arc(cx, cy, radius, -Math.PI / 2, -Math.PI / 2 + (Math.PI * 2 * progress / 100));
                ctx.stroke();
            }

            Connections {
                target: meter
                function onValueChanged() {
                    ring.requestPaint();
                }
            }

            Component.onCompleted: requestPaint()
        }
    }
}
