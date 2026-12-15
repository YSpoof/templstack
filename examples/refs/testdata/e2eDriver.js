// End-to-end driver of refs_e2e_test.go, served as /e2e.js: the dialog of
// one shard gives the focus back to the button of another, found by its id,
// however it was opened and closed. It posts what it saw to /e2e/result.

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
const dialog = () => one("dialog.notice");
const focused = () => document.activeElement?.id || document.activeElement?.localName || "";
const opened = () => until(() => dialog().open && dialog().matches(":modal"));
// closing runs action, which closes the dialog, and waits for its close
// event, after which the page's on.Close has run (it listens first), and
// returns where the focus is then. The browser's own focus restore comes
// before the event, so the focus is checked only after it.
const closing = async (action) => {
  const { promise, resolve } = Promise.withResolvers();
  dialog().addEventListener("close", resolve, { once: true });
  action();
  await Promise.race([promise, wait(5000)]);
  await wait(0);
  return focused();
};
// traversed waits for a Back or Forward to have ended, as a visitor's next
// press would.
const traversed = () => until(() => (globalThis.navigation?.transition ?? null) === null);
// escape asks the dialog to close as the Escape key does: a close request.
const escape = () => dialog().requestClose();

const seen = { ready: await e2eReady() };
try {
  // A click opens the dialog with a history entry; Back closes it.
  one("#loadButton").focus();
  one("#loadButton").click();
  seen.clickOpens = await opened();
  seen.afterBack = await closing(() => history.back());
  await traversed();

  // Forward opens it again while the button does not have the focus.
  document.activeElement.blur();
  history.forward();
  seen.forwardOpens = await opened();
  seen.afterForward = await closing(escape);

  // The button's shard rendered again replaces the button that had the
  // focus.
  const first = one("#loadButton");
  first.focus();
  first.click();
  await opened();
  one(".again").click();
  seen.replaced = await until(() => one("#loadButton") !== first);
  seen.afterRefresh = await closing(escape);
} catch (error) {
  seen.error = String(error);
}
seen.errors = errors;
await fetch("/e2e/result", { method: "POST", body: JSON.stringify(seen) });
