// The page's own script: it sets up what a shard renders, again after every
// render, and shows one message when any request of the runtime fails.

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
