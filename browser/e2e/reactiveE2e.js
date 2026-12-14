// End-to-end driver for reactivity. reactive_e2e_test.go adds this script to
// its page; it uses the page like a person would and writes what it saw into
// <pre id="e2e">.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};

const one = (selector) => {
  const element = document.querySelector(selector);
  if (!element) throw new Error(`no element for ${selector}`);
  return element;
};
const text = (selector) => one(selector).textContent.trim();

// click clicks and waits for the bindings, which update in a microtask.
const click = async (selector) => {
  one(selector).click();
  await wait(0);
};

const type = async (selector, value) => {
  const input = one(selector);
  input.focus();
  input.value = value;
  input.dispatchEvent(new Event("input", { bubbles: true }));
  await wait(0);
  input.blur();
};

const seen = {};
try {
  seen.ready = await e2eReady();

  // A computed, a class toggle and an effect, all from one signal.
  seen.doubleInitial = text("#double");
  seen.cInitial = text("#cOnly");
  seen.cPlusDoubleInitial = text("#cPlusDouble");
  seen.oddInitial = one("#odd").classList.contains("odd");
  seen.changesInitial = text("#changes");
  await click("#plus");
  seen.doubleAfterOne = text("#double");
  seen.oddAfterOne = one("#odd").classList.contains("odd");
  seen.classAfterOne = one("#odd").className;
  seen.changesAfterOne = text("#changes");
  await click("#plus");
  seen.doubleAfterTwo = text("#double");
  seen.cAfterTwo = text("#cOnly");
  seen.cPlusDoubleAfterTwo = text("#cPlusDouble");
  seen.oddAfterTwo = one("#odd").classList.contains("odd");
  seen.changesAfterTwo = text("#changes");

  // A checkbox bound to a signal that a style toggle reads.
  seen.colorInitial = one("#styled").style.getPropertyValue("color");
  await click("#flag");
  seen.colorChecked = one("#styled").style.getPropertyValue("color");
  await click("#flag");
  seen.colorUnchecked = one("#styled").style.getPropertyValue("color");
  seen.changesAfterFlag = text("#changes");

  // A number field: valid text updates the signal, invalid text does not.
  await type("#num", "2.25");
  seen.numAfterTyping = text("#numText");
  await type("#num", "");
  seen.numAfterInvalid = text("#numText");

  // The select follows its signal at start, not its selected option.
  seen.pickValue = one("#pick").value;
  seen.pickSelected = [...one("#pick").options].map((o) => o.selected);

  // A checkbox whose clicks the page cancels: programmatic and user-like.
  const guarded = one("#guarded");
  const cancel = (event) => event.preventDefault();
  guarded.addEventListener("click", cancel);
  guarded.click();
  await wait(20);
  seen.guardedAfterClick = [guarded.checked, text("#guardedText")];
  guarded.dispatchEvent(new MouseEvent("click", { bubbles: true, cancelable: true }));
  await wait(20);
  seen.guardedAfterUserClick = [guarded.checked, text("#guardedText")];
  guarded.removeEventListener("click", cancel);
  guarded.click();
  await wait(20);
  seen.guardedAfterLetThrough = [guarded.checked, text("#guardedText")];

  // A custom event, dispatched by a script of the page.
  one("#custom").dispatchEvent(new CustomEvent("my:event"));
  one("#custom").dispatchEvent(new CustomEvent("my:event", { bubbles: true }));
  await wait(0);
  seen.customEvents = text("#custom");

  // A handler before the two-way binding sees the typed text.
  await type("#named", "ann");
  seen.echoAfterTyping = text("#echo");

  // A radio group.
  await click("#rb");
  seen.choiceAfterB = text("#choice");
  seen.raChecked = one("#ra").checked;
  seen.rbChecked = one("#rb").checked;

  // A procedure whose pending state disables its button.
  seen.disabledInitially = one("#call").disabled;
  one("#call").click();
  await null; // the bindings' update runs in the microtask before this
  seen.disabledWhileCalling = one("#call").disabled;
  for (let i = 0; i < 300 && text("#result") !== "42"; i++) await wait(10);
  await wait(0);
  seen.result = text("#result");
  seen.disabledAfter = one("#call").disabled;
  seen.failed = text("#failed");

  // A slice of structs, a derived sum of one field, and a handler that
  // replaces the slice with a longer one.
  seen.pointsInitial = text("#points");
  seen.todosInitial = text("#todoCount");
  await click("#addTodo");
  seen.pointsAfterAdd = text("#points");
  seen.todosAfterAdd = text("#todoCount");
  await click("#addTodo");
  seen.pointsAfterTwo = text("#points");
  seen.todosAfterTwo = text("#todoCount");

  // A style value the rules refuse leaves the style as rendered.
  await click("#unsafeStyle");
  seen.backgroundAfterRefusal = one("#background").style.getPropertyValue("background-color");

  // A forged marker without the page's token is not bound.
  const doubleBefore = text("#double");
  const changesBefore = text("#changes");
  await click("#forged");
  seen.forgedDidNothing = text("#double") === doubleBefore && text("#changes") === changesBefore;
  // The forged comment marker was not bound: its text stays as written,
  // although the value it names changed many times.
  seen.forgedTextUntouched = text("#forgedText") === "forged";
} catch (error) {
  seen.failure = String(error);
}
seen.consoleErrors = globalThis.e2eErrors;

const out = document.createElement("pre");
out.id = "e2e";
out.textContent = JSON.stringify(seen);
document.body.append(out);
