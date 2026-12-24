// End-to-end driver of navigations in place inside view transitions
// (add-view-transitions): transition_e2e_test.go serves two pages that opt
// in on html; the driver follows a link, then goes back, then the same with a
// link to another query of one path, watching each frame, and posts what it
// saw to /e2e/result.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};
const frame = () => {
  const { promise, resolve } = Promise.withResolvers();
  requestAnimationFrame(resolve);
  return promise;
};
const animating = () => document.getAnimations().some((a) => String(a.effect?.pseudoElement ?? "").startsWith("::view-transition"));

// watch runs act, then watches frames until the body names page: whether a
// view transition ran, of which types, whether the page's CSS selected the
// type same, and whether the navigation's event
// came before its animation ended (an animation frame after the event).
const watch = async (act, page) => {
  const seen = { animated: false, types: [], styledSame: false };
  let frames = 0;
  let announced = Infinity;
  let lastAnimated = -1;
  const listener = () => (announced = Math.min(announced, frames));
  document.addEventListener("templstack:navigate", listener);
  act();
  for (let i = 0; i < 120; i++, frames++) {
    if (animating()) {
      seen.animated = true;
      lastAnimated = frames;
    }
    for (const type of ["forward", "back", "same"]) {
      if (document.documentElement.matches(`:active-view-transition-type(${type})`) && !seen.types.includes(type)) seen.types.push(type);
    }
    seen.styledSame ||= getComputedStyle(document.documentElement).getPropertyValue("--e2e-same").trim() === "yes";
    if (document.body.className === page && i > 30) break;
    await frame();
  }
  document.removeEventListener("templstack:navigate", listener);
  seen.shown = document.body.className;
  seen.announcedBeforeTheEnd = announced <= lastAnimated;
  return seen;
};

const seen = {};
try {
  seen.ready = await e2eReady();
  seen.api = typeof window.navigation?.addEventListener === "function";
  window.e2eMarker = "kept";
  seen.forward = await watch(() => document.querySelector("#toTwo").click(), "two");
  await wait(300);
  seen.back = await watch(() => history.back(), "one");
  await wait(300);
  seen.page = await watch(() => document.querySelector("#toPage2").click(), "pageTwo");
  await wait(300);
  seen.pageBack = await watch(() => history.back(), "one");
  seen.inPlace = window.e2eMarker === "kept";
} catch (error) {
  seen.failure = String(error);
}
seen.errors = globalThis.e2eErrors ?? [];
await fetch("/e2e/result", { method: "POST", body: JSON.stringify(seen) });
