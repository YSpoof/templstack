// End-to-end driver of a form inside a shard rendered again while the form
// is being sent. formshard_e2e_test.go serves the page; its form's function
// answers once the driver posted /e2e/sampled. The driver submits, renders
// the shard again, then records what the new content's pending text shows
// while the one outside the shard reads true, and posts it to /e2e/result.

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

const seen = { ready: await e2eReady() };
document.getElementById("send").click();
await until(() => text("outside") === "true");
seen.pendingBefore = text("inside");
const stamp = text("stamp");
document.getElementById("refresh").click();
seen.rendered = await until(() => text("stamp") !== stamp);
// The server holds the answer until the samples were taken.
const shown = new Set();
for (let i = 0; i < 10; i++) {
  shown.add(text("inside"));
  await wait(10);
}
seen.outsideWhileSampled = text("outside");
await fetch("/e2e/sampled", { method: "POST" });
while (text("outside") === "true") {
  shown.add(text("inside"));
  await wait(10);
}
seen.insideWhilePending = [...shown];
seen.insideAfter = text("inside");
fetch("/e2e/result", { method: "POST", body: JSON.stringify({ ...seen, errors: globalThis.e2eErrors ?? [] }) });
