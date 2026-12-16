// End-to-end driver for the browser abilities of handlers.
// abilities_e2e_test.go adds this script to its page; it acts on the page
// and writes what it saw into <pre id="e2e">.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};
const one = (selector) => document.querySelector(selector);
const texts = (...ids) => ids.map((id) => one(`#${id}`).textContent);

const seen = {};
try {
  seen.ready = await e2eReady();

  // on.Toggle: e.Open() is true when shown, false when hidden.
  one("#tip").showPopover();
  await wait(50);
  seen.toggleShown = texts("opens", "closes");
  one("#tip").hidePopover();
  await wait(50);
  seen.toggleHidden = texts("opens", "closes");

  // ui.CopyText: one branch runs, once.
  one("#copy").click();
  for (let i = 0; i < 400 && texts("copied", "copyFailed").join(" ") === "0 0"; i++) await wait(50);
  await wait(100);
  const [copied, failed] = texts("copied", "copyFailed");
  seen.copyOneBranch = [copied, failed].sort().join(" ") === "0 1";

  // ui.After: shown for 2.5 seconds; a second click at 2 seconds restarts
  // the delay, so it is still shown at 3 seconds and gone at 5.
  one("#check").click();
  await wait(0);
  seen.afterShown = one("#shown").textContent;
  await wait(2000);
  seen.afterStill = one("#shown").textContent;
  one("#check").click();
  await wait(1000);
  seen.afterRestarted = one("#shown").textContent;
  await wait(2000);
  seen.afterReverted = one("#shown").textContent;
} catch (error) {
  seen.error = String(error);
}
seen.errors = globalThis.e2eErrors;
const out = document.createElement("pre");
out.id = "e2e";
out.textContent = JSON.stringify(seen);
document.body.append(out);
