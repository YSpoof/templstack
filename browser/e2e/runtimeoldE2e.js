// End-to-end driver of a page whose runtime directory the server does not
// serve (add-runtime-bundle): /rd/one?old=1 names another directory, so its
// runtime never starts and it stays plain HTML; its link loads /rd/two as a
// document, whose runtime, of the served directory, starts.

const gone = "/_templstack/runtime-000000000000000000000000/";
const src = document.querySelector("script[data-templstack-build]").getAttribute("src");

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};

if (new URL(location.href).searchParams.has("old")) {
  // The runtime's module failed to load before the load event.
  if (document.readyState !== "complete") {
    const loaded = Promise.withResolvers();
    addEventListener("load", loaded.resolve, { once: true });
    await loaded.promise;
  }
  await wait(500);
  const seen = { plainHTML: document.documentElement.dataset.templstack !== "ready", oldDirectory: src.startsWith(gone) };
  sessionStorage.setItem("e2eRuntimeOld", JSON.stringify(seen));
  document.querySelector("#two").click(); // no runtime: a document load
} else {
  const seen = JSON.parse(sessionStorage.getItem("e2eRuntimeOld") ?? "{}");
  seen.ready = await e2eReady();
  seen.directory = src.startsWith("/_templstack/runtime-") && !src.startsWith(gone);
  seen.violations = globalThis.e2eViolations;
  seen.errors = globalThis.e2eErrors;
  await fetch("/e2e/result", { method: "POST", body: JSON.stringify(seen) });
}
