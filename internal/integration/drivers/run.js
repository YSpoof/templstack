// Runs the drivers its address names (run.js?drivers=main,notes), in order,
// once the runtime is ready, and writes what they saw into <pre id="e2e">.
// The test compares that with what it wants.

import { seen, untilFetched } from "./lib.js";

try {
  await untilFetched(() => document.documentElement.dataset.templstack === "ready");
  seen.ready = document.documentElement.dataset.templstack === "ready";
  window.e2eMarker = "kept";
  // Which driver runs: the test hides the Navigation API for the History one.
  seen.navigationApi = typeof window.navigation?.addEventListener === "function";
  for (const name of new URL(import.meta.url).searchParams.get("drivers").split(",")) {
    const { default: drive } = await import(`./${name}.js`);
    await drive();
  }
} catch (error) {
  seen.failure = String(error);
}
seen.marker = window.e2eMarker;
seen.consoleErrors = globalThis.e2eErrors;
seen.violations = globalThis.e2eViolations;

const out = document.createElement("pre");
out.id = "e2e";
out.textContent = JSON.stringify(seen);
document.body.append(out);
