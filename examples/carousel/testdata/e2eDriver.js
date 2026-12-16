// End-to-end driver of carousel_e2e_test.go, served as /e2e.js: it moves the
// carousel below the fold, pauses its autoplay as a pointer over it does,
// presses its buttons, scrolls its track as a visitor's swipe would and
// lets autoplay go on. Each step records the slide the track shows, the
// current dot and the page's own scroll. Then it opens the menu with a
// right click at a position, centres the carousel from it, asks for
// fullscreen without a user activation, and presses space in the note field
// and on the page. Below it picks a row of the playlist, opens the menu
// anchored to its ⋮ button and centres a line of the lyrics in their panel.
// It posts what it saw to /e2e/result.

const errors = [];
const consoleError = console.error;
console.error = (...args) => {
  errors.push(args.map(String).join(" "));
  consoleError(...args);
};
addEventListener("error", (e) => errors.push(`uncaught: ${e.message}`));
addEventListener("unhandledrejection", (e) => errors.push(`unhandled: ${e.reason}`));

// The element methods the page calls record their arguments, before the
// runtime first looks them up.
const called = [];
for (const name of ["scrollIntoView", "requestFullscreen"]) {
  const native = Element.prototype[name];
  Element.prototype[name] = function (...args) {
    called.push([name, this.className, ...args]);
    return native.apply(this, args);
  };
}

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
  one("body").style.padding = "1500px 0";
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

  // A right click at 50, 61 opens the menu there; its first item
  // centres the carousel, smoothly.
  const menu = one(".menu");
  const opened = track.dispatchEvent(new MouseEvent("contextmenu", { clientX: 50, clientY: 61, bubbles: true, cancelable: true }));
  await until(() => !menu.hidden, 1000);
  menu.click(); // on the menu's own padding: no item, the menu stays
  await wait(50);
  seen.menu = [opened, menu.hidden, menu.style.left, menu.style.top];
  const scrolled = Promise.withResolvers();
  addEventListener("scrollend", scrolled.resolve, { once: true });
  setTimeout(scrolled.resolve, 3000);
  one(".centre").click();
  await scrolled.promise;
  const box = one(".carousel").getBoundingClientRect();
  seen.centred = [menu.hidden, Math.abs(box.top + box.height / 2 - innerHeight / 2) < 2, called.filter(([name]) => name === "scrollIntoView")];

  // Without a user activation the browser refuses fullscreen: the refusal
  // is handled, the button stays; ui.ExitFullscreen does nothing.
  one(".fullscreen").click();
  await wait(300);
  one(".exit").click();
  await wait(100);
  seen.fullscreen = [called.filter(([name]) => name === "requestFullscreen").length, document.fullscreenElement === null, one(".fullscreen").hidden];

  // Space in the note field is typing; on the page it stops the autoplay.
  const key = (target) => target.dispatchEvent(new KeyboardEvent("keydown", { key: " ", bubbles: true, cancelable: true }));
  const typed = key(one(".note"));
  await wait(50);
  const typedState = one(".state").textContent;
  const pressed = key(document.body);
  await until(() => one(".state").textContent.startsWith("Stopped"), 1000);
  seen.space = [typed, typedState, pressed, one(".state").textContent];

  // One handler on the list: a click on the name inside a row's button
  // reads the row's data-track; one on the list's padding reads none.
  one(".tracks li:nth-child(3) b").click();
  await until(() => one(".picked").textContent === "Picked: Dusk", 1000);
  const dusk = one(".picked").textContent;
  one(".tracks").click();
  await until(() => one(".picked").textContent === "Picked: ", 1000);
  seen.picked = [dusk, one(".picked").textContent];

  // The menu opens below its ⋮ button, left edges meeting.
  one(".opener").click();
  const more = one(".more").getBoundingClientRect();
  const opener = one(".opener").getBoundingClientRect();
  seen.anchored = [one(".more").matches(":popover-open"), Math.abs(more.top - opener.bottom) < 1 && Math.abs(more.left - opener.left) < 1];
  one(".more").hidePopover();

  // Next line, four times: line 4 is centred in the panel, and the page
  // keeps its scroll.
  const lyrics = one(".lyrics");
  const pageAt = window.scrollY;
  for (let i = 0; i < 4; i++) one(".line").click();
  const settled = Promise.withResolvers();
  lyrics.addEventListener("scrollend", settled.resolve, { once: true });
  setTimeout(settled.resolve, 3000);
  await settled.promise;
  const area = lyrics.getBoundingClientRect().top + lyrics.clientTop + lyrics.clientHeight / 2;
  const fifth = lyrics.children[4].getBoundingClientRect();
  seen.lyrics = [lyrics.scrollTop > 0, Math.abs((fifth.top + fifth.bottom) / 2 - area) <= 1, window.scrollY === pageAt];
} catch (error) {
  seen.error = String(error);
}
seen.errors = errors;
await fetch("/e2e/result", { method: "POST", body: JSON.stringify(seen) });
