// End-to-end driver for selects a signal writes, whose options a block that
// reads that signal renders. boundRows_e2e_test.go adds this script to its
// page; it counts the version up, chooses options as a visitor would after
// the versions the page names, and writes what every select showed with each
// version, and what its signal's output did, before the choice, into
// <pre id="e2e">.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};
const one = (selector) => document.querySelector(selector);

// shown maps each select's id to the value of the option it shows, "-" for
// none.
const shown = () => Object.fromEntries(Array.from(document.querySelectorAll("select"), (select) => [select.id, select.selectedOptions[0]?.value ?? "-"]));

// signals maps the id of each select whose signal the page shows, in the output
// signal-ID, to that text.
const signals = () => Object.fromEntries(Array.from(document.querySelectorAll("output"), (output) => [output.id.replace("signal-", ""), output.textContent]));

const choose = (id, value) => {
  const select = one(`#${id}`);
  select.selectedIndex = Array.from(select.options).findIndex((option) => option.value === value);
  for (const type of ["input", "change"]) select.dispatchEvent(new Event(type, { bubbles: true }));
};

const next = async (version) => {
  one("#again").click();
  for (let i = 0; i < 300; i++) {
    if (one("#version").textContent === version) return;
    await wait(10);
  }
  throw new Error(`timed out waiting for version ${version}`);
};

const seen = { shown: [], signals: [] };
try {
  seen.ready = await e2eReady();
  // choices[version] maps ids to the value chosen once that version shows.
  const { versions, choices } = JSON.parse(one("#choices").textContent);
  for (let version = 0; version < versions; version++) {
    if (version > 0) await next(String(version));
    seen.shown.push(shown());
    seen.signals.push(signals());
    for (const [id, value] of Object.entries(choices[version] ?? {})) choose(id, value);
    await wait(20);
  }
} catch (error) {
  seen.failure = String(error);
}
seen.consoleErrors = globalThis.e2eErrors;

const out = document.createElement("pre");
out.id = "e2e";
out.textContent = JSON.stringify(seen);
document.body.append(out);
