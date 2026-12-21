import assert from "node:assert/strict";
import { createServer } from "node:http";
import { mkdtemp, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { spawn, spawnSync } from "node:child_process";
import { once } from "node:events";
import { dirname } from "node:path";
import { fileURLToPath } from "node:url";

const root = resolve(dirname(fileURLToPath(import.meta.url)), "..");
const extensionRoots = [root, join(root, "theme")];
const extensionArg = extensionRoots.join(",");
const chromium = findChromium();
const profileDir = await mkdtemp(join(tmpdir(), "tesseract-chromium-extension-"));
let page;
await writeFile(join(profileDir, "Local State"), JSON.stringify({
  browser: {
    enabled_labs_experiments: ["extensions-on-chrome-urls"]
  }
}));
const server = createServer((req, res) => {
  res.writeHead(200, { "content-type": "text/html; charset=utf-8" });
  res.end(`<!doctype html>
    <html>
      <head><meta charset="utf-8"><title>tesseract-chromium-extension Test</title></head>
      <body style="margin:0;height:5000px;padding-top:600px">
        <input id="field" style="position:fixed;top:8px;left:8px" value="typing stays normal">
      </body>
    </html>`);
});

await new Promise((resolveServer) => server.listen(0, "127.0.0.1", resolveServer));
const { port: pagePort } = server.address();

const chrome = spawn(chromium, [
  "--headless=new",
  "--no-sandbox",
  "--disable-gpu",
  "--window-size=500,300",
  `--user-data-dir=${profileDir}`,
  `--disable-extensions-except=${extensionArg}`,
  `--load-extension=${extensionArg}`,
  "--remote-debugging-port=0",
  "about:blank"
], { stdio: ["ignore", "ignore", "pipe"] });

let stderr = "";
chrome.stderr.on("data", (chunk) => {
  stderr += chunk.toString();
});

try {
  const browserWsUrl = await waitForWsUrl(() => stderr);
  const debugPort = new URL(browserWsUrl).port;
  page = await connectCdp(await waitForAnyPageWsUrl(debugPort));

  await page.send("Runtime.enable");
  await page.send("Page.enable");
  await page.send("Emulation.setDeviceMetricsOverride", {
    width: 500,
    height: 300,
    deviceScaleFactor: 1,
    mobile: false
  });

  await verifyWebPageHasNoBlackLayer(page);
  await verifyNewTabBlackLayer(page);
  await verifyNormalPage(page);
  await verifyCtrlITab(page);
  await verifyCtrlMEnter(page);
  await verifyScrollableRegionCycling(page);
  await verifySettingsPage(page);
  await verifyDownloadsPage(page);
  await verifyTabActionsIgnoreInputs(page, debugPort);
  await verifyAltTabNavigation(page, debugPort);
  await verifyOpenAndCloseTab(page, debugPort);

  console.log("Runtime extension checks passed.");
} finally {
  page?.close();
  server.close();
  if (chrome.exitCode === null && chrome.signalCode === null) {
    chrome.kill("SIGTERM");
  }
  await Promise.race([once(chrome, "exit"), sleep(3000)]).catch(() => {});
  if (chrome.exitCode === null && chrome.signalCode === null) {
    chrome.kill("SIGKILL");
    await Promise.race([once(chrome, "exit"), sleep(3000)]).catch(() => {});
  }
  await rm(profileDir, {
    recursive: true,
    force: true,
    maxRetries: 10,
    retryDelay: 250
  });
}

async function verifyWebPageHasNoBlackLayer(page) {
  await page.send("Page.navigate", { url: `http://127.0.0.1:${pagePort}/?no-black-layer` });
  await waitForReady(page);

  const state = await blackLayerState(page);
  assert.equal(state.exists, false);

  const backgroundState = JSON.parse(await evalString(page, `JSON.stringify({
    htmlBackgroundStyle: document.documentElement.style.getPropertyValue("background-color"),
    bodyBackgroundStyle: document.body.style.getPropertyValue("background-color")
  })`));
  assert.equal(backgroundState.htmlBackgroundStyle, "");
  assert.equal(backgroundState.bodyBackgroundStyle, "");
}

async function verifyNewTabBlackLayer(page) {
  await page.send("Page.navigate", { url: "chrome://newtab/" });
  await waitForReady(page);
  await waitForBlackLayer(page);

  const state = await blackLayerState(page);
  assert.equal(state.exists, true);
  assert.equal(state.backgroundColor, "rgb(0, 0, 0)");
  assert.equal(state.opacity, "1");
  assert.equal(state.htmlBackgroundColor, "rgb(0, 0, 0)");

  await page.send("Runtime.evaluate", {
    expression: `document
      .getElementById("tesseract-chromium-extension-black-layer")
      ?.remove()`
  });
  await waitForBlackLayer(page);

  assert.equal((await blackLayerState(page)).exists, true);
}

async function verifyNormalPage(page) {
  await page.send("Page.navigate", { url: `http://127.0.0.1:${pagePort}/` });
  await waitForReady(page);

  const before = await evalNumber(page, "window.scrollY");
  await key(page, "j");
  await sleep(150);
  const afterJ = await evalNumber(page, "window.scrollY");
  await key(page, "k");
  await sleep(150);
  const afterK = await evalNumber(page, "window.scrollY");

  assert.ok(afterJ > before, `j should scroll down: ${before} -> ${afterJ}`);
  assert.ok(afterK < afterJ, `k should scroll up: ${afterJ} -> ${afterK}`);

  await page.send("Runtime.evaluate", {
    expression: `(() => {
      window.scrollTo(0, 300);
      const field = document.querySelector("#field");
      field.focus({ preventScroll: true });
      field.setSelectionRange(field.value.length, field.value.length);
    })()`
  });
  await sleep(100);
  const inputScrollBefore = await evalNumber(page, "window.scrollY");
  await key(page, "j");
  await sleep(150);
  const inputScrollAfter = await evalNumber(page, "window.scrollY");
  const inputValue = await evalString(page, "document.querySelector('#field').value");

  assert.equal(inputValue, "typing stays normalj");
  assert.equal(inputScrollAfter, inputScrollBefore);
}

async function verifyScrollableRegionCycling(page) {
  await page.send("Runtime.evaluate", {
    expression: `(() => {
      window.scrollTo(0, 0);
      document.body.innerHTML = "";
      document.body.style.cssText = "margin:0;height:300px;overflow:hidden";

      for (const id of ["left-pane", "right-pane"]) {
        const pane = document.createElement("div");
        pane.id = id;
        pane.style.cssText = [
          "position:fixed",
          id === "left-pane" ? "left:0" : "left:250px",
          "top:0",
          "width:240px",
          "height:220px",
          "overflow:auto"
        ].join(";");

        const filler = document.createElement("div");
        filler.style.height = "1200px";
        pane.append(filler);
        document.body.append(pane);
      }
    })()`
  });

  await key(page, "s", { altKey: true });
  await sleep(150);
  await key(page, "j");
  await sleep(150);
  assert.equal(await paneScrollTop(page, "left-pane"), 96);
  assert.equal(await paneScrollTop(page, "right-pane"), 0);

  await key(page, "s", { altKey: true });
  await sleep(150);
  await key(page, "j");
  await sleep(150);
  assert.equal(await paneScrollTop(page, "left-pane"), 96);
  assert.equal(await paneScrollTop(page, "right-pane"), 96);

  await key(page, "p", { ctrlKey: true });
  await sleep(150);
  await key(page, "k");
  await sleep(150);
  assert.equal(await paneScrollTop(page, "left-pane"), 0);
  assert.equal(await paneScrollTop(page, "right-pane"), 96);
}

async function verifyCtrlITab(page) {
  await page.send("Runtime.evaluate", {
    expression: `(() => {
      document.body.innerHTML = "";
      document.body.style.cssText = "margin:0;height:300px";

      const first = document.createElement("input");
      first.id = "first";
      first.value = "first";

      const second = document.createElement("button");
      second.id = "second";
      second.textContent = "Second";

      const third = document.createElement("input");
      third.id = "third";
      third.value = "third";

      document.body.append(first, second, third);
      first.focus();
    })()`
  });

  await key(page, "i", { ctrlKey: true });
  await sleep(150);
  assert.equal(await evalString(page, "document.activeElement.id"), "second");
  assert.equal(await evalString(page, "document.querySelector('#first').value"), "first");

  await key(page, "i", { ctrlKey: true });
  await sleep(150);
  assert.equal(await evalString(page, "document.activeElement.id"), "third");
}

async function verifyCtrlMEnter(page) {
  await page.send("Runtime.evaluate", {
    expression: `(() => {
      document.body.innerHTML = "";
      document.body.style.cssText = "margin:0;height:300px";

      window.enterKeydowns = 0;
      window.buttonClicks = 0;

      const button = document.createElement("button");
      button.id = "enter-button";
      button.textContent = "Enter";
      button.addEventListener("keydown", (event) => {
        if (event.key === "Enter") {
          window.enterKeydowns += 1;
        }
      });
      button.addEventListener("click", () => {
        window.buttonClicks += 1;
      });

      const textarea = document.createElement("textarea");
      textarea.id = "enter-textarea";
      textarea.value = "topbottom";

      document.body.append(button, textarea);
      button.focus();
    })()`
  });

  await key(page, "m", { ctrlKey: true });
  await sleep(150);
  assert.equal(await evalNumber(page, "window.enterKeydowns"), 1);
  assert.equal(await evalNumber(page, "window.buttonClicks"), 1);

  await page.send("Runtime.evaluate", {
    expression: `(() => {
      const textarea = document.querySelector("#enter-textarea");
      textarea.focus();
      textarea.setSelectionRange(3, 3);
    })()`
  });

  await key(page, "m", { ctrlKey: true });
  await sleep(150);
  assert.equal(await evalString(page, "document.querySelector('#enter-textarea').value"), "top\nbottom");
}

async function verifyOpenAndCloseTab(page, debugPort) {
  const url = `http://127.0.0.1:${pagePort}/?tab-actions`;
  await page.send("Page.navigate", { url });
  await waitForReady(page);

  const beforePlainN = await pageTargets(debugPort);
  await key(page, "n");
  await sleep(300);
  assert.equal(
    (await pageTargets(debugPort)).length,
    beforePlainN.length,
    "n should not open a new tab"
  );

  const beforeAltNewTab = await pageTargets(debugPort);
  await key(page, "t", { altKey: true });
  await waitForPageTargetCount(debugPort, beforeAltNewTab.length + 1);
  const afterAltNewTab = await pageTargets(debugPort);
  const beforeAltIds = new Set(beforeAltNewTab.map((target) => target.id));
  const altNewTarget = afterAltNewTab.find((target) => !beforeAltIds.has(target.id));
  assert.ok(altNewTarget?.webSocketDebuggerUrl, "Alt+t should open a new tab");
  const altNewPage = await connectCdp(altNewTarget.webSocketDebuggerUrl);
  try {
    await altNewPage.send("Runtime.enable");
    await altNewPage.send("Page.enable");
    await altNewPage.send("Page.navigate", {
      url: `http://127.0.0.1:${pagePort}/?alt-close-tab`
    });
    await waitForReady(altNewPage);
    await altNewPage.send("Page.bringToFront");
    await sleep(300);
    await keyDown(altNewPage, "w", { altKey: true });
    await waitForPageTargetCount(debugPort, beforeAltNewTab.length);
  } finally {
    altNewPage.close();
  }

  const beforePlainW = await pageTargets(debugPort);
  await keyDown(page, "w");
  await sleep(300);
  assert.equal(
    (await pageTargets(debugPort)).length,
    beforePlainW.length,
    "w should not close the current tab"
  );
}

async function verifyTabActionsIgnoreInputs(page, debugPort) {
  const url = `http://127.0.0.1:${pagePort}/?input-guard`;
  await page.send("Page.navigate", { url });
  await waitForReady(page);
  await page.send("Runtime.evaluate", {
    expression: `(() => {
      document.body.innerHTML = '<input id="field" value="">';
      document.querySelector("#field").focus();
    })()`
  });

  const beforeTargets = await pageTargets(debugPort);
  await key(page, "n");
  await sleep(300);
  assert.equal((await pageTargets(debugPort)).length, beforeTargets.length);
  assert.equal(await evalString(page, "document.querySelector('#field').value"), "n");

  await key(page, "w");
  await sleep(300);
  assert.equal((await pageTargets(debugPort)).length, beforeTargets.length);
  assert.equal(await evalString(page, "document.querySelector('#field').value"), "nw");
}

async function verifyAltTabNavigation(page, debugPort) {
  const firstUrl = `http://127.0.0.1:${pagePort}/?alt-tabs-one`;
  await page.send("Page.navigate", { url: firstUrl });
  await waitForReady(page);

  const beforeTargets = await pageTargets(debugPort);
  await key(page, "t", { altKey: true });
  await waitForPageTargetCount(debugPort, beforeTargets.length + 1);

  const afterTargets = await pageTargets(debugPort);
  const beforeIds = new Set(beforeTargets.map((target) => target.id));
  const secondTarget = afterTargets.find((target) => !beforeIds.has(target.id));
  assert.ok(secondTarget?.webSocketDebuggerUrl, "Alt+t should open a second tab for Alt+h/l checks");

  const secondPage = await connectCdp(secondTarget.webSocketDebuggerUrl);
  try {
    await secondPage.send("Runtime.enable");
    await secondPage.send("Page.enable");
    await secondPage.send("Page.navigate", {
      url: `http://127.0.0.1:${pagePort}/?alt-tabs-two`
    });
    await waitForReady(secondPage);
    await waitForVisibilityState(secondPage, "visible");

    await key(secondPage, "h", { altKey: true });
    await waitForVisibilityState(page, "visible");
    await waitForVisibilityState(secondPage, "hidden");

    await key(page, "l", { altKey: true });
    await waitForVisibilityState(secondPage, "visible");
    await waitForVisibilityState(page, "hidden");
  } finally {
    secondPage.close();
    await closeTarget(debugPort, secondTarget.id);
    await waitForPageTargetCount(debugPort, beforeTargets.length);
  }

  await waitForVisibilityState(page, "visible");
}

async function paneScrollTop(page, id) {
  return evalNumber(page, `document.querySelector("#${id}")?.scrollTop ?? -1`);
}

async function verifySettingsPage(page) {
  await page.send("Page.navigate", { url: "chrome://settings/content" });
  await sleep(2500);

  const before = await settingsScrollState(page);
  await key(page, "j");
  await sleep(300);
  const afterJ = await settingsScrollState(page);
  await key(page, "k");
  await sleep(300);
  const afterK = await settingsScrollState(page);

  assert.equal(before.href, "chrome://settings/content");
  assert.ok(before.scrollHeight > before.clientHeight);
  assert.ok(afterJ.scrollTop > before.scrollTop, "j should scroll Chromium settings down");
  assert.ok(afterK.scrollTop < afterJ.scrollTop, "k should scroll Chromium settings up");
}

async function verifyDownloadsPage(page) {
  await page.send("Page.navigate", { url: "chrome://downloads/" });
  await sleep(1500);

  await page.send("Runtime.evaluate", {
    expression: `(() => {
      const probe = document.createElement("div");
      probe.id = "tesseract-chromium-extension-downloads-probe";
      probe.style.cssText = [
        "position:fixed",
        "inset:0",
        "overflow:auto",
        "background:white",
        "z-index:2147483647"
      ].join(";");
      const filler = document.createElement("div");
      filler.style.height = "2000px";
      probe.append(filler);
      document.body.append(probe);
    })()`
  });

  const before = await downloadsProbeScrollTop(page);
  await key(page, "j");
  await sleep(300);
  const afterJ = await downloadsProbeScrollTop(page);
  await key(page, "k");
  await sleep(300);
  const afterK = await downloadsProbeScrollTop(page);

  assert.ok(afterJ > before, "j should scroll chrome://downloads down");
  assert.ok(afterK < afterJ, "k should scroll chrome://downloads up");
}

async function settingsScrollState(page) {
  const value = await evalString(page, `(() => {
    const container = document
      .querySelector("settings-ui")
      ?.shadowRoot
      ?.querySelector("#container");
    return JSON.stringify({
      href: location.href,
      scrollTop: container?.scrollTop ?? -1,
      scrollHeight: container?.scrollHeight ?? -1,
      clientHeight: container?.clientHeight ?? -1
    });
  })()`);
  return JSON.parse(value);
}

async function downloadsProbeScrollTop(page) {
  return evalNumber(page, "document.querySelector('#tesseract-chromium-extension-downloads-probe')?.scrollTop ?? -1");
}

async function waitForBlackLayer(page) {
  const started = Date.now();
  while (Date.now() - started < 5000) {
    if ((await blackLayerState(page)).exists) {
      return;
    }
    await sleep(100);
  }
  throw new Error("Timed out waiting for the tesseract black layer.");
}

async function blackLayerState(page) {
  const value = await evalString(page, `(() => {
    const layer = document.getElementById("tesseract-chromium-extension-black-layer");
    if (!layer) {
      return JSON.stringify({ exists: false });
    }

    const style = getComputedStyle(layer);
    return JSON.stringify({
      exists: true,
      parentTagName: layer.parentElement?.tagName ?? "",
      position: style.position,
      pointerEvents: style.pointerEvents,
      backgroundColor: style.backgroundColor,
      opacity: style.opacity,
      mixBlendMode: style.mixBlendMode,
      zIndex: style.zIndex,
      htmlBackgroundColor: getComputedStyle(document.documentElement).backgroundColor,
      bodyBackgroundColor: getComputedStyle(document.body).backgroundColor
    });
  })()`);
  return JSON.parse(value);
}

function findChromium() {
  if (process.env.CHROMIUM_BIN) {
    return process.env.CHROMIUM_BIN;
  }

  for (const candidate of [
    "/usr/lib/chromium/chromium",
    "/opt/google/chrome/chrome"
  ]) {
    const result = spawnSync("test", ["-x", candidate]);
    if (result.status === 0) {
      return candidate;
    }
  }

  for (const candidate of [
    "chromium",
    "chromium-browser",
    "google-chrome",
    "google-chrome-stable"
  ]) {
    const result = spawnSync("bash", ["-lc", `command -v ${candidate}`], {
      encoding: "utf8"
    });
    if (result.status === 0 && result.stdout.trim()) {
      return result.stdout.trim();
    }
  }

  throw new Error("Could not find a Chromium-compatible browser.");
}

async function waitForWsUrl(readStderr) {
  const started = Date.now();
  while (Date.now() - started < 10000) {
    const match = readStderr().match(/DevTools listening on (ws:\/\/[^\s]+)/);
    if (match) {
      return match[1];
    }
    await sleep(100);
  }
  throw new Error(`Timed out waiting for Chromium DevTools URL.\n${readStderr()}`);
}

async function waitForAnyPageWsUrl(debugPort) {
  const started = Date.now();
  while (Date.now() - started < 10000) {
    const response = await fetch(`http://127.0.0.1:${debugPort}/json/list`).catch(() => null);
    if (response?.ok) {
      const targets = await response.json();
      const page = targets.find((target) => target.type === "page");
      if (page?.webSocketDebuggerUrl) {
        return page.webSocketDebuggerUrl;
      }
    }
    await sleep(100);
  }
  throw new Error("Timed out waiting for a page target.");
}

async function pageTargets(debugPort) {
  const response = await fetch(`http://127.0.0.1:${debugPort}/json/list`);
  const targets = await response.json();
  return targets.filter((target) => target.type === "page");
}

async function waitForPageTargetCount(debugPort, count) {
  const started = Date.now();
  while (Date.now() - started < 10000) {
    const targets = await pageTargets(debugPort);
    if (targets.length === count) {
      return;
    }
    await sleep(100);
  }
  throw new Error(`Timed out waiting for ${count} page targets.`);
}

async function closeTarget(debugPort, targetId) {
  await fetch(`http://127.0.0.1:${debugPort}/json/close/${targetId}`).catch(() => {});
}

async function connectCdp(url) {
  const socket = new WebSocket(url);
  await new Promise((resolveOpen, rejectOpen) => {
    socket.addEventListener("open", resolveOpen, { once: true });
    socket.addEventListener("error", rejectOpen, { once: true });
  });

  let id = 0;
  const pending = new Map();
  socket.addEventListener("message", (event) => {
    const message = JSON.parse(event.data);
    if (message.id && pending.has(message.id)) {
      const { resolveMessage, rejectMessage } = pending.get(message.id);
      pending.delete(message.id);
      if (message.error) {
        rejectMessage(new Error(JSON.stringify(message.error)));
      } else {
        resolveMessage(message.result);
      }
    }
  });

  return {
    send(method, params = {}) {
      const callId = ++id;
      socket.send(JSON.stringify({ id: callId, method, params }));
      return new Promise((resolveMessage, rejectMessage) => {
        pending.set(callId, { resolveMessage, rejectMessage });
      });
    },
    close() {
      socket.close();
    }
  };
}

async function waitForReady(page) {
  const started = Date.now();
  while (Date.now() - started < 10000) {
    const ready = await evalString(page, "document.readyState");
    if (ready === "interactive" || ready === "complete") {
      return;
    }
    await sleep(100);
  }
  throw new Error("Timed out waiting for document readiness.");
}

async function waitForVisibilityState(page, state) {
  const started = Date.now();
  while (Date.now() - started < 10000) {
    if (await evalString(page, "document.visibilityState") === state) {
      return;
    }
    await sleep(100);
  }
  throw new Error(`Timed out waiting for document.visibilityState to be ${state}.`);
}

async function key(page, keyText, options = {}) {
  await keyDown(page, keyText, options);
  await keyUp(page, keyText, options);
}

async function keyDown(page, keyText, options = {}) {
  const eventBase = keyEventBase(keyText, options);

  await page.send("Input.dispatchKeyEvent", {
    type: "keyDown",
    ...eventBase,
    text: keyText,
    unmodifiedText: keyText
  });
}

async function keyUp(page, keyText, options = {}) {
  await page.send("Input.dispatchKeyEvent", {
    type: "keyUp",
    ...keyEventBase(keyText, options)
  });
}

function keyEventBase(keyText, options = {}) {
  const code = keyText === "j" ? "KeyJ" : "KeyK";
  const keyCode = keyText.toUpperCase().charCodeAt(0);
  const modifiers = (options.altKey ? 1 : 0) | (options.ctrlKey ? 2 : 0);
  return {
    key: keyText,
    code: keyText.length === 1 ? `Key${keyText.toUpperCase()}` : code,
    windowsVirtualKeyCode: keyCode,
    nativeVirtualKeyCode: keyCode,
    modifiers,
    altKey: Boolean(options.altKey),
    ctrlKey: Boolean(options.ctrlKey)
  };
}

async function evalNumber(page, expression) {
  return Number(await evalValue(page, expression));
}

async function evalString(page, expression) {
  return String(await evalValue(page, expression));
}

async function evalValue(page, expression) {
  const result = await page.send("Runtime.evaluate", {
    expression,
    returnByValue: true
  });
  if (result.exceptionDetails) {
    throw new Error(`Runtime evaluation failed: ${result.exceptionDetails.text}`);
  }
  return result.result.value;
}

function sleep(ms) {
  return new Promise((resolveSleep) => setTimeout(resolveSleep, ms));
}
