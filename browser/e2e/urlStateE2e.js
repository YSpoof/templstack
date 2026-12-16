// End-to-end driver for URL state (urlstate_e2e_test.go): it types into the
// field bound to q, follows the pager link, goes back and forward, and
// writes what it saw into <pre id="e2e">.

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
  const field = one("#q");
  field.focus();
  field.setRangeText("go", 0, 0, "end");
  field.dispatchEvent(new Event("input", { bubbles: true }));
  await until(() => location.search === "?q=go");
  seen.typed = location.search;
  seen.typedShown = text("#shownQ");
  seen.typedEntries = history.length - start;
  const swaps = [];
  document.addEventListener("templstack:navigate", (event) => swaps.push(event.detail.swap));
  one("#p2").click();
  await until(() => location.search === "?page=2" && text("#shownPage") === "2");
  seen.pager = location.search;
  seen.pagerShown = text("#shownPage");
  seen.pagerEntries = history.length - start;
  seen.pagerSwap = swaps;
  history.back();
  await until(() => location.search === "?q=go" && text("#shownPage") === "1");
  seen.back = location.search;
  seen.backShown = [field.value, text("#shownPage")];
  history.forward();
  await until(() => location.search === "?page=2" && text("#shownPage") === "2");
  seen.forward = location.search;
  seen.forwardShown = [field.value, text("#shownPage")];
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
