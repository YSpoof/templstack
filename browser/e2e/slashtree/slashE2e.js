// End-to-end driver for a route tree whose page addresses end in a slash
// (//templstack:slash). slash_e2e_test.go adds this script to the first
// page, /, loaded as a document; it follows a typed link, a link written by
// hand without the slash, submits a form and goes back, as a person would,
// and writes what it saw into <pre id="e2e">. A document load would end the
// script, so a result shows that every step stayed in place.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};

const one = (selector) => {
  const element = document.querySelector(selector);
  if (!element) throw new Error(`no element for ${selector}`);
  return element;
};

// marked lists the ids of the navigation's links that carry
// aria-current="page".
const marked = () => Array.from(document.querySelectorAll("nav a[aria-current=page]"), (a) => a.id).sort();

// navigated runs action and resolves with the path of the next in-place
// navigation, or "timeout".
const navigated = async (action) => {
  const { promise, resolve } = Promise.withResolvers();
  const listener = (event) => resolve(new URL(event.detail.url).pathname);
  document.addEventListener("templstack:navigate", listener, { once: true });
  const timer = setTimeout(() => resolve("timeout"), 5000);
  action();
  const path = await promise;
  clearTimeout(timer);
  document.removeEventListener("templstack:navigate", listener);
  await wait(50);
  return path;
};

const seen = {};
try {
  seen.ready = await globalThis.e2eReady();
  seen.markedHome = marked();
  seen.typedHref = one("#about").getAttribute("href");

  seen.typed = await navigated(() => one("#about").click());
  seen.addressTyped = location.pathname;
  seen.markedTyped = marked();

  seen.back = await navigated(() => history.back());
  seen.addressBack = location.pathname;

  seen.plain = await navigated(() => one("#aboutPlain").click());
  seen.addressPlain = location.pathname;
  seen.markedPlain = marked();

  const before = one("#sent").textContent;
  seen.action = new URL(one("#note").action).pathname;
  seen.submitted = await navigated(() => one("#note").requestSubmit());
  seen.addressSubmitted = location.pathname;
  seen.sentBefore = before;
  seen.sentAfter = one("#sent").textContent;

  seen.backAfterSubmit = await navigated(() => history.back());
  seen.addressBackAfterSubmit = location.pathname;
  seen.markedBackAfterSubmit = marked();
} catch (error) {
  seen.failure = String(error);
}
seen.errors = globalThis.e2eErrors;
const pre = document.createElement("pre");
pre.id = "e2e";
pre.textContent = JSON.stringify(seen);
document.body.append(pre);
