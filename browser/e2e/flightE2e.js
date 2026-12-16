// End-to-end driver of a handler inside the shard its procedure refreshes
// in one round trip (ui.Refreshes). flight_e2e_test.go serves the page. The
// driver clicks the button inside the list and records the signals the
// handler set outside it, the list's new content and the server's calls,
// then posts them to /e2e/result.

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
seen.stamp = text("stamp");
document.getElementById("toggle").click();
seen.rendered = await until(() => text("stamp") !== seen.stamp);
await until(() => text("after") === "true");
seen.msg = text("msg");
seen.done = text("done");
seen.after = text("after");
seen.calls = await (await fetch("/e2e/calls")).json();
fetch("/e2e/result", { method: "POST", body: JSON.stringify({ ...seen, errors: globalThis.e2eErrors ?? [] }) });
