// End-to-end driver for the same-entry rule (sameentry_e2e_test.go): a link
// that changes a followed key and adds a fragment adds an entry, under
// either driver; back shows the entry before it without a fetch. It writes
// what it saw into <pre id="e2e">.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};
const one = (selector) => document.querySelector(selector);
const text = (selector) => one(selector).textContent.trim();
const until = async (check) => {
  for (let i = 0; i < 300 && !check(); i++) await wait(10);
  return check();
};

const seen = {};
try {
  seen.ready = await e2eReady();
  window.e2eMarker = true;
  const start = history.length;
  const swaps = [];
  document.addEventListener("templstack:navigate", (event) => swaps.push(event.detail.swap));
  one("#p2").click();
  await until(() => location.hash === "#sec" && swaps.length === 1 && text("#shownPage") === "2");
  seen.link = location.search + location.hash;
  seen.linkShown = text("#shownPage");
  seen.linkEntries = history.length - start;
  history.back();
  await until(() => location.search === "" && text("#shownPage") === "1");
  seen.back = location.search + location.hash;
  seen.backShown = text("#shownPage");
  seen.swaps = swaps;
} catch (error) {
  seen.failure = String(error);
}
seen.marker = window.e2eMarker === true;
seen.driver = typeof window.navigation?.addEventListener === "function" ? "api" : "history";
seen.consoleErrors = globalThis.e2eErrors;
const out = document.createElement("pre");
out.id = "e2e";
out.textContent = JSON.stringify(seen);
document.body.append(out);
