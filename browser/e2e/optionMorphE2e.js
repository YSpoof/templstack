// End-to-end driver for selects in a shard updated in place.
// optionMorph_e2e_test.go adds this script to its page; it chooses options as
// a visitor would, has the shard render again twice and writes what every
// select then shows, and what the last answer loaded as a page shows, into
// <pre id="e2e">.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};
const one = (selector) => document.querySelector(selector);

const chosen = (select) => {
  for (const type of ["input", "change"]) select.dispatchEvent(new Event(type, { bubbles: true }));
};

// choose selects the options of values, in a single select one after the
// other, and fires what a choice fires. A single select is given its index,
// as a pick gives it: only the picked options were then set by the visitor.
const choose = (select, values) => {
  if (select.multiple) {
    for (const option of select.options) option.selected = values.includes(option.value);
    chosen(select);
    return;
  }
  for (const value of values) {
    select.selectedIndex = Array.from(select.options).findIndex((option) => option.value === value);
    chosen(select);
  }
};

// shown returns what every select under root shows, by id.
const shown = (root) => Object.fromEntries(Array.from(root.querySelectorAll("select"), (select) => [select.id, Array.from(select.selectedOptions, (option) => option.value).join(" ")]));

const renderAgain = async (version) => {
  one("#again").click();
  for (let i = 0; i < 300; i++) {
    if (one("#version").textContent === version) return;
    await wait(10);
  }
  throw new Error(`timed out waiting for render ${version}`);
};

const seen = {};
try {
  seen.ready = await e2eReady();
  for (const [id, values] of Object.entries(JSON.parse(one("#choices").textContent))) choose(one(`#${id}`), values);
  const records = [];
  const observer = new MutationObserver((list) => records.push(...list));
  observer.observe(one("#shard"), { attributes: true, subtree: true });
  await renderAgain("1");
  await renderAgain("2");
  records.push(...observer.takeRecords());
  seen.written = {};
  for (const { target, attributeName } of records) {
    const id = target.closest("select")?.id;
    if (id !== undefined) (seen.written[id] ??= []).push(attributeName);
  }
  seen.marks = Object.fromEntries(Array.from(document.querySelectorAll("#shard select"), (select) => [select.id, select.innerHTML]));
  seen.shown = shown(one("#shard"));
  seen.loaded = shown(new DOMParser().parseFromString(await (await fetch("/e2e/last")).text(), "text/html"));
} catch (error) {
  seen.failure = String(error);
}
seen.consoleErrors = globalThis.e2eErrors;

const out = document.createElement("pre");
out.id = "e2e";
out.textContent = JSON.stringify(seen);
document.body.append(out);
