import QtQuick
import Quickshell
import Quickshell.Wayland

// The `tesseract open space` overlay: one full-screen panel that hosts the
// space navigator, gives it the keys, and quits when it is done or
// dismissed. SpaceNavigator owns the data, the keys, and the commands.
ShellRoot {
    id: root

    // Follow mode is the hold overlay. It draws the planets over the live
    // workspace and leaves the keyboard with Hyprland, so Super+Shift+H and
    // Super+Shift+L still move the workspace.
    readonly property bool follow: Quickshell.env("TESSERACT_SPACE_FOLLOW") === "1"
    readonly property int followFrom: parseInt(Quickshell.env("TESSERACT_SPACE_FROM") || "0")

    PanelWindow {
        id: panel

        exclusiveZone: 0
        color: "transparent"
        WlrLayershell.layer: WlrLayer.Overlay
        WlrLayershell.keyboardFocus: root.follow ? WlrKeyboardFocus.None : WlrKeyboardFocus.Exclusive
        WlrLayershell.namespace: root.follow ? "tesseract-space-hold" : "tesseract-space-navigator"

        anchors {
            top: true
            bottom: true
            left: true
            right: true
        }

        SpaceNavigator {
            id: navigator

            anchors.fill: parent
            command: Quickshell.env("TESSERACT_SPACE_COMMAND") || "tesseract"
            followActive: root.follow
            voidOpacity: root.follow ? 0 : 0.97
            restoreWorkspace: root.follow ? root.followFrom : 0
            onHideRequested: {
                panel.WlrLayershell.keyboardFocus = WlrKeyboardFocus.None;
                panel.visible = false;
            }
            onFinished: Qt.quit()
            onCloseRequested: Qt.quit()
            Component.onCompleted: navigator.open()
        }

        Item {
            anchors.fill: parent
            focus: !root.follow
            visible: !root.follow
            Keys.onPressed: (event) => {
                return navigator.handleKey(event);
            }
            Component.onCompleted: {
                if (!root.follow)
                    forceActiveFocus();
            }
        }

        MouseArea {
            anchors.fill: parent
            enabled: !root.follow
            onClicked: Qt.quit()
        }

    }

}
