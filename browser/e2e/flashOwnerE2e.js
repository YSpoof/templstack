// End-to-end driver of a procedure call whose handler's part of the page a
// render of its shard released before the answer: the handler goes on. flashowner_e2e_test.go serves the page; its
// procedure answers, with a flash and an emitted event, once the driver
// posted /e2e/sampled. The driver calls, renders the shard again, then
// records what the page got and posts it to /e2e/result.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};

const until = async (check, tries = 300) => {
  for (let i = 0; i < tries && !check(); i++) await wait(10);
  return Boolean(check());
};

const text = (id) => document.getElementById(id).textContent;

const flashes = [];
const events = [];
document.addEventListener("templstack:flash", (e) => flashes.push(e.detail));
window.addEventListener("app:saved", (e) => events.push(e.detail));

const seen = { ready: await e2eReady() };
document.getElementById("save").click();
seen.pending = await until(() => text("pending") === "true");
const stamp = text("stamp");
document.getElementById("refresh").click();
seen.rendered = await until(() => text("stamp") !== stamp);
// The server holds the answer until the shard was rendered again.
await fetch("/e2e/sampled", { method: "POST" });
await until(() => text("pending") === "false" && flashes.length > 0 && events.length > 0);
// A moment more, so a second dispatch would be seen too.
await wait(100);
seen.flashes = flashes;
seen.events = events;
seen.resumed = globalThis.e2eResumed === true;
seen.pendingAfter = text("pending");
fetch("/e2e/result", { method: "POST", body: JSON.stringify({ ...seen, errors: globalThis.e2eErrors ?? [] }) });
