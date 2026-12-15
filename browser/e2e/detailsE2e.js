// End-to-end driver of details bindings (add-details-binding).
// details_e2e_test.go serves the page: a bound details with a text of its
// signal and a close button, a shard holding a bound details with a refresh
// button, and a named group of three. The driver clicks, records what the
// page shows and posts it to /e2e/result.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};

const until = async (check, tries = 300) => {
  for (let i = 0; i < tries && !check(); i++) await wait(10);
  return Boolean(check());
};

const one = (id) => document.getElementById(id);
const text = (id) => one(id).textContent;
const group = () => ["g0", "g1", "g2"].map((id) => one(id).open);

const seen = { ready: await e2eReady() };
try {
  seen.start = [one("panel").open, text("text")];
  one("summary").click();
  await until(() => text("text") === "true");
  seen.opened = [one("panel").open, text("text")];
  one("close").click();
  await until(() => text("text") === "false");
  seen.closed = [one("panel").open, text("text")];

  const inner = one("inner");
  one("innerSummary").click();
  await wait(100); // the toggle event, a task later
  seen.inner = [inner.open, text("stamp")];
  seen.refreshed = [];
  for (let i = 0; i < 3; i++) {
    const stamp = text("stamp");
    one("refresh").click();
    await until(() => text("stamp") !== stamp);
    await wait(100);
    seen.refreshed.push([one("inner") === inner, one("inner").open, text("stamp")]);
  }

  seen.group = [group(), text("group")];
  one("s1").click();
  await until(() => text("group") === "false true false");
  seen.second = [group(), text("group")];
  one("s2").click();
  await until(() => text("group") === "false false true");
  seen.third = [group(), text("group")];
} catch (error) {
  seen.error = String(error);
}
fetch("/e2e/result", { method: "POST", body: JSON.stringify({ ...seen, errors: globalThis.e2eErrors ?? [] }) });
