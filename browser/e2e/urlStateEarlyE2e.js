// Real-time driver for URL state bound before the first element
// (urlstate_e2e_test.go): the button sets n, the effect written before
// <!DOCTYPE html> sets load from it, and the address must follow. It posts
// what it saw to /e2e/result.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};
const until = async (check) => {
  for (let i = 0; i < 300 && !check(); i++) await wait(10);
  return check();
};

const seen = { ready: await e2eReady() };
seen.before = location.search;
document.querySelector("#set").click();
await until(() => location.search === "?load=c1");
seen.after = location.search;
seen.consoleErrors = globalThis.e2eErrors;
await fetch("/e2e/result", { method: "POST", body: JSON.stringify(seen) });
