// End-to-end helpers of fresh_e2e_test.go, evaluated in every document of
// the tab that arrives by clicks and in each tab that loads an address
// fresh. freshShot returns what a visitor sees of the page; freshAct runs
// one interaction and waits until it settled.

/** freshErrors records uncaught errors, rejections and console.error calls. */
globalThis.freshErrors = [];
addEventListener("error", (e) => freshErrors.push(String(e.message || e.target?.src || e.target?.localName)), true);
addEventListener("unhandledrejection", (e) => freshErrors.push(String(e.reason)));
{
  const report = console.error.bind(console);
  console.error = (...args) => {
    freshErrors.push(args.map(String).join(" "));
    report(...args);
  };
}

/** freshText collapses the whitespace of s. */
const freshText = (s) => s.replace(/\s+/g, " ").trim();

/**
 * freshShot returns the address, the text of main without its local state
 * (elements marked data-local) and without scripts, the title, the links
 * marked current in the navigation bar and in main, the values of main's
 * visible fields, the flash messages, and the local state.
 */
globalThis.freshShot = () => {
  const main = document.querySelector("main");
  const region = main.cloneNode(true);
  for (const el of region.querySelectorAll("[data-local], script, template, style")) el.remove();
  const where = (a) => (a.closest("main") ? "main" : "bar");
  return {
    address: location.pathname + location.search,
    region: freshText(region.textContent),
    title: document.title,
    marks: Array.from(document.querySelectorAll("nav.bar a[aria-current=page], main a[aria-current=page]"), (a) => `${where(a)} ${a.getAttribute("href")}`),
    fields: Array.from(main.querySelectorAll("input:not([type=hidden]):not([data-local]), textarea:not([data-local])"), (f) => `${f.name} ${f.value}`),
    flash: Array.from(document.querySelectorAll(".flash"), (p) => freshText(p.textContent)),
    locals: Array.from(main.querySelectorAll("[data-local]"), (e) => `${e.id} ${e.localName === "input" ? e.value : freshText(e.textContent)}`),
  };
};

/** freshTurn resolves after the tasks queued so far have run. */
const freshTurn = () => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, 0);
  return promise;
};

/**
 * freshAct runs action and waits until it settled, as wait says: "local"
 * for an action that does not navigate; "event" for the next
 * templstack:navigate; "content" for a change of the address and of the
 * region's text, for back and forward between entries of URL state alone,
 * which dispatch no event. It waits 5 seconds at most, then throws naming
 * what it waited for; then two turns of the event loop for what the
 * listeners and the bindings queued. It resolves with the event's swap and
 * render, or wait.
 */
globalThis.freshAct = async (label, wait, action) => {
  let how = wait;
  if (wait === "event") {
    const { promise, resolve } = Promise.withResolvers();
    const listener = (event) => resolve(event.detail);
    document.addEventListener("templstack:navigate", listener, { once: true });
    const timer = setTimeout(() => resolve(null), 5000);
    action();
    const detail = await promise;
    clearTimeout(timer);
    document.removeEventListener("templstack:navigate", listener);
    if (detail === null) throw new Error(`no templstack:navigate within 5 seconds after ${label}`);
    how = `${detail.swap}/${detail.render}`;
  } else if (wait === "content") {
    const before = freshShot();
    const changed = () => {
      const now = freshShot();
      return now.address !== before.address && now.region !== before.region;
    };
    action();
    const end = Date.now() + 5000;
    while (!changed()) {
      if (Date.now() > end) throw new Error(`the address and the region's text did not change within 5 seconds after ${label}`);
      await freshTurn();
    }
  } else {
    action();
  }
  await freshTurn();
  await freshTurn();
  return how;
};

/** freshType sets the value of the field selector names and announces it. */
globalThis.freshType = (selector, value) => {
  const field = document.querySelector(selector);
  field.value = value;
  field.dispatchEvent(new Event("input", { bubbles: true }));
};
