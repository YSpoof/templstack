// End-to-end driver for handler and binding options. options_e2e_test.go
// adds this script to its page; it acts on the page and writes what it saw
// into <pre id="e2e">.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};
const one = (selector) => document.querySelector(selector);
const text = (selector) => one(selector).textContent.trim();
const typeInto = (selector, value) => {
  const input = one(selector);
  input.focus();
  input.value = value;
  input.dispatchEvent(new Event("input", { bubbles: true }));
};
const key = (target, init) => {
  const event = new KeyboardEvent("keydown", { bubbles: true, cancelable: true, ...init });
  target.dispatchEvent(event);
  return event.defaultPrevented;
};

const seen = {};
try {
  seen.ready = await e2eReady();

  // Debounce: the field shows the typing, the signal waits.
  for (const value of ["a", "ab", "abc"]) {
    typeInto("#search", value);
    await wait(50);
  }
  seen.searchWhileTyping = text("#q");
  await wait(400);
  seen.searchAfter = text("#q");
  // Enter on the same field: its handler reads what was just typed.
  typeInto("#search", "abcd");
  seen.enterPrevented = key(one("#search"), { key: "Enter" });
  await wait(0);
  seen.echo = text("#echo");

  // Keys and prevent on the window: only ctrl+k.
  seen.plainKPrevented = key(document.body, { key: "k" });
  seen.ctrlKPrevented = key(document.body, { key: "k", ctrlKey: true });
  seen.ctrlShiftKPrevented = key(document.body, { key: "K", ctrlKey: true, shiftKey: true });
  await wait(0);
  seen.shortcuts = text("#shortcuts");

  // Outside: a click in the menu does nothing, one elsewhere closes it; a
  // hidden menu does not react.
  one("#item").click();
  await wait(0);
  seen.outsideAfterInside = text("#outside");
  one("#elsewhere").click();
  await wait(0);
  seen.outsideAfterElsewhere = text("#outside");
  one("#menu").hidden = true;
  one("#elsewhere").click();
  await wait(0);
  seen.outsideWhileHidden = text("#outside");

  // A lazy field's form submit: the submit handler reads the typed text.
  typeInto("#lazy", "typed");
  await wait(0);
  seen.lazyBeforeSubmit = text("#lazyText");
  one("#form").requestSubmit();
  await wait(0);
  seen.submitted = text("#submitted");
  seen.stillHere = location.pathname;
} catch (error) {
  seen.error = String(error);
}
seen.errors = globalThis.e2eErrors;
const out = document.createElement("pre");
out.id = "e2e";
out.textContent = JSON.stringify(seen);
document.body.append(out);
