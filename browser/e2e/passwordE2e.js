// End-to-end driver of a form whose password input no ui.Sensitive names
// (password_e2e_test.go). On the page it first loads, it submits in place
// with the password hunter2, which the server refuses (422), records where
// hunter2 still is and posts that to /e2e/inPlace, then types it again and
// posts the form as a document, without the runtime. On the 422 page that
// comes back it records the same and posts it to /e2e/result. hunter2 must
// be in no control, no table of the page, no history state and no stored
// snapshot.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};

const until = async (check, tries = 300) => {
  for (let i = 0; i < tries && !check(); i++) await wait(10);
  return Boolean(check());
};

const secret = "hunter2";

/** leaks lists the places that hold the password. */
const leaks = () => {
  const found = [];
  if (document.getElementById("password").value.includes(secret)) found.push("control");
  if (document.documentElement.outerHTML.includes(secret)) found.push("document");
  if (JSON.stringify(history.state ?? null).includes(secret)) found.push("history");
  for (const store of [sessionStorage, localStorage]) {
    for (let i = 0; i < store.length; i++) if ((store.getItem(store.key(i)) ?? "").includes(secret)) found.push("storage");
  }
  return found;
};

const ready = await e2eReady();
const form = document.getElementById("form");
if (!location.search.includes("_form=")) {
  document.getElementById("email").value = "a@b";
  document.getElementById("password").value = secret;
  document.getElementById("send").click();
  const shown = await until(() => document.getElementById("password").getAttribute("aria-invalid") === "true");
  await wait(50);
  await fetch("/e2e/inPlace", { method: "POST", body: JSON.stringify({ ready, shown, leaks: leaks(), errors: globalThis.e2eErrors ?? [] }) });
  document.getElementById("password").value = secret;
  form.submit(); // a document submission: the runtime sees no submit event
} else {
  const email = document.getElementById("email").value;
  fetch("/e2e/result", { method: "POST", body: JSON.stringify({ ready, email, leaks: leaks(), errors: globalThis.e2eErrors ?? [] }) });
}
