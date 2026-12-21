(() => {
  "use strict";

  const SCROLL_PIXELS = 96;
  const BLACK_LAYER_ID = "tesseract-chromium-extension-black-layer";
  const BLACK_LAYER_Z_INDEX = "2147483646";
  const BLACK_LAYER_OPACITY = "0.18";
  const CHROME_PAGE_BLACK_LAYER_OPACITY = "1";
  const MODIFIER_KEYS = new Set(["Alt", "Control", "Meta"]);
  const TEXT_INPUT_ROLES = new Set([
    "combobox",
    "searchbox",
    "spinbutton",
    "textbox"
  ]);

  let lastPointerTarget = null;
  let selectedScrollTarget = null;
  let highlightElement = null;
  let blackLayerObserver = null;
  let blackLayerObserverRoot = null;
  let highlightTimer = 0;

  installBlackLayer();
  document.addEventListener(
    "pointermove",
    (event) => {
      lastPointerTarget = event.target;
    },
    { capture: true, passive: true }
  );

  document.addEventListener("keydown", handleKeydown, { capture: true });
  document.addEventListener("readystatechange", installBlackLayer);
  window.addEventListener("pageshow", installBlackLayer);

  function installBlackLayer() {
    const root = document.documentElement;
    if (!root) {
      return;
    }

    if (!shouldInstallBlackLayer()) {
      removeBlackLayer();
      return;
    }

    observeBlackLayer();

    applyBlackBackground(root);
    if (document.body) {
      applyBlackBackground(document.body);
    }

    let layer = document.getElementById(BLACK_LAYER_ID);
    if (!layer) {
      layer = document.createElement("div");
      layer.id = BLACK_LAYER_ID;
      layer.setAttribute("aria-hidden", "true");
      layer.dataset.tesseractChromiumExtension = "black-layer";
    }

    applyBlackLayerStyle(layer);

    if (layer.parentElement !== root) {
      root.append(layer);
    }
  }

  function applyBlackBackground(element) {
    element.style.setProperty("background-color", "#000000", "important");
  }

  function applyBlackLayerStyle(layer) {
    layer.style.setProperty("position", "fixed", "important");
    layer.style.setProperty("inset", "0", "important");
    layer.style.setProperty("width", "100vw", "important");
    layer.style.setProperty("height", "100vh", "important");
    layer.style.setProperty("pointer-events", "none", "important");
    layer.style.setProperty("background", "#000000", "important");
    layer.style.setProperty("opacity", getBlackLayerOpacity(), "important");
    layer.style.setProperty("mix-blend-mode", "multiply", "important");
    layer.style.setProperty("z-index", BLACK_LAYER_Z_INDEX, "important");
    layer.style.setProperty("display", "block", "important");
    layer.style.setProperty("contain", "strict", "important");
  }

  function shouldInstallBlackLayer() {
    return location.protocol === "chrome:";
  }

  function removeBlackLayer() {
    document.getElementById(BLACK_LAYER_ID)?.remove();

    if (blackLayerObserver) {
      blackLayerObserver.disconnect();
      blackLayerObserver = null;
      blackLayerObserverRoot = null;
    }
  }

  function getBlackLayerOpacity() {
    return isChromiumNewTabPage()
      ? CHROME_PAGE_BLACK_LAYER_OPACITY
      : BLACK_LAYER_OPACITY;
  }

  function isChromiumNewTabPage() {
    return location.protocol === "chrome:"
      && (location.hostname === "newtab" || location.hostname === "new-tab-page");
  }

  function observeBlackLayer() {
    const root = document.documentElement;
    if (!root || typeof MutationObserver !== "function") {
      return;
    }

    if (blackLayerObserver && blackLayerObserverRoot === root) {
      return;
    }

    if (blackLayerObserver) {
      blackLayerObserver.disconnect();
    }

    blackLayerObserver = new MutationObserver(() => installBlackLayer());
    blackLayerObserverRoot = root;
    blackLayerObserver.observe(root, {
      childList: true,
      subtree: false
    });
  }

  function handleKeydown(event) {
    const browserAction = getBrowserAction(event);
    if (browserAction) {
      if (browserAction.requiresTextSafety && shouldIgnoreEvent(event)) {
        return;
      }

      event.preventDefault();
      event.stopImmediatePropagation();
      sendBrowserAction(browserAction.action);
      return;
    }

    if (isCtrlITab(event)) {
      event.preventDefault();
      event.stopImmediatePropagation();
      focusNextTabbable();
      return;
    }

    if (isCtrlMEnter(event)) {
      event.preventDefault();
      event.stopImmediatePropagation();
      pressEnter(event);
      return;
    }

    const cycleDirection = getCycleDirection(event);
    if (cycleDirection !== 0) {
      if (shouldIgnoreEvent(event)) {
        return;
      }

      event.preventDefault();
      event.stopImmediatePropagation();
      selectScrollTarget(cycleDirection, event);
      return;
    }

    const direction = getScrollDirection(event);
    if (direction === 0 || shouldIgnoreEvent(event)) {
      return;
    }

    event.preventDefault();
    event.stopImmediatePropagation();

    const target = findScrollTarget(direction, [
      lastPointerTarget,
      event.target,
      document.activeElement
    ]);

    target.scrollBy({
      top: direction * SCROLL_PIXELS,
      left: 0,
      behavior: "auto"
    });
  }

  function getScrollDirection(event) {
    if (event.isComposing || MODIFIER_KEYS.has(event.key)) {
      return 0;
    }

    if (event.altKey || event.ctrlKey || event.metaKey) {
      return 0;
    }

    const key = event.key.toLowerCase();
    if (key === "j") {
      return 1;
    }
    if (key === "k") {
      return -1;
    }
    return 0;
  }

  function isCtrlITab(event) {
    if (event.isComposing || event.altKey || event.metaKey || event.shiftKey) {
      return false;
    }

    return event.ctrlKey && event.key.toLowerCase() === "i";
  }

  function isCtrlMEnter(event) {
    if (event.isComposing || event.altKey || event.metaKey || event.shiftKey) {
      return false;
    }

    return event.ctrlKey && event.key.toLowerCase() === "m";
  }

  function pressEnter(sourceEvent) {
    const target = getDeepActiveElement() || sourceEvent.target || document.body;
    const keydownAllowed = dispatchEnterKey(target, "keydown");
    dispatchEnterKey(target, "keypress");

    if (keydownAllowed) {
      runEnterDefault(target);
    }

    dispatchEnterKey(target, "keyup");
  }

  function dispatchEnterKey(target, type) {
    const event = new KeyboardEvent(type, {
      bubbles: true,
      cancelable: true,
      composed: true,
      key: "Enter",
      code: "Enter",
      keyCode: 13,
      which: 13
    });

    return target.dispatchEvent(event);
  }

  function runEnterDefault(target) {
    if (!(target instanceof Element)) {
      return;
    }

    const clickable = target.closest("button, input[type='button'], input[type='submit'], input[type='reset'], a[href], summary");
    if (clickable && isVisibleForFocus(clickable)) {
      clickable.click();
      return;
    }

    if (target instanceof HTMLTextAreaElement) {
      insertTextIntoControl(target, "\n");
      return;
    }

    if (target instanceof HTMLInputElement) {
      submitInputForm(target);
      return;
    }

    const editable = target.closest("[contenteditable]");
    if (editable && isEditableNode(editable)) {
      insertContentEditableBreak(editable);
    }
  }

  function insertTextIntoControl(control, text) {
    const start = control.selectionStart ?? control.value.length;
    const end = control.selectionEnd ?? control.value.length;
    control.setRangeText(text, start, end, "end");
    control.dispatchEvent(new InputEvent("input", {
      bubbles: true,
      composed: true,
      inputType: "insertLineBreak",
      data: text
    }));
  }

  function submitInputForm(input) {
    const form = input.form;
    if (!form) {
      return;
    }

    if (typeof form.requestSubmit === "function") {
      form.requestSubmit();
      return;
    }

    form.submit();
  }

  function insertContentEditableBreak(editable) {
    editable.focus();
    document.execCommand("insertLineBreak");
    editable.dispatchEvent(new InputEvent("input", {
      bubbles: true,
      composed: true,
      inputType: "insertLineBreak",
      data: "\n"
    }));
  }

  function getBrowserAction(event) {
    if (event.isComposing || event.metaKey || event.shiftKey || event.repeat) {
      return null;
    }

    const key = event.key.toLowerCase();

    if (!event.altKey || event.ctrlKey) {
      return null;
    }

    if (key === "h") {
      return { action: "previous-tab", requiresTextSafety: false };
    }

    if (key === "l") {
      return { action: "next-tab", requiresTextSafety: false };
    }

    if (key === "t") {
      return { action: "new-tab", requiresTextSafety: true };
    }

    if (key === "w") {
      return { action: "close-tab", requiresTextSafety: true };
    }

    return null;
  }

  function sendBrowserAction(action) {
    chrome.runtime.sendMessage({
      type: "tesseract-chromium-extension-command",
      action
    });
  }

  function getCycleDirection(event) {
    if (event.isComposing || event.metaKey) {
      return 0;
    }

    const key = event.key.toLowerCase();

    if (event.altKey && !event.ctrlKey && !event.shiftKey && key === "s") {
      return 1;
    }

    if (!event.ctrlKey || event.altKey || event.shiftKey) {
      return 0;
    }

    if (key === "n") {
      return 1;
    }
    if (key === "p") {
      return -1;
    }
    return 0;
  }

  function shouldIgnoreEvent(event) {
    const path = typeof event.composedPath === "function"
      ? event.composedPath()
      : [event.target];

    return path.some((node) => isEditableNode(node))
      || isEditableNode(document.activeElement);
  }

  function isEditableNode(node) {
    if (!(node instanceof Element)) {
      return false;
    }

    if (node.closest("input, textarea, select")) {
      return true;
    }

    if (node.isContentEditable) {
      return true;
    }

    const editable = node.closest("[contenteditable]");
    if (editable) {
      const value = editable.getAttribute("contenteditable");
      return value === "" || value === null || value.toLowerCase() !== "false";
    }

    const roleNode = node.closest("[role]");
    const role = roleNode ? roleNode.getAttribute("role") : null;
    return role ? TEXT_INPUT_ROLES.has(role.toLowerCase()) : false;
  }

  function focusNextTabbable() {
    const candidates = getTabbableCandidates();
    if (candidates.length === 0) {
      return;
    }

    const activeElement = getDeepActiveElement();
    const activeIndex = candidates.indexOf(activeElement);
    const nextIndex = activeIndex === -1
      ? 0
      : wrapIndex(activeIndex + 1, candidates.length);

    candidates[nextIndex].focus({ preventScroll: false });
  }

  function getTabbableCandidates() {
    return collectFocusableElements(document)
      .filter((element) => isTabbableElement(element))
      .sort(compareTabOrder);
  }

  function collectFocusableElements(root) {
    const candidates = [];
    if (!root || typeof root.querySelectorAll !== "function") {
      return candidates;
    }

    for (const element of root.querySelectorAll("*")) {
      candidates.push(element);
      if (element.shadowRoot) {
        candidates.push(...collectFocusableElements(element.shadowRoot));
      }
    }

    return candidates;
  }

  function isTabbableElement(element) {
    if (!(element instanceof HTMLElement) && !(element instanceof SVGElement)) {
      return false;
    }

    if (!isFocusableElement(element)) {
      return false;
    }

    const tabIndex = getElementTabIndex(element);
    return tabIndex >= 0 && isVisibleForFocus(element);
  }

  function isFocusableElement(element) {
    if (element.matches("input, select, textarea, button")) {
      return !element.disabled && element.type !== "hidden";
    }

    if (element.matches("a[href], area[href], iframe, object, embed, summary")) {
      return true;
    }

    if (element.isContentEditable) {
      return true;
    }

    return element.hasAttribute("tabindex");
  }

  function getElementTabIndex(element) {
    const value = element.getAttribute("tabindex");
    if (value === null) {
      return 0;
    }

    const parsed = Number.parseInt(value, 10);
    return Number.isNaN(parsed) ? 0 : parsed;
  }

  function isVisibleForFocus(element) {
    if (element.closest("[hidden], [inert]")) {
      return false;
    }

    const style = getComputedStyle(element);
    if (style.visibility === "hidden" || style.display === "none") {
      return false;
    }

    if (element.getClientRects().length === 0) {
      return false;
    }

    return true;
  }

  function compareTabOrder(left, right) {
    const leftTabIndex = getElementTabIndex(left);
    const rightTabIndex = getElementTabIndex(right);

    if (leftTabIndex > 0 || rightTabIndex > 0) {
      if (leftTabIndex === 0) {
        return 1;
      }
      if (rightTabIndex === 0) {
        return -1;
      }
      if (leftTabIndex !== rightTabIndex) {
        return leftTabIndex - rightTabIndex;
      }
    }

    return 0;
  }

  function getDeepActiveElement() {
    let activeElement = document.activeElement;
    while (activeElement && activeElement.shadowRoot?.activeElement) {
      activeElement = activeElement.shadowRoot.activeElement;
    }
    return activeElement;
  }

  function findScrollTarget(direction, candidates) {
    if (isSelectedTargetUsable()) {
      return selectedScrollTarget;
    }

    for (const candidate of candidates) {
      const scrollable = findScrollableAncestor(candidate, direction);
      if (scrollable) {
        return scrollable;
      }
    }

    const scrollableDescendant = findScrollableDescendant(direction);
    if (scrollableDescendant) {
      return scrollableDescendant;
    }

    return getRootScroller();
  }

  function selectScrollTarget(step, event) {
    const candidates = getScrollableCandidates();
    if (candidates.length === 0) {
      selectedScrollTarget = null;
      return;
    }

    let currentIndex = candidates.indexOf(selectedScrollTarget);
    if (currentIndex === -1) {
      const currentTarget = findScrollTargetFromEvent(event);
      currentIndex = candidates.indexOf(currentTarget);
    }

    const nextIndex = currentIndex === -1
      ? (step > 0 ? 0 : candidates.length - 1)
      : wrapIndex(currentIndex + step, candidates.length);

    selectedScrollTarget = candidates[nextIndex];
    showSelectedTarget(selectedScrollTarget);
  }

  function findScrollTargetFromEvent(event) {
    for (const candidate of [lastPointerTarget, event.target, document.activeElement]) {
      const scrollable = findScrollableAncestor(candidate, 1)
        || findScrollableAncestor(candidate, -1);
      if (scrollable) {
        return scrollable;
      }
    }

    return isScrollableElement(getRootScroller()) ? getRootScroller() : null;
  }

  function wrapIndex(index, length) {
    return ((index % length) + length) % length;
  }

  function isSelectedTargetUsable() {
    if (!selectedScrollTarget || !selectedScrollTarget.isConnected) {
      selectedScrollTarget = null;
      return false;
    }

    if (!isScrollableElement(selectedScrollTarget)) {
      selectedScrollTarget = null;
      return false;
    }

    return true;
  }

  function findScrollableAncestor(node, direction) {
    let current = asElement(node);

    while (current && current !== document.documentElement) {
      if (canScrollElement(current, direction)) {
        return current;
      }
      current = getParentElement(current);
    }

    return canScrollElement(getRootScroller(), direction) ? getRootScroller() : null;
  }

  function asElement(node) {
    if (node instanceof Element) {
      return node;
    }
    return node && node.parentElement ? node.parentElement : null;
  }

  function getParentElement(element) {
    if (element.parentElement) {
      return element.parentElement;
    }

    const root = typeof element.getRootNode === "function"
      ? element.getRootNode()
      : null;

    return root && root.host instanceof Element ? root.host : null;
  }

  function canScrollElement(element, direction) {
    if (!isScrollableElement(element)) {
      return false;
    }

    if (direction > 0) {
      return element.scrollTop + element.clientHeight < element.scrollHeight - 1;
    }

    return element.scrollTop > 1;
  }

  function isScrollableElement(element) {
    if (!element || typeof element.scrollBy !== "function") {
      return false;
    }

    if (element !== getRootScroller()) {
      const style = getComputedStyle(element);
      const overflow = `${style.overflowY} ${style.overflow}`;
      if (!/(auto|scroll|overlay)/.test(overflow)) {
        return false;
      }
    }

    if (element.scrollHeight <= element.clientHeight + 1) {
      return false;
    }

    return true;
  }

  function findScrollableDescendant(direction) {
    const candidates = getScrollableCandidates()
      .filter((element) => canScrollElement(element, direction))
      .sort((left, right) => getVisibleArea(right) - getVisibleArea(left));

    return candidates[0] || null;
  }

  function getScrollableCandidates() {
    const candidates = [];
    const seen = new Set();
    const rootScroller = getRootScroller();

    if (isVisible(rootScroller) && isScrollableElement(rootScroller)) {
      candidates.push(rootScroller);
      seen.add(rootScroller);
    }

    collectScrollableDescendants(document, candidates, seen);
    candidates.sort(compareScrollablePosition);

    return candidates;
  }

  function collectScrollableDescendants(root, candidates, seen) {
    if (!root || typeof root.querySelectorAll !== "function") {
      return;
    }

    for (const element of root.querySelectorAll("*")) {
      if (!seen.has(element) && isVisible(element) && isScrollableElement(element)) {
        candidates.push(element);
        seen.add(element);
      }

      if (element.shadowRoot) {
        collectScrollableDescendants(element.shadowRoot, candidates, seen);
      }
    }
  }

  function compareScrollablePosition(left, right) {
    const leftRect = left === getRootScroller()
      ? { top: 0, left: 0 }
      : left.getBoundingClientRect();
    const rightRect = right === getRootScroller()
      ? { top: 0, left: 0 }
      : right.getBoundingClientRect();
    const topDelta = leftRect.top - rightRect.top;
    if (Math.abs(topDelta) > 2) {
      return topDelta;
    }

    const leftDelta = leftRect.left - rightRect.left;
    if (Math.abs(leftDelta) > 2) {
      return leftDelta;
    }

    return 0;
  }

  function isVisible(element) {
    if (element === getRootScroller()) {
      return true;
    }

    return getVisibleArea(element) > 0;
  }

  function getVisibleArea(element) {
    const rect = element.getBoundingClientRect();
    const visibleWidth = Math.max(
      0,
      Math.min(rect.right, window.innerWidth) - Math.max(rect.left, 0)
    );
    const visibleHeight = Math.max(
      0,
      Math.min(rect.bottom, window.innerHeight) - Math.max(rect.top, 0)
    );

    return visibleWidth * visibleHeight;
  }

  function showSelectedTarget(element) {
    if (!highlightElement) {
      highlightElement = document.createElement("div");
      highlightElement.setAttribute("aria-hidden", "true");
      highlightElement.style.cssText = [
        "position:fixed",
        "pointer-events:none",
        "z-index:2147483647",
        "border:2px solid #0ea5e9",
        "box-sizing:border-box",
        "border-radius:4px",
        "background:transparent"
      ].join(";");
      document.documentElement.append(highlightElement);
    }

    const rect = element === getRootScroller()
      ? {
          top: 0,
          left: 0,
          right: window.innerWidth,
          bottom: window.innerHeight
        }
      : element.getBoundingClientRect();

    const top = Math.max(0, rect.top);
    const left = Math.max(0, rect.left);
    const right = Math.min(window.innerWidth, rect.right);
    const bottom = Math.min(window.innerHeight, rect.bottom);

    highlightElement.style.top = `${top}px`;
    highlightElement.style.left = `${left}px`;
    highlightElement.style.width = `${Math.max(0, right - left)}px`;
    highlightElement.style.height = `${Math.max(0, bottom - top)}px`;
    highlightElement.style.display = "block";

    window.clearTimeout(highlightTimer);
    highlightTimer = window.setTimeout(() => {
      if (highlightElement) {
        highlightElement.style.display = "none";
      }
    }, 900);
  }

  function getRootScroller() {
    return document.scrollingElement || document.documentElement;
  }
})();
