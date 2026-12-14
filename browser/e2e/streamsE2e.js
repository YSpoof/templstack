// End-to-end driver for streams. streams_e2e_test.go adds this script to
// page A; it starts a stream, waits for its rows, follows the link to page B
// in place and asks the server whether the stream was aborted. It writes
// what it saw into <pre id="e2e">.
//
// Headless Chrome's virtual time holds timers back while a fetch is under
// way, and the stream is one until it is aborted: so the driver waits on
// mutations of the page, never on a timer, once the stream started.

// mutation resolves once ok() holds, checked at each change of the page.
const mutation = (ok) => {
  const { promise, resolve } = Promise.withResolvers();
  const observer = new MutationObserver(() => {
    if (!ok()) return;
    observer.disconnect();
    resolve();
  });
  observer.observe(document.documentElement, { subtree: true, childList: true, characterData: true, attributes: true });
  if (ok()) {
    observer.disconnect();
    resolve();
  }
  return promise;
};

const text = (selector) => document.querySelector(selector)?.textContent ?? null;

const seen = {};
try {
  seen.ready = await e2eReady();
  globalThis.e2eSameDocument = true;

  document.querySelector("#start").click();
  await mutation(() => text("#rows") === "|r1|r2|r3");
  seen.rows = text("#rows");

  document.querySelector("#toB").click();
  await mutation(() => text("#b") !== null);
  seen.inPlace = globalThis.e2eSameDocument === true && text("#rows") === null;
  seen.aborted = await (await fetch("/e2e/streamAborted")).text();
} catch (error) {
  seen.failure = String(error);
}
seen.errors = globalThis.e2eErrors;
const out = document.createElement("pre");
out.id = "e2e";
out.textContent = JSON.stringify(seen);
document.body.append(out);
