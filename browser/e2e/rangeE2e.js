// End-to-end driver for a string signal bound to a range input.
// range_e2e_test.go adds this script to its page; it acts on the page and
// writes what it saw into <pre id="e2e">. A range input corrects what is
// written to it: the signal must end equal to what the input shows.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};
const one = (selector) => document.querySelector(selector);
const text = (selector) => one(selector).textContent.trim();

const seen = {};
try {
  seen.ready = await e2eReady();
  seen.start = [one("#range").value, text("#shown")];
  for (const [name, button] of [["empty", "#empty"], ["past", "#past"], ["offStep", "#offStep"]]) {
    one(button).click();
    await wait(50);
    seen[name] = [one("#range").value, text("#shown")];
  }
} catch (error) {
  seen.error = String(error);
}
seen.errors = globalThis.e2eErrors;
const out = document.createElement("pre");
out.id = "e2e";
out.textContent = JSON.stringify(seen);
document.body.append(out);
