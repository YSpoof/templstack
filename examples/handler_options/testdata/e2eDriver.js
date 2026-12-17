// End-to-end driver of handler_options_e2e_test.go, served as /e2e.js: the
// field and the button that share choose, and the rows that each declare
// pick. It posts what it saw to /e2e/result.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};

// e2eReady waits for the runtime as the drivers' e2eReady of package
// browser does (browser/e2e/navigate_e2e_test.go), which this package cannot
// reach: up to 20 seconds, for <html data-templstack="ready">. A timeout
// reports the scripts loaded, each with its status when that is not 200: 0
// for a network error.
const e2eReady = async () => {
  const start = performance.now();
  while (document.documentElement.dataset.templstack !== "ready") {
    if (performance.now() - start > 20000) {
      const scripts = performance.getEntriesByType("resource").filter((e) => new URL(e.name).pathname.endsWith(".js")).map((e) => new URL(e.name).pathname + (e.responseStatus === 200 ? "" : "(" + e.responseStatus + ")"));
      console.error("e2eReady: the runtime was not ready after 20000 ms; scripts loaded: " + scripts.join(" "));
      return false;
    }
    await wait(25);
  }
  return true;
};

// until polls check, as the other examples' drivers do, for up to 5 s.
const until = async (check) => {
  for (let i = 0; i < 500 && !check(); i++) await wait(10);
  return Boolean(check());
};

const one = (selector) => document.querySelector(selector);
const type = (value) => {
  const field = one(".draft");
  field.focus();
  field.value = value;
  field.dispatchEvent(new Event("input", { bubbles: true }));
};
// state is what the visitor sees once the step shows choice, or after 5 s.
const state = async (choice, prevented) => {
  await until(() => one(".choice").textContent === choice && one(".draft").value === "");
  return { choice: one(".choice").textContent, field: one(".draft").value, prevented };
};

let submits = 0;
one("form.share").addEventListener("submit", (e) => {
  submits++;
  e.preventDefault();
});

const seen = { ready: await e2eReady() };
type("a");
const enter = new KeyboardEvent("keydown", { key: "Enter", bubbles: true, cancelable: true });
one(".draft").dispatchEvent(enter);
seen.afterEnter = await state("a", enter.defaultPrevented);
type("b");
one(".choose").click();
seen.afterClick = await state("b", false);
document.querySelectorAll(".row")[1].click();
seen.afterRow = await state("2", false);
seen.submits = submits;
seen.path = location.pathname;
await fetch("/e2e/result", { method: "POST", body: JSON.stringify(seen) });
