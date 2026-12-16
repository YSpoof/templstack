// End-to-end driver of guarded_e2e_test.go, served as /e2e.js and put in
// every page the server answers as a document. The visitor is signed in
// (the test's server adds the cookie). It marks the end of each step at
// /e2e/mark, so the server counts the code module requests of each: the
// first document load of /; a second document load of /; a navigation in
// place to / again; one into /admin, whose page binds; then / and /admin
// again in place. It posts what it saw to /e2e/result.

const errors = [];
const consoleError = console.error;
console.error = (...args) => {
  errors.push(args.map(String).join(" "));
  consoleError(...args);
};
addEventListener("error", (e) => errors.push(`uncaught: ${e.message}`));

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};

// until waits up to ms for check to hold, and returns whether it did.
const until = async (check, ms = 10000) => {
  const start = performance.now();
  while (!check()) {
    if (performance.now() - start > ms) return false;
    await wait(25);
  }
  return true;
};

const ready = () => until(() => document.documentElement.getAttribute("data-templstack") === "ready");
const mark = (step) => fetch(`/e2e/mark?step=${step}`, { method: "POST" });

// go follows a link to path, as a visitor's click does, and waits until the
// page shows it.
const go = async (path) => {
  const link = document.createElement("a");
  link.href = path;
  document.body.append(link);
  link.click();
  return until(() => location.pathname + location.search === path && (path !== "/admin" || document.querySelector(".who")?.textContent === "ada"));
};

const step = sessionStorage.getItem("step") ?? "first";
await ready();
if (step === "first") {
  sessionStorage.setItem("step", "second");
  await mark("first");
  location.href = "/?second";
} else {
  const seen = { errors };
  await mark("second");
  seen.inside = await go("/?inside");
  await mark("inside");
  seen.entered = await go("/admin");
  // The page bound with the section's code: its button calls the procedure.
  document.querySelector("button.purge")?.click();
  seen.purged = await until(() => document.querySelector(".result")?.textContent === "purged by ada");
  await mark("entered");
  seen.again = (await go("/")) && (await go("/admin"));
  await mark("again");
  await fetch("/e2e/result", { method: "POST", body: JSON.stringify(seen) });
}
