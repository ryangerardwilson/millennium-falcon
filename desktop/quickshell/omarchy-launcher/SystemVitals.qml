import QtQuick

Item {
    id: panel

    property var vitals: ({})
    property bool refreshing: false
    property color accent: "#ffffff"
    property real columnWidth: 64

    readonly property bool ready: !!(vitals && vitals.ok)
    readonly property var cpuEntry: (vitals && vitals.cpu) ? vitals.cpu : ({})
    readonly property var memEntry: (vitals && vitals.memory) ? vitals.memory : ({})
    readonly property var diskEntry: (vitals && vitals.disk) ? vitals.disk : ({})
    readonly property var batEntry: (vitals && vitals.battery) ? vitals.battery : ({})
    readonly property bool batCharging: !!(batEntry.present && batEntry.status === "Charging")
    readonly property bool batLow: !!(batEntry.present && batEntry.status === "Discharging" && Number(batEntry.percent) <= 15)

    width: vitalsRow.width
    height: vitalsRow.height

    function formatPct(entry, isBattery) {
        const ok = isBattery ? !!(entry && entry.ok && entry.present) : !!(entry && entry.ok);
        const parsed = Number(entry && entry.percent);
        if (!ok || Number.isNaN(parsed))
            return "—";
        return String(Math.round(Math.max(0, Math.min(100, parsed))));
    }

    function cpuSub() {
        if (!cpuEntry || !cpuEntry.ok)
            return panel.ready ? "—" : "...";
        const ghz = Number(cpuEntry.freq_ghz);
        if (!Number.isNaN(ghz) && ghz > 0)
            return ghz.toFixed(1) + "GHz";
        const active = Number(cpuEntry.active_cores);
        const cores = Number(cpuEntry.cores);
        if (!Number.isNaN(active) && !Number.isNaN(cores) && cores > 0)
            return active.toFixed(1) + "/" + Math.round(cores) + "C";
        return "—";
    }

    function gibPair(entry) {
        if (!entry || !entry.ok)
            return panel.ready ? "—" : "...";
        const used = Number(entry.used_gib);
        const total = Number(entry.total_gib);
        if (Number.isNaN(used) || Number.isNaN(total) || total <= 0)
            return "—";
        const u = used >= 100 ? String(Math.round(used)) : used.toFixed(1);
        const t = total >= 100 ? String(Math.round(total)) : String(Math.round(total));
        return u + "/" + t + "G";
    }

    function batSub() {
        if (!batEntry || !batEntry.ok || !batEntry.present)
            return panel.ready ? "N/A" : "...";
        const watts = Number(batEntry.watts);
        if (!Number.isNaN(watts) && watts > 0) {
            const sign = batEntry.status === "Charging" ? "+" : "-";
            return sign + watts.toFixed(1) + "W";
        }
        const wh = Number(batEntry.wh_now);
        if (!Number.isNaN(wh) && wh > 0)
            return wh.toFixed(1) + "Wh";
        return batEntry.status || "BAT";
    }

    readonly property var metrics: [
        {
            "label": "Cpu",
            "value": panel.formatPct(panel.cpuEntry, false),
            "available": !!(panel.cpuEntry && panel.cpuEntry.ok),
            "sub": panel.cpuSub(),
            "charging": false,
            "alertPulse": false
        },
        {
            "label": "Mem",
            "value": panel.formatPct(panel.memEntry, false),
            "available": !!(panel.memEntry && panel.memEntry.ok),
            "sub": panel.gibPair(panel.memEntry),
            "charging": false,
            "alertPulse": false
        },
        {
            "label": "Disk",
            "value": panel.formatPct(panel.diskEntry, false),
            "available": !!(panel.diskEntry && panel.diskEntry.ok),
            "sub": panel.gibPair(panel.diskEntry),
            "charging": false,
            "alertPulse": false
        },
        {
            "label": "Bat",
            "value": panel.formatPct(panel.batEntry, true),
            "available": !!(panel.batEntry && panel.batEntry.ok && panel.batEntry.present),
            "sub": panel.batSub(),
            "charging": panel.batCharging,
            "alertPulse": panel.batLow
        }
    ]

    Row {
        id: vitalsRow

        spacing: 7

        Repeater {
            model: panel.metrics

            Row {
                id: cell

                required property var modelData
                required property int index

                spacing: vitalsRow.spacing

                Rectangle {
                    visible: cell.index > 0
                    width: 1
                    height: metricColumn.height
                    color: Qt.rgba(1, 1, 1, 0.15)
                }

                Column {
                    id: metricColumn

                    width: panel.columnWidth
                    spacing: 1
                    opacity: cell.modelData.available ? 1 : 0.38

                    Text {
                        width: parent.width
                        horizontalAlignment: Text.AlignHCenter
                        text: cell.modelData.label
                        color: "#707070"
                        font.family: "JetBrainsMono Nerd Font"
                        font.pixelSize: 9
                        font.capitalization: Font.SmallCaps
                        font.letterSpacing: 1
                    }

                    Row {
                        anchors.horizontalCenter: parent.horizontalCenter

                        Text {
                            id: readingValue

                            text: cell.modelData.value
                            color: panel.accent
                            font.family: "JetBrainsMono Nerd Font"
                            font.pixelSize: 13
                            font.features: {
                                "tnum": 1
                            }

                            SequentialAnimation on opacity {
                                running: panel.visible && cell.modelData.alertPulse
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

                        Text {
                            visible: cell.modelData.available
                            anchors.baseline: readingValue.baseline
                            text: cell.modelData.charging ? "%+" : "%"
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
                        elide: Text.ElideRight
                        text: cell.modelData.sub
                        color: "#707070"
                        font.family: "JetBrainsMono Nerd Font"
                        font.pixelSize: 9
                        font.letterSpacing: 0.5
                        font.features: {
                            "tnum": 1
                        }
                    }
                }
            }
        }
    }
}
