// End-to-end driver for on.Mount across navigations in place.
// mountnav_e2e_test.go loads this module in the head of both pages; it runs
// on the first document only, follows the link, goes back, notes where focus
// is when each page is shown and a moment later, and posts what it saw to
// /e2e/result.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};

const focused = () => document.activeElement?.id ?? "";

// until polls check every 25 ms for up to 10 seconds.
const until = async (check, what) => {
  for (let i = 0; i < 400; i++) {
    if (check()) return;
    await wait(25);
  }
  throw new Error(`timed out waiting for ${what}`);
};

// navigated runs action and resolves, once the next navigation in place is
// shown (templstack:navigate, which the Navigation API driver dispatches
// after the navigation's transition finished), with its path, the focused
// element then and 300 ms later.
const navigated = async (action) => {
  const { promise, resolve } = Promise.withResolvers();
  document.addEventListener("templstack:navigate", (event) => resolve(`${new URL(event.detail.url).pathname} ${focused()}`), { once: true });
  action();
  const shown = await Promise.race([promise, wait(8000).then(() => "timeout")]);
  await wait(300);
  return `${shown} ${focused()}`;
};

const seen = { api: typeof window.navigation?.addEventListener === "function", steps: [] };
try {
  seen.ready = await e2eReady();
  await until(() => focused() === "hone", "the first heading's focus");
  seen.first = focused();
  await wait(300); // the page list
  seen.steps.push(await navigated(() => document.getElementById("to").click()));
  seen.steps.push(await navigated(() => history.back()));
  seen.mounts = globalThis.e2eMounts ?? [];
} catch (error) {
  seen.failure = String(error);
}
seen.errors = globalThis.e2eErrors ?? [];
await fetch("/e2e/result", { method: "POST", body: JSON.stringify(seen) });
