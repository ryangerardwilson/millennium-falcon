import QtQuick
import Quickshell
import Quickshell.Io

Item {
  id: root
  property var bar
  property string moduleName
  property var settings
  property var system: ({})

  readonly property color ink: bar ? bar.foreground : "#ffffff"
  readonly property string batteryMode: {
    const capacity = String(root.system.batteryCapacity ?? "").trim()
    if (capacity === "" || Number.isNaN(Number(capacity)))
      return "none"
    const status = String(root.system.batteryStatus || "")
    if (status === "Full")
      return "full"
    if (status === "Charging")
      return "charging"
    if (status === "Discharging" && Number(capacity) <= 15)
      return "low"
    return "plain"
  }

  // Emitted after every status poll, so a meter can confirm a step that held
  // its value even when no property changed.
  signal polled()

  implicitWidth: row.width
  implicitHeight: bar ? bar.barSize : 26

  function clamp(value, fallback) {
    const parsed = Number(value)
    if (Number.isNaN(parsed))
      return fallback
    return Math.max(0, Math.min(100, parsed))
  }

  function refresh() {
    if (!statusProc.running)
      statusProc.running = true
  }

  Process {
    id: statusProc
    command: [Quickshell.env("HOME") + "/.config/quickshell/omarchy-bar/status.sh"]
    stdout: StdioCollector {
      waitForEnd: true
      onStreamFinished: {
        try {
          const parsed = JSON.parse(text)
          root.system = parsed.system || {}
          root.polled()
        } catch (error) {
        }
      }
    }
  }

  Timer {
    interval: 3000
    running: true
    repeat: true
    triggeredOnStart: true
    onTriggered: root.refresh()
  }

  Row {
    id: row
    anchors.verticalCenter: parent.verticalCenter
    spacing: 6

    SandMeter { label: "C"; value: root.clamp(root.system.cpu, 0) }
    SandMeter { label: "M"; value: root.clamp(root.system.mem, 0) }
    SandMeter { label: "D"; value: root.clamp(root.system.storage, 0) }
    SandMeter {
      label: "B"
      value: root.clamp(root.system.batteryCapacity, 0)
      mode: root.batteryMode
    }
  }

  // Dot Sand: a solid letter with a 3x4 grid of 1px grains to its right.
  // Grains settle from the bottom row up, left to right; empty slots stay as
  // ghosts. A step commits only when two polls in a row agree. New grains fall
  // in 40ms apart and removed ones lift away; charging flips that direction and
  // sends a traveler grain climbing between steps.
  component SandMeter: Item {
    id: meter
    property string label: ""
    property real value: 0
    // plain | charging | full | low | none
    property string mode: "plain"
    readonly property int count: 12
    property int committed: -1
    property int pending: -1
    property string committedMode: ""
    property bool settling: false
    readonly property bool climbing: committedMode === "charging" && committed >= 0 && !settling
    readonly property int climbX: committed < count ? (committed % 3) * 3 : 6
    readonly property int climbTop: committed < count ? (3 - Math.floor(committed / 3)) * 3 : -2

    width: letter.width + 2 + grid.width
    height: Math.max(letter.height, grid.height)
    opacity: mode === "none" ? 0.32 : 1

    function stepOf(level) {
      return Math.max(0, Math.min(count, Math.round(level / 100 * count)))
    }

    function targetStep() {
      if (mode === "none")
        return 0
      if (mode === "full")
        return count
      if (mode === "low")
        return 1
      return stepOf(value)
    }

    function grain(i) {
      return grains.itemAt(i) as Grain
    }

    function updateSettling() {
      for (let i = 0; i < count; i++) {
        const g = grain(i)
        if (g && g.moving) {
          settling = true
          return
        }
      }
      settling = false
    }

    function snapTo(step) {
      for (let i = 0; i < count; i++)
        grain(i).snap(i < step)
      committed = step
    }

    function settleTo(step) {
      const fromBelow = mode === "charging"
      const from = committed
      for (let i = from; i < step; i++)
        grain(i).enter((i - from) * 40, fromBelow)
      for (let i = step; i < from; i++)
        grain(i).leave(fromBelow)
      committed = step
    }

    function sample() {
      const step = targetStep()
      if (committed < 0 || mode === "none") {
        pending = -1
        committedMode = mode
        snapTo(step)
        return
      }
      if (mode !== committedMode) {
        pending = -1
        committedMode = mode
        settleTo(step)
        return
      }
      if (step === committed) {
        pending = -1
        return
      }
      if (step !== pending) {
        pending = step
        return
      }
      pending = -1
      settleTo(step)
    }

    Connections {
      target: root
      function onPolled() { meter.sample() }
    }

    Item {
      id: letter
      opacity: 0.4
      y: meter.height - height
      width: Math.ceil(metrics.tightBoundingRect.width)
      height: Math.ceil(metrics.tightBoundingRect.height)

      TextMetrics {
        id: metrics
        font: glyph.font
        text: meter.label
      }

      Text {
        id: glyph
        x: -Math.round(metrics.tightBoundingRect.x)
        y: -Math.round(baselineOffset + metrics.tightBoundingRect.y)
        text: meter.label
        textFormat: Text.PlainText
        color: root.ink
        renderType: Text.NativeRendering
        font.family: root.bar ? root.bar.fontFamily : "monospace"
        font.pixelSize: 9
        font.weight: Font.Black
      }
    }

    Item {
      id: grid
      x: letter.width + 2
      y: meter.height - height
      width: 7
      height: 10

      Repeater {
        id: grains
        model: meter.count

        Grain {
          required property int index
          x: (index % 3) * 3
          y: (3 - Math.floor(index / 3)) * 3
          onMovingChanged: meter.updateSettling()
        }
      }

      Rectangle {
        id: traveler
        property real rise: 0
        x: meter.climbX
        y: Math.round(rise)
        width: 1
        height: 1
        color: root.ink
        opacity: 0
      }
    }

    // Charging: once the real grains settle, a traveler grain that is not one
    // of the twelve rises from 4px below the grid into the next empty slot, or
    // 2px above the top of the right column when full, fades, waits, and repeats.
    SequentialAnimation {
      id: climb
      running: meter.climbing
      loops: Animation.Infinite
      onRunningChanged: if (!running) traveler.opacity = 0
      PropertyAction { target: traveler; property: "rise"; value: grid.height + 3 }
      PropertyAction { target: traveler; property: "opacity"; value: 1 }
      ParallelAnimation {
        NumberAnimation {
          target: traveler
          property: "rise"
          to: meter.climbTop
          duration: 700
          easing.type: Easing.OutCubic
        }
        SequentialAnimation {
          PauseAnimation { duration: 460 }
          NumberAnimation { target: traveler; property: "opacity"; to: 0; duration: 240 }
        }
      }
      PauseAnimation { duration: 400 }
    }

    // Low: the single grain lifts 1px and drops back every 4 seconds.
    Timer {
      interval: 4000
      repeat: true
      running: meter.mode === "low" && meter.committedMode === "low"
      onRunningChanged: if (!running && meter.committed > 0) meter.grain(0).rest()
      onTriggered: meter.grain(0).bob()
    }
  }

  // One slot: a ghost that never moves and a grain of ink that arrives,
  // departs, or bobs over it. dir is +1 when gravity pulls down, -1 when
  // charging pulls up.
  component Grain: Item {
    id: grain
    property bool full: false
    property real shift: 0
    readonly property bool moving: arrive.running || depart.running

    width: 1
    height: 1

    function stopAll() {
      arrive.stop()
      depart.stop()
      bobbing.stop()
    }

    function snap(on) {
      stopAll()
      full = on
      shift = 0
      sand.opacity = on ? 1 : 0
    }

    function enter(delay, fromBelow) {
      const dir = fromBelow ? -1 : 1
      stopAll()
      full = true
      arriveWait.duration = delay
      arriveStart.value = -4 * dir
      arriveLand.to = dir
      arrive.start()
    }

    function leave(fromBelow) {
      const dir = fromBelow ? -1 : 1
      stopAll()
      full = false
      departMove.to = -4 * dir
      depart.start()
    }

    function bob() {
      if (full && !arrive.running && !depart.running)
        bobbing.restart()
    }

    function rest() {
      if (!bobbing.running)
        return
      bobbing.stop()
      shift = 0
    }

    Rectangle {
      anchors.fill: parent
      color: root.ink
      opacity: 0.22
    }

    Rectangle {
      id: sand
      y: Math.round(grain.shift)
      width: 1
      height: 1
      color: root.ink
      opacity: 0
    }

    SequentialAnimation {
      id: arrive
      PauseAnimation { id: arriveWait; duration: 0 }
      PropertyAction { id: arriveStart; target: grain; property: "shift"; value: -4 }
      PropertyAction { target: sand; property: "opacity"; value: 0 }
      ParallelAnimation {
        NumberAnimation {
          id: arriveLand
          target: grain
          property: "shift"
          to: 1
          duration: 160
          easing.type: Easing.InQuad
        }
        NumberAnimation { target: sand; property: "opacity"; to: 1; duration: 120 }
      }
      NumberAnimation {
        target: grain
        property: "shift"
        to: 0
        duration: 90
        easing.type: Easing.OutQuad
      }
    }

    SequentialAnimation {
      id: depart
      ParallelAnimation {
        NumberAnimation {
          id: departMove
          target: grain
          property: "shift"
          to: -4
          duration: 220
          easing.type: Easing.OutCubic
        }
        NumberAnimation { target: sand; property: "opacity"; to: 0; duration: 220 }
      }
      PropertyAction { target: grain; property: "shift"; value: 0 }
    }

    SequentialAnimation {
      id: bobbing
      NumberAnimation {
        target: grain
        property: "shift"
        to: -1
        duration: 160
        easing.type: Easing.OutQuad
      }
      NumberAnimation {
        target: grain
        property: "shift"
        to: 0
        duration: 160
        easing.type: Easing.InQuad
      }
    }
  }
}
