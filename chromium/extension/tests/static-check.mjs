import assert from "node:assert/strict";
import { existsSync, readFileSync } from "node:fs";
import { dirname, join, resolve } from "node:path";
import { spawnSync } from "node:child_process";
import { fileURLToPath } from "node:url";

const root = resolve(dirname(fileURLToPath(import.meta.url)), "..");
const manifestPath = join(root, "manifest.json");
const manifest = JSON.parse(readFileSync(manifestPath, "utf8"));
const themeManifestPath = join(root, "theme", "manifest.json");
const themeManifest = JSON.parse(readFileSync(themeManifestPath, "utf8"));
const contentSource = readFileSync(join(root, "src", "content.js"), "utf8");
const launcherSource = readFileSync(join(root, "scripts", "launch-chromium"), "utf8");

assert.equal(manifest.manifest_version, 3);
assert.equal(manifest.name, "tesseract-chromium-extension");
assert.equal(manifest.version, "0.1.0");
assert.deepEqual(manifest.permissions, ["tabs"]);
assert.equal("theme" in manifest, false);
assert.deepEqual(manifest.background, {
  service_worker: "src/background.js",
  type: "module"
});
assert.deepEqual(Object.keys(manifest.commands).sort(), [
  "close-tab",
  "new-tab",
  "next-tab",
  "previous-tab"
]);
assert.equal(manifest.commands["new-tab"].suggested_key.default, "Alt+T");
assert.equal(manifest.commands["close-tab"].suggested_key.default, "Alt+W");
assert.equal(manifest.commands["previous-tab"].suggested_key.default, "Alt+H");
assert.equal(manifest.commands["next-tab"].suggested_key.default, "Alt+L");

assert.equal(manifest.content_scripts.length, 1);
const [contentScript] = manifest.content_scripts;
assert.deepEqual(contentScript.matches, [
  "<all_urls>",
  "chrome://downloads/*",
  "chrome://new-tab-page/*",
  "chrome://newtab/*",
  "chrome://settings/*",
  "chrome://settings-frame/*"
]);
assert.deepEqual(contentScript.js, ["src/content.js"]);
assert.equal(contentScript.run_at, "document_start");
assert.equal(contentScript.all_frames, true);
assert.match(contentSource, /tesseract-chromium-extension-black-layer/);
assert.match(contentSource, /#000000/);
assert.match(contentSource, /pointer-events/);
assert.match(contentSource, /location\.protocol === "chrome:"/);
assert.match(launcherSource, /THEME_ROOT="\$ROOT\/theme"/);
assert.match(launcherSource, /--load-extension="\$ROOT,\$THEME_ROOT"/);

assert.equal(themeManifest.manifest_version, 3);
assert.equal(themeManifest.name, "tesseract-chromium-extension Black Theme");
assert.equal(themeManifest.version, "0.1.0");
assert.deepEqual(themeManifest.theme.colors.frame, [0, 0, 0]);
assert.deepEqual(themeManifest.theme.colors.frame_inactive, [0, 0, 0]);
assert.deepEqual(themeManifest.theme.colors.toolbar, [0, 0, 0]);
assert.deepEqual(themeManifest.theme.colors.ntp_background, [0, 0, 0]);

for (const script of [...contentScript.js, manifest.background.service_worker]) {
  const scriptPath = join(root, script);
  assert.equal(existsSync(scriptPath), true, `${script} should exist`);

  const check = spawnSync(process.execPath, ["--check", scriptPath], {
    encoding: "utf8"
  });
  assert.equal(
    check.status,
    0,
    `${script} should parse cleanly\n${check.stderr || check.stdout}`
  );
}

console.log("Static extension checks passed.");
