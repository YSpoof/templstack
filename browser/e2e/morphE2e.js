// End-to-end driver for shards updated in place. morph_e2e_test.go adds
// this script to its page; it types and clicks as a visitor would and
// writes what it saw into <pre id="e2e">.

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

// until waits for check to hold, as a shard answer arrives in its own time.
const until = async (check, what) => {
  for (let i = 0; i < 300; i++) {
    if (check()) return;
    await wait(10);
  }
  throw new Error(`timed out waiting for ${what}`);
};

// typeAt inserts text into field at its caret, as typing does: the value,
// the caret and the dirty flag change, then an input event fires.
const typeAt = (field, text) => {
  field.setRangeText(text, field.selectionStart, field.selectionEnd, "end");
  field.dispatchEvent(new Event("input", { bubbles: true }));
};

const firstRow = () => one("#rows li").dataset.templstackKey;
const caret = (field) => [field.selectionStart, field.selectionEnd];

const seen = {};
try {
  seen.ready = await e2eReady();
  seen.moveBefore = "moveBefore" in Element.prototype;
  seen.initialRows = one("#count").textContent;

  // Typing in the middle of a search field that sits inside its own
  // results shard, while the shard renders again for each change.
  const field = one("#query");
  field.focus();
  typeAt(field, "gol");
  await until(() => one("#count").dataset.query === "gol", "the render for gol");
  seen.insertHint = document.querySelector("#hint") !== null;
  seen.insertSameField = one("#query") === field;
  seen.insertFocused = document.activeElement === field;
  field.setSelectionRange(2, 2); // go|l
  typeAt(field, "x");
  await until(() => one("#count").dataset.query === "goxl", "the render for goxl");
  seen.searchRendered = one("#count").dataset.query;
  seen.searchSameField = one("#query") === field;
  seen.searchFocused = document.activeElement === field;
  seen.searchValue = field.value;
  seen.searchCaret = caret(field);

  // A row added above the row whose unbound note field has focus, in a
  // scrolled list. The button is clicked by script, which leaves focus.
  const list = one("#rows");
  const row = one('#rows li[data-templstack-key="c"]');
  const note = row.querySelector(".note");
  note.focus();
  typeAt(note, "milk");
  note.setSelectionRange(2, 2);
  list.scrollTop = 20;
  const scrolled = list.scrollTop;
  one("#add").click();
  await until(() => firstRow() === "new1", "the added row");
  seen.addFirstRow = firstRow();
  seen.addSameRow = one('#rows li[data-templstack-key="c"]') === row;
  seen.addFocused = document.activeElement === note;
  seen.addValue = note.value;
  seen.addCaret = caret(note);
  seen.scrollKept = scrolled > 0 && list.scrollTop >= scrolled;

  // The rows reversed: the focused row moves.
  note.setSelectionRange(1, 3);
  one("#reverse").click();
  await until(() => firstRow() === "g", "the reversed rows");
  seen.reverseFirstRow = firstRow();
  seen.reverseSameRow = one('#rows li[data-templstack-key="c"]') === row;
  seen.reverseFocused = document.activeElement === note;
  seen.reverseSelection = caret(note);
  seen.reverseValue = note.value;
  // Time for a script or a frame to load and run, which must not happen.
  await wait(300);
  seen.scriptsRan = globalThis.e2eRan ?? [];
  seen.frameRan = globalThis.e2eFrameRan === true;
} catch (error) {
  seen.failure = String(error);
}
seen.consoleErrors = globalThis.e2eErrors;

const out = document.createElement("pre");
out.id = "e2e";
out.textContent = JSON.stringify(seen);
document.body.append(out);
