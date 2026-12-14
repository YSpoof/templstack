// End-to-end driver for the mount trigger. mount_e2e_test.go adds this
// script to its page; it clicks as a visitor would, notes where focus is
// after each render of the shard and posts what it saw to /e2e/result.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};

// until waits up to 5 seconds for check to hold, as a shard answer arrives
// in its own time.
const until = async (check, what) => {
  const start = performance.now();
  while (!check()) {
    if (performance.now() - start > 5000) throw new Error(`timed out waiting for ${what}`);
    await wait(10);
  }
};

const state = () => document.querySelector("#state").dataset;
const focused = () => document.activeElement?.id ?? "";

// render clicks the button id and waits until the shard shows the argument
// name at value. The mount handlers run in a microtask of the task that
// swapped the content, so they have run when the poll, a later task, sees it.
const render = async (id, name, value) => {
  document.getElementById(id).click();
  await until(() => state()[name] === String(value), `${name} ${value}`);
};

const seen = {};
try {
  seen.ready = await e2eReady();
  await until(() => focused() === "hr1", "the first row's focus");
  seen.afterBind = focused();

  await render("add", "rows", 2);
  seen.afterAdd = focused();

  // Renders that keep every row: focus stays in the field.
  seen.afterAgain = [];
  for (let i = 1; i <= 3; i++) {
    document.getElementById("other").focus();
    await render("again", "again", i);
    seen.afterAgain.push(focused());
  }

  await render("add", "rows", 3);
  seen.afterAddAgain = focused();

  document.getElementById("other").focus();
  await render("again", "again", 4);
  seen.afterLast = focused();
  seen.mounts = globalThis.e2eMounts ?? [];
} catch (error) {
  seen.failure = String(error);
}
seen.errors = globalThis.e2eErrors;
await fetch("/e2e/result", { method: "POST", body: JSON.stringify(seen) });
