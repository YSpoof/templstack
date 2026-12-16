// End-to-end driver of carousel_e2e_test.go, served as /e2e.js: it moves the
// carousel below the fold, pauses its autoplay as a pointer over it does,
// presses its buttons, scrolls its track as a visitor's swipe would and
// lets autoplay go on. Each step records the slide the track shows, the
// current dot and the page's own scroll. It posts what it saw to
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

// until waits up to ms for check to hold, and returns whether it did.
const until = async (check, ms = 5000) => {
  const start = performance.now();
  while (!check()) {
    if (performance.now() - start > ms) return false;
    await wait(25);
  }
  return true;
};

// e2eReady waits for the runtime as the drivers' e2eReady of package
// browser does (browser/e2e/navigate_e2e_test.go), which this package cannot
// reach: up to 20 seconds, for <html data-templstack="ready">.
const e2eReady = () => until(() => document.documentElement.dataset.templstack === "ready", 20000);

const one = (selector) => document.querySelector(selector);
const track = one(".track");
const current = () => [...document.querySelectorAll(".dot")].findIndex((dot) => dot.classList.contains("current"));
const shown = () => Math.round(track.scrollLeft / track.clientWidth);

// scrollEnd resolves at the track's next scrollend, or after 3 seconds.
const scrollEnd = () => {
  const { promise, resolve } = Promise.withResolvers();
  track.addEventListener("scrollend", resolve, { once: true });
  setTimeout(resolve, 3000);
  return promise;
};

// step presses button, waits for the track's scroll to end and the dot to
// follow, and returns the slide shown, the current dot and the page's
// scroll.
const step = async (button, want) => {
  const ended = scrollEnd();
  button.click();
  await ended;
  await until(() => current() === want, 1000);
  return [shown(), current(), window.scrollY];
};

const seen = {};
try {
  seen.ready = await e2eReady();
  one("body").style.paddingTop = "1500px";
  one(".carousel").dispatchEvent(new PointerEvent("pointerenter"));

  seen.next = await step(one(".next"), 1);
  seen.previous = await step(one(".previous"), 0);
  seen.dot = await step(document.querySelectorAll(".dot")[4], 4);

  track.scrollTo({ left: 2 * track.clientWidth, behavior: "instant" });
  await until(() => current() === 2);
  seen.scrolled = current();

  one(".carousel").dispatchEvent(new PointerEvent("pointerleave"));
  await until(() => current() === 3, 6000);
  seen.autoplay = current();
} catch (error) {
  seen.error = String(error);
}
seen.errors = errors;
await fetch("/e2e/result", { method: "POST", body: JSON.stringify(seen) });
