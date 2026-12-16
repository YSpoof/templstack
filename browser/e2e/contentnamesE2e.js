// End-to-end driver of exprs.js and pages.js by their content names
// (content-named-code-files). The first load, /rd/one?names=1 with its
// preload links, starts in an empty cache; the second is /rd/two loaded as
// a document. Each step posts /e2e/mark once its page is ready and the
// page list is in, so the server counts the requests of each; the last
// posts what the steps saw to /e2e/result.

const seen = JSON.parse(sessionStorage.getItem("e2eContentNames") ?? "{}");
const script = () => document.querySelector("script[data-templstack-build]");
const named = () => /^exprs-[0-9a-f]{24}\.js$/.test(script().dataset.templstackExprs) && /^pages-[0-9a-f]{24}\.js$/.test(script().dataset.templstackPages);

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};

// pagesLoaded: the page list loads beside navigation, so it may still be on
// its way when the page is ready.
const pagesLoaded = () => performance.getEntriesByType("resource").some((entry) => new URL(entry.name).pathname.endsWith(`/${script().dataset.templstackPages}`));

const step = new URL(location.href).searchParams.has("names") ? "first" : "second";
seen[`${step}Ready`] = await e2eReady();
seen[`${step}Named`] = named();
for (let i = 0; i < 400 && !pagesLoaded(); i++) await wait(25);
await wait(200); // a request still on its way would have reached the server by now
await fetch(`/e2e/mark?step=${step}`, { method: "POST" });
if (step === "first") {
  sessionStorage.setItem("e2eContentNames", JSON.stringify(seen));
  document.querySelector("#reload").click(); // a document load of /rd/two
} else {
  seen.violations = globalThis.e2eViolations;
  seen.errors = globalThis.e2eErrors;
  await fetch("/e2e/result", { method: "POST", body: JSON.stringify(seen) });
}
