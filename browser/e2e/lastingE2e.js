// End-to-end driver for a stream that stays open. lasting_e2e_test.go adds
// this script to its page, whose paragraph starts the stream when it is
// first visible, without a click. The server ends the first attempt and
// fails the second; the driver waits for the third attempt's value and
// posts what it saw to /e2e/result. The waits between attempts are timers,
// so the page runs in real time.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};
// until waits up to 10 seconds for check to hold: the waits between the
// attempts are 1 and 2 seconds and a little more.
const until = async (check) => {
  const start = performance.now();
  while (!check() && performance.now() - start < 10_000) await wait(25);
};
const text = (selector) => document.querySelector(selector).textContent;

const seen = { events: [] };
document.addEventListener("templstack:error", (event) => seen.events.push(event.detail));
try {
  seen.ready = await e2eReady();
  await until(() => text("#rows") === "|a|b|c");
  seen.rows = text("#rows");
  seen.failed = text("#failed");
  seen.attempts = await (await fetch("/e2e/attempts")).text();
} catch (error) {
  seen.error = String(error);
}
seen.errors = globalThis.e2eErrors;
await fetch("/e2e/result", { method: "POST", body: JSON.stringify(seen) });
