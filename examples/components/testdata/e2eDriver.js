// End-to-end driver of components_e2e_test.go, served as /e2e.js: the
// shared Button and Dialog of package kit run the handlers and open through
// the ref that the page forwards to them; the Button's busy class follows
// the page's signal beside the forwarded handler. It posts what it saw to
// /e2e/result.

const errors = [];
const consoleError = console.error;
console.error = (...args) => {
  errors.push(args.map(String).join(" "));
  consoleError(...args);
};
addEventListener("error", (e) => errors.push(`uncaught: ${e.message}`));

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};

// e2eReady waits for the runtime as the drivers' e2eReady of package
// browser does (browser/e2e/navigate_e2e_test.go), which this package cannot
// reach: up to 20 seconds, for <html data-templstack="ready">.
const e2eReady = async () => {
  const start = performance.now();
  while (document.documentElement.dataset.templstack !== "ready") {
    if (performance.now() - start > 20000) return false;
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
const button = (label) => [...document.querySelectorAll("button.btn")].find((b) => b.textContent === label);
const text = (selector) => one(selector).textContent;
const dialog = () => one("dialog.dialog");

const seen = { ready: await e2eReady() };
try {
  // The forwarded on.Click changes the page's signal, twice.
  button("Add").click();
  button("Add").click();
  seen.clicks = (await until(() => text(".clicks") === "2")) && text(".clicks");

  // The page's handler opens the shared dialog through the page's ref.
  button("Open").click();
  seen.opened = await until(() => dialog().open && dialog().matches(":modal") && text(".state") === "open");
  seen.busy = await until(() => button("Open").classList.contains("btn-busy") && button("Add").className === "btn btn-busy");

  // The dialog's own close button closes it; the forwarded on.Close runs.
  one("dialog .close").click();
  seen.closed = (await until(() => !dialog().open && text(".state") === "closed")) && text(".state");
  seen.idle = await until(() => button("Open").className === "btn");
} catch (error) {
  seen.error = String(error);
}
seen.errors = errors;
await fetch("/e2e/result", { method: "POST", body: JSON.stringify(seen) });
