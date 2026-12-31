import QtQuick
import Quickshell
import Quickshell.Io
import Quickshell.Wayland

ShellRoot {
    id: root

    property string view: "hub"
    property string inputMode: "select"
    property var hubItems: [{
        "name": "Books",
        "key": "B",
        "mode": "books",
        "detail": "LIBRARY"
    }, {
        "name": "Tmux",
        "key": "T",
        "mode": "tmux",
        "detail": "SESSIONS"
    }, {
        "name": "Apps",
        "key": "A",
        "mode": "apps",
        "detail": "LAUNCHER"
    }]
    property var apps: []
    property var shownApps: []
    property var tabs: []
    property var shownTabs: []
    property var sessions: []
    property var shownSessions: []
    property var books: []
    property var shownBooks: []
    property var shaders: []
    property var shownShaders: []
    property int selectedIndex: 0
    property int rotationIndex: 0
    property int maxVisible: 9
    property int maxRotations: 3
    property string filterBuffer: ""
    property string appsFilter: ""
    property string tabsFilter: ""
    property string sessionsFilter: ""
    property string booksFilter: ""
    property string shadersFilter: ""
    property var usage: ({})
    property var matterDesks: []
    property var slackDesks: []
    property var systemVitals: ({})
    property string browserMessage: ""
    property string booksMessage: ""
    property string createBuffer: ""
    property int createCursor: 0
    property string renameBuffer: ""
    property int renameCursor: 0
    property string renameTarget: ""
    property string leaderBuffer: ""
    property int filterCursor: 0
    property string preferredSession: ""
    property string tmuxActionKind: ""
    property string browserActionKind: ""
    property int agentWorkingHoldMs: 9000
    property bool sessionsLoading: false
    property bool browserLaunching: false
    property var sessionWorkingUntil: ({})
    // The space navigator is the tmux view's second center, after the session
    // radial and before Musica. It is loaded from the installed tesseract app
    // by URL, because Quickshell cannot import QML from outside this folder,
    // and its space commands run the installed tesseract.
    readonly property string spaceNavigatorUrl: "file://@HOME@/.mf/app/quickshell/space-navigator/SpaceNavigator.qml"
    readonly property string spaceCommand: "@HOME@/.local/bin/mf"
    property bool spaceShown: false
    // Where the space navigator was left in this menu: the workspace id and
    // the lit app's address, "" on a workspace with no apps; workspace 0 is
    // none. The navigator is made again each time it shows and comes back
    // here. The place lives only as long as this process and never goes into
    // the reopen mark.
    property int spaceWorkspace: 0
    property string spaceAddress: ""
    // The navigator while the space shows. It comes from outside this folder,
    // so its type is only known once it loads.
    readonly property var spaceNavigator: spaceLoader.item
    // Musica is the tmux view's third center, drawn from what `musica serve`
    // streams over its control socket. musicaFrom is the center it came from
    // and goes back to when the player leaves or ends: "tmux" or "space".
    readonly property string musicaCommand: "@HOME@/.local/bin/mf"
    property bool musicaShown: false
    property bool slackShown: false
    property bool powersaver: false
    property string musicaFrom: "tmux"
    // Musica while it shows. It is made each time it shows.
    readonly property var musicaCenter: musicaLoader.item
    readonly property var slackDesk: slackLoader.item
    readonly property bool radialHidden: spaceShown || musicaShown || slackShown
    // The session radial's ? modal: the keys handleKey takes on the tmux
    // radial. A second ? closes it. No legend is painted at rest.
    property bool radialKeysShown: false
    readonly property var radialKeyLines: ["H K  LEFT UP     PREVIOUS ITEM", "L J  RIGHT DOWN  NEXT ITEM", "0  $            FIRST, LAST ITEM", "1 - 9           OPEN THAT ITEM", "ENTER  SPACE    OPEN THE ITEM", "/               FILTER", "N               NEW SESSION", "X               DELETE THE SESSION", ",RN             RENAME THE SESSION", "TAB CTRL+I/L    NEXT TAB (TMUX / APPS / MUSICA / SLACK)", "S-TAB CTRL+S-I/H PREVIOUS TAB", "R               RELOAD MUSICA FROM THE LATEST BINARY", "SUPER+ENTER     THE HUB", "SUPER+B         BOOKS", "Q  ESC          CLOSE THE MENU", "?               CLOSE THESE KEYS"]
    // The Super+T menu's four tabs, in the order Tab walks them. Shift+Tab
    // walks back, and both wrap.
    readonly property var centers: ["tmux", "apps", "musica", "slack"]
    readonly property int maxNavigable: maxVisible * maxRotations
    readonly property var navigableItems: view === "hub" ? hubItems : (view === "apps" ? shownApps : (view === "browser" ? shownTabs : (view === "tmux" ? shownSessions : (view === "shaders" ? shownShaders : shownBooks))))
    readonly property int rotationStart: view === "hub" ? 0 : rotationIndex * maxVisible
    readonly property int rotationCount: Math.max(1, Math.ceil(navigableItems.length / maxVisible))
    readonly property var currentItems: navigableItems.slice(rotationStart, rotationStart + maxVisible)
    readonly property var selectedItem: currentItems.length > 0 ? currentItems[selectedIndex] : null
    readonly property bool filterMode: inputMode === "filter"
    readonly property bool createMode: inputMode === "create"
    readonly property bool renameMode: inputMode === "rename"
    readonly property bool leaderMode: inputMode === "leader"
    readonly property bool closingMode: inputMode === "closing"
    readonly property color accent: Qt.color("#ffffff")
    readonly property string editCursor: "\u2588"

    function hasMeta(event) {
        return (event.modifiers & Qt.MetaModifier) || (event.modifiers & Qt.GroupSwitchModifier);
    }

    function isReturnKey(event) {
        return event.key === Qt.Key_Return || event.key === Qt.Key_Enter || (event.key === Qt.Key_M && (event.modifiers & Qt.ControlModifier));
    }

    function isEscapeKey(event) {
        return event.key === Qt.Key_Escape || (event.key === Qt.Key_BracketLeft && (event.modifiers & Qt.ControlModifier));
    }

    // The Tab key arrives as Ctrl+I.
    function isTabKey(event) {
        return event.key === Qt.Key_Tab || event.key === Qt.Key_Backtab || (event.key === Qt.Key_I && (event.modifiers & Qt.ControlModifier));
    }

    // Shift+Tab arrives as Backtab, or as Tab or Ctrl+I with Shift held.
    function isBacktabKey(event) {
        return event.key === Qt.Key_Backtab || (root.isTabKey(event) && (event.modifiers & Qt.ShiftModifier) !== 0);
    }

    // centerTabStep returns +1 for Tab/Ctrl+I/Ctrl+L, -1 for
    // Shift+Tab/Ctrl+Shift+I/Ctrl+H, and 0 otherwise.
    function centerTabStep(event) {
        if (root.isTabKey(event))
            return root.isBacktabKey(event) ? -1 : 1;
        const ctrl = (event.modifiers & Qt.ControlModifier) !== 0;
        const noAltMeta = (event.modifiers & (Qt.AltModifier | Qt.MetaModifier)) === 0;
        if (ctrl && noAltMeta && event.key === Qt.Key_H)
            return -1;
        if (ctrl && noAltMeta && event.key === Qt.Key_L)
            return 1;
        return 0;
    }

    // A bare ? opens and closes the keys of the screen that shows. Shift
    // makes the ?; Ctrl, Alt, and Super keep it.
    function isKeysKey(event) {
        return event.text === "?" && (event.modifiers & (Qt.ControlModifier | Qt.AltModifier | Qt.MetaModifier)) === 0;
    }

    // keysShown is whether the ? modal of the screen that shows is open: the
    // session radial's, the space navigator's, or Musica's.
    function keysShown() {
        if (root.musicaShown)
            return !!(root.musicaCenter && root.musicaCenter.keysShown);

        if (root.spaceShown)
            return !!(root.spaceNavigator && root.spaceNavigator.keysShown);

        return root.view === "tmux" && root.radialKeysShown;
    }

    // handleKeysKey takes every key while a ? modal is open. A second ?
    // closes it, and Escape or Ctrl+[ closes the whole menu as it does with
    // the modal shut. Every other key does nothing: no move, no confirm, no
    // r, and no Tab.
    function handleKeysKey(event) {
        event.accepted = true;
        if (root.isEscapeKey(event)) {
            if (root.musicaShown)
                root.escapeMusica();
            else if (root.spaceShown)
                root.spaceNavigator.cancel();
            else
                root.dismiss("escape keys");
        } else if (root.isKeysKey(event)) {
            if (root.musicaShown)
                root.musicaCenter.handleKey(event);
            else if (root.spaceShown)
                root.spaceNavigator.handleKey(event);
            else
                root.radialKeysShown = false;
        }
    }

    // Bare r, in any of the three Tesseract centers, replaces the running
    // player with the binary on disk. Shift, Ctrl, Alt, and Super keep r.
    // Musica's ,rn rename keeps r too, until the rename prompt is up.
    function isBareR(event) {
        return event.key === Qt.Key_R && (event.modifiers & (Qt.ShiftModifier | Qt.ControlModifier | Qt.AltModifier | Qt.MetaModifier)) === 0;
    }

    function reinitiate() {
        if (root.musicaCenter && root.musicaCenter.beginReload)
            root.musicaCenter.beginReload();
        Quickshell.execDetached([root.musicaCommand, "reload"]);
    }

    function dismiss(_reason) {
        // Escape from Musica is the way back to that center. Leaving on the
        // tmux sessions clears both memories. Closing from the space keeps
        // the electron memory and clears Musica.
        if (root.musicaShown)
            root.rememberMusicaOpen();
        else
            root.forgetMusicaOpen();
        if (root.view === "tmux" && !root.radialHidden)
            root.forgetSpaceOpen();

        Qt.quit();
    }

    function shellQuote(value) {
        return "'" + String(value).replace(/'/g, "'\"'\"'") + "'";
    }

    function modeForKey(event) {
        if (event.key === Qt.Key_B)
            return "books";

        if (event.key === Qt.Key_T)
            return "tmux";

        return "";
    }

    function refreshUsage() {
        if (!usageProc.running)
            usageProc.running = true;
    }

    function usageEntry(id) {
        return (root.usage && root.usage[id]) ? root.usage[id] : ({});
    }

    function agyWindow(name) {
        const agy = root.usageEntry("agy");
        const windows = agy.windows || {};
        const found = windows[name];
        if (found)
            return found;
        return {
            "ok": false,
            "remaining": 0,
            "mark": name === "weekly" ? "WK" : "5H"
        };
    }

    function claudeWindow(name) {
        const claude = root.usageEntry("claude");
        const windows = claude.windows || {};
        const found = windows[name];
        if (found)
            return found;
        return {
            "ok": false,
            "remaining": 0,
            "mark": name === "weekly" ? "WK" : "5H",
            "window_label": name === "weekly" ? "" : "5 hours"
        };
    }

    function applyMatterPayload(payloadText) {
        try {
            const parsed = JSON.parse(payloadText);
            root.matterDesks = parsed.desks || [];
            return true;
        } catch (error) {
            console.warn("Unable to parse ClickUp matter counts:", error);
            return false;
        }
    }

    function loadMatterCache() {
        if (!matterCacheProc.running && !matterProc.running)
            matterCacheProc.running = true;
    }

    function refreshMatters() {
        if (!matterProc.running)
            matterProc.running = true;
    }

    function applySlackPayload(payloadText) {
        try {
            const parsed = JSON.parse(payloadText);
            root.slackDesks = parsed.desks || [];
            return true;
        } catch (error) {
            console.warn("Unable to parse Slack unread counts:", error);
            return false;
        }
    }

    function refreshSlack() {
        if (!slackProc.running)
            slackProc.running = true;
    }

    function applyVitalsPayload(payloadText) {
        try {
            const parsed = JSON.parse(payloadText);
            if (parsed && parsed.ok) {
                root.systemVitals = parsed;
                return true;
            }
            return false;
        } catch (error) {
            console.warn("Unable to parse system vitals:", error);
            return false;
        }
    }

    function refreshVitals() {
        if (!vitalsProc.running)
            vitalsProc.running = true;
    }

    function enterView(target) {
        root.leaveSpace();
        root.musicaShown = false;
        root.slackShown = false;
        root.radialKeysShown = false;
        root.inputMode = "select";
        root.filterBuffer = "";
        root.filterCursor = 0;
        root.leaderBuffer = "";
        root.createBuffer = "";
        root.createCursor = 0;
        root.renameBuffer = "";
        root.renameCursor = 0;
        root.renameTarget = "";
        root.view = target;
        root.selectedIndex = 0;
        root.rotationIndex = 0;
        if (target === "browser")
            root.loadTabs();
        else if (target === "tmux") {
            root.loadSessions();
            root.refreshUsage();
            root.loadMatterCache();
            root.refreshSlack();
            root.refreshVitals();
        }
        else if (target === "apps")
            root.rebuildApps();
        else if (target === "books")
            root.loadBooks();
        else if (target === "shaders")
            root.loadShaders();
    }

    function goHub() {
        root.leaveSpace();
        root.musicaShown = false;
        root.slackShown = false;
        root.radialKeysShown = false;
        root.view = "hub";
        root.inputMode = "select";
        root.selectedIndex = 0;
        root.rotationIndex = 0;
        root.filterBuffer = "";
        root.filterCursor = 0;
        root.leaderBuffer = "";
        root.createBuffer = "";
        root.createCursor = 0;
        root.renameBuffer = "";
        root.renameCursor = 0;
        root.renameTarget = "";
    }

    function activeFilter() {
        if (root.view === "apps")
            return root.appsFilter;

        if (root.view === "browser")
            return root.tabsFilter;

        if (root.view === "tmux")
            return root.sessionsFilter;

        if (root.view === "books")
            return root.booksFilter;

        if (root.view === "shaders")
            return root.shadersFilter;

        return "";
    }

    function setActiveFilter(value) {
        root.selectedIndex = 0;
        root.rotationIndex = 0;
        root.filterCursor = 0;
        if (root.view === "apps") {
            root.appsFilter = value;
            root.rebuildApps();
        } else if (root.view === "browser") {
            root.tabsFilter = value;
            root.rebuildTabs();
        } else if (root.view === "tmux") {
            root.sessionsFilter = value;
            root.rebuildSessions();
        } else if (root.view === "books") {
            root.booksFilter = value;
            root.rebuildBooks();
        } else if (root.view === "shaders") {
            root.shadersFilter = value;
            root.rebuildShaders();
        }
    }

    function appTokens(app) {
        return String((app.name || "") + " " + (app.tags || "")).toLowerCase().split(/\s+/).filter((token) => {
            return token.length > 0;
        });
    }

    function tabTokens(tab) {
        const source = String((tab.title || "") + " " + (tab.domain || "") + " " + (tab.url || "")).toLowerCase();
        return source.split(/[^a-z0-9]+/).filter((token) => {
            return token.length > 0;
        });
    }

    function bookTokens(book) {
        const source = String((book.name || "") + " " + (book.tags || "") + " " + (book.path || "")).toLowerCase();
        return source.split(/[^a-z0-9]+/).filter((token) => {
            return token.length > 0;
        });
    }

    function matchesTokens(tokens, query) {
        if (query.length === 0)
            return true;

        return tokens.some((token) => {
            return token.indexOf(query) === 0;
        });
    }

    function rebuildApps() {
        const query = root.appsFilter.trim().toLowerCase();
        let matches = root.apps;
        if (query.length > 0)
            matches = root.apps.filter((app) => {
            return root.matchesTokens(root.appTokens(app), query);
        });

        root.shownApps = matches.slice(0, root.maxNavigable);
        root.clampSelection();
    }

    function rebuildTabs() {
        const query = root.tabsFilter.trim().toLowerCase();
        let matches = root.tabs;
        if (query.length > 0)
            matches = root.tabs.filter((tab) => {
            return root.matchesTokens(root.tabTokens(tab), query);
        });

        root.shownTabs = matches.slice(0, root.maxNavigable);
        root.clampSelection();
    }

    function rebuildSessions() {
        const query = root.sessionsFilter.trim().toLowerCase();
        let matches = root.sessions;
        if (query.length > 0)
            matches = root.sessions.filter((session) => {
            return String(session.name || "").toLowerCase().indexOf(query) === 0;
        });

        root.shownSessions = matches.slice(0, root.maxNavigable);
        if (root.preferredSession.length > 0 && root.maxNavigable > 0) {
            const preferredIndex = matches.findIndex((session) => {
                return (session.name || "") === root.preferredSession;
            });
            if (preferredIndex >= root.maxNavigable) {
                const preferred = matches[preferredIndex];
                root.shownSessions = matches.slice(0, root.maxNavigable - 1).concat([preferred]);
            }
        }
        root.clampSelection();
    }

    function rebuildBooks() {
        const query = root.booksFilter.trim().toLowerCase();
        let matches = root.books;
        if (query.length > 0)
            matches = root.books.filter((book) => {
            return root.matchesTokens(root.bookTokens(book), query);
        });

        root.shownBooks = matches.slice(0, root.maxNavigable);
        root.clampSelection();
    }

    function shaderTokens(shader) {
        return String((shader.name || "") + " " + (shader.tags || "") + " " + (shader.id || "")).toLowerCase().split(/\s+/).filter((token) => {
            return token.length > 0;
        });
    }

    function rebuildShaders() {
        const query = root.shadersFilter.trim().toLowerCase();
        let matches = root.shaders;
        if (query.length > 0)
            matches = root.shaders.filter((shader) => {
            return root.matchesTokens(root.shaderTokens(shader), query);
        });

        root.shownShaders = matches.slice(0, root.maxNavigable);
        root.clampSelection();
        const activeIndex = root.shownShaders.findIndex((shader) => shader.active);
        if (activeIndex >= 0)
            root.setGlobalIndex(activeIndex);
    }

    function selectedGlobalIndex() {
        if (root.navigableItems.length === 0)
            return 0;

        return Math.min(root.rotationStart + root.selectedIndex, root.navigableItems.length - 1);
    }

    function setGlobalIndex(index) {
        const total = root.navigableItems.length;
        if (total === 0) {
            root.selectedIndex = 0;
            root.rotationIndex = 0;
            return ;
        }

        const clamped = Math.max(0, Math.min(index, total - 1));
        root.rotationIndex = Math.floor(clamped / root.maxVisible);
        root.selectedIndex = clamped - root.rotationIndex * root.maxVisible;
    }

    function clampSelection() {
        root.setGlobalIndex(root.selectedGlobalIndex());
    }

    function selectActiveTab() {
        for (let i = 0; i < root.shownTabs.length; i++) {
            if (root.shownTabs[i].active) {
                root.setGlobalIndex(i);
                return ;
            }
        }
    }

    function selectPreferredSession(name) {
        if (!name)
            return ;

        for (let i = 0; i < root.shownSessions.length; i++) {
            if ((root.shownSessions[i].name || "") === name) {
                root.setGlobalIndex(i);
                return ;
            }
        }
    }

    function angleFor(index) {
        if (root.currentItems.length === 0)
            return -90;

        return (360 * index) / root.currentItems.length - 90;
    }

    function sessionsWithWorkingHold(sessions) {
        const now = Date.now();
        const nextHolds = {};
        const smoothed = [];

        for (let index = 0; index < sessions.length; index++) {
            const session = sessions[index];
            const name = String(session.name || "");
            const agentTotal = Number(session.agent_total || 0);
            const rawWorking = Number(session.agent_working || 0);
            const existingHold = root.sessionWorkingUntil[name] || 0;
            const holdUntil = rawWorking > 0 ? now + root.agentWorkingHoldMs : existingHold;
            const displayWorking = rawWorking > 0 ? rawWorking : (holdUntil > now && agentTotal > 0 ? 1 : 0);
            const copy = {};

            for (const key in session)
                copy[key] = session[key];

            if (displayWorking > 0) {
                copy.agent_working = displayWorking;
                copy.agent_idle = Math.max(0, agentTotal - displayWorking);
                copy.agent_unseen = 0;
            }
            if (holdUntil > now && agentTotal > 0)
                nextHolds[name] = holdUntil;

            smoothed.push(copy);
        }

        root.sessionWorkingUntil = nextHolds;
        return smoothed;
    }

    function moveSelection(delta) {
        if (root.currentItems.length === 0)
            return ;

        const total = root.navigableItems.length;
        let nextIndex = root.selectedGlobalIndex() + delta;
        if (nextIndex < 0)
            nextIndex = total - 1;
        else if (nextIndex >= total)
            nextIndex = 0;

        root.setGlobalIndex(nextIndex);
    }

    function selectFirstItem() {
        if (root.navigableItems.length === 0)
            return ;

        root.setGlobalIndex(0);
    }

    function selectLastItem() {
        if (root.navigableItems.length === 0)
            return ;

        root.setGlobalIndex(root.navigableItems.length - 1);
    }

    function beginFilter() {
        if (root.view === "hub")
            return ;

        root.inputMode = "filter";
        root.filterBuffer = "";
        root.filterCursor = 0;
    }

    function commitFilter() {
        root.inputMode = "select";
        root.setActiveFilter(root.filterBuffer.trim().toLowerCase());
        root.filterBuffer = "";
        root.filterCursor = 0;
    }

    function clampEditCursor(cursor, buffer) {
        return Math.max(0, Math.min(cursor, String(buffer).length));
    }

    function activeEditBuffer() {
        if (root.filterMode)
            return root.filterBuffer;

        if (root.createMode)
            return root.createBuffer;

        if (root.renameMode)
            return root.renameBuffer;

        return "";
    }

    function activeEditCursor() {
        if (root.filterMode)
            return root.filterCursor;

        if (root.createMode)
            return root.createCursor;

        if (root.renameMode)
            return root.renameCursor;

        return 0;
    }

    function setActiveEditState(buffer, cursor) {
        const value = String(buffer);
        const clampedCursor = root.clampEditCursor(cursor, value);

        if (root.filterMode) {
            root.filterBuffer = value;
            root.filterCursor = clampedCursor;
        } else if (root.createMode) {
            root.createBuffer = value;
            root.createCursor = clampedCursor;
        } else if (root.renameMode) {
            root.renameBuffer = value;
            root.renameCursor = clampedCursor;
        }
    }

    function previousWordStart(buffer, cursor) {
        let index = root.clampEditCursor(cursor, buffer);

        while (index > 0 && /\s/.test(buffer.charAt(index - 1)))
            index -= 1;

        while (index > 0 && !/\s/.test(buffer.charAt(index - 1)))
            index -= 1;

        return index;
    }

    function nextWordEnd(buffer, cursor) {
        let index = root.clampEditCursor(cursor, buffer);

        while (index < buffer.length && /\s/.test(buffer.charAt(index)))
            index += 1;

        while (index < buffer.length && !/\s/.test(buffer.charAt(index)))
            index += 1;

        return index;
    }

    function displayEditBuffer(buffer, cursor, placeholder) {
        const value = String(buffer);
        if (value.length === 0)
            return root.editCursor + placeholder;

        const clampedCursor = root.clampEditCursor(cursor, value);
        return value.slice(0, clampedCursor) + root.editCursor + value.slice(clampedCursor);
    }

    function handleEditKey(event) {
        const ctrl = event.modifiers & Qt.ControlModifier;
        const alt = event.modifiers & Qt.AltModifier;
        const text = event.text || "";
        const buffer = root.activeEditBuffer();
        const cursor = root.activeEditCursor();

        if (ctrl && event.key === Qt.Key_A) {
            root.setActiveEditState(buffer, 0);
            return true;
        }

        if (ctrl && event.key === Qt.Key_E) {
            root.setActiveEditState(buffer, buffer.length);
            return true;
        }

        if (alt && event.key === Qt.Key_B) {
            root.setActiveEditState(buffer, root.previousWordStart(buffer, cursor));
            return true;
        }

        if (alt && event.key === Qt.Key_F) {
            root.setActiveEditState(buffer, root.nextWordEnd(buffer, cursor));
            return true;
        }

        if (ctrl && event.key === Qt.Key_W) {
            const start = root.previousWordStart(buffer, cursor);
            root.setActiveEditState(buffer.slice(0, start) + buffer.slice(cursor), start);
            return true;
        }

        if ((ctrl && event.key === Qt.Key_H) || event.key === Qt.Key_Backspace) {
            if (cursor > 0)
                root.setActiveEditState(buffer.slice(0, cursor - 1) + buffer.slice(cursor), cursor - 1);

            return true;
        }

        if (ctrl && event.key === Qt.Key_D) {
            if (cursor < buffer.length)
                root.setActiveEditState(buffer.slice(0, cursor) + buffer.slice(cursor + 1), cursor);

            return true;
        }

        if (ctrl && event.key === Qt.Key_U) {
            root.setActiveEditState("", 0);
            return true;
        }

        if (text.length === 1 && /^[ -~]$/.test(text) && !(ctrl || alt || (event.modifiers & Qt.MetaModifier))) {
            root.setActiveEditState(buffer.slice(0, cursor) + text + buffer.slice(cursor), cursor + 1);
            return true;
        }

        return false;
    }

    function handleFilterKey(event) {
        if (root.isEscapeKey(event)) {
            root.dismiss("escape filter");
            event.accepted = true;
        } else if (root.isReturnKey(event)) {
            root.commitFilter();
            event.accepted = true;
        } else {
            root.handleEditKey(event);
            event.accepted = true;
        }
    }

    function beginCreate() {
        root.inputMode = "create";
        root.createBuffer = "";
        root.createCursor = 0;
    }

    function beginRename() {
        if (root.view !== "tmux" || !root.selectedItem)
            return ;

        root.inputMode = "rename";
        root.renameTarget = root.selectedItem.name || "";
        root.renameBuffer = root.renameTarget;
        root.renameCursor = root.renameBuffer.length;
    }

    function beginLeader() {
        if (root.view !== "tmux")
            return ;

        root.inputMode = "leader";
        root.leaderBuffer = "";
    }

    function handleCreateKey(event) {
        if (root.isEscapeKey(event)) {
            root.dismiss("escape create");
            event.accepted = true;
        } else if (root.isReturnKey(event)) {
            const cleanedName = root.createBuffer.trim();
            if (cleanedName.length > 0) {
                root.preferredSession = cleanedName;
                tmuxAction.command = [Quickshell.shellDir + "/tesseract-sessions.sh", "create", cleanedName];
                root.tmuxActionKind = "create";
                tmuxAction.running = true;
            }
            event.accepted = true;
        } else {
            root.handleEditKey(event);
            event.accepted = true;
        }
    }

    function handleRenameKey(event) {
        if (root.isEscapeKey(event)) {
            root.dismiss("escape rename");
            event.accepted = true;
        } else if (root.isReturnKey(event)) {
            const cleanedName = root.renameBuffer.trim();
            if (root.renameTarget.length > 0 && cleanedName.length > 0) {
                root.preferredSession = cleanedName;
                tmuxAction.command = [Quickshell.shellDir + "/tesseract-sessions.sh", "rename", root.renameTarget, cleanedName];
                root.tmuxActionKind = "rename";
                tmuxAction.running = true;
            }
            event.accepted = true;
        } else {
            root.handleEditKey(event);
            event.accepted = true;
        }
    }

    function handleLeaderKey(event) {
        if (root.isEscapeKey(event)) {
            root.dismiss("escape leader");
            event.accepted = true;
        } else if (root.leaderBuffer === "" && event.key === Qt.Key_R) {
            root.leaderBuffer = "r";
            event.accepted = true;
        } else if (root.leaderBuffer === "r" && event.key === Qt.Key_N) {
            root.leaderBuffer = "";
            root.beginRename();
            event.accepted = true;
        } else {
            root.inputMode = "select";
            root.leaderBuffer = "";
            event.accepted = true;
        }
    }

    function loadTabs() {
        root.browserLaunching = false;
        tabLoader.running = false;
        tabLoader.running = true;
    }

    function loadSessions() {
        if (sessionLoader.running)
            return ;

        root.sessionsLoading = true;
        sessionLoader.running = true;
    }

    function loadBooks() {
        bookLoader.running = false;
        bookLoader.running = true;
    }

    function loadShaders() {
        shaderLoader.running = false;
        shaderLoader.running = true;
    }

    function launchApp(app) {
        if (!app || appLauncher.running)
            return ;

        if (app.mode) {
            root.enterView(String(app.mode));
            return ;
        }

        if (!app.exec)
            return ;

        appLauncher.command = ["bash", "-lc", String(app.exec) + " >/dev/null 2>&1"];
        appLauncher.running = true;
    }

    function activateTab(tab) {
        if (!tab || !tab.id || browserAction.running)
            return ;

        root.browserActionKind = "activate";
        browserAction.command = [Quickshell.shellDir + "/tabs.sh", "activate", tab.id];
        browserAction.running = true;
    }

    function newTab() {
        if (browserAction.running)
            return ;

        root.browserActionKind = "new";
        browserAction.command = [Quickshell.shellDir + "/tabs.sh", "new"];
        browserAction.running = true;
    }

    function launchBrowser() {
        if (browserAction.running)
            return ;

        root.browserLaunching = true;
        root.browserActionKind = "launch";
        browserAction.command = [Quickshell.shellDir + "/launch-or-focus.sh", "browser"];
        browserAction.running = true;
    }

    function closeTab(tab) {
        if (!tab || !tab.id || browserAction.running)
            return ;

        root.browserActionKind = "close";
        root.inputMode = "closing";
        browserAction.command = [Quickshell.shellDir + "/tabs.sh", "close", tab.id];
        browserAction.running = true;
    }

    function selectSession(session) {
        if (!session || !session.name || tmuxLauncher.running)
            return ;

        root.forgetSpaceOpen();
        root.forgetMusicaOpen();
        tmuxLauncher.command = [Quickshell.shellDir + "/open-tmux-session.sh", session.name];
        tmuxLauncher.running = true;
    }

    function selectBook(book) {
        if (!book || !book.path || bookLauncher.running)
            return ;

        bookLauncher.command = [Quickshell.shellDir + "/books.sh", "open", book.path];
        bookLauncher.running = true;
    }

    function applyShader(shader) {
        if (!shader || !shader.id || shaderLauncher.running)
            return ;

        shaderLauncher.command = [Quickshell.shellDir + "/shaders.sh", "apply", shader.id];
        shaderLauncher.running = true;
    }

    property string confirmDeleteSession: ""
    property double confirmDeleteUntil: 0

    function deleteSession(session) {
        if (!session || !session.name || tmuxAction.running)
            return ;

        // Two-press confirmation guard for destructive session deletion (UI-6).
        const now = Date.now();
        if (root.confirmDeleteSession !== session.name || now > root.confirmDeleteUntil) {
            root.confirmDeleteSession = session.name;
            root.confirmDeleteUntil = now + 3500;
            root.browserMessage = "Press x again to delete " + session.name;
            return ;
        }
        root.confirmDeleteSession = "";
        root.confirmDeleteUntil = 0;
        root.browserMessage = "";
        root.tmuxActionKind = "delete";
        tmuxAction.command = [Quickshell.shellDir + "/tesseract-sessions.sh", "delete", session.name];
        tmuxAction.running = true;
    }

    function activateSelected() {
        if (root.view === "hub" && root.selectedItem)
            root.enterView(root.selectedItem.mode || "hub");
        else if (root.view === "apps")
            root.launchApp(root.selectedItem);
        else if (root.view === "browser") {
            if (root.selectedItem)
                root.activateTab(root.selectedItem);
            else
                root.launchBrowser();
        } else if (root.view === "tmux")
            root.selectSession(root.selectedItem);
        else if (root.view === "books")
            root.selectBook(root.selectedItem);
        else if (root.view === "shaders")
            root.applyShader(root.selectedItem);
    }

    function detailForSession(session) {
        if (!session)
            return "";

        const parts = [];
        parts.push((session.windows || 0) + "W");
        parts.push((session.attached || 0) > 0 ? "ATTACHED" : "FREE");
        if ((session.agent_working || 0) > 0)
            parts.push("AI WORKING");
        else if ((session.agent_total || 0) > 0)
            parts.push("AI IDLE");
        return parts.join("  ");
    }

    function centerTitle() {
        if (root.view === "hub")
            return root.selectedItem ? String(root.selectedItem.name).toUpperCase() : "RADIAL";

        if (root.filterMode)
            return "FILTER";

        if (root.createMode)
            return "NEW SESSION";

        if (root.renameMode)
            return "RENAME";

        if (root.leaderMode)
            return "COMMAND";

        if (root.closingMode)
            return "CLOSING";

        if (root.view === "apps")
            return root.selectedItem ? String(root.selectedItem.name).toUpperCase() : "NO APPS";

        if (root.view === "browser")
            return root.selectedItem ? String(root.selectedItem.title || root.selectedItem.domain || "TAB").toUpperCase() : (root.browserLaunching ? "OPENING BROWSER" : "NO TABS");

        if (root.view === "tmux")
            return root.selectedItem ? String(root.selectedItem.name).toUpperCase() : (root.sessionsLoading ? "RESTORING" : "NO SESSIONS");

        if (root.view === "books")
            return root.selectedItem ? String(root.selectedItem.name).toUpperCase() : "NO BOOKS";

        if (root.view === "shaders")
            return root.selectedItem ? String(root.selectedItem.name).toUpperCase() : "NO SHADERS";

        return "RADIAL";
    }

    function centerLine() {
        if (root.view === "hub")
            return root.selectedItem ? String(root.selectedItem.detail || "") : "";

        if (root.filterMode)
            return "/" + root.displayEditBuffer(root.filterBuffer, root.filterCursor, "");

        if (root.createMode)
            return root.displayEditBuffer(root.createBuffer, root.createCursor, "NAME");

        if (root.renameMode)
            return root.displayEditBuffer(root.renameBuffer, root.renameCursor, "NAME");

        if (root.leaderMode)
            return "," + root.leaderBuffer;

        if (root.closingMode)
            return "TAB";

        const filter = root.activeFilter();
        if (filter.length > 0)
            return "/" + filter;

        if (root.view === "apps")
            return root.selectedItem ? String(root.selectedItem.exec || root.selectedItem.mode || "") : "";

        if (root.view === "browser") {
            if (root.selectedItem) {
                const domain = String(root.selectedItem.domain || "tab").toUpperCase();
                return domain + "  " + String(root.selectedGlobalIndex() + 1) + "/" + String(root.shownTabs.length);
            }
            if (root.browserLaunching)
                return "workspace 2";
            return root.browserMessage;
        }
        if (root.view === "tmux")
            return root.selectedItem ? root.detailForSession(root.selectedItem) : (root.sessionsLoading ? "loading saved sessions" : "");

        if (root.view === "books")
            return root.selectedItem ? String(root.selectedItem.path || "") : root.booksMessage;

        if (root.view === "shaders")
            return root.selectedItem ? String(root.selectedItem.detail || root.selectedItem.id || "") : "";

        return "";
    }

    // showSpace swaps the tmux view's session radial for the space
    // navigator, which reads the space afresh each time it shows. The picture
    // loads after this returns. A failed load brings the radial back.
    function showSpace() {
        root.spaceShown = true;
    }

    // leaveSpace brings the session radial back as it was. A window the
    // navigator carried is dropped, since Hyprland never saw it; while a
    // focus or a move is under way the navigator stays until the menu quits.
    function leaveSpace() {
        if (root.spaceNavigator && !root.spaceNavigator.leave())
            return ;

        root.rememberSpacePlace();
        root.spaceShown = false;
    }

    // rememberSpacePlace keeps where the navigator rests, read after leave()
    // has put a carried app back. A navigator that has not read the space
    // yet, or one without place(), leaves the last place as it was.
    function rememberSpacePlace() {
        const navigator = root.spaceNavigator;
        if (!navigator || typeof navigator.place !== "function")
            return ;

        const place = navigator.place();
        if (place.workspace <= 0)
            return ;

        root.spaceWorkspace = place.workspace;
        root.spaceAddress = place.address;
    }

    // showMusica swaps the tmux sessions, or the space navigator, for Musica.
    // The navigator is let go as leaveSpace lets it go, so a carried window
    // is dropped; while a focus or a move is under way it keeps the center.
    function showMusica() {
        if (!root.spaceShown) {
            root.openMusica("tmux");
            return ;
        }
        if (root.spaceNavigator && !root.spaceNavigator.leave())
            return ;

        root.rememberSpacePlace();
        root.spaceShown = false;
        root.openMusica("space");
    }

    function openMusica(from) {
        root.musicaFrom = from;
        root.musicaShown = true;
    }

    // leaveMusica brings back the center Musica came from. The player keeps
    // playing in musica serve.
    function leaveMusica() {
        if (!root.musicaShown)
            return ;

        if (root.musicaCenter && root.musicaCenter.releaseLeader)
            root.musicaCenter.releaseLeader();
        root.musicaShown = false;
        if (root.musicaFrom === "space")
            root.showSpace();
    }


    // showSlack is the fourth center. The desk is the same picture Super+S
    // opens, drawn inside this menu. Tab walks on; Escape closes the menu.
    function showSlack() {
        if (root.spaceShown) {
            if (root.spaceNavigator && !root.spaceNavigator.leave())
                return ;
            root.rememberSpacePlace();
            root.spaceShown = false;
        }
        if (root.musicaCenter && root.musicaCenter.releaseLeader)
            root.musicaCenter.releaseLeader();
        root.musicaShown = false;
        root.slackShown = true;
    }

    function handleSlackKey(event) {
        event.accepted = true;
        const step = root.centerTabStep(event);
        if (step !== 0)
            root.cycleCenter(step);
        else if (root.isEscapeKey(event))
            root.dismiss("escape slack");
        else if (root.slackDesk)
            root.slackDesk.handleKey(event);
    }

    function currentCenter() {
        if (root.musicaShown)
            return "musica";
        if (root.slackShown)
            return "slack";
        if (root.spaceShown)
            return "space";
        if (root.view === "apps" || root.view === "shaders")
            return "apps";
        return "tmux";
    }

    function selectCenter(target) {
        if (target === "musica") {
            root.slackShown = false;
            root.view = "tmux";
            root.showMusica();
            return ;
        }
        if (target === "slack") {
            root.view = "tmux";
            root.showSlack();
            return ;
        }
        if (target === "apps") {
            root.enterView("apps");
            return ;
        }
        root.musicaShown = false;
        root.slackShown = false;
        if (root.musicaCenter && root.musicaCenter.releaseLeader)
            root.musicaCenter.releaseLeader();
        if (target === "space")
            root.showSpace();
        else {
            root.leaveSpace();
            if (root.view !== "tmux")
                root.enterView("tmux");
        }
    }

    // cycleCenter shows the center step places on from the one showing: 1 for
    // Tab, -1 for Shift+Tab. Leaving the space keeps where the navigator
    // rests and coming back hands it that place; Musica keeps playing in
    // musica serve. None of it writes or clears the reopen mark.
    function cycleCenter(step) {
        const count = root.centers.length;
        const idx = root.centers.indexOf(root.currentCenter());
        const next = root.centers[((idx < 0 ? 0 : idx) + step + count) % count];
        root.selectCenter(next);
    }

    function tabCenter(event) {
        root.cycleCenter(root.isBacktabKey(event) ? -1 : 1);
    }

    function spaceOpenPath() {
        const runtime = Quickshell.env("XDG_RUNTIME_DIR");
        return (runtime && runtime.length > 0 ? runtime : "/tmp") + "/omarchy-launcher-open-space";
    }

    function spaceOpenRemembered() {
        spaceOpenMark.path = root.spaceOpenPath();
        return spaceOpenMark.text().trim() === "1";
    }

    function rememberSpaceOpen() {
        spaceOpenMark.path = root.spaceOpenPath();
        spaceOpenMark.setText("1\n");
    }

    function forgetSpaceOpen() {
        spaceOpenMark.path = root.spaceOpenPath();
        spaceOpenMark.setText("0\n");
    }

    function musicaOpenPath() {
        const runtime = Quickshell.env("XDG_RUNTIME_DIR");
        return (runtime && runtime.length > 0 ? runtime : "/tmp") + "/omarchy-launcher-open-musica";
    }

    function musicaOpenRemembered() {
        musicaOpenMark.path = root.musicaOpenPath();
        return musicaOpenMark.text().trim() === "1";
    }

    function rememberMusicaOpen() {
        musicaOpenMark.path = root.musicaOpenPath();
        musicaOpenMark.setText("1\n");
    }

    function forgetMusicaOpen() {
        musicaOpenMark.path = root.musicaOpenPath();
        musicaOpenMark.setText("0\n");
    }

    // While the space shows, Tab goes on to Musica and Shift+Tab back to the
    // session radial, and every other key is the navigator's.
    function handleSpaceKey(event) {
        event.accepted = true;
        const step = root.centerTabStep(event);
        if (step !== 0)
            root.cycleCenter(step);
        else if (root.spaceNavigator)
            root.spaceNavigator.handleKey(event);
    }

    // While Musica shows, Tab/Ctrl+I/Ctrl+L moves right and
    // Shift+Tab/Ctrl+Shift+I/Ctrl+H moves left across tabs, except into an open
    // Musica prompt, which keeps them. Escape and Ctrl+[ are escapeMusica's.
    function handleMusicaKey(event) {
        event.accepted = true;
        const center = root.musicaCenter;
        // f and b stack on musica's own clock. A repeat would only
        // restart that hold.
        if (event.isAutoRepeat && center && center.prompt === null && (center.keyName(event) === "f" || center.keyName(event) === "b"))
            return;

        const step = root.centerTabStep(event);
        if (step !== 0 && !(center && center.prompt !== null))
            root.cycleCenter(step);
        else if (root.isEscapeKey(event))
            root.escapeMusica();
        else if (center)
            center.handleKey(event);
    }

    // handleMusicaRelease plays a held f or b seek. The press started it.
    function handleMusicaRelease(event) {
        if (!root.musicaShown || event.isAutoRepeat)
            return;

        event.accepted = true;
        const center = root.musicaCenter;
        if (!center)
            return;

        const name = center.keyName(event);
        if (name === "f" || name === "b")
            center.release(name);
    }

    // escapeMusica closes the whole menu, as Escape does on the session
    // radial, whatever Musica has open: a prompt, help, the download view,
    // and a cassette's tracks stay as they are, and nothing is sent to
    // musica. The player keeps playing in musica serve.
    function escapeMusica() {
        root.dismiss("escape musica");
    }

    function handleKey(event) {
        const shortcutMode = root.modeForKey(event);
        if (root.keysShown()) {
            root.handleKeysKey(event);
        } else if (root.musicaShown) {
            const center = root.musicaCenter;
            if (root.isBareR(event) && !(center && (center.prompt !== null || center.leader || center.renamePending))) {
                root.reinitiate();
                event.accepted = true;
                return ;
            }
            root.handleMusicaKey(event);
        } else if (root.slackShown) {
            root.handleSlackKey(event);
        } else if (root.spaceShown) {
            if (root.isBareR(event)) {
                root.reinitiate();
                event.accepted = true;
                return ;
            }
            root.handleSpaceKey(event);
        } else if (root.hasMeta(event) && root.isReturnKey(event)) {
            root.goHub();
            event.accepted = true;
        } else if (root.hasMeta(event) && shortcutMode.length > 0) {
            root.enterView(shortcutMode);
            event.accepted = true;
        } else if (root.filterMode) {
            root.handleFilterKey(event);
        } else if (root.createMode) {
            root.handleCreateKey(event);
        } else if (root.renameMode) {
            root.handleRenameKey(event);
        } else if (root.leaderMode) {
            root.handleLeaderKey(event);
        } else if (root.view === "tmux" && root.isKeysKey(event)) {
            root.radialKeysShown = true;
            event.accepted = true;
        } else if (root.view === "tmux" && root.isBareR(event)) {
            root.reinitiate();
            event.accepted = true;
        } else if (event.key === Qt.Key_Q) {
            root.dismiss("q");
            event.accepted = true;
        } else if (root.isEscapeKey(event)) {
            if (root.view === "shaders")
                root.enterView("apps");
            else
                root.dismiss("escape");
            event.accepted = true;
        } else if (root.view === "hub" && shortcutMode.length > 0) {
            root.enterView(shortcutMode);
            event.accepted = true;
        } else if (root.isReturnKey(event) || event.key === Qt.Key_Space) {
            root.activateSelected();
            event.accepted = true;
        } else if (event.key === Qt.Key_Left || event.key === Qt.Key_Up) {
            root.moveSelection(-1);
            event.accepted = true;
        } else if ((root.view === "tmux" || root.view === "apps" || root.view === "shaders") && root.centerTabStep(event) !== 0) {
            root.cycleCenter(root.centerTabStep(event));
            event.accepted = true;
        } else if (root.isBacktabKey(event)) {
            root.moveSelection(-1);
            event.accepted = true;
        } else if (event.key === Qt.Key_Right || event.key === Qt.Key_Down || root.isTabKey(event)) {
            root.moveSelection(1);
            event.accepted = true;
        } else if (event.key === Qt.Key_H || event.key === Qt.Key_K) {
            root.moveSelection(-1);
            event.accepted = true;
        } else if (event.key === Qt.Key_L || event.key === Qt.Key_J) {
            root.moveSelection(1);
            event.accepted = true;
        } else if (event.text === "$") {
            root.selectLastItem();
            event.accepted = true;
        } else if (event.key === Qt.Key_0) {
            root.selectFirstItem();
            event.accepted = true;
        } else if (event.key === Qt.Key_Slash) {
            root.beginFilter();
            event.accepted = true;
        } else if (root.view === "browser" && event.key === Qt.Key_X) {
            root.closeTab(root.selectedItem);
            event.accepted = true;
        } else if (root.view === "browser" && event.key === Qt.Key_N) {
            root.newTab();
            event.accepted = true;
        } else if (root.view === "tmux" && event.key === Qt.Key_N) {
            root.beginCreate();
            event.accepted = true;
        } else if (root.view === "tmux" && event.key === Qt.Key_X) {
            root.deleteSession(root.selectedItem);
            event.accepted = true;
        } else if (root.view === "tmux" && event.key === Qt.Key_Comma) {
            root.beginLeader();
            event.accepted = true;
        } else if (event.key >= Qt.Key_1 && event.key <= Qt.Key_9) {
            const index = event.key - Qt.Key_1;
            if (index < root.currentItems.length) {
                root.selectedIndex = index;
                root.activateSelected();
            }
            event.accepted = true;
        }
    }

    function applySessionPayload(text) {
        try {
            const parsed = JSON.parse(text);
            const preferred = parsed.preferred || root.preferredSession;
            root.preferredSession = preferred;
            root.sessions = root.sessionsWithWorkingHold(parsed.sessions || []);
            root.rebuildSessions();
            root.selectPreferredSession(preferred);
            root.preferredSession = "";
        } catch (error) {
            console.warn("Unable to parse tm sessions:", error);
            root.sessions = [];
            root.rebuildSessions();
        }
        root.sessionsLoading = false;
    }

    FileView {
        id: spaceOpenMark
        printErrors: false
        blockLoading: true
        blockWrites: true
        atomicWrites: true
    }

    FileView {
        id: musicaOpenMark
        printErrors: false
        blockLoading: true
        blockWrites: true
        atomicWrites: true
    }

    Process {
        id: initialModeLoader

        running: true
        command: [Quickshell.shellDir + "/initial-mode.sh"]

        stdout: StdioCollector {
            onStreamFinished: {
                const requested = this.text.trim();
                if (requested === "tmux" || requested === "musica" || requested === "slack") {
                    root.enterView("tmux");
                    if (requested === "slack")
                        root.showSlack();
                    else if (requested === "musica" || root.musicaOpenRemembered())
                        root.openMusica("tmux");
                } else if (requested === "apps" || requested === "books" || requested === "shaders")
                    root.enterView(requested);
                else
                    root.goHub();
            }
        }

    }

    IpcHandler {
        function hub() : string {
            root.goHub();
            return root.view;
        }

        function apps() : string {
            root.enterView("apps");
            return root.view;
        }

        function tmux() : string {
            root.enterView("tmux");
            return root.view;
        }

        function books() : string {
            root.enterView("books");
            return root.view;
        }

        function musica() : string {
            root.enterView("tmux");
            root.openMusica("tmux");
            return "musica";
        }

        function slack() : string {
            root.enterView("tmux");
            root.showSlack();
            return "slack";
        }

        function shaders() : string {
            root.enterView("shaders");
            return root.view;
        }

        function close() : string {
            root.dismiss("ipc close");
            return "close";
        }

        target: "launcher"
    }

    Process {
        id: appConfigLoader

        running: true
        command: ["bash", "-lc", "cat " + root.shellQuote(Quickshell.shellDir + "/apps.json")]

        stdout: StdioCollector {
            onStreamFinished: {
                try {
                    const parsed = JSON.parse(this.text);
                    root.apps = parsed.apps || [];
                    root.rebuildApps();
                } catch (error) {
                    console.warn("Unable to parse launcher apps.json:", error);
                    root.apps = [];
                    root.rebuildApps();
                }
            }
        }

    }

    Process {
        id: tabLoader

        running: false
        command: [Quickshell.shellDir + "/tabs.sh", "list"]

        stdout: StdioCollector {
            onStreamFinished: {
                try {
                    const parsed = JSON.parse(this.text);
                    root.browserMessage = parsed.message || "";
                    root.tabs = parsed.tabs || [];
                    root.rebuildTabs();
                    root.selectActiveTab();
                    if ((parsed.ok === false || root.browserMessage.length > 0) && root.tabs.length === 0 && root.view === "browser")
                        root.launchBrowser();
                } catch (error) {
                    console.warn("Unable to parse Chromium tabs:", error);
                    root.browserMessage = "TAB DATA UNAVAILABLE";
                    root.tabs = [];
                    root.rebuildTabs();
                }
            }
        }

    }

    Process {
        id: sessionLoader

        running: false
        command: [Quickshell.shellDir + "/tesseract-sessions.sh", "list"]

        stdout: StdioCollector {
            onStreamFinished: root.applySessionPayload(this.text)
        }

    }

    Process {
        id: bookLoader

        running: false
        command: [Quickshell.shellDir + "/books.sh", "list"]

        stdout: StdioCollector {
            onStreamFinished: {
                try {
                    const parsed = JSON.parse(this.text);
                    root.booksMessage = parsed.message || "";
                    root.books = parsed.books || [];
                    root.rebuildBooks();
                } catch (error) {
                    console.warn("Unable to parse books:", error);
                    root.booksMessage = "BOOK DATA UNAVAILABLE";
                    root.books = [];
                    root.rebuildBooks();
                }
            }
        }

    }

    Process {
        id: shaderLoader

        running: false
        command: [Quickshell.shellDir + "/shaders.sh", "list"]

        stdout: StdioCollector {
            onStreamFinished: {
                try {
                    const parsed = JSON.parse(this.text);
                    root.shaders = parsed.shaders || [];
                    root.rebuildShaders();
                } catch (error) {
                    console.warn("Unable to parse shaders:", error);
                    root.shaders = [];
                    root.rebuildShaders();
                }
            }
        }

    }

    Process {
        id: usageProc
        running: false
        command: [Quickshell.env("HOME") + "/.config/quickshell/omarchy-bar/usage-limits.py"]
        stdout: StdioCollector {
            waitForEnd: true
            onStreamFinished: {
                try {
                    root.usage = JSON.parse(text);
                } catch (error) {
                }
            }
        }
    }

    Timer {
        interval: 4000
        repeat: true
        running: root.view === "tmux"
        triggeredOnStart: true
        onTriggered: root.refreshUsage()
    }

    Process {
        id: matterCacheProc
        running: false
        command: [Quickshell.shellDir + "/clickup-assigned-counts.sh", "--cached"]

        stdout: StdioCollector {
            waitForEnd: true
            onStreamFinished: {
                root.applyMatterPayload(text);
                root.refreshMatters();
            }
        }
    }

    Process {
        id: matterProc
        running: false
        command: [Quickshell.shellDir + "/clickup-assigned-counts.sh", "--refresh"]

        stdout: StdioCollector {
            waitForEnd: true
            onStreamFinished: root.applyMatterPayload(text)
        }
    }

    Timer {
        interval: 120000
        repeat: true
        running: root.view === "tmux"
        onTriggered: root.refreshMatters()
    }

    Process {
        id: slackProc
        running: false
        command: [Quickshell.shellDir + "/slack-unread-counts.sh"]

        stdout: StdioCollector {
            waitForEnd: true
            onStreamFinished: root.applySlackPayload(text)
        }
    }

    Timer {
        interval: 5000
        repeat: true
        running: root.view === "tmux"
        onTriggered: root.refreshSlack()
    }

    Process {
        id: vitalsProc
        running: false
        command: [Quickshell.shellDir + "/system-vitals.py"]

        stdout: StdioCollector {
            waitForEnd: true
            onStreamFinished: root.applyVitalsPayload(text)
        }
    }

    Timer {
        interval: 2000
        repeat: true
        running: root.view === "tmux" && !root.musicaShown && !root.slackShown
        onTriggered: root.refreshVitals()
    }

    Timer {
        interval: 1600
        repeat: true
        running: root.view === "tmux" && !tmuxAction.running && !tmuxLauncher.running
        onTriggered: root.loadSessions()
    }

    Process {
        id: appLauncher

        running: false
        onExited: Qt.quit()
    }

    Process {
        id: browserAction

        running: false
        onExited: {
            if (root.browserActionKind === "activate" || root.browserActionKind === "new" || root.browserActionKind === "launch") {
                Qt.quit();
            } else {
                root.browserActionKind = "";
                root.browserLaunching = false;
                root.inputMode = "select";
                root.loadTabs();
            }
        }
    }

    Process {
        id: tmuxAction

        running: false
        onExited: {
            root.inputMode = "select";
            root.createBuffer = "";
            root.createCursor = 0;
            root.renameBuffer = "";
            root.renameCursor = 0;
            root.renameTarget = "";
            root.leaderBuffer = "";
            root.tmuxActionKind = "";
            root.sessionsFilter = "";
        }

        stdout: StdioCollector {
            onStreamFinished: root.applySessionPayload(this.text)
        }

    }

    Process {
        id: tmuxLauncher

        running: false
        onExited: Qt.quit()
    }

    Process {
        id: bookLauncher

        running: false
        onExited: Qt.quit()
    }

    Process {
        id: shaderLauncher

        running: false
        onExited: Qt.quit()
    }

    Process {
        id: powersaverProbe
        running: true
        command: ["sh", "-c", "cat @HOME@/.mf/state/powersaver 2>/dev/null || echo off"]
        stdout: StdioCollector {
            onStreamFinished: root.powersaver = this.text.trim().toLowerCase() === "on"
        }
    }

    Shortcut {
        sequence: "Escape"
        context: Qt.ApplicationShortcut
        onActivated: {
            if (root.musicaShown)
                root.escapeMusica();
            else if (root.spaceShown && root.spaceNavigator)
                root.spaceNavigator.cancel();
            else if (root.view === "shaders")
                root.enterView("apps");
            else
                root.dismiss("escape shortcut");
        }
    }

    PanelWindow {
        id: panel

        readonly property real shortSide: Math.min(width, height)
        readonly property int visibleCount: root.currentItems.length
        readonly property real orbitRadius: visibleCount > 18 ? Math.max(190, Math.min(shortSide * 0.38, 360)) : Math.max(154, Math.min(shortSide * 0.31, 270))
        readonly property real tileSize: visibleCount > 24 ? Math.max(36, Math.min(shortSide * 0.055, 48)) : (visibleCount > 18 ? Math.max(44, Math.min(shortSide * 0.07, 58)) : (visibleCount > 12 ? Math.max(56, Math.min(shortSide * 0.09, 70)) : Math.max(70, Math.min(shortSide * 0.12, 92))))
        readonly property bool showTileLabels: visibleCount <= 12
        readonly property real stageSize: Math.max(440, orbitRadius * 2 + tileSize * 2 + 84)
        // The space navigator stands between the corner panels, which reach
        // 172 px in from each side: the 24 px margin and the widest token
        // radial.
        readonly property real spaceWidth: Math.max(stageSize, width - 344)
        exclusiveZone: 0
        color: "transparent"
        WlrLayershell.layer: WlrLayer.Overlay
        WlrLayershell.keyboardFocus: WlrKeyboardFocus.Exclusive
        WlrLayershell.namespace: "omarchy-launcher"

        anchors {
            top: true
            bottom: true
            left: true
            right: true
        }

        Item {
            anchors.fill: parent
            focus: true
            Keys.onPressed: (event) => {
                return root.handleKey(event);
            }
            Keys.onReleased: (event) => {
                return root.handleMusicaRelease(event);
            }
            Component.onCompleted: forceActiveFocus()

            // Exclusive focus does not stop Hyprland from running Super+A.
            // That shortcut was replacing the open menu with the app radial.
            ShortcutInhibitor {
                window: panel
                enabled: true
            }
        }

        Rectangle {
            id: radialBackdrop
            anchors.fill: parent
            visible: root.view === "apps" || root.view === "tmux"
            color: Qt.rgba(0, 0, 0, 0.5)
        }

        MouseArea {
            anchors.fill: parent
            onClicked: root.goHub()
        }

        MatrixRain {
            anchors.fill: parent
            visible: !root.musicaShown && !root.powersaver
            animating: !root.musicaShown && !root.powersaver
            opacity: 0.5
            cell: 19
            interval: 48
            minSpeed: 0.22
            maxSpeed: 0.76
            tailRatio: 0.34
            headAlpha: 0.38
            tailAlpha: 0.16
            drive: 0
        }

        Item {
            id: stage

            width: panel.stageSize
            height: panel.stageSize
            anchors.centerIn: parent

            Rectangle {
                visible: !root.radialHidden
                width: Math.min(parent.width, panel.orbitRadius * 2 + panel.tileSize + 64)
                height: width
                radius: width / 2
                anchors.centerIn: parent
                color: Qt.rgba(0, 0, 0, 0.42)
                border.color: Qt.rgba(1, 1, 1, 0.08)
                border.width: 1
            }

            RingField {
                visible: !root.radialHidden
                anchors.fill: parent
                orbitRadius: panel.orbitRadius
                accent: root.accent
                focusAngle: root.angleFor(root.selectedIndex)
            }

            Column {
                id: centerStack

                visible: !root.radialHidden
                anchors.centerIn: parent
                width: Math.min(420, parent.width * 0.58)
                spacing: 12

                Text {
                    width: parent.width
                    horizontalAlignment: Text.AlignHCenter
                    text: root.centerTitle()
                    textFormat: Text.PlainText
                    color: root.accent
                    elide: Text.ElideRight
                    font.family: "JetBrainsMono Nerd Font"
                    font.pixelSize: 25
                    font.weight: Font.Bold
                }

                Rectangle {
                    anchors.horizontalCenter: parent.horizontalCenter
                    width: 88
                    height: 2
                    color: root.accent
                    opacity: 0.88
                }

                Text {
                    width: parent.width
                    horizontalAlignment: Text.AlignHCenter
                    text: root.centerLine()
                    textFormat: Text.PlainText
                    color: root.filterMode || root.createMode || root.renameMode || root.leaderMode || root.closingMode ? "#ffffff" : "#707070"
                    elide: Text.ElideMiddle
                    font.family: "JetBrainsMono Nerd Font"
                    font.pixelSize: root.filterMode || root.createMode || root.renameMode || root.leaderMode || root.closingMode ? 17 : 10
                    font.weight: root.filterMode || root.createMode || root.renameMode || root.leaderMode || root.closingMode ? Font.Bold : Font.Normal
                }

            }

            Repeater {
                model: root.view === "browser" ? [] : root.currentItems

                OrbitTile {
                    required property var modelData
                    required property int index
                    readonly property real angle: root.angleFor(index) * Math.PI / 180

                    visible: !root.radialHidden
                    appName: modelData.name || ""
                    iconName: ""
                    accent: root.view === "apps" ? root.accent : (modelData.color || root.accent)
                    selected: index === root.selectedIndex
                    agentTotal: modelData.agent_total || 0
                    agentWorking: modelData.agent_working || 0
                    agentUnseen: modelData.agent_unseen || 0
                    showLabel: root.view === "hub" || panel.showTileLabels
                    tileSize: panel.tileSize
                    x: stage.width / 2 - width / 2 + Math.cos(angle) * panel.orbitRadius
                    y: stage.height / 2 - height / 2 + Math.sin(angle) * panel.orbitRadius

                    MouseArea {
                        anchors.fill: parent
                        hoverEnabled: true
                        cursorShape: Qt.PointingHandCursor
                        onEntered: root.selectedIndex = parent.index
                        onClicked: root.activateSelected()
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

            Repeater {
                model: root.view === "browser" ? root.currentItems : []

                TabTile {
                    required property var modelData
                    required property int index
                    readonly property real angle: root.angleFor(index) * Math.PI / 180

                    title: modelData.title || ""
                    domain: modelData.domain || ""
                    accent: root.accent
                    selected: index === root.selectedIndex
                    active: modelData.active || false
                    showLabel: panel.showTileLabels
                    tileSize: panel.tileSize
                    x: stage.width / 2 - width / 2 + Math.cos(angle) * panel.orbitRadius
                    y: stage.height / 2 - height / 2 + Math.sin(angle) * panel.orbitRadius

                    MouseArea {
                        anchors.fill: parent
                        hoverEnabled: true
                        cursorShape: Qt.PointingHandCursor
                        onEntered: root.selectedIndex = parent.index
                        onClicked: root.activateSelected()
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

            // The space navigator shows in place of the session radial.
            // It is made each time it shows and reads the space afresh, comes
            // back to where it was left in this menu, and the launcher's own
            // backdrop stands in for its void.
            Loader {
                id: spaceLoader

                anchors.centerIn: parent
                width: panel.spaceWidth
                height: panel.height
                active: root.spaceShown
                source: root.spaceNavigatorUrl
                onStatusChanged: {
                    if (spaceLoader.status === Loader.Error)
                        root.spaceShown = false;
                }
                onLoaded: {
                    root.spaceNavigator.command = root.spaceCommand;
                    root.spaceNavigator.voidOpacity = 0;
                    // An older navigator has no place to come back to and
                    // opens on the active workspace as it did.
                    if ("restoreWorkspace" in root.spaceNavigator) {
                        root.spaceNavigator.restoreWorkspace = root.spaceWorkspace;
                        root.spaceNavigator.restoreAddress = root.spaceAddress;
                    }
                    root.spaceNavigator.open();
                }
            }

            // Musica shows in place of the session radial or the space
            // navigator. It is made each time it shows; the player keeps
            // playing in musica serve after it goes.
            Loader {
                id: musicaLoader

                anchors.centerIn: parent
                width: panel.spaceWidth
                height: panel.height
                active: root.musicaShown
                source: "MusicaCenter.qml"
                onLoaded: {
                    root.musicaCenter.command = root.musicaCommand;
                    root.musicaCenter.refSide = panel.shortSide;
                    root.musicaCenter.orbitRadius = panel.orbitRadius;
                    root.musicaCenter.tileSize = panel.tileSize;
                    root.musicaCenter.stageSize = panel.stageSize;
                }
            }


            Loader {
                id: slackLoader
                anchors.centerIn: parent
                width: panel.spaceWidth
                height: panel.height
                active: root.slackShown
                source: "SlackDesk.qml"
                onLoaded: item.powersaver = Qt.binding(() => root.powersaver)
            }

            // Enter opens the conversation as a tab in the running browser.
            // The menu has to leave, or that tab stays hidden behind it.
            Connections {
                function onCloseRequested() {
                    panel.WlrLayershell.keyboardFocus = WlrKeyboardFocus.None;
                    root.dismiss("slack");
                }

                target: root.slackDesk
            }

                        // Musica asks to go back when its player leaves or ends: q,
            // Ctrl+C, or a closed session. The center goes once its own
            // handler has returned.
            Connections {
                function onLeaveRequested() {
                    Qt.callLater(root.leaveMusica);
                }

                target: root.musicaCenter
            }

            // Hyprland refuses focus while the launcher holds the keyboard,
            // so the menu hides and quits once the navigator has started the
            // command. The command focuses or moves after this layer is gone.
            Connections {
                function onHideRequested() {
                    panel.WlrLayershell.keyboardFocus = WlrKeyboardFocus.None;
                    panel.visible = false;
                }

                function onFinished() {
                    root.forgetMusicaOpen();
                    root.rememberSpaceOpen();
                    Qt.quit();
                }

                function onCloseRequested() {
                    root.dismiss("space");
                }

                target: root.spaceNavigator
            }

        }

        // Top-center tab strip for the Super+T tabbable views.
        Row {
            id: centerTabs

            visible: root.view === "tmux" || root.view === "apps" || root.view === "shaders" || root.musicaShown || root.slackShown
            anchors.horizontalCenter: parent.horizontalCenter
            anchors.top: parent.top
            anchors.topMargin: 24
            spacing: 22
            z: 20

            Repeater {
                model: root.centers

                Item {
                    id: tabItem

                    required property string modelData
                    readonly property bool active: root.currentCenter() === modelData

                    width: tabLabel.implicitWidth + 8
                    height: tabLabel.implicitHeight + 8

                    Text {
                        id: tabLabel

                        anchors.horizontalCenter: parent.horizontalCenter
                        anchors.top: parent.top
                        text: tabItem.modelData.toUpperCase()
                        textFormat: Text.PlainText
                        color: tabItem.active ? "#ffffff" : "#666666"
                        font.family: "JetBrainsMono Nerd Font"
                        font.pixelSize: 11
                        font.weight: tabItem.active ? Font.Bold : Font.Normal
                        font.letterSpacing: 1.6
                    }

                    Rectangle {
                        visible: tabItem.active
                        anchors.horizontalCenter: parent.horizontalCenter
                        anchors.bottom: parent.bottom
                        width: tabLabel.implicitWidth
                        height: 2
                        color: "#ffffff"
                        opacity: 0.9
                    }

                    MouseArea {
                        anchors.fill: parent
                        cursorShape: Qt.PointingHandCursor
                        onClicked: root.selectCenter(tabItem.modelData)
                    }
                }
            }
        }

        TokenRadial {
            id: grokUsage
            visible: root.view === "tmux" && !root.musicaShown && !root.slackShown
            title: "GROK"
            entry: root.usageEntry("grok")
            link: "https://grok.com"
            anchors.left: parent.left
            anchors.top: parent.top
            anchors.margins: 24
        }

        TokenRadial {
            visible: root.view === "tmux" && !root.musicaShown && !root.slackShown
            title: "CLAUDE"
            closed: true
            entry: root.claudeWindow("session")
            centerMark: root.claudeWindow("session").mark || "5H"
            link: "https://claude.ai/settings/usage"
            outerTitle: "WEEK"
            outerEntry: root.claudeWindow("weekly")
            outerCenterMark: root.claudeWindow("weekly").mark || "WK"
            ringSize: 112
            anchors.left: parent.left
            anchors.top: grokUsage.bottom
            anchors.leftMargin: 24
            anchors.topMargin: 10
        }

        TokenRadial {
            id: codexUsage
            visible: root.view === "tmux" && !root.musicaShown && !root.slackShown
            title: "CODEX"
            closed: true
            entry: root.usageEntry("codex")
            link: "https://chatgpt.com/codex/settings/usage"
            anchors.right: parent.right
            anchors.top: parent.top
            anchors.margins: 24
        }

        TokenRadial {
            visible: root.view === "tmux" && !root.musicaShown && !root.slackShown
            title: "GEMINI"
            entry: root.agyWindow("session")
            centerMark: root.agyWindow("session").mark || "5H"
            link: "https://one.google.com/ai"
            outerTitle: "WEEK"
            outerEntry: root.agyWindow("weekly")
            outerCenterMark: root.agyWindow("weekly").mark || "WK"
            ringSize: 112
            anchors.right: parent.right
            anchors.top: codexUsage.bottom
            anchors.rightMargin: 24
            anchors.topMargin: 10
        }

        ClickUpMatters {
            id: clickUpMatters
            visible: root.view === "tmux" && !root.musicaShown && !root.slackShown
            desks: root.matterDesks
            refreshing: matterProc.running
            anchors.left: parent.left
            anchors.bottom: parent.bottom
            anchors.margins: 24
        }

        WorldClock {
            visible: root.view === "tmux" && !root.musicaShown && !root.slackShown && !(root.filterMode || root.createMode || root.renameMode || root.leaderMode || root.closingMode)
            accent: root.accent
            zones: [{
                "city": "New Delhi",
                "zone": "Asia/Kolkata"
            }, {
                "city": "Melbourne",
                "zone": "Australia/Melbourne"
            }, {
                "city": "New York",
                "zone": "America/New_York"
            }]
            anchors.left: parent.left
            anchors.bottom: clickUpMatters.top
            anchors.leftMargin: 24
            anchors.bottomMargin: 22
        }

        SystemVitals {
            id: systemVitals
            visible: root.view === "tmux" && !root.musicaShown && !root.slackShown
            accent: root.accent
            vitals: root.systemVitals
            refreshing: vitalsProc.running
            anchors.right: parent.right
            anchors.bottom: slackNotifications.top
            anchors.rightMargin: 24
            anchors.bottomMargin: 22
        }

        SlackNotifications {
            id: slackNotifications
            visible: root.view === "tmux" && !root.musicaShown && !root.slackShown
            desks: root.slackDesks
            refreshing: slackProc.running
            anchors.right: parent.right
            anchors.bottom: parent.bottom
            anchors.margins: 24
        }

        Row {
            visible: !root.radialHidden
            spacing: 5

            anchors {
                bottom: parent.bottom
                horizontalCenter: parent.horizontalCenter
                bottomMargin: 30
            }

            Repeater {
                model: root.navigableItems.length

                Item {
                    id: indicatorSlot

                    required property int index
                    readonly property bool selected: index === root.selectedGlobalIndex()
                    readonly property bool inCurrentRotation: Math.floor(index / root.maxVisible) === root.rotationIndex

                    width: segment.width
                    height: 7

                    Rectangle {
                        id: segment

                        width: indicatorSlot.selected ? 32 : (indicatorSlot.inCurrentRotation ? 12 : 8)
                        height: indicatorSlot.selected ? 5 : (indicatorSlot.inCurrentRotation ? 4 : 3)
                        radius: height / 2
                        anchors.verticalCenter: parent.verticalCenter
                        color: indicatorSlot.selected ? root.accent : (indicatorSlot.inCurrentRotation ? Qt.rgba(1, 1, 1, 0.48) : Qt.rgba(1, 1, 1, 0.18))

                        Behavior on width {
                            NumberAnimation {
                                duration: 160
                                easing.type: Easing.OutCubic
                            }

                        }

                        Behavior on height {
                            NumberAnimation {
                                duration: 160
                                easing.type: Easing.OutCubic
                            }

                        }

                        Behavior on color {
                            ColorAnimation {
                                duration: 160
                            }

                        }

                    }

                }

            }

        }

        // The session radial's ? modal: quiet and white, over the radial and
        // the corner panels.
        Rectangle {
            visible: root.view === "tmux" && !root.radialHidden && root.radialKeysShown
            anchors.centerIn: parent
            width: radialKeyColumn.implicitWidth + 48
            height: radialKeyColumn.implicitHeight + 36
            color: Qt.rgba(0, 0, 0, 0.82)
            border.color: Qt.rgba(1, 1, 1, 0.5)
            border.width: 1

            Column {
                id: radialKeyColumn

                anchors.centerIn: parent
                spacing: 5

                Repeater {
                    model: root.radialKeyLines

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

}
