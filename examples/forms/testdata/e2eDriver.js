// End-to-end driver of forms_e2e_test.go, whose server puts it in the
// page's head: the dialog that stays, an error cleared on edit, Reset on
// reopening, the flash event and the toast on.Flash fills,
// and the flash after a redirect with JavaScript (in place) and without it
// (the browser posts the form itself). It posts what it saw to /e2e/result.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};

const until = async (check) => {
  for (let i = 0; i < 500 && !check(); i++) await wait(10);
  return Boolean(check());
};

const $ = (selector) => document.querySelector(selector);
const report = (result) => fetch("/e2e/result", { method: "POST", body: JSON.stringify(result) });
const shownFlash = () => $(".flash")?.textContent ?? null;
const flashAgain = async () => (await (await fetch("/")).text()).includes('class="flash');

// fillSignUp fills the sign-up form for name and returns it.
const fillSignUp = (name) => {
  const form = $('form input[name="Age"]').form;
  form.elements.Name.value = name;
  form.elements.Age.value = "42";
  form.elements["Address.City"].value = "Lisbon";
  form.elements.Terms.checked = true;
  return form;
};

// hoverWithFlash rests the pointer on a link with preload hover while a
// flash cookie waits: the prefetch gets 204 and leaves the cookie, the page
// stays; the click fetches the page again, which shows the flash once.
// Nothing is reported in the console or as templstack:error.
const hoverWithFlash = async () => {
  await until(() => document.documentElement.dataset.templstack === "ready");
  const reported = [];
  const consoleError = console.error;
  console.error = (...args) => (reported.push(String(args[0])), consoleError(...args));
  document.addEventListener("templstack:error", (e) => reported.push(`templstack:error ${e.detail?.kind}`));
  const fetched = () => performance.getEntriesByType("resource").filter((e) => e.name.endsWith("/?again"));
  const waiting = () => document.cookie.includes("flash=");
  // Outside development mode, as here, the cookie is __Host-flash; its
  // value is sealed by the server's process, which /e2e/flash hands out.
  const sealed = await (await fetch("/e2e/flash")).text();
  document.cookie = `__Host-flash=${sealed}; Path=/; Secure; SameSite=Lax`;
  const link = Object.assign(document.createElement("a"), { href: "/?again", textContent: "again" });
  link.dataset.templstackPreload = "hover";
  document.body.append(link);
  link.dispatchEvent(new PointerEvent("pointerover", { bubbles: true }));
  const prefetched = await until(() => fetched().length === 1);
  // responseStatus of Resource Timing: Chrome has it, which is the browser
  // of these tests; others may not.
  const seen = { prefetchStatus: prefetched ? fetched()[0].responseStatus : null, shownBefore: shownFlash(), waitingBefore: waiting() };
  link.click();
  await until(() => location.search === "?again" && shownFlash() === "Hovered");
  Object.assign(seen, { shownAfter: shownFlash(), fetches: fetched().length, waitingAfter: waiting(), reported });
  console.error = consoleError;
  return seen;
};

if (sessionStorage.getItem("e2eStep") === "document") {
  // The page the browser loaded after posting the sign-up form itself.
  sessionStorage.removeItem("e2eStep");
  const result = JSON.parse(sessionStorage.getItem("e2eResult"));
  result.documentFlash = shownFlash();
  result.documentFlashAgain = await flashAgain();
  result.prefetch = await hoverWithFlash();
  await report(result);
} else {
  const result = {};
  const flashes = [];
  const added = [];
  const input = () => $("dialog.add input[name=Name]");
  const error = () => $(".item-error").textContent;
  // The toast is on.Flash's, which runs after this listener; the page
  // shows its update a task later.
  document.addEventListener("templstack:flash", (e) => {
    const seen = { ...e.detail, bubbles: e.bubbles, cancelable: e.cancelable };
    flashes.push(seen);
    setTimeout(() => Object.assign(seen, { toast: $(".toast").textContent, toastHidden: $(".toast").hidden }), 0);
  });
  // The form is no longer pending when app:added comes; the button shows it
  // once the page's update is applied, a task later.
  window.addEventListener("app:added", (e) => {
    const seen = { detail: e.detail, flashesBefore: flashes.length, field: input().value };
    added.push(seen);
    setTimeout(() => (seen.disabledAfter = $(".add-submit").disabled), 0);
  });
  result.ready = await until(() => document.documentElement.dataset.templstack === "ready");

  // An error, cleared by typing in its field.
  $(".open").click();
  $(".add-submit").click();
  result.required = await until(() => error() === "is required, at most 40 characters");
  input().value = "T";
  input().dispatchEvent(new Event("input", { bubbles: true }));
  result.clearedOnEdit = await until(() => error() === "");

  // A stay: the dialog stays open, the field is reset, the list shows the
  // item, the flash and then the event arrive.
  input().value = "Tea";
  $(".add-submit").click();
  result.added = await until(() => added.length === 1);
  result.listed = await until(() => [...document.querySelectorAll(".items li")].some((li) => li.textContent === "Tea"));
  result.afterStay = { open: $("dialog.add").open, field: input().value, error: error(), url: location.pathname + location.search, history: history.length };

  // A refusal, then the dialog closed and opened again: Reset cleared the
  // error, the value stays.
  input().value = "Tea";
  $(".add-submit").click();
  result.duplicate = await until(() => error() === "is already on the list");
  $(".close").click();
  $(".open").click();
  const cleared = await until(() => error() === "");
  result.afterReopen = { open: $("dialog.add").open, field: input().value, cleared };
  $(".close").click();

  // Sign up in place: the redirect's flash is rendered by the page, once.
  fillSignUp("linus");
  $(".submit").click();
  result.inPlaceFlash = (await until(() => shownFlash() !== null)) ? shownFlash() : null;
  result.inPlaceFlashAgain = await flashAgain();
  result.flashes = flashes;
  result.addedEvents = added;

  // Sign up without the runtime: the browser posts the form and follows
  // the 303; this script runs again on the new page.
  sessionStorage.setItem("e2eResult", JSON.stringify(result));
  sessionStorage.setItem("e2eStep", "document");
  HTMLFormElement.prototype.submit.call(fillSignUp("grace"));
}
