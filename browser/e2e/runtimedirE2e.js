// End-to-end driver of the runtime directory (add-runtime-bundle). The
// first load, /rd/one?first=1&bare=1, served without its preload links,
// fetches the runtime; it notes which modules the page loaded and which the
// links of /rd/one name. The second, /rd/two loaded as a document, finds
// the modules in the browser's cache; then a navigation in place to /rd/one
// asks for no module. Each step keeps what it saw in sessionStorage; the
// last posts it to /e2e/result.

const seen = JSON.parse(sessionStorage.getItem("e2eRuntimeDir") ?? "{}");
const script = () => document.querySelector("script[data-templstack-build]");
const directory = () => new URL(".", script().src).pathname;
const modules = () => performance.getEntriesByType("resource").filter((entry) => new URL(entry.name).pathname.startsWith(directory()));
const nameOf = (entry) => new URL(entry.name).pathname.slice(directory().length);
// generated: exprs.js or pages.js, under a content name or the plain one.
const generated = (entry) => /^(exprs|pages)(-[0-9a-f]{24})?\.js$/.test(nameOf(entry));
const fetched = (entry) => entry.transferSize > 0;
const loaded = () => [...new Set(modules().map(nameOf))].sort();

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};

// until waits, for at most ten seconds, for check to hold.
const until = async (check) => {
  for (let i = 0; i < 400 && !check(); i++) await wait(25);
};
// pagesLoaded: the page list loads beside navigation, so it may still be on
// its way when the page is ready.
const pagesLoaded = () => loaded().some((name) => name.startsWith("pages"));

const ready = await e2eReady();
if (new URL(location.href).searchParams.has("first")) {
  seen.directory = script().getAttribute("src").startsWith("/_templstack/runtime-");
  seen.firstReady = ready;
  seen.firstFetched = modules().filter((entry) => !generated(entry) && fetched(entry)).length > 0;
  await until(pagesLoaded);
  seen.loaded = loaded();
  const page = new DOMParser().parseFromString(await (await fetch("/rd/one")).text(), "text/html");
  seen.preloaded = [...page.querySelectorAll('link[rel="modulepreload"]')].map((link) => link.getAttribute("href").slice(directory().length)).sort();
  sessionStorage.setItem("e2eRuntimeDir", JSON.stringify(seen));
  document.querySelector("#reload").click(); // a document load of /rd/two
} else {
  seen.secondReady = ready;
  seen.secondFetched = modules().filter((entry) => !generated(entry) && fetched(entry)).map(nameOf);
  seen.generatedAsked = modules().filter((entry) => generated(entry) && fetched(entry)).map(nameOf).sort();
  await until(pagesLoaded);
  seen.secondLoaded = loaded();
  const before = modules().length;
  window.e2eMarker = "kept";
  document.querySelector("#one").click();
  await until(() => location.pathname === "/rd/one" && document.querySelector("h1")?.textContent === "One");
  await wait(200); // a module the new body asked for would have shown by now
  seen.inPlace = location.pathname === "/rd/one" && window.e2eMarker === "kept";
  seen.inPlaceLoaded = modules().slice(before).map(nameOf);
  seen.violations = globalThis.e2eViolations;
  seen.errors = globalThis.e2eErrors;
  await fetch("/e2e/result", { method: "POST", body: JSON.stringify(seen) });
}
