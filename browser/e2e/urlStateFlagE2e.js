// End-to-end driver for a presence flag (urlstateflag_e2e_test.go): the
// dialog follows add in the address. On /flag?add= it closes the dialog,
// follows the link to ?add=, the link without the key, goes back and
// forward; on /flag it only looks. It writes what it saw into <pre id="e2e">.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};
const one = (selector) => document.querySelector(selector);
const until = async (check) => {
  for (let i = 0; i < 300 && !check(); i++) await wait(10);
  return check();
};
const modal = () => one("#dialog").open && one("#dialog").matches(":modal");
const shown = (search, open) => location.search === search && modal() === open;

const seen = {};
try {
  seen.ready = await e2eReady();
  await wait(50);
  seen.loaded = [location.search, modal()];
  if (location.search !== "") {
    window.e2eMarker = true;
    const start = history.length;
    one("#close").click();
    await until(() => shown("", false));
    seen.closed = [location.search, modal(), history.length - start];
    one("#add").click();
    await until(() => shown("?add=", true));
    seen.linked = [location.search, modal(), history.length - start];
    one("#away").click();
    await until(() => shown("", false));
    seen.away = [location.search, modal(), history.length - start];
    history.back();
    await until(() => shown("?add=", true));
    seen.back = [location.search, modal()];
    history.forward();
    await until(() => shown("", false));
    seen.forward = [location.search, modal()];
    seen.marker = window.e2eMarker === true;
  }
} catch (error) {
  seen.failure = String(error);
}
seen.consoleErrors = globalThis.e2eErrors;
const out = document.createElement("pre");
out.id = "e2e";
out.textContent = JSON.stringify(seen);
document.body.append(out);
