pragma ComponentBehavior: Bound
import QtQuick
import Quickshell
import Quickshell.Io

// MusicaCenter is the Super+T menu's third center: the musica player. The
// player runs in `musica serve`. This item reads the frames that session
// writes on its control socket, draws them, and sends it the keys. Musica
// decides what a key means, so a key typed into one of its prompts stays
// text. It never reads sqlite or hyprctl. A session that holds the socket and
// will not stream frames, such as a terminal TUI, is taken over: the center
// runs `musica end` and then starts `musica serve` in its place.
Item {
    id: center

    // The musica binary: `musica serve` when no session answers, and
    // `musica end` for a session that will not stream frames.
    property string command: "musica"
    // Optional reference short-side and radial dimensions from the host screen
    // so the 4D orrery and cassette/song radial match TMUX and APPS exactly.
    property real refSide: 0
    property real orbitRadius: 0
    property real tileSize: 0
    property real stageSize: 0
    // The last frame musica sent, or null before the first.
    property var frame: null
    // Frames have arrived on this connection.
    property bool watched: false
    // This connection reached a session, so a hang-up before the first frame
    // means the session will not stream.
    property bool reached: false
    // A session that would not stream has been ended, once.
    property bool handedOff: false
    // musica end is running for the hand-off.
    property bool ending: false
    property bool started: false
    // When musica serve was started. It has ten seconds to answer.
    property real startedAt: 0
    // leaveRequested has been sent; it is sent once.
    property bool leaving: false
    // r is replacing the running player with the binary on disk. A socket
    // that closes for that comes back, and does not leave this center.
    property bool reloading: false
    property string notice: "STARTING MUSICA"
    readonly property string runtimeDir: Quickshell.env("XDG_RUNTIME_DIR") || "/tmp"
    readonly property bool playing: center.frame !== null && center.frame.state === "playing"
    // The kick the picture and the rain answer, from 0 to 1. A frame's thump
    // lifts it on that frame, with no easing up: a thump of half or more is a
    // whole kick, and a softer one strikes in proportion, so 0.35 strikes at
    // 0.7. It holds for a moment and is gone 120 ms on, by the clock.
    property real kick: 0
    property real kickPeak: 0
    property real kickAt: 0
    // How hard the music pushes the launcher's rain, from 0 to 1: the kick,
    // so the rain surges on a kick and settles with it, and a quiet stretch
    // leaves it at its own pace.
    readonly property real drive: center.playing ? center.kick : 0
    readonly property var downloads: center.frame !== null ? center.frame.downloads : null
    readonly property var prompt: center.frame !== null && center.frame.prompt ? center.frame.prompt : null
    readonly property bool downloadsShown: center.downloads !== null && center.downloads.shown
    // The dial is the menu as the terminal player drew it over its
    // visualizer: one line, the selected row on the left and the playing
    // field on the right. It shows while the menu is open and the download
    // list is not.
    readonly property bool dialShown: !center.downloadsShown && center.frame !== null && center.frame.menu
    readonly property var radialRows: center.frame !== null && Array.isArray(center.frame.rows) ? center.frame.rows : []
    readonly property int selectedRowIndex: {
        if (center.frame === null || center.radialRows.length === 0)
            return 0;
        for (let i = 0; i < center.radialRows.length; i++) {
            if (center.radialRows[i].index === center.frame.selected)
                return i;
        }
        return 0;
    }
    readonly property var selectedRow: center.radialRows.length > 0 ? center.radialRows[center.selectedRowIndex] : null
    readonly property real effectiveShortSide: center.refSide > 0 ? center.refSide : Math.min(center.width, center.height)
    readonly property real effectiveOrbitRadius: center.orbitRadius > 0 ? center.orbitRadius : Math.max(154, Math.min(center.effectiveShortSide * 0.31, 270))
    readonly property real effectiveTileSize: center.tileSize > 0 ? center.tileSize : Math.max(70, Math.min(center.effectiveShortSide * 0.12, 92))
    readonly property real effectiveStageSize: center.stageSize > 0 ? center.stageSize : Math.max(440, center.effectiveOrbitRadius * 2 + center.effectiveTileSize * 2 + 84)
    // The compact box holds downloads and text prompts, clear of the radial set.
    readonly property bool overlayShown: center.downloadsShown || center.prompt !== null
    // The picture stays up under the menu, a prompt, and the download list.
    // Before the first frame nothing is known, so it waits.
    readonly property bool pictureShown: center.frame !== null
    // The picture takes the room from near the top down to the foot, with
    // the system at its middle, and the state and the status stand small at
    // the foot, clear of the nucleus.
    readonly property int footTop: center.height - 76
    readonly property int pictureTop: Math.round(center.height * 0.07)
    readonly property int pictureBottom: center.footTop - 8
    // The ? modal lists this center's keys; a second ? closes it. It is the
    // center's own and never musica's help view. While it is open no other
    // key reaches musica, and Escape still closes the whole menu.
    property bool keysShown: false
    // leader follows Musica's comma sequence. A bare r reloads the player,
    // and this stays set so the r in ,rn reaches Musica instead.
    property bool leader: false
    property string leaderSeq: ""
    // renamePending keeps that hold until the rename prompt's frame arrives,
    // so the first letters of the new name are not a reload.
    property bool renamePending: false
    readonly property var keyLines: ["J K          MOVE THROUGH THE CASSETTES OR TRACKS", "H L          MOVE ON THE CASSETTE LIST TOO", "H            BACK FROM TRACKS OR DOWNLOADS", "ENTER        OPEN A CASSETTE OR PLAY A TRACK", "SPACE        PAUSE AND OPEN THE MENU; AGAIN RESUMES AND CLOSES IT", "M            TOGGLE THE MENU", "F B          HOLD 10S STEPS; RELEASE PLAYS", "X            STOP", "S            SHUFFLE", "/ N          SEARCH, NEXT MATCH", "U            DOWNLOADS", "Y            YOUTUBE INTO THE OPEN CASSETTE", "CTRL+V       PASTE INTO A PROMPT", "/EXIT ENTER  CLOSE THE YOUTUBE URL PROMPT", ",RN          RENAME", "DD           DELETE", "ESC  CTRL+[  CLOSE THE MENU AND KEEP PLAYING", "TAB          THE TMUX SESSIONS", "SHIFT+TAB    THE SPACE", "R            RELOAD FROM THE LATEST BINARY", "CTRL+C       END MUSICA", "?            CLOSE THESE KEYS"]
    // How many cells of the dial's font fit across the overlay box, as the
    // terminal's modal width less its border and padding.
    readonly property int dialColumns: Math.max(8, Math.floor((overlay.width - 24) / Math.max(1, dialMetrics.averageCharacterWidth)))

    // Musica asked the host to show the center it came from: its player left
    // or ended (q, Ctrl+C, or a closed session), or q came before it
    // answered.
    signal leaveRequested()

    // keyName is the key as musica's player reads it, or "" for a key it
    // does not take. Enter arrives as Ctrl+M. Escape and Ctrl+[ are never
    // musica's: the host closes the whole menu on them, as on the session
    // radial. The arrow keys move nothing; j and k do, and h and l on the
    // cassette list.
    function keyName(event) {
        const ctrl = (event.modifiers & Qt.ControlModifier) !== 0;
        if (event.key === Qt.Key_Return || event.key === Qt.Key_Enter || (ctrl && event.key === Qt.Key_M))
            return "enter";

        if (event.key === Qt.Key_Escape || (ctrl && event.key === Qt.Key_BracketLeft))
            return "";

        if (center.prompt === null && center.dialShown) {
            if (event.key === Qt.Key_Left || event.key === Qt.Key_Up)
                return "k";
            if (event.key === Qt.Key_Right || event.key === Qt.Key_Down)
                return "j";
        }
        if (event.key === Qt.Key_Up || event.key === Qt.Key_Down || event.key === Qt.Key_Left || event.key === Qt.Key_Right)
            return "";

        if (event.key === Qt.Key_Backspace)
            return "backspace";

        if (ctrl)
            return center.controlName(event.key);

        const text = event.text || "";
        if ((event.modifiers & (Qt.AltModifier | Qt.MetaModifier)) === 0 && text.length === 1 && text >= " " && text <= "~")
            return text;

        return "";
    }

    function controlName(key) {
        if (key === Qt.Key_C)
            return "ctrl+c";

        if (key === Qt.Key_H)
            return "ctrl+h";

        if (key === Qt.Key_W)
            return "ctrl+w";

        if (key === Qt.Key_J)
            return "ctrl+j";

        if (key === Qt.Key_K)
            return "ctrl+k";

        return "";
    }

    // isPasteKey is Ctrl+V, Ctrl+Shift+V, or Shift+Insert, with no Alt or Super.
    function isPasteKey(event) {
        if ((event.modifiers & (Qt.AltModifier | Qt.MetaModifier)) !== 0)
            return false;

        const ctrl = (event.modifiers & Qt.ControlModifier) !== 0;
        const shift = (event.modifiers & Qt.ShiftModifier) !== 0;
        if (ctrl && event.key === Qt.Key_V)
            return true;

        return shift && !ctrl && event.key === Qt.Key_Insert;
    }

    // pasteClipboard types the clipboard into the open prompt, one character
    // at a time. The prompt is painted text, so a compositor paste never
    // lands in it. A copied URL often ends in a newline, and that is dropped.
    function pasteClipboard() {
        if (center.prompt === null || !center.watched)
            return ;

        const chars = Array.from(String(Quickshell.clipboardText || ""));
        const limit = Math.min(chars.length, 4096);
        for (let i = 0; i < limit; i++) {
            const ch = chars[i];
            if (ch === "\n" || ch === "\r" || ch < " " || ch === "\u007f")
                continue ;

            center.press(ch);
        }
    }

    function leave() {
        if (center.leaving)
            return ;

        center.leaving = true;
        center.leaveRequested();
    }

    // beginReload keeps this center up while musica reload replaces the
    // running player. The next frame clears it.
    function beginReload() {
        center.reloading = true;
        center.started = true;
        center.handedOff = true;
        center.startedAt = Date.now();
    }

    // isKeysKey is a bare ?, with no Ctrl, Alt, or Super held.
    function isKeysKey(event) {
        return event.text === "?" && (event.modifiers & (Qt.ControlModifier | Qt.AltModifier | Qt.MetaModifier)) === 0;
    }

    // handleKey toggles the ? modal outside a prompt and sends every other
    // key to musica. A ? in a prompt is text. While the modal is open, no
    // key but ? does anything here.
    function handleKey(event) {
        if (center.isKeysKey(event) && (center.keysShown || center.prompt === null)) {
            center.keysShown = !center.keysShown;
            return ;
        }
        if (center.keysShown)
            return ;

        if (center.prompt !== null && center.isPasteKey(event)) {
            center.pasteClipboard();
            return ;
        }

        center.press(center.keyName(event));
    }

    // press sends a key to musica. A bare m toggles the cassette menu.
    // q does not stop or leave, in a prompt or before musica answers: r
    // reloads the binary, and Escape closes the menu. A key typed before
    // musica answers waits. Leaving never sends end, so a session the center
    // has not taken over yet keeps going.
    function press(name) {
        if (name === "" || (name === "q" && center.prompt === null))
            return ;

        if (!center.watched)
            return ;
        const message = name === "f" || name === "b" ? {
            "key": name,
            "down": true
        } : {
            "key": name
        };
        socket.write(JSON.stringify(message) + "\n");
        socket.flush();
        center.noteLeader(name);
    }

    // release ends a held f or b. musica plays the stacked seek.
    function release(name) {
        if ((name !== "f" && name !== "b") || !center.watched)
            return;

        socket.write(JSON.stringify({
            "key": name,
            "up": true
        }) + "\n");
        socket.flush();
    }

    // noteLeader follows the player's comma sequence. A comma outside a
    // prompt opens it, r continues it, and n finishes it into rename.
    function noteLeader(name) {
        if (center.prompt !== null) {
            center.releaseLeader();
            return ;
        }
        if (center.leader) {
            const seq = center.leaderSeq + name;
            if (seq === "rn") {
                center.leader = false;
                center.leaderSeq = "";
                center.renamePending = true;
                return ;
            }
            if ("rn".startsWith(seq)) {
                center.leaderSeq = seq;
                return ;
            }
            center.leader = false;
            center.leaderSeq = "";
            return ;
        }
        if (name === ",") {
            center.leader = true;
            center.leaderSeq = "";
        }
    }

    function releaseLeader() {
        center.leader = false;
        center.leaderSeq = "";
        center.renamePending = false;
    }

    function applyLine(line) {
        let message = null;
        try {
            message = JSON.parse(line);
        } catch (error) {
            // A terminal session answers watch with unknown command. Any line
            // that is not JSON means the session will not stream.
            center.notStreaming();
            return ;
        }
        if (message.type === "frame") {
            frameWait.stop();
            center.watched = true;
            center.reloading = false;
            center.frame = message;
            center.hit(Number(message.thump) || 0);
            if (message.prompt) {
                center.leader = false;
                center.leaderSeq = "";
                center.renamePending = false;
            } else if (message.status === "nothing to rename")
                center.renamePending = false;
        } else if (message.type === "leave" || message.type === "ended") {
            center.leave();
        }
    }

    // hit lifts the kick at once on a frame's thump, a whole kick from a
    // thump of half, unless what is left of a harder kick is higher still.
    function hit(thump) {
        const lift = Math.min(1, Math.max(0, thump) / 0.5);
        if (lift <= center.kick)
            return ;

        center.kickPeak = lift;
        center.kickAt = Date.now();
        center.kick = lift;
    }

    // notStreaming is a session that answered watch without a frame: it wrote
    // something else, hung up, or stayed quiet. It is called from the
    // socket's own signals, and Quickshell crashes when a socket is closed
    // inside its error signal, so the session is dropped once they return.
    function notStreaming() {
        if (center.watched || center.leaving || center.reloading)
            return ;

        frameWait.stop();
        Qt.callLater(center.dropSession);
    }

    // dropSession closes the connection to a session that will not stream.
    // The first one is handed off. A session that still holds the socket
    // after the hand-off keeps musica serve out, so the center only tries
    // again until serve's time is up.
    function dropSession() {
        if (center.watched || center.leaving)
            return ;

        socket.connected = false;
        if (center.handedOff)
            center.retry();
        else
            center.handOff();
    }

    // handOff ends that session with musica end, which notes the track the
    // session had loaded and returns once it has let go. musica serve then
    // opens that track's cassette paused and plays nothing. If the center
    // goes first, musica end goes with it and serve is not started.
    function handOff() {
        center.handedOff = true;
        center.ending = true;
        ender.running = true;
    }

    // ended starts musica serve once musica end has returned, whether or not
    // the session let go.
    function ended() {
        if (!center.ending)
            return ;

        center.ending = false;
        center.started = false;
        center.retry();
    }

    // retry connects again after a refused connection. The first refusal
    // starts musica serve in its own session, with nothing tied to this
    // launcher, so it keeps playing after the menu closes.
    function retry() {
        if (socket.connected || center.watched || center.ending || center.leaving)
            return ;

        if (!center.started) {
            center.started = true;
            center.startedAt = Date.now();
            Quickshell.execDetached(["setsid", "-f", "sh", "-c", "exec \"$0\" serve </dev/null >/dev/null 2>\"$1\"", center.command, center.runtimeDir + "/musica-serve.log"]);
        }
        if (Date.now() - center.startedAt > 10000) {
            center.notice = "MUSICA DID NOT START";
            return ;
        }
        reconnect.restart();
    }

    function start() {
        socket.connected = true;
    }

    function angleFor(index) {
        const count = Math.max(1, center.radialRows.length);
        return -90 + (360 / count) * index;
    }

    function radialTitle() {
        if (center.frame === null)
            return center.notice;
        if (center.frame.count === 0)
            return center.frame.view === "tracks" ? "NO TRACKS" : "NO CASSETTES";
        const row = center.selectedRow;
        if (!row)
            return center.frame.view === "tracks" && center.frame.cassette ? String(center.frame.cassette).toUpperCase() : "CASSETTES";
        return String(row.name || "(EMPTY)").toUpperCase();
    }

    function radialSubtitle() {
        if (center.frame === null)
            return "";
        if (center.frame.count === 0)
            return center.frame.view === "tracks" ? "H BACK TO CASSETTES" : "Y YOUTUBE OR N NEW CASSETTE";
        const row = center.selectedRow;
        if (!row)
            return "";
        const pos = "[" + row.slot + "] " + center.twoDigits(center.frame.selected + 1) + "/" + center.twoDigits(Math.max(1, center.frame.count));
        const kind = row.live ? "LIVE" : String(row.kind || "");
        if (center.frame.view === "tracks" && center.frame.cassette)
            return String(center.frame.cassette).toUpperCase() + "  ·  " + pos + "  ·  " + kind;
        return pos + "  ·  " + kind;
    }

    function selectRadialRow(targetIndex) {
        if (!center.watched || targetIndex < 0 || targetIndex >= center.radialRows.length)
            return ;
        const delta = targetIndex - center.selectedRowIndex;
        if (delta === 0) {
            center.press("enter");
            return ;
        }
        const key = delta > 0 ? "j" : "k";
        const steps = Math.abs(delta);
        for (let i = 0; i < steps; i++)
            center.press(key);
    }

    function stateLine() {
        if (center.frame === null)
            return center.notice;

        const state = String(center.frame.state || "idle").toUpperCase();
        return center.frame.elapsed ? state + "   " + center.frame.elapsed : state;
    }

    // truncateMiddle, truncateEnd, and padRight cut and pad by characters,
    // as the terminal player does by cells.
    function truncateMiddle(value, limit) {
        if (limit <= 0 || value.length <= limit)
            return value;

        if (limit < 5)
            return value.slice(0, limit);

        const half = Math.floor((limit - 3) / 2);
        return value.slice(0, half) + "..." + value.slice(value.length - (limit - 3 - half));
    }

    function truncateEnd(value, limit) {
        if (limit <= 0)
            return "";

        if (value.length <= limit)
            return value;

        if (limit <= 3)
            return value.slice(0, limit);

        return value.slice(0, limit - 3) + "...";
    }

    function padRight(value, width) {
        return value.length >= width ? value : value + " ".repeat(width - value.length);
    }

    function twoDigits(number) {
        return number < 10 ? "0" + number : String(number);
    }

    // selectedField is the selected row as the terminal's itemFieldText
    // draws it: `[slot] [01/12] KIND name`, LIVE for the row that plays, and
    // the open cassette before it on a track list.
    function selectedField() {
        const frame = center.frame;
        const rows = frame.rows || [];
        let row = null;
        for (let i = 0; i < rows.length; i++) {
            if (rows[i].index === frame.selected)
                row = rows[i];

        }
        if (row === null)
            return "";

        let subject = (row.live ? "LIVE" : String(row.kind)) + "  " + (row.name ? String(row.name) : "(empty)");
        if (frame.view === "tracks" && frame.cassette)
            subject = "CASSETTE " + frame.cassette + "  " + subject;

        return "[" + row.slot + "] [" + center.twoDigits(frame.selected + 1) + "/" + center.twoDigits(Math.max(1, frame.count)) + "] " + subject;
    }

    // playingField is the terminal's playingFieldText: `playing 04:11
    // Title` or `paused 04:11 Title`, the pending word while an audio op
    // runs, or idle.
    function playingField() {
        const state = String(center.frame.state || "idle");
        if ((state !== "playing" && state !== "paused") || !center.frame.title)
            return state;

        return state + " " + (center.frame.elapsed ? center.frame.elapsed + " " : "") + center.frame.title;
    }

    // fitPlaying keeps the state and the time whole and cuts the end of the
    // title, as the terminal's fitPlaying does.
    function fitPlaying(playing, width) {
        if (width <= 0 || playing.length <= width)
            return playing;

        const prefix = String(center.frame.state) + " " + (center.frame.elapsed ? center.frame.elapsed + " " : "");
        if (playing === String(center.frame.state) || prefix.length >= width)
            return center.truncateEnd(playing, width);

        return prefix + center.truncateEnd(String(center.frame.title), width - prefix.length);
    }

    function playingColumnWidth(length, width) {
        const most = Math.max(20, width - 36 - 2);
        if (length < 20)
            return 20;

        return Math.min(length, most);
    }

    // dialLine is the terminal's menuDialLine in `width` cells: the selected
    // row cut in the middle on the left, two spaces, and the playing field on
    // the right. A narrow line drops the right side.
    function dialLine(width) {
        if (center.frame === null || width < 1)
            return "";

        if (center.frame.count === 0)
            return center.truncateMiddle(center.frame.view === "tracks" ? "No tracks in this cassette." : "No cassettes or root tracks found.", width);

        const selected = center.selectedField();
        const playing = center.playingField();
        if (width < 28)
            return center.truncateMiddle(selected, width);

        const rightWidth = playing !== "idle" && width >= 64 ? center.playingColumnWidth(playing.length, width) : 12;
        const leftWidth = width - rightWidth - 2;
        if (leftWidth < 1)
            return center.truncateMiddle(selected, width);

        const shown = playing === "idle" ? playing : center.fitPlaying(playing, rightWidth);
        return center.padRight(center.truncateMiddle(selected, leftWidth), leftWidth) + "  " + center.padRight(shown, rightWidth);
    }

    // jobWindow is up to five download rows around the selected one, each
    // with its index in the whole list, so the list stays short over the
    // picture.
    function jobWindow() {
        const rows = center.downloads.rows || [];
        const start = Math.min(Math.max(0, center.downloads.selected - 2), Math.max(0, rows.length - 5));
        const shown = [];
        for (let i = start; i < Math.min(rows.length, start + 5); i++)
            shown.push({
            "job": rows[i],
            "index": i
        });
        return shown;
    }

    function jobLine(job, index) {
        const mark = index === center.downloads.selected ? "> " : "  ";
        const percent = job.status === "running" && job.percent > 0 ? "  " + Math.round(job.percent) + "%" : "";
        return mark + job.title + "   " + String(job.status).toUpperCase() + percent + (job.error ? "   " + job.error : "");
    }

    // The first connect waits for the host to name the binary: a refused
    // local connection is reported at once, before the host's onLoaded.
    Component.onCompleted: Qt.callLater(center.start)

    Socket {
        id: socket

        path: center.runtimeDir + "/musica/control.sock"
        onConnectionStateChanged: {
            if (socket.connected) {
                center.reached = true;
                socket.write("watch\n");
                socket.flush();
                frameWait.restart();
            } else if (center.leaving) {
                return ;
            } else if (center.watched && center.reloading) {
                center.watched = false;
                center.reached = false;
                center.started = true;
                center.handedOff = true;
                center.startedAt = Date.now();
                reconnect.restart();
            } else if (center.watched) {
                center.leave();
            }
        }
        // A refused connection tries again. A session that hangs up before
        // its first frame will not stream.
        onError: {
            if (center.reached)
                center.notStreaming();
            else
                center.retry();
        }

        parser: SplitParser {
            onRead: (line) => {
                return center.applyLine(line);
            }
        }

    }

    // A session that sends no frame this long after watch will not stream: a
    // terminal session answers at once, and musica serve sends a frame on
    // every tick.
    Timer {
        id: frameWait

        interval: 3000
        onTriggered: center.notStreaming()
    }

    Timer {
        id: reconnect

        interval: 150
        onTriggered: {
            center.reached = false;
            socket.connected = false;
            socket.connected = true;
        }
    }

    // The kick falls back by the clock, so a slow frame or a hidden picture
    // cannot hold it up. It stays near its height for the first frames, so
    // the eye and the rain catch it, is half gone 60 ms on, and is gone at
    // 120 ms.
    FrameAnimation {
        running: center.kick > 0
        onTriggered: {
            const t = Math.min(1, (Date.now() - center.kickAt) / 120);
            center.kick = center.kickPeak * (1 - t) * (1 - t) * (1 + 2 * t);
        }
    }

    // ender runs musica end for the hand-off. A run that fails to start ends
    // too, so serve is still tried.
    Process {
        id: ender

        command: [center.command, "end"]
        onExited: center.ended()
        onRunningChanged: {
            if (!ender.running)
                center.ended();
        }
    }

    TesseractField {
        id: picture

        anchors.fill: parent
        visible: center.pictureShown && !center.dialShown
        animating: center.pictureShown && !center.dialShown
        refSide: center.refSide
        levels: center.frame !== null ? center.frame.levels : []
        peaks: center.frame !== null ? center.frame.peaks : []
        bass: center.frame !== null ? center.frame.bass : 0
        energy: center.frame !== null ? center.frame.energy : 0
        kick: center.kick
        playing: center.playing
    }

    FontMetrics {
        id: dialMetrics

        font.family: "JetBrainsMono Nerd Font"
        font.pixelSize: 12
    }

    // Radial cassette and song menu aligned with the TMUX sessions and APPS radial set.
    Item {
        id: radialStage

        visible: center.dialShown
        width: center.effectiveStageSize
        height: center.effectiveStageSize
        anchors.centerIn: parent

        RingField {
            anchors.fill: parent
            orbitRadius: center.effectiveOrbitRadius
            accent: "#ffffff"
            focusAngle: center.angleFor(center.selectedRowIndex)
        }

        Column {
            id: radialCenterStack

            visible: center.prompt === null
            anchors.centerIn: parent
            width: Math.min(420, parent.width * 0.58)
            spacing: 12

            Text {
                width: parent.width
                horizontalAlignment: Text.AlignHCenter
                text: center.radialTitle()
                textFormat: Text.PlainText
                color: "#ffffff"
                elide: Text.ElideRight
                font.family: "JetBrainsMono Nerd Font"
                font.pixelSize: 25
                font.weight: Font.Bold
            }

            Rectangle {
                anchors.horizontalCenter: parent.horizontalCenter
                width: 88
                height: 2
                color: "#ffffff"
                opacity: 0.88
            }

            Text {
                width: parent.width
                horizontalAlignment: Text.AlignHCenter
                text: center.radialSubtitle()
                textFormat: Text.PlainText
                color: "#707070"
                elide: Text.ElideMiddle
                font.family: "JetBrainsMono Nerd Font"
                font.pixelSize: 10
            }
        }

        Repeater {
            model: center.dialShown ? center.radialRows : []

            OrbitTile {
                required property var modelData
                required property int index
                readonly property real angle: center.angleFor(index) * Math.PI / 180

                appName: modelData.name || "(empty)"
                iconName: ""
                accent: modelData.live ? "#ffffff" : "#cfd8dc"
                selected: center.frame !== null && modelData.index === center.frame.selected
                showLabel: true
                tileSize: center.effectiveTileSize
                x: radialStage.width / 2 - width / 2 + Math.cos(angle) * center.effectiveOrbitRadius
                y: radialStage.height / 2 - height / 2 + Math.sin(angle) * center.effectiveOrbitRadius

                MouseArea {
                    anchors.fill: parent
                    hoverEnabled: true
                    cursorShape: Qt.PointingHandCursor
                    onClicked: center.selectRadialRow(parent.index)
                }

                Behavior on x {
                    NumberAnimation {
                        duration: 180
                        easing.type: Easing.OutCubic
                    }
                }

                Behavior on y {
                    NumberAnimation {
                        duration: 180
                        easing.type: Easing.OutCubic
                    }
                }
            }
        }
    }

    // Compact box for downloads and text prompts, kept clear of the radial set.
    Rectangle {
        id: overlay

        visible: center.overlayShown
        anchors.horizontalCenter: parent.horizontalCenter
        y: center.dialShown ? Math.max(24, center.footTop - overlay.height - 18) : (picture.y + Math.round((picture.height - overlay.height) / 2))
        width: Math.round(Math.min(center.width * 0.62, 124 * dialMetrics.averageCharacterWidth + 24))
        height: overlayLines.implicitHeight + 12
        color: Qt.rgba(0, 0, 0, 0.72)
        border.color: Qt.rgba(1, 1, 1, 0.5)
        border.width: 1

        Column {
            id: overlayLines

            anchors.centerIn: parent
            width: overlay.width - 24
            spacing: 4

            Text {
                visible: center.downloadsShown
                width: parent.width
                text: center.downloadsShown && center.downloads.rows.length === 0 ? "DOWNLOADS   NONE" : "DOWNLOADS"
                textFormat: Text.PlainText
                color: "#ffffff"
                font.family: "JetBrainsMono Nerd Font"
                font.pixelSize: 10
                font.letterSpacing: 1.5
            }

            Repeater {
                model: center.downloadsShown ? center.jobWindow() : []

                Text {
                    required property var modelData

                    width: parent.width
                    text: center.jobLine(modelData.job, modelData.index)
                    textFormat: Text.PlainText
                    color: "#ffffff"
                    elide: Text.ElideRight
                    font: dialMetrics.font
                }

            }

            Text {
                visible: center.prompt !== null
                width: parent.width
                text: center.prompt !== null ? center.prompt.label + "   " + center.prompt.text + "█" : ""
                textFormat: Text.PlainText
                color: "#ffffff"
                elide: Text.ElideLeft
                font: dialMetrics.font
            }

        }

    }

    // The foot is the small state line and the status under it.
    Column {
        anchors.horizontalCenter: parent.horizontalCenter
        y: center.footTop
        width: Math.min(620, center.width * 0.72)
        spacing: 4

        Text {
            width: parent.width
            horizontalAlignment: Text.AlignHCenter
            text: center.stateLine()
            textFormat: Text.PlainText
            color: "#ffffff"
            elide: Text.ElideRight
            font.family: "JetBrainsMono Nerd Font"
            font.pixelSize: 10
            font.weight: Font.Bold
            font.letterSpacing: 1.5
        }

        Text {
            visible: text.length > 0
            width: parent.width
            horizontalAlignment: Text.AlignHCenter
            text: center.frame !== null && center.prompt === null ? String(center.frame.status || "") : ""
            textFormat: Text.PlainText
            color: "#ffffff"
            elide: Text.ElideRight
            font.family: "JetBrainsMono Nerd Font"
            font.pixelSize: 10
        }

    }

    // The ? modal: this center's keys, quiet and white, over everything.
    Rectangle {
        visible: center.keysShown
        anchors.centerIn: parent
        width: keyColumn.implicitWidth + 48
        height: keyColumn.implicitHeight + 36
        color: Qt.rgba(0, 0, 0, 0.82)
        border.color: Qt.rgba(1, 1, 1, 0.5)
        border.width: 1

        Column {
            id: keyColumn

            anchors.centerIn: parent
            spacing: 5

            Repeater {
                model: center.keyLines

                Text {
                    required property string modelData

                    text: modelData
                    textFormat: Text.PlainText
                    color: "#ffffff"
                    font.family: "JetBrainsMono Nerd Font"
                    font.pixelSize: 11
                }

            }

        }

    }

}
