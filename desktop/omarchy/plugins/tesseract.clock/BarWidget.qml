import QtQuick
import Quickshell
import Quickshell.Io
import qs.Commons
import qs.Ui
import "Model.js" as Model

// Date/time label for the bar, retaining the inherited calendar panel for IPC
// compatibility. Left click runs the rig click setting, right click
// walks the common label formats, and middle click opens the timezone picker.
BarWidget {
  id: root
  moduleName: "tesseract.clock"

  property date displayDate: clock.date

  readonly property string configuredFormat: vertical
    ? setting("verticalFormat", "HH\n—\nmm")
    : setting("format", "dddd HH:mm")
  readonly property string configuredAltFormat: vertical
    ? setting("verticalFormatAlt", "dd\nMMM\n'W'ww\n''yy")
    : setting("formatAlt", "d MMMM 'W'ww yyyy")

  readonly property var formatRing: Model.clockFormatRing(configuredFormat, configuredAltFormat, Model.clockFormats(vertical))

  // What the bar shows is what shell.json stores, so a cycled format is the
  // format from then on rather than something that reverts on restart.
  readonly property string activeFormat: configuredFormat
  readonly property string displayText: formatted(displayDate)
  readonly property var verticalLines: displayText.split("\n")

  // A horizontal HH:mm label is drawn as four rolling digit slots and a colon
  // instead of the button's plain text. On a new minute only the digits that
  // changed roll up, right to left 60ms apart; a jump of more than 90s, or a
  // step backward, snaps.
  readonly property bool cascade: !vertical && /^\d{2}:\d{2}$/.test(displayText)
  property string shownClock: ""
  property real shownClockMs: 0

  function advanceCascade() {
    var slots = [hourTens, hourOnes, minuteTens, minuteOnes]
    var chars = [0, 1, 3, 4]
    if (!cascade) {
      shownClock = ""
      return
    }
    var next = displayText
    var nowMs = displayDate.getTime()
    var prev = shownClock
    var elapsed = nowMs - shownClockMs
    shownClock = next
    shownClockMs = nowMs
    if (prev === next) return

    var i
    if (prev === "" || elapsed <= 0 || elapsed > 90000) {
      for (i = 0; i < slots.length; i++) slots[i].snapTo(next.charAt(chars[i]))
      return
    }
    var delay = 0
    for (i = slots.length - 1; i >= 0; i--) {
      var digit = next.charAt(chars[i])
      if (digit === prev.charAt(chars[i])) continue
      slots[i].rollTo(digit, delay)
      delay += 60
    }
  }

  onDisplayTextChanged: advanceCascade()
  onCascadeChanged: advanceCascade()
  Component.onCompleted: advanceCascade()

  function refresh() {
    displayDate = new Date()
    if (panelLoader.item && panelLoader.item.refresh) panelLoader.item.refresh()
  }

  function cycleFormat() {
    var current = String(configuredFormat)
    var next = Model.nextClockFormat(formatRing, current)
    if (next === "" || next === current) return

    var entry = { id: root.moduleName }
    for (var key in root.settings) if (key !== "id") entry[key] = root.settings[key]
    entry[vertical ? "verticalFormat" : "format"] = next

    // Applied locally first so the label changes on the click itself; the
    // shell.json write comes back through the bar as the same value.
    root.settings = entry
    if (root.bar && root.bar.shell && typeof root.bar.shell.updateEntryInline === "function")
      root.bar.shell.updateEntryInline(root.moduleName, entry)
  }

  function formatted(date) {
    return Qt.formatDateTime(date, activeFormat.replace(/ww/g, Model.isoWeekLiteral(date.getFullYear(), date.getMonth(), date.getDate())))
  }

  // ---- Calendar popup. Shape contract for shell.summon/hide/toggle
  //      routing: Bar.findPanelWidget requires open/close/opened on the
  //      bar-widget root.
  readonly property bool opened: panelLoader.item ? panelLoader.item.opened === true : false

  function open() {
    if (panelLoader.item) panelLoader.item.open()
  }

  function close() {
    if (panelLoader.item) panelLoader.item.close()
  }

  function togglePanel() {
    if (panelLoader.item) panelLoader.item.toggle()
  }

  function toggleWeekStart() {
    if (panelLoader.item) panelLoader.item.toggleWeekStart()
  }

  // The clock fills more slot than it paints a mark for, at both
  // orientations: horizontally it is a text label in a padded slot, so the
  // dot takes the label width; vertically it is a stack of icon-sized lines,
  // so the dot takes one line — the same mark every icon widget gets, rather
  // than a rule running the height of the whole stack.
  readonly property real openPanelIndicatorWidth: cascade ? cascadeRow.width : button.labelWidth
  readonly property real openPanelIndicatorHeight: Math.max(Style.space(10), Math.round(Style.bar.iconSlot * 0.55))

  // Forwarded so this widget can stand in for the panel as the bar's popout
  // identity: Bar.requestPopout prefers closeForPopoutSwitch over close, and
  // KeyboardPanel reads popoutSwitchClosing back off its owner.
  readonly property bool popoutSwitchClosing: panelLoader.item ? panelLoader.item.popoutSwitchClosing === true : false

  function closeForPopoutSwitch() {
    if (panelLoader.item) panelLoader.item.closeForPopoutSwitch()
  }

  function injectPanel() {
    var target = panelLoader.item
    if (!target) return
    if ("bar" in target) target.bar = root.bar
    if ("settings" in target) target.settings = root.settings
    if ("anchorItem" in target) target.anchorItem = button
    if ("hostWidget" in target) target.hostWidget = root
  }

  implicitWidth: button.implicitWidth
  implicitHeight: button.implicitHeight

  onBarChanged: injectPanel()
  onSettingsChanged: injectPanel()

  SystemClock {
    id: clock
    precision: SystemClock.Minutes
    onDateChanged: root.displayDate = date
  }

  Loader {
    id: panelLoader
    active: true
    source: Qt.resolvedUrl("Panel.qml")
    visible: false
    onLoaded: {
      root.injectPanel()
      Qt.callLater(root.injectPanel)
    }
  }

  IpcHandler {
    target: "omarchy.clock"

    function refresh(): void { root.broadcast("refresh") }
    function cycleFormat(): void { root.cycleFormat() }
    function toggleWeekStart(): void { root.toggleWeekStart() }
    function open(): void { root.open() }
    function close(): void { root.close() }
    function show(): void { root.open() }
    function hide(): void { root.close() }
    function toggle(): void { root.togglePanel() }
  }

  WidgetButton {
    id: button
    anchors.fill: parent
    bar: root.bar
    text: root.vertical ? "" : root.displayText
    labelVisible: !root.vertical && !root.cascade
    hasVisualContent: root.vertical ? root.verticalLines.length > 0 : text !== ""
    fixedHeight: root.vertical ? root.verticalLines.length * Style.bar.iconSlot : -1
    fixedWidth: root.cascade ? Math.max(12, cascadeRow.width + button.scaledHorizontalMargin * 2) : -1
    fontSize: 9
    horizontalMargin: 4
    verticalPadding: 4

    onPressed: function(b) {
      if (b === Qt.RightButton) root.cycleFormat()
      else if (b === Qt.MiddleButton) { if (root.bar) root.bar.run("omarchy-menu-timezone") }
      else if (root.bar) root.bar.run(root.setting("click", ""))
    }

    Column {
      visible: root.vertical
      anchors.fill: parent

      Repeater {
        model: root.verticalLines

        OpticalGlyph {
          required property string modelData
          width: button.width
          height: Style.bar.iconSlot
          text: modelData
          fontFamily: button.fontFamily
          fontSize: modelData.length > 3
            ? button.fontSize * 0.9
            : button.fontSize
          color: button.foreground
        }
      }
    }

    // Lined up with where the plain label would sit: the figure height is
    // centered on the bar, not the line box.
    Row {
      id: cascadeRow
      visible: root.cascade
      anchors.centerIn: parent
      anchors.verticalCenterOffset: (cascadeMetrics.descent - cascadeMetrics.ascent + cascadeMetrics.tightBoundingRect("0").height) / 2
      scale: button.pressScale

      ClockDigit { id: hourTens }
      ClockDigit { id: hourOnes }
      Text {
        text: ":"
        textFormat: Text.PlainText
        color: button.foreground
        font: cascadeMetrics.font
        renderType: Text.NativeRendering
      }
      ClockDigit { id: minuteTens }
      ClockDigit { id: minuteOnes }
    }
  }

  FontMetrics {
    id: cascadeMetrics
    font.family: button.fontFamily
    font.pixelSize: button.fontSize
  }

  // One digit slot, as wide as the widest figure so a roll never shifts the
  // row. The new digit rises in from below as the old one leaves upward.
  component ClockDigit: Item {
    id: slot
    property string digit: ""
    property string prior: ""
    property string target: ""
    property real progress: 1
    property int delay: 0

    width: Math.ceil(Math.max(
      cascadeMetrics.advanceWidth("0"), cascadeMetrics.advanceWidth("1"), cascadeMetrics.advanceWidth("2"),
      cascadeMetrics.advanceWidth("3"), cascadeMetrics.advanceWidth("4"), cascadeMetrics.advanceWidth("5"),
      cascadeMetrics.advanceWidth("6"), cascadeMetrics.advanceWidth("7"), cascadeMetrics.advanceWidth("8"),
      cascadeMetrics.advanceWidth("9")))
    height: cascadeMetrics.height
    clip: true

    function snapTo(value) {
      rollAnimation.stop()
      digit = value
      target = value
      progress = 1
    }

    function rollTo(value, startDelay) {
      snapTo(digit)
      target = value
      delay = startDelay
      rollAnimation.start()
    }

    Text {
      x: Math.round((slot.width - implicitWidth) / 2)
      y: Math.round(slot.height * (1 - slot.progress))
      text: slot.digit
      textFormat: Text.PlainText
      color: button.foreground
      font: cascadeMetrics.font
      renderType: Text.NativeRendering
    }

    Text {
      visible: slot.progress < 1
      x: Math.round((slot.width - implicitWidth) / 2)
      y: Math.round(-slot.height * slot.progress)
      text: slot.prior
      textFormat: Text.PlainText
      color: button.foreground
      font: cascadeMetrics.font
      renderType: Text.NativeRendering
    }

    SequentialAnimation {
      id: rollAnimation
      PauseAnimation { duration: Style.duration(slot.delay) }
      ScriptAction {
        script: {
          slot.prior = slot.digit
          slot.digit = slot.target
          slot.progress = 0
        }
      }
      NumberAnimation {
        target: slot
        property: "progress"
        to: 1
        duration: Style.duration(180)
        easing.type: Easing.OutCubic
      }
    }
  }
}
