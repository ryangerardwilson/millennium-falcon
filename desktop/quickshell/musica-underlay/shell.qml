import QtQuick
import Quickshell
import Quickshell.Io
import Quickshell.Wayland

// MusicaUnderlay draws the 4D tesseract, its orbits, and the matrix rain on
// the layer above the wallpaper and below every window, on every screen, so
// both show on every workspace. While nothing is playing, the kick stays down
// and the motion stays steady. While a track is playing on AC power, the
// background tesseract, its orbits, and the rain take the thump directly so
// Musica does not spawn a second visualizer layer. This panel watches musica
// serve. It never sends a key, never runs musica end, and never starts a serve.
ShellRoot {
    id: root

    property var frame: null
    readonly property bool playing: root.frame !== null && root.frame.state === "playing"
    property real kick: 0
    property real kickPeak: 0
    property real kickAt: 0
    property bool reached: false
    property bool onAC: true
    property bool powersaver: false
    property bool animationsEnabled: true
    readonly property string runtimeDir: Quickshell.env("XDG_RUNTIME_DIR") || "/tmp"

    function applyPower(text) {
        try {
            const parsed = JSON.parse(text);
            root.onAC = parsed.on_ac !== false;
            root.powersaver = parsed.powersaver === true;
            root.animationsEnabled = parsed.animations_enabled !== undefined ? parsed.animations_enabled !== false : (root.onAC && !root.powersaver);
        } catch (error) {
        }
    }

    function attach() {
        socket.connected = true;
    }

    IpcHandler {
        target: "underlay"

        function ping(): string {
            return "ok";
        }

        function refresh(): string {
            powerLoader.running = false;
            powerLoader.running = true;
            return "ok";
        }
    }

    function applyLine(line) {
        let message = null;
        try {
            message = JSON.parse(line);
        } catch (error) {
            // A terminal session will not stream. Leave it alone.
            root.quiet();
            return ;
        }
        if (message.type !== "frame") {
            if (message.type === "ended")
                root.frame = null;
            return ;
        }
        frameWait.stop();
        retry.interval = 400;
        root.frame = message;
        root.hit(Number(message.thump) || 0);
    }

    function hit(thump) {
        if (!root.playing)
            return;

        const lift = Math.min(1, Math.max(0, thump) / 0.5);
        if (lift <= root.kick)
            return ;

        root.kickPeak = lift;
        root.kickAt = Date.now();
        root.kick = lift;
    }

    // quiet drops a session that will not stream and tries again later.
    // Closing the socket inside its own error signal crashes Quickshell.
    function quiet() {
        frameWait.stop();
        root.frame = null;
        root.reached = false;
        retry.interval = 2000;
        Qt.callLater(root.drop);
    }

    function drop() {
        socket.connected = false;
        retry.restart();
    }

    Component.onCompleted: root.attach()

    Variants {
        model: Quickshell.screens

        delegate: Component {
            PanelWindow {
                id: panel

                required property var modelData

                screen: modelData
                visible: root.animationsEnabled
                color: "transparent"
                surfaceFormat.opaque: false
                exclusionMode: ExclusionMode.Ignore
                exclusiveZone: 0
                WlrLayershell.layer: WlrLayer.Bottom
                WlrLayershell.keyboardFocus: WlrKeyboardFocus.None
                WlrLayershell.namespace: "musica-underlay"

                // Nothing in the picture takes a click. The wallpaper and
                // the desktop keep whatever the compositor would have hit.
                mask: Region {
                    width: 0
                    height: 0
                }

                anchors {
                    top: true
                    bottom: true
                    left: true
                    right: true
                }

                MatrixRain {
                    anchors.fill: parent
                    visible: root.animationsEnabled
                    animating: root.animationsEnabled
                    opacity: 0.5
                    cell: 19
                    interval: 48
                    minSpeed: 0.22
                    maxSpeed: 0.76
                    tailRatio: 0.34
                    headAlpha: 0.38
                    tailAlpha: 0.16
                    drive: root.playing ? root.kick : 0
                }

                Loader {
                    id: picture

                    anchors.fill: parent
                    active: root.animationsEnabled
                    source: "TesseractField.qml"
                    onLoaded: picture.item.anchors.fill = picture
                }

                Binding {
                    target: picture.item
                    property: "animating"
                    value: root.animationsEnabled
                    when: picture.item !== null
                }

                Binding {
                    target: picture.item
                    property: "levels"
                    value: root.frame !== null ? root.frame.levels : []
                    when: picture.item !== null
                }

                Binding {
                    target: picture.item
                    property: "peaks"
                    value: root.frame !== null ? root.frame.peaks : []
                    when: picture.item !== null
                }

                Binding {
                    target: picture.item
                    property: "bass"
                    value: root.frame !== null ? root.frame.bass : 0
                    when: picture.item !== null
                }

                Binding {
                    target: picture.item
                    property: "energy"
                    value: root.frame !== null ? root.frame.energy : 0
                    when: picture.item !== null
                }

                Binding {
                    target: picture.item
                    property: "kick"
                    value: root.playing ? root.kick : 0
                    when: picture.item !== null
                }

                Binding {
                    target: picture.item
                    property: "playing"
                    value: root.playing
                    when: picture.item !== null
                }

            }

        }

    }

    Socket {
        id: socket

        path: root.runtimeDir + "/musica/control.sock"
        onConnectionStateChanged: {
            if (socket.connected) {
                root.reached = true;
                socket.write("watch\n");
                socket.flush();
                frameWait.restart();
            } else {
                root.reached = false;
                root.frame = null;
                retry.restart();
            }
        }
        onError: root.quiet()

        parser: SplitParser {
            onRead: line => root.applyLine(line)
        }

    }

    Timer {
        id: frameWait

        interval: 3000
        onTriggered: root.quiet()
    }

    Timer {
        id: retry

        interval: 400
        onTriggered: root.attach()
    }

    Process {
        id: powerLoader

        running: true
        command: ["@HOME@/.config/quickshell/omarchy-bar/power-state.sh"]

        stdout: StdioCollector {
            onStreamFinished: root.applyPower(this.text)
        }
    }

    Timer {
        interval: 2000
        repeat: true
        running: true
        onTriggered: {
            if (!powerLoader.running)
                powerLoader.running = true;
        }
    }

    FrameAnimation {
        running: root.animationsEnabled && root.kick > 0
        onTriggered: {
            const t = Math.min(1, (Date.now() - root.kickAt) / 120);
            root.kick = root.kickPeak * (1 - t) * (1 - t) * (1 + 2 * t);
        }
    }

}
