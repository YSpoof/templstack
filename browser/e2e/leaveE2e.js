// End-to-end driver for leaving a page in place (add-leave-hook).
// leave_e2e_test.go loads this module in the head of both pages; it runs on
// the first document only, leaves page one by a link, page two by back and
// page one again with a slow save, and posts what it saw to /e2e/result.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};

const one = (selector) => {
  const element = document.querySelector(selector);
  if (!element) throw new Error(`no element for ${selector}`);
  return element;
};

// until polls check, which may be async, every 25 ms for up to 10 seconds:
// margins that hold on a loaded machine.
const until = async (check, what) => {
  for (let i = 0; i < 400; i++) {
    if (await check()) return;
    await wait(25);
  }
  throw new Error(`timed out waiting for ${what}`);
};

const mode = location.pathname.split("/")[2];
const saved = async () => (await (await fetch("/e2e/saved")).json()).filter((text) => text.startsWith(`${mode} `));

// type writes text into the field as typing does: the input handler sets
// the signal.
const type = (text) => {
  const field = one("#draft");
  field.value = text;
  field.dispatchEvent(new Event("input", { bubbles: true }));
};

// navigated runs action and resolves, once the next navigation in place is
// shown, with its path, the milliseconds it took and what the server had
// saved by then.
const navigated = async (action) => {
  const { promise, resolve } = Promise.withResolvers();
  document.addEventListener("templstack:navigate", (event) => resolve(new URL(event.detail.url).pathname), { once: true });
  const started = performance.now();
  action();
  const path = await Promise.race([promise, wait(8000).then(() => "timeout")]);
  const ms = performance.now() - started;
  return { path, ms, saved: await saved() };
};

const loads = Number(sessionStorage.getItem("e2eLeaveLoads") ?? "0") + 1;
sessionStorage.setItem("e2eLeaveLoads", String(loads));
const seen = { api: typeof window.navigation?.addEventListener === "function", loads, events: [], paths: [], savedAtShow: [], waited: [] };
try {
  if (!(await e2eReady())) throw new Error("timed out waiting for the runtime");
  await wait(300); // the page list
  // The listener runs before the leave handlers: what it appends reaches
  // the server through the handler's call.
  document.addEventListener("templstack:leave", (event) => {
    const field = document.querySelector("#draft");
    seen.events.push(`${new URL(event.detail.url).pathname} ${field?.closest("main").id} ${field?.value}`);
    field.value += "!";
    field.dispatchEvent(new Event("input", { bubbles: true }));
  });
  const step = async (text, action) => {
    type(`${mode} ${text}`);
    const result = await navigated(action);
    seen.paths.push(result.path);
    seen.savedAtShow.push(result.saved);
    return result;
  };
  // A save takes 300 ms: the swap waits for it.
  seen.waited.push((await step("first", () => one("#to").click())).ms >= 300);
  seen.waited.push((await step("second", () => history.back())).ms >= 300);
  // A save of 5 seconds holds the swap 2 seconds, and completes later.
  const slow = await step("slow", () => one("#to").click());
  seen.slowLimited = slow.ms >= 1900 && slow.ms < 3500;
  if (!seen.slowLimited) seen.ms = slow.ms;
  await until(async () => (await saved()).length === 3, "the slow save");
  seen.savedAtEnd = await saved();
} catch (error) {
  seen.failure = String(error);
}
seen.errors = globalThis.e2eErrors ?? [];
await fetch("/e2e/result", { method: "POST", body: JSON.stringify(seen) });
