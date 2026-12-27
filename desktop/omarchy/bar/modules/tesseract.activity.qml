import QtQuick
import Quickshell
import Quickshell.Io

Item {
  id: root
  property var bar
  property string moduleName
  property var settings
  property var looptab: ({ running: false, count: 0, jobs: [] })
  property var clean: ({ running: false, started_at: "" })
  property var gmail: ({ running: false, task: "", started_at: "" })
  property var c3po: ({ running: false, task: "", started_at: "" })
  property var agents: ({ total: 0, working: 0, idle: 0, sessions: [] })
  property real nowMs: Date.now()
  property real phase: 0
  // Claude's spinner leaves its status row out of the tmux capture on some
  // frames. Hold a working session the same way the Tmux radial does so the
  // marks do not collapse and restart.
  property int agentWorkingHoldMs: 9000
  property var sessionWorkingUntil: ({})
  property var sessionPeakWorking: ({})

  readonly property color ink: bar ? bar.foreground : "#ffffff"
  readonly property var jobs: looptabActiveJobs()
  readonly property bool looptabActive: jobs.length > 0 || root.clean.running === true || root.gmail.running === true || (root.c3po && root.c3po.running === true)
  readonly property int working: Number(agents.working || 0)
  readonly property int unseen: Number(agents.unseen || 0)
  readonly property bool agentActive: working > 0 || unseen > 0
  readonly property bool active: looptabActive || agentActive
  readonly property string looptabStatus: looptabStatusText(jobs)
  // One running diamond per working agent, then one waiting diamond per agent
  // that finished unseen work in a settled session. Capped so the bar stays one line.
  readonly property int maxAgentCircles: 8
  readonly property int spinningCircles: Math.min(working, maxAgentCircles)
  readonly property int pausedCircles: Math.min(unseen, maxAgentCircles - spinningCircles)
  readonly property int hiddenCircles: working + unseen - spinningCircles - pausedCircles
  // Waiting diamonds ping every third pulse beat, staggered by waiting index.
  // The rhythm restarts when the unseen count rises, so the first new waiting
  // diamond pings at once and older ones keep to the next round.
  readonly property real pingEveryBeats: 3
  readonly property real pingBeats: 600 / 1100
  readonly property real pingStaggerBeats: pingEveryBeats / maxAgentCircles
  property int beat: 0
  property real lastPhase: 0
  property int lastUnseen: 0
  property real pingRiseBeat: 0
  property real pingOrigin: 0

  visible: active
  implicitWidth: visible ? row.width : 0
  implicitHeight: bar ? bar.barSize : 26

  onPhaseChanged: {
    if (phase < lastPhase)
      beat++
    lastPhase = phase
  }

  // Ping only when the unseen count rises. A running diamond that loses its
  // spin while the operator watches does not raise unseen, so it does not ping.
  onUnseenChanged: {
    const rose = unseen - lastUnseen
    lastUnseen = unseen
    if (rose <= 0)
      return
    const liveWorking = Math.min(Number(agents.working || 0), maxAgentCircles)
    const waiting = Math.min(unseen, maxAgentCircles - liveWorking)
    const firstNew = Math.max(0, waiting - rose)
    // Wait a turn so a pulse clock that was stopped has restarted from 0.
    if (firstNew < waiting)
      Qt.callLater(root.startPingRound, firstNew)
  }

  function looptabActiveJobs() {
    const jobs = root.looptab.jobs || []
    if (!Array.isArray(jobs))
      return []
    return jobs.slice().sort((a, b) => {
      const aStart = String(a.started_at || "")
      const bStart = String(b.started_at || "")
      if (aStart !== bStart)
        return aStart < bStart ? -1 : 1
      return String(a.job_id || "").localeCompare(String(b.job_id || ""))
    })
  }

  function padNumber(value, width) {
    let text = String(Math.floor(Math.max(0, value)))
    while (text.length < width)
      text = "0" + text
    return text
  }

  function formatElapsed(ms) {
    const safeMs = Math.max(0, Math.floor(Number(ms) || 0))
    const millis = safeMs % 1000
    const totalSeconds = Math.floor(safeMs / 1000)
    const seconds = totalSeconds % 60
    const minutes = Math.floor(totalSeconds / 60) % 60
    const hours = Math.floor(totalSeconds / 3600)
    if (hours > 0)
      return hours + ":" + padNumber(minutes, 2) + ":" + padNumber(seconds, 2) + "." + padNumber(millis, 3)
    if (totalSeconds >= 60)
      return Math.floor(totalSeconds / 60) + ":" + padNumber(seconds, 2) + "." + padNumber(millis, 3)
    return seconds + "." + padNumber(millis, 3) + "s"
  }

  function looptabElapsedMillis(job) {
    const started = Date.parse(String(job.started_at || ""))
    if (!Number.isNaN(started))
      return Math.max(0, Math.floor(root.nowMs - started))
    const duration = Number(job.duration_millis || 0)
    return Number.isNaN(duration) ? 0 : Math.max(0, Math.floor(duration))
  }

  function looptabProcessName(job, fallbackIndex) {
    if (!job || typeof job !== "object")
      return String(fallbackIndex)
    const cleanToken = (raw) => {
      const s = String(raw || "").trim().replace(/^@/, "")
      const slash = s.lastIndexOf("/")
      return slash >= 0 ? s.slice(slash + 1) : s
    }
    const isSubcommand = (raw) => {
      const s = String(raw || "").trim()
      return s.length > 0 && s[0] !== "-" && s.indexOf("/") < 0
    }
    if (Array.isArray(job.command) && job.command.length > 0) {
      const base = cleanToken(job.command[0])
      if (base) {
        if (job.command.length > 1 && isSubcommand(job.command[1]))
          return (base + " " + String(job.command[1]).trim()).slice(0, 24)
        return base.slice(0, 24)
      }
    }
    if (job.agent) {
      const ag = cleanToken(job.agent)
      if (ag)
        return ag.slice(0, 24)
    }
    if (job.action_display) {
      const head = String(job.action_display).split(/\s+(?:\?|:|&&)\s+/)[0].trim()
      const parts = head.split(/\s+/).filter(Boolean)
      if (parts.length > 0) {
        const base = cleanToken(parts[0])
        if (parts.length > 1 && isSubcommand(parts[1]))
          return (base + " " + parts[1]).slice(0, 24)
        return base.slice(0, 24)
      }
    }
    return String(job.job_id || fallbackIndex)
  }

  function looptabStatusText(jobs) {
    const tokens = []
    for (let i = 0; i < jobs.length; i++)
      tokens.push("[" + looptabProcessName(jobs[i], i) + ":" + formatElapsed(looptabElapsedMillis(jobs[i])) + "]")
    if (root.clean.running === true)
      tokens.push("[clean:" + formatElapsed(looptabElapsedMillis({ started_at: root.clean.started_at })) + "]")
    if (root.gmail && root.gmail.running === true) {
      const label = String(root.gmail.task || "gmail clean").trim() || "gmail clean"
      tokens.push("[" + label + ":" + formatElapsed(looptabElapsedMillis({ started_at: root.gmail.started_at })) + "]")
    }
    if (root.c3po && root.c3po.running === true) {
      const label = String(root.c3po.task || "c3po release").trim() || "c3po release"
      tokens.push("[" + label + ":" + formatElapsed(looptabElapsedMillis({ started_at: root.c3po.started_at })) + "]")
    }
    return tokens.join(" ")
  }

  function beatPosition() {
    return root.beat + root.phase
  }

  function startPingRound(firstSlot) {
    root.pingRiseBeat = beatPosition()
    root.pingOrigin = root.pingRiseBeat - firstSlot * root.pingStaggerBeats
  }

  // Progress from 0 to 1 of the ping on a waiting slot, or -1 when it is quiet.
  function pingProgress(slot) {
    const now = beatPosition()
    const sinceOrigin = now - root.pingOrigin - slot * root.pingStaggerBeats
    if (sinceOrigin < 0)
      return -1
    const age = sinceOrigin % root.pingEveryBeats
    if (age >= root.pingBeats || now - age < root.pingRiseBeat - 0.001)
      return -1
    return age / root.pingBeats
  }

  function refresh() {
    if (!statusProc.running)
      statusProc.running = true
  }

  function heldAgentCounts(parsedAgents) {
    const now = Date.now()
    const sessions = (parsedAgents && parsedAgents.sessions) || []
    const nextHolds = {}
    const nextPeaks = {}
    let working = 0
    let unseen = 0
    let total = 0

    for (let index = 0; index < sessions.length; index++) {
      const session = sessions[index]
      const name = String(session.name || "")
      const agentTotal = Number(session.agent_total || 0)
      const rawWorking = Number(session.agent_working || 0)
      const attached = Number(session.attached || 0) > 0
      const sessionUnseen = Number(session.agent_unseen || 0) === 1
      const existingHold = root.sessionWorkingUntil[name] || 0
      const existingPeak = Number(root.sessionPeakWorking[name] || 0)
      const holdUntil = rawWorking > 0 ? now + root.agentWorkingHoldMs : existingHold
      const displayWorking = rawWorking > 0 ? rawWorking : (holdUntil > now && agentTotal > 0 ? 1 : 0)

      let peakWorking = existingPeak
      if (attached) {
        peakWorking = rawWorking
      } else if (rawWorking > 0) {
        peakWorking = Math.max(existingPeak, rawWorking)
      }

      total += agentTotal
      working += displayWorking
      if (displayWorking === 0 && sessionUnseen && agentTotal > 0) {
        const finished = Math.min(agentTotal, peakWorking > 0 ? peakWorking : 1)
        unseen += finished
        nextPeaks[name] = finished
      } else if (displayWorking > 0 && peakWorking > 0) {
        nextPeaks[name] = Math.min(agentTotal, peakWorking)
      }
      if (holdUntil > now && agentTotal > 0)
        nextHolds[name] = holdUntil
    }

    root.sessionWorkingUntil = nextHolds
    root.sessionPeakWorking = nextPeaks
    return {
      total: total,
      working: working,
      unseen: unseen,
      idle: Math.max(0, total - working),
      sessions: sessions
    }
  }

  Process {
    id: statusProc
    command: [Quickshell.env("HOME") + "/.config/quickshell/omarchy-bar/status.sh"]
    stdout: StdioCollector {
      waitForEnd: true
      onStreamFinished: {
        try {
          const parsed = JSON.parse(text)
          root.looptab = parsed.looptab || ({ running: false, count: 0, jobs: [] })
          root.clean = parsed.clean || ({ running: false, started_at: "" })
          root.gmail = parsed.gmail || ({ running: false, task: "", started_at: "" })
          root.c3po = parsed.c3po || ({ running: false, task: "", started_at: "" })
          root.agents = root.heldAgentCounts(parsed.agents || ({ total: 0, working: 0, idle: 0, sessions: [] }))
        } catch (error) {
        }
      }
    }
  }

  Timer {
    interval: 1000
    running: true
    repeat: true
    triggeredOnStart: true
    onTriggered: {
      root.nowMs = Date.now()
      root.refresh()
    }
  }

  NumberAnimation on phase {
    from: 0
    to: 1
    duration: 1100
    loops: Animation.Infinite
    running: root.active
  }

  Row {
    id: row
    anchors.verticalCenter: parent.verticalCenter
    spacing: 4

    Canvas {
      id: pulse
      visible: root.active
      width: 28
      height: 12
      onPaint: {
        const ctx = getContext("2d")
        const ink = root.ink
        ctx.reset()
        ctx.lineWidth = 1.1
        ctx.lineCap = "round"
        for (let i = 0; i < 4; i++) {
          const local = (root.phase + i * 0.22) % 1
          const alpha = 0.18 + 0.82 * Math.pow(1 - Math.abs(local - 0.5) * 2, 2)
          const x = 4 + i * 6
          const lift = 1.5 * Math.sin(local * Math.PI * 2)
          ctx.strokeStyle = Qt.rgba(ink.r, ink.g, ink.b, alpha)
          ctx.beginPath()
          ctx.moveTo(x, 8.5 + lift)
          ctx.lineTo(x + 3.2, 4.5 - lift)
          ctx.stroke()
        }
      }
      Connections {
        target: root
        function onPhaseChanged() { pulse.requestPaint() }
        function onInkChanged() { pulse.requestPaint() }
      }
      Component.onCompleted: requestPaint()
    }

    Text {
      visible: root.looptabActive
      text: root.looptabStatus
      color: root.ink
      elide: Text.ElideRight
      font.family: bar ? bar.fontFamily : "monospace"
      font.pixelSize: 9
      font.weight: Font.Bold
      MouseArea {
        anchors.fill: parent
        cursorShape: Qt.PointingHandCursor
        onClicked: if (bar) bar.run("omarchy-launch-floating-terminal-with-presentation mf cockpit looptab inspect")
      }
    }

    Row {
      id: agentCircles
      visible: root.agentActive
      anchors.verticalCenter: parent.verticalCenter
      spacing: 3

      Repeater {
        model: root.spinningCircles + root.pausedCircles

        // A 7px stroke diamond in a 14px slot. Running agents flash its four
        // edges in turn on the pulse clock, like the pulse strokes. Finished,
        // unseen runs hold every edge at full ink until agent_unseen drops, and
        // a faint copy grows out of the diamond every third beat.
        Canvas {
          id: mark
          required property int index
          readonly property bool spinning: index < root.spinningCircles
          readonly property int waitingSlot: index - root.spinningCircles
          anchors.verticalCenter: parent.verticalCenter
          width: 14
          height: 12
          onPaint: {
            const ctx = getContext("2d")
            const ink = root.ink
            const cx = mark.width / 2
            const cy = mark.height / 2
            ctx.reset()
            ctx.lineWidth = 1.3
            ctx.lineCap = "round"
            ctx.lineJoin = "round"
            const ping = mark.spinning ? -1 : root.pingProgress(mark.waitingSlot)
            if (ping >= 0) {
              const reach = 3.5 + 1.5 * ping
              ctx.strokeStyle = Qt.rgba(ink.r, ink.g, ink.b, 0.35 * (1 - ping))
              ctx.beginPath()
              ctx.moveTo(cx, cy - reach)
              ctx.lineTo(cx + reach, cy)
              ctx.lineTo(cx, cy + reach)
              ctx.lineTo(cx - reach, cy)
              ctx.closePath()
              ctx.stroke()
            }
            const corners = [[cx, cy - 3.5], [cx + 3.5, cy], [cx, cy + 3.5], [cx - 3.5, cy]]
            for (let i = 0; i < 4; i++) {
              const local = (root.phase + i * 0.22) % 1
              const alpha = mark.spinning ? 0.18 + 0.82 * Math.pow(1 - Math.abs(local - 0.5) * 2, 2) : 1
              const from = corners[i]
              const to = corners[(i + 1) % 4]
              ctx.strokeStyle = Qt.rgba(ink.r, ink.g, ink.b, alpha)
              ctx.beginPath()
              ctx.moveTo(from[0], from[1])
              ctx.lineTo(to[0], to[1])
              ctx.stroke()
            }
          }
          onSpinningChanged: requestPaint()
          Connections {
            target: root
            function onPhaseChanged() { mark.requestPaint() }
            function onInkChanged() { mark.requestPaint() }
          }
          Component.onCompleted: requestPaint()
        }
      }

      Text {
        visible: root.hiddenCircles > 0
        anchors.verticalCenter: parent.verticalCenter
        text: "+" + root.hiddenCircles
        color: root.ink
        font.family: bar ? bar.fontFamily : "monospace"
        font.pixelSize: 9
      }
    }
  }

  MouseArea {
    x: row.x + pulse.x
    width: pulse.width
    height: parent.height
    visible: pulse.visible
    cursorShape: Qt.PointingHandCursor
    onClicked: {
      if (!bar)
        return
      if (root.looptabActive)
        bar.run("omarchy-launch-floating-terminal-with-presentation mf cockpit looptab inspect")
      else
        bar.run("mf open picker")
    }
  }

  MouseArea {
    x: row.x + agentCircles.x
    width: agentCircles.width
    height: parent.height
    visible: agentCircles.visible
    cursorShape: Qt.PointingHandCursor
    onClicked: if (bar) bar.run("mf open picker")
  }
}
