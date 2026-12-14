// End-to-end driver for triggers. triggers_e2e_test.go adds this script to
// its page; it acts on the page and posts what it saw to /e2e/result. The
// observers need rendered frames, which Chrome does not make under
// --virtual-time-budget, so the page runs in real time.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};
// until waits up to 5 seconds for check to hold: observers report with a
// rendered frame, which comes late on a loaded machine.
const until = async (check) => {
  const start = performance.now();
  while (!check() && performance.now() - start < 5000) await wait(25);
};
const text = (selector) => document.querySelector(selector).textContent.trim();
// setHidden switches the visibility the page reads (hidden.js) and tells it.
const setHidden = (hidden) => {
  globalThis.e2eHidden = hidden;
  document.dispatchEvent(new Event("visibilitychange"));
};

const seen = {};
try {
  seen.ready = await e2eReady();

  // Size: the first size, then a change.
  await until(() => text("#size") !== "");
  seen.sizeFirst = text("#size");
  document.querySelector("#box").style.width = "200px";
  await until(() => text("#size") !== seen.sizeFirst);
  seen.sizeChanged = text("#size");

  // Visible: below the fold until scrolled into view.
  seen.visibleBefore = text("#seen");
  document.querySelector("#sentinel").scrollIntoView();
  await until(() => text("#seen") !== "0");
  seen.visibleAfter = text("#seen");

  // Interval: runs while shown, not while hidden, once when shown again.
  setHidden(false);
  await until(() => Number(text("#ticks")) >= 2);
  seen.ranWhileShown = Number(text("#ticks")) >= 2;
  setHidden(true);
  const before = Number(text("#ticks"));
  await wait(1000);
  seen.ranWhileHidden = Number(text("#ticks")) - before;
  setHidden(false);
  await until(() => Number(text("#ticks")) > before);
  seen.ranWhenShown = Number(text("#ticks")) - before;
} catch (error) {
  seen.error = String(error);
}
seen.errors = globalThis.e2eErrors;
await fetch("/e2e/result", { method: "POST", body: JSON.stringify(seen) });
