// End-to-end driver of forms_e2e_test.go, whose server puts it in the
// page's head: the dialog that stays, an error cleared on edit, Reset on
// reopening, the flash event and the toast on.Flash fills, the aria
// attributes of signUp.Field in place, the password's lasting hint and the
// sensitive password,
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
  form.elements.Newsletter.value = "true";
  form.elements["Address.City"].value = "Lisbon";
  form.elements.Password.value = "correct horse";
  form.elements.Terms.checked = true;
  return form;
};

// aria returns the aria attributes signUp.Field writes on control.
const aria = (control) => [control.getAttribute("aria-invalid"), control.getAttribute("aria-describedby")];

// fieldHelper submits the sign-up in place with an error on Name: Name is
// marked invalid and described by its error element, the sensitive
// password is emptied, the explicit City keeps what was typed. Typing in
// Name clears the marks; with Name fixed and Age wrong, the next answer
// marks Age and leaves Name alone.
const fieldHelper = async () => {
  const form = fillSignUp("");
  const { Name: name, Age: age } = form.elements;
  $(".submit").click();
  await until(() => $(".name-error").textContent !== "" && !$(".submit").disabled);
  const seen = {
    invalid: name.getAttribute("aria-invalid"),
    described: document.getElementById(name.getAttribute("aria-describedby"))?.textContent ?? null,
    password: form.elements.Password.value,
    city: form.elements["Address.City"].value,
  };
  name.value = "linus";
  name.dispatchEvent(new Event("input", { bubbles: true }));
  await until(() => aria(name)[0] === null);
  seen.afterEdit = aria(name);
  age.value = "5";
  $(".submit").click();
  await until(() => $(".age-error").textContent !== "" && !$(".submit").disabled);
  seen.afterFix = { name: aria(name), age: age.getAttribute("aria-invalid") };
  return seen;
};

// passwordHint reads the aria attributes of the password, which ui.DescribedBy
// gives a hint: the hint's id alone at first; a short password fails in
// place and the error's id follows the hint; a valid one with another field
// wrong takes the error's id away, the hint stays.
const passwordHint = async () => {
  const form = fillSignUp("linus");
  const { Password: password, Age: age } = form.elements;
  const seen = { before: aria(password) };
  password.value = "short";
  $(".submit").click();
  await until(() => $(".password-error").textContent !== "" && !$(".submit").disabled);
  seen.failed = aria(password);
  password.value = "correct horse";
  age.value = "5";
  $(".submit").click();
  await until(() => $(".age-error").textContent !== "" && $(".password-error").textContent === "" && !$(".submit").disabled);
  seen.corrected = aria(password);
  return seen;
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

// documentEdit reads, on the page a failed document submission rendered
// with the runtime running, the error of Name and its aria-invalid, then
// types in Name: both clear as after a 422 in place.
const documentEdit = async () => {
  await until(() => document.documentElement.dataset.templstack === "ready");
  const name = $('form input[name="Age"]').form.elements.Name;
  const read = () => ({ error: $(".name-error").textContent, invalid: name.getAttribute("aria-invalid") });
  const seen = { before: read() };
  name.value = "linus";
  name.dispatchEvent(new Event("input", { bubbles: true }));
  await until(() => read().error === "");
  seen.after = read();
  return seen;
};

if (sessionStorage.getItem("e2eStep") === "document422") {
  // The page a failed document submission rendered: then sign up as a
  // document.
  const result = JSON.parse(sessionStorage.getItem("e2eResult"));
  result.documentEdit = await documentEdit();
  sessionStorage.setItem("e2eResult", JSON.stringify(result));
  sessionStorage.setItem("e2eStep", "document");
  HTMLFormElement.prototype.submit.call(fillSignUp("grace"));
} else if (sessionStorage.getItem("e2eStep") === "document") {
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
  // item, the flash and then the event arrive; the list's new content came
  // with the stay (ui.Refreshes): one POST.
  const posts = async () => Number(await (await fetch("/e2e/posts")).text());
  const before = await posts();
  input().value = "Tea";
  $(".add-submit").click();
  result.added = await until(() => added.length === 1);
  result.listed = await until(() => [...document.querySelectorAll(".items li")].some((li) => li.textContent === "Tea"));
  await wait(100);
  result.addPosts = (await posts()) - before;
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

  result.passwordHint = await passwordHint();
  result.fieldHelper = await fieldHelper();

  // Sign up in place: the redirect's flash is rendered by the page, once.
  fillSignUp("linus");
  $(".submit").click();
  result.inPlaceFlash = (await until(() => shownFlash() !== null)) ? shownFlash() : null;
  result.inPlaceFlashAgain = await flashAgain();
  result.flashes = flashes;
  result.addedEvents = added;

  // Sign up without the runtime, failing first: the browser posts the form
  // and gets the page with status 422; this script runs again there.
  sessionStorage.setItem("e2eResult", JSON.stringify(result));
  sessionStorage.setItem("e2eStep", "document422");
  HTMLFormElement.prototype.submit.call(fillSignUp(""));
}
