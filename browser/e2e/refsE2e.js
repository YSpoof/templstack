// End-to-end driver for element references. refs_e2e_test.go adds this
// script to its page; it acts on the page and writes what it saw into
// <pre id="e2e">.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};
const one = (selector) => document.querySelector(selector);

const seen = {};
try {
  seen.ready = await e2eReady();

  one("#edit").click();
  await wait(0);
  seen.focused = document.activeElement?.id ?? "";
  seen.selected = one("#field").selectionStart === 0 && one("#field").selectionEnd === one("#field").value.length;

  one("#open").click();
  await wait(0);
  seen.modal = one("#dialog").open && one("#dialog").matches(":modal");
  one("#close").click();
  await wait(0);
  seen.closed = !one("#dialog").open;

  // A method the element lacks does nothing.
  one("#wrong").click();
  await wait(0);
  seen.stillHere = location.pathname;

  // An id no element has: no error, and the focus stays where it was.
  one("#field").focus();
  one("#missing").click();
  await wait(0);
  seen.byIDMissing = document.activeElement?.id ?? "";
} catch (error) {
  seen.error = String(error);
}
seen.errors = globalThis.e2eErrors;
const out = document.createElement("pre");
out.id = "e2e";
out.textContent = JSON.stringify(seen);
document.body.append(out);
