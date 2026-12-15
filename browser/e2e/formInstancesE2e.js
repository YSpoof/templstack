// End-to-end driver of one form placed on three rows, each row its own
// instance (ui.Form.At). forminstances_e2e_test.go serves the page; the
// form's function answers once the driver posted /e2e/release. The driver
// submits row 2 with an empty title, then rows 1 and 3 at once, records
// which rows are busy while the answers wait and what each row shows after
// them, and posts it to /e2e/result.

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
const rows = (prefix) => ["1", "2", "3"].map((key) => text(prefix + key));
/** release opens the server's gate once it has seen arrived submissions. */
const release = (arrived) => fetch(`/e2e/release?after=${arrived}`, { method: "POST" });

const seen = { ready: await e2eReady() };

// Row 2 alone, its title emptied: only row 2 is busy, then only row 2
// shows the error.
document.getElementById("title2").value = "";
document.getElementById("send2").click();
await until(() => text("busy2") === "true");
await wait(50);
seen.busyWhileRow2 = rows("busy");
await release(1);
await until(() => text("busy2") === "false");
seen.afterRow2 = { busy: rows("busy"), errors: rows("err") };

// Rows 1 and 3 at once: the second is sent while the first is pending.
document.getElementById("send1").click();
document.getElementById("send3").click();
await until(() => text("busy1") === "true" && text("busy3") === "true");
seen.busyWhileBoth = rows("busy");
await release(3);
await until(() => text("busy1") === "false" && text("busy3") === "false");
seen.afterRows1And3 = { busy: rows("busy"), errors: rows("err") };

fetch("/e2e/result", { method: "POST", body: JSON.stringify({ ...seen, errors: globalThis.e2eErrors ?? [] }) });
