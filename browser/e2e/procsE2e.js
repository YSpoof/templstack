// End-to-end driver for procedure policies, streams and application events.
// procs_e2e_test.go adds this script to its page; it uses the page like a
// person would and writes what it saw into <pre id="e2e">.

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
const text = (selector) => one(selector).textContent.trim();

// until waits up to two seconds for ok() to hold.
const until = async (ok) => {
  for (let i = 0; i < 200 && !ok(); i++) await wait(10);
};

const type = (selector, value) => {
  const input = one(selector);
  input.value = value;
  input.dispatchEvent(new Event("input", { bubbles: true }));
};

const seen = {};
try {
  seen.ready = await e2eReady();

  // A double click on a dropping procedure: one run on the server.
  // Headless Chrome's virtual time holds back timers and other tasks while
  // a fetch is under way, so the second input comes in the same task as the
  // first: a later task would only run after the answer.
  one("#pay").click();
  one("#pay").click();
  await until(() => text("#paid") !== "0");
  await wait(400); // a second run, had there been one, would have ended
  seen.paid = text("#paid");
  seen.payRuns = await (await fetch("/e2e/payRuns")).text();

  // A search typed fast: the late answer for "a" is ignored.
  type("#search", "a");
  type("#search", "ab");
  await until(() => text("#found") !== "");
  await wait(500); // the answer for "a" arrives meanwhile, if at all
  seen.found = text("#found");

  // A toast a procedure emitted, shown by a window handler as text.
  one("#save").click();
  await until(() => text("#toast") !== "");
  seen.toast = text("#toast");
  seen.toastMarkup = document.querySelector("#toast b") !== null;

  // An event a button dispatches, read by its list.
  one("#child").click();
  await wait(0);
  seen.last = text("#last");

  // Three queued calls in one task: one at a time on the server.
  one("#queue").click();
  one("#queue").click();
  one("#queue").click();
  await until(() => text("#queued").split("|").length === 4);
  seen.queued = text("#queued");
  seen.queueMax = await (await fetch("/e2e/queueMax")).text();

  // A sign-in that emits and redirects: the event reaches the destination.
  globalThis.e2eSameDocument = true;
  one("#signin").click();
  await until(() => document.querySelector("#welcome")?.textContent === "welcome");
  seen.inPlace = globalThis.e2eSameDocument === true && document.querySelector("#pay") === null;
  seen.welcome = document.querySelector("#welcome")?.textContent ?? null;
} catch (error) {
  seen.failure = String(error);
}
seen.errors = globalThis.e2eErrors;
const out = document.createElement("pre");
out.id = "e2e";
out.textContent = JSON.stringify(seen);
document.body.append(out);
