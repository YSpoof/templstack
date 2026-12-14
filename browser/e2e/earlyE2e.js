// End-to-end driver of early_e2e_test.go, on every page of /early/MODE/.
// At form it submits as soon as the runtime took the form, then clicks again
// (twice at once, once after the answer), long before
// navigate.js arrives (the server holds it until the function ran and the
// destination was requested); at hop it submits once
// the runtime is ready, to plain, a page without the runtime. The page the
// redirect ends on posts what it saw to /e2e/result: where it is, how many
// times the form's function ran, and every error of the tab's documents.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};

const [, , mode, page] = location.pathname.split("/");
const form = document.querySelector("form");

// report posts the result once the page settled: its load event, then a
// moment for a late error. loaded says whether this document was loaded
// for the destination, not shown in place.
const report = async (loaded) => {
  if (document.readyState !== "complete") {
    const { promise, resolve } = Promise.withResolvers();
    addEventListener("load", resolve, { once: true });
    await promise;
  }
  await wait(500);
  const runs = await (await fetch(`/e2e/runs?mode=${mode}`)).json();
  const seen = { path: location.pathname, document: loaded, runs, readyAtSubmit: sessionStorage.getItem("e2eReadyAtSubmit"), errors: globalThis.e2eErrors };
  await fetch("/e2e/result", { method: "POST", body: JSON.stringify(seen) });
};

// leaves waits up to 10 s for the destination in place; a document load
// ends this driver before, and the destination's reports.
const leaves = async (destination) => {
  for (let i = 0; i < 400 && location.pathname !== destination; i++) await wait(25);
  await report(false);
};

switch (page) {
  case "form": {
    // A script's submit event submits nothing by itself: once the runtime's
    // listener is there, it prevents the event and sends the form in place.
    for (let taken = false; !taken; ) {
      const event = new SubmitEvent("submit", { bubbles: true, cancelable: true });
      form.dispatchEvent(event);
      taken = event.defaultPrevented;
      if (!taken) await wait(2);
    }
    sessionStorage.setItem("e2eReadyAtSubmit", document.documentElement.dataset.templstack ?? "none");
    // A double click in the same task, then a click once the POST was
    // answered, while the destination takes a second: the submission is
    // pending until the page is left, so neither sends.
    const button = form.querySelector("button");
    button.click();
    button.click();
    const answered = () => performance.getEntriesByType("resource").some((entry) => entry.name.includes("_form="));
    while (!answered()) await wait(2);
    await wait(20);
    button.click();
    await leaves(`/early/${mode}/done`);
    break;
  }
  case "hop":
    await e2eReady();
    form.requestSubmit();
    await leaves(`/early/${mode}/plain`);
    break;
  default:
    await report(true);
}
