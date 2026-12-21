import QtQuick
import Quickshell
import Quickshell.Io

Item {
  id: root
  property var bar
  property string moduleName
  property var settings
  property int workspaceId: 0

  readonly property color ink: bar ? bar.foreground : "#ffffff"

  // The digit on screen, the one rolling out, and which way they roll: 1 when
  // the id rose (roll up), -1 when it fell (roll down).
  property bool primed: false
  property int shownId: 0
  property int priorId: 0
  property int rollDirection: 1
  property real rollProgress: 1

  implicitWidth: Math.max(10, digitWindow.width + 4)
  implicitHeight: bar ? bar.barSize : 26

  function labelFor(id) {
    return id > 0 ? String(id) : "-"
  }

  function refresh() {
    if (!statusProc.running)
      statusProc.running = true
  }

  onWorkspaceIdChanged: {
    if (!primed || roll.running) {
      // First report, or a new id inside a running roll: jump to the newest
      // number rather than queueing another roll.
      roll.stop()
      primed = true
      shownId = workspaceId
      rollProgress = 1
      return
    }
    if (workspaceId === shownId)
      return
    rollDirection = workspaceId > shownId ? 1 : -1
    priorId = shownId
    shownId = workspaceId
    rollProgress = 0
    roll.restart()
    underlineSweep.restart()
  }

  Process {
    id: statusProc
    command: ["hyprctl", "activeworkspace", "-j"]
    stdout: StdioCollector {
      waitForEnd: true
      onStreamFinished: {
        try {
          const parsed = JSON.parse(text)
          const id = Number(parsed.id || 0)
          root.workspaceId = Number.isFinite(id) ? id : 0
        } catch (error) {
        }
      }
    }
  }

  Timer {
    interval: 200
    running: true
    repeat: true
    triggeredOnStart: true
    onTriggered: root.refresh()
  }

  Item {
    id: digitWindow
    anchors.centerIn: parent
    width: Math.max(label.implicitWidth, roll.running ? priorLabel.implicitWidth : 0)
    height: label.implicitHeight
    clip: true

    Text {
      id: label
      x: Math.round((digitWindow.width - implicitWidth) / 2)
      y: Math.round(root.rollDirection * digitWindow.height * (1 - root.rollProgress))
      text: root.labelFor(root.shownId)
      textFormat: Text.PlainText
      color: root.ink
      font.family: bar ? bar.fontFamily : "monospace"
      font.pixelSize: 9
      font.weight: Font.Bold
    }

    Text {
      id: priorLabel
      visible: roll.running
      x: Math.round((digitWindow.width - implicitWidth) / 2)
      y: Math.round(-root.rollDirection * digitWindow.height * root.rollProgress)
      text: root.labelFor(root.priorId)
      textFormat: Text.PlainText
      color: root.ink
      font: label.font
    }
  }

  // Sweeps in under the digit from the side the workspace came from: from the
  // right when the id rose, from the left when it fell, then fades.
  Rectangle {
    id: underline
    property real reach: 0
    property bool fromRight: root.rollDirection > 0
    x: digitWindow.x + (fromRight ? digitWindow.width - width : 0)
    y: digitWindow.y + digitWindow.height
    width: Math.round(digitWindow.width * reach)
    height: 1
    color: root.ink
    opacity: 0
  }

  NumberAnimation {
    id: roll
    target: root
    property: "rollProgress"
    from: 0
    to: 1
    duration: 180
    easing.type: Easing.OutCubic
  }

  SequentialAnimation {
    id: underlineSweep
    PropertyAction { target: underline; property: "opacity"; value: 1 }
    NumberAnimation {
      target: underline
      property: "reach"
      from: 0
      to: 1
      duration: 180
      easing.type: Easing.OutCubic
    }
    NumberAnimation {
      target: underline
      property: "opacity"
      to: 0
      duration: 600
      easing.type: Easing.OutCubic
    }
  }
}
