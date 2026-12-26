// Helpers of the drivers, and what they saw. A driver is a module whose
// default export runs its steps on the page and writes into seen; run.js
// runs the drivers a test names, in order, in one document.

export const seen = {};

// The drivers count Resource Timing entries, and each poll of untilFetched
// adds one: Chrome's default of 250 could fill and drop the counted one.
performance.setResourceTimingBufferSize(2000);

export const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};

export const one = (selector) => {
  const element = document.querySelector(selector);
  if (!element) throw new Error(`no element for ${selector}`);
  return element;
};

export const text = (selector) => one(selector).textContent.replace(/\s+/g, " ").trim();

// click clicks selector times times, then lets the bindings update, which
// happens in a microtask after the handler.
export const click = async (selector, times = 1) => {
  for (let i = 0; i < times; i++) one(selector).click();
  await wait(0);
};

// type sets the value of selector and fires an input event.
export const type = async (selector, value) => {
  const input = one(selector);
  input.value = value;
  input.dispatchEvent(new Event("input", { bubbles: true }));
  await wait(0);
};

// typeAt inserts text into field at its caret, as typing does: the value,
// the caret and the dirty flag change, then an input event fires.
export const typeAt = (field, value) => {
  field.setRangeText(value, field.selectionStart, field.selectionEnd, "end");
  field.dispatchEvent(new Event("input", { bubbles: true }));
};

// until waits for check to hold, for at most three seconds.
export const until = async (check) => {
  for (let i = 0; i < 300 && !check(); i++) await wait(10);
  return Boolean(check());
};

// untilFetched is until for what waits on a request. Virtual time stands
// still while a request is under way and runs ahead while only timers wait,
// so on a loaded machine until's three seconds can pass before the answer
// shows. Each poll also waits for a request the server holds (/e2e/beat:
// 25 ms), so this waits up to five real seconds.
export const untilFetched = async (check) => {
  for (let i = 0; i < 200 && !check(); i++) {
    await wait(10);
    await fetch("/e2e/beat", { cache: "no-store" });
  }
  return Boolean(check());
};

// at waits for the address (path and query) and an element of the page,
// then for the new body's bindings; the marker on window shows that no
// document was loaded.
export const at = async (address, ready) => {
  const arrived = await untilFetched(() => location.pathname + location.search === address && document.querySelector(ready) !== null);
  await wait(20);
  return arrived && window.e2eMarker === "kept";
};

// visit clicks the link of selector to path and waits for the page that
// holds ready, as at does; seen records whether it arrived in place.
export const visit = async (selector, path, ready) => {
  one(selector).click();
  const arrived = await untilFetched(() => location.pathname === path && document.querySelector(ready) !== null);
  await wait(20); // the new body's bindings start after it is in place
  seen[`visit ${path}`] = arrived && window.e2eMarker === "kept";
};
