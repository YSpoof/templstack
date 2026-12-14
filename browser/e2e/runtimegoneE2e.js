// End-to-end driver of a navigation module that is gone (add-runtime-bundle):
// the server answers 404 for it while the first document loads, so the
// runtime reloads the page once; the reloaded page starts and posts what it
// saw. A first document that does not reload posts too, which fails the
// test.

const ready = await e2eReady();
const src = document.querySelector("script[data-templstack-build]").getAttribute("src");
const seen = {
  reloaded: performance.getEntriesByType("navigation")[0]?.type === "reload",
  goneReloads: JSON.parse(sessionStorage.getItem("templstack.goneReloads") ?? "[]").length,
  ready,
  directory: src.startsWith("/_templstack/runtime-"),
  violations: globalThis.e2eViolations,
  errors: globalThis.e2eErrors,
};
await fetch("/e2e/result", { method: "POST", body: JSON.stringify(seen) });
