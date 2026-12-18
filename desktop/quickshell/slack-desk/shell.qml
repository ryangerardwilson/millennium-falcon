import QtQuick
import Quickshell
import Quickshell.Wayland

ShellRoot {
    PanelWindow {
        anchors.fill: parent
        color: "transparent"
        WlrLayershell.layer: WlrLayer.Overlay
        WlrLayershell.keyboardFocus: WlrKeyboardFocus.Exclusive
        WlrLayershell.namespace: "slack-desk"

        Loader {
            anchors.fill: parent
            source: "@HOME@/.config/quickshell/omarchy-launcher/SlackDesk.qml"
            onLoaded: {
                item.forceActiveFocus();
                item.closeRequested.connect(function() { Qt.quit(); });
            }
        }
    }
}
