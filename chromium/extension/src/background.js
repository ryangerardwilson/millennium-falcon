const MESSAGE_TYPE = "tesseract-chromium-extension-command";

chrome.runtime.onMessage.addListener((message, sender, sendResponse) => {
  if (!message || message.type !== MESSAGE_TYPE) {
    return false;
  }

  handleAction(message.action, sender)
    .then(() => sendResponse({ ok: true }))
    .catch((error) => sendResponse({
      ok: false,
      error: error instanceof Error ? error.message : String(error)
    }));

  return true;
});

chrome.commands.onCommand.addListener((command) => {
  handleAction(command).catch(() => {});
});

async function handleAction(action, sender = {}) {
  if (action === "new-tab") {
    await openNewTab(sender.tab);
    return;
  }

  if (action === "close-tab") {
    await closeTab(sender.tab);
    return;
  }

  if (action === "previous-tab") {
    await activateSiblingTab(-1, sender.tab);
    return;
  }

  if (action === "next-tab") {
    await activateSiblingTab(1, sender.tab);
  }
}

async function openNewTab(tab) {
  if (tab && typeof tab.windowId === "number" && typeof tab.index === "number") {
    await chrome.tabs.create({
      active: true,
      index: tab.index + 1,
      windowId: tab.windowId
    });
    return;
  }

  await chrome.tabs.create({ active: true });
}

async function closeTab(tab) {
  const target = tab || await getActiveTab();
  if (target?.id) {
    await chrome.tabs.remove(target.id);
  }
}

async function activateSiblingTab(step, tab) {
  const activeTab = tab || await getActiveTab();
  if (!activeTab || typeof activeTab.windowId !== "number") {
    return;
  }

  const tabs = await chrome.tabs.query({ windowId: activeTab.windowId });
  const orderedTabs = tabs.sort((left, right) => left.index - right.index);
  const activeIndex = orderedTabs.findIndex((candidate) => candidate.id === activeTab.id);
  if (activeIndex === -1 || orderedTabs.length === 0) {
    return;
  }

  const nextIndex = wrapIndex(activeIndex + step, orderedTabs.length);
  const nextTab = orderedTabs[nextIndex];
  if (nextTab?.id) {
    await chrome.tabs.update(nextTab.id, { active: true });
  }
}

async function getActiveTab() {
  const [activeTab] = await chrome.tabs.query({
    active: true,
    currentWindow: true
  });
  return activeTab;
}

function wrapIndex(index, length) {
  return ((index % length) + length) % length;
}
