// The page's own script: it sets up what a shard renders, again after every
// render, shows one message when any request of the runtime fails, and
// holds the polled shard's updates while a pointer is down inside it.

// setUp marks each stamp inside root (an element, or the document), root
// included. It may run on an element twice (a render keeps the element and
// resets the attributes a script wrote), so it only adds what is missing.
const setUp = (root) => {
  const stamps = [...root.querySelectorAll("[data-stamp]:not([data-ready])")];
  if (root.matches?.("[data-stamp]:not([data-ready])")) stamps.unshift(root);
  for (const el of stamps) {
    el.dataset.ready = "";
    el.title = `set up at ${new Date().toLocaleTimeString()}`;
  }
};

setUp(document);
// After a shard's markup changed: only inside its top-level elements. After
// a page shown in place: the whole document.
document.addEventListener("templstack:shard", (e) => e.detail.elements.forEach(setUp));
document.addEventListener("templstack:navigate", () => setUp(document));

// One message for every failed request. reason is the text Failed() shows;
// network means the answer did not arrive, or not whole.
document.addEventListener("templstack:error", (e) => {
  const { kind, name, status, reason } = e.detail;
  const note = document.querySelector(".trouble");
  note.textContent = reason === "network" ? "No connection. Try again." : `Something went wrong (${kind} ${name}: ${status} ${reason}).`;
  note.hidden = false;
});

// Hold the ticker's updates while a primary press is down inside it. The
// runtime does this for a press by itself; the recipe shows how a script makes
// an update wait for something of its own (5 s at most). Released after
// pointerup's task, which for a mouse holds the click. A press that opens the
// context menu (another button, Ctrl+click on macOS) gets no pointerup: it
// holds nothing, and contextmenu or the window's blur releases a hold.
const ticker = document.querySelector(".ticker");
let press = null;
ticker.addEventListener("pointerdown", (e) => {
  if (press !== null || !e.isPrimary || e.button !== 0 || e.ctrlKey) return;
  press = Promise.withResolvers();
  press.pointerId = e.pointerId;
});
const release = () => {
  if (press === null) return;
  setTimeout(press.resolve);
  press = null;
};
const lift = (e) => e.pointerId === press?.pointerId && release();
document.addEventListener("pointerup", lift);
document.addEventListener("pointercancel", lift);
document.addEventListener("contextmenu", release);
window.addEventListener("blur", release);
document.addEventListener("templstack:beforeshard", (e) => {
  if (press !== null && e.detail.name === "runtimeevents.ticker") e.detail.hold(press.promise);
});
