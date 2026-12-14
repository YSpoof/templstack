// End-to-end driver for the debug list. debug_e2e_test.go adds this script
// to its pages; it reads the list, clicks, reads it again and writes what
// it saw into <pre id="e2e">.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};
const list = () => document.querySelector(".templstack-debug");

const seen = {};
try {
  seen.ready = await e2eReady();
  for (let i = 0; i < 100 && list().textContent === ""; i++) await wait(10);
  seen.before = list().textContent;
  document.querySelector("#plus").click();
  await wait(50);
  seen.after = list().textContent;
  seen.elements = list().children.length;
} catch (error) {
  seen.error = String(error);
}
seen.errors = globalThis.e2eErrors;
const out = document.createElement("pre");
out.id = "e2e";
out.textContent = JSON.stringify(seen);
document.body.append(out);
