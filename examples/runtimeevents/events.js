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

// Hold the ticker's updates while a pointer is down inside it, so a new
// render never changes the button under a press (the runtime waits 5 s at
// most). Released after pointerup's task, which for a mouse holds the click.
const ticker = document.querySelector(".ticker");
const pointers = new Set();
let press = null;
ticker.addEventListener("pointerdown", (e) => {
  pointers.add(e.pointerId);
  press ??= Promise.withResolvers();
});
const lift = (e) => {
  if (!pointers.delete(e.pointerId) || pointers.size > 0) return;
  setTimeout(press.resolve);
  press = null;
};
document.addEventListener("pointerup", lift);
document.addEventListener("pointercancel", lift);
document.addEventListener("templstack:beforeshard", (e) => {
  if (press !== null && e.detail.name === "runtimeevents.ticker") e.detail.hold(press.promise);
});
