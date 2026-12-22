// End-to-end driver of a layout's form declared with ui.Action("/").
// formaction_e2e_test.go serves the page, another page or a not-found
// one. The driver submits a refused value, records the error shown at the
// field, submits an accepted one, waits for the stay to clear the error,
// and posts what it saw, with the addresses the server got the POSTs at, to
// /e2e/result.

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
const email = document.getElementById("email");

const seen = { ready: await e2eReady(), page: location.pathname };
email.value = "bad";
document.getElementById("send").click();
await until(() => text("error") === "is bad");
seen.error = text("error");
// Set without an input event: an edit would clear the error itself.
email.value = "ok";
document.getElementById("send").click();
seen.cleared = await until(() => text("error") === "");
seen.pathAfter = location.pathname;
seen.posts = await (await fetch("/e2e/posts")).json();
fetch("/e2e/result", { method: "POST", body: JSON.stringify({ ...seen, errors: globalThis.e2eErrors ?? [] }) });
