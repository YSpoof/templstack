// End-to-end driver of navigations in place on pages that opt in to view
// transitions, under --virtual-time-budget, where Chrome renders no frame
// (transition_e2e_test.go): the browser never captures the old state, so
// the runtime must give up the transition and show the page without it.
// The driver follows a link, then goes back, and writes what it saw into
// <pre id="e2e">.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};

// until waits up to 5 s for the body to name page.
const until = async (page) => {
  for (let i = 0; i < 100 && document.body.className !== page; i++) await wait(50);
  return document.body.className;
};

const seen = {};
try {
  seen.ready = await e2eReady();
  window.e2eMarker = "kept";
  document.querySelector("#toTwo").click();
  seen.forward = await until("two");
  seen.forwardAddress = location.pathname;
  await wait(300);
  history.back();
  seen.back = await until("one");
  seen.backAddress = location.pathname;
  await wait(300);
  seen.pending = document.documentElement.hasAttribute("data-templstack-pending");
  seen.inPlace = window.e2eMarker === "kept";
} catch (error) {
  seen.failure = String(error);
}
seen.errors = globalThis.e2eErrors ?? [];
const out = document.createElement("pre");
out.id = "e2e";
out.textContent = JSON.stringify(seen);
document.body.append(out);
