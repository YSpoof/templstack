// End-to-end driver for field bindings (add-bind-field).
// bindfield_e2e_test.go adds this script to a page whose inputs are bound to
// two fields of one struct signal; it types into each and writes what it
// saw into <pre id="e2e">.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};
const one = (id) => document.getElementById(id);
const text = (id) => one(id).textContent.trim();

// type sets the input's text as typing would and waits for the shard's
// answer.
const type = async (id, value) => {
  const echo = text("echo");
  one(id).value = value;
  one(id).dispatchEvent(new Event("input", { bubbles: true }));
  for (let i = 0; i < 200 && text("echo") === echo; i++) await wait(50);
  return [text("text"), text("echo")];
};

const seen = {};
try {
  seen.ready = await e2eReady();
  seen.start = [one("model").value, one("year").value, text("text"), text("echo")];
  seen.model = await type("model", "Polo");
  seen.year = await type("year", "2021");
  await wait(500);
  seen.later = text("echo");
} catch (error) {
  seen.error = String(error);
}
seen.errors = globalThis.e2eErrors;
const out = document.createElement("pre");
out.id = "e2e";
out.textContent = JSON.stringify(seen);
document.body.append(out);
