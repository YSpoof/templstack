// End-to-end driver of toasts_e2e_test.go, whose server puts it in the
// page's head: a flash on a stay adds a toast, a failed call adds the
// generic one, a toast goes by its button and another after its seconds; a
// redirect's flash is the destination's first state, and a stay's flash on
// that page joins it.
// The page has no script of its own: the stack is on.Flash's, on.Failure's
// and on.Interval's. It posts what it saw to /e2e/result.

const errors = [];
for (const level of ["error", "warn"]) {
  const original = console[level];
  console[level] = (...args) => {
    errors.push(`${level}: ${args.map(String).join(" ")}`);
    original(...args);
  };
}

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};

// e2eReady waits for the runtime as the drivers' e2eReady of package
// browser does (browser/e2e/navigate_e2e_test.go), which this page cannot
// reach: up to 20 seconds, for <html data-templstack="ready">.
const e2eReady = async () => {
  const start = performance.now();
  while (document.documentElement.dataset.templstack !== "ready") {
    if (performance.now() - start > 20000) return false;
    await wait(25);
  }
  return true;
};

const until = async (check, limit = 5000) => {
  const start = performance.now();
  while (!check() && performance.now() - start < limit) await wait(25);
  return Boolean(check());
};

const $ = (selector) => document.querySelector(selector);
// shown lists the toasts on screen as "kind: text".
const shown = () => [...document.querySelectorAll(".toasts li:not([hidden])")].map((li) => `${li.dataset.kind}: ${li.querySelector(".text").textContent}`);

const result = { ready: await e2eReady() };

// A flash on a stay: on.Flash adds the toast.
const form = $("form.note");
form.elements.Text.value = "milk";
$(".save").click();
await until(() => shown().length === 1);
result.afterStay = shown();

// A failed call: on.Failure adds the generic toast.
$(".break").click();
await until(() => shown().length === 2);
result.afterFailure = shown();

// The first goes by its button; the other after its seconds (8).
$(".toasts li:not([hidden]) .close").click();
await until(() => shown().length === 1);
result.afterClose = shown();
result.goneInTime = await until(() => shown().length === 0, 12000);

// A form redirects in place with a flash: the destination's stack shows it
// from ui.Flashed, its first state; then a stay's flash on that page comes
// through on.Flash, into the same stack.
$("form.publish").elements.Title.value = "Tea";
$(".publish-submit").click();
await until(() => shown().length === 1);
result.afterRedirect = shown();
$("form.note").elements.Text.value = "bread";
$(".save").click();
await until(() => shown().length === 2);
result.afterRedirectAndStay = shown();
result.errors = errors;

await fetch("/e2e/result", { method: "POST", body: JSON.stringify(result) });
