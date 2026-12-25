// End-to-end driver of the mark of a navigation in place without a view
// transition (data-templstack-navigation): navigationmark_e2e_test.go serves
// pages whose card enters by @starting-style unless the move is back, and
// whose probe element notes what the document holds as it is inserted. The
// driver follows a link and goes back, then the same within one path, and
// posts what it saw to /e2e/result.

const frame = () => {
  const { promise, resolve } = Promise.withResolvers();
  requestAnimationFrame(resolve);
  return promise;
};

// visit runs act and returns what the probe of page noted, and the mark once
// frames were rendered after the navigation's event.
const visit = async (act) => {
  globalThis.e2eProbes.length = 0;
  const { promise, resolve } = Promise.withResolvers();
  document.addEventListener("templstack:navigate", resolve, { once: true });
  act();
  await promise;
  for (let i = 0; i < 3; i++) await frame();
  return { ...globalThis.e2eProbes[0], after: document.documentElement.getAttribute("data-templstack-navigation"), shown: document.body.className };
};

const seen = {};
try {
  seen.ready = await e2eReady();
  seen.api = typeof window.navigation?.addEventListener === "function";
  seen.forward = await visit(() => document.querySelector("#toTwo").click());
  seen.back = await visit(() => history.back());
  seen.page = await visit(() => document.querySelector("#toPage2").click());
  seen.pageBack = await visit(() => history.back());
} catch (error) {
  seen.failure = String(error);
}
seen.errors = globalThis.e2eErrors ?? [];
await fetch("/e2e/result", { method: "POST", body: JSON.stringify(seen) });
