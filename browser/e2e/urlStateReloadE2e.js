// Real-time driver for URL state (urlstate_e2e_test.go): the first load
// types a term and reloads once the address holds it; the reloaded page
// records what the server rendered, follows the link to another page and
// posts what it saw to /e2e/result.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};
const until = async (check) => {
  for (let i = 0; i < 300 && !check(); i++) await wait(10);
  return check();
};
const one = (selector) => document.querySelector(selector);

await e2eReady();
if (sessionStorage.getItem("e2eReloaded") === null) {
  const field = one("#q");
  field.focus();
  field.setRangeText("go", 0, 0, "end");
  field.dispatchEvent(new Event("input", { bubbles: true }));
  await until(() => location.search === "?q=go");
  sessionStorage.setItem("e2eReloaded", "yes");
  location.reload();
} else {
  const seen = {};
  seen.reloadedAddress = location.search;
  seen.reloadedField = one("#q").value;
  seen.reloadedShown = one("#shownQ").textContent.trim();
  one("#other").click();
  await until(() => location.pathname === "/other");
  seen.otherPath = location.pathname;
  seen.consoleErrors = globalThis.e2eErrors;
  await fetch("/e2e/result", { method: "POST", body: JSON.stringify(seen) });
}
