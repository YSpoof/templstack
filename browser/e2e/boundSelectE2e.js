// End-to-end driver for selects a signal writes. boundSelect_e2e_test.go
// adds this script to its page; it has the blocks and shards render again
// twice, chooses nothing, and writes what every select then shows, and what
// the selects bound one way showed as served and as the page started, into
// <pre id="e2e">.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};
const one = (selector) => document.querySelector(selector);

// ofSelects maps the id of each select of doc that matches selector to
// read(select).
const ofSelects = (read, selector = "select", doc = document) => Object.fromEntries(Array.from(doc.querySelectorAll(selector), (select) => [select.id, read(select)]));

const shardsInside = ["#shardInside", "#markGone", "#otherMarked", "#arrives", "#arrivesMarked"];

// renderAgain counts up and waits for the shards' answers.
const renderAgain = async (count) => {
  one("#again").click();
  for (let i = 0; i < 300; i++) {
    if (one("#count").textContent === count && shardsInside.every((select) => one(select).options.length === 3)) {
      await wait(50);
      return;
    }
    await wait(10);
  }
  throw new Error(`timed out waiting for render ${count}`);
};

const seen = {};
try {
  const showing = (select) => select.selectedOptions[0]?.value ?? null;
  const served = new DOMParser().parseFromString(await (await fetch("/")).text(), "text/html");
  seen.served = ofSelects(showing, "[id^=oneWay]", served);
  seen.ready = await e2eReady();
  seen.started = ofSelects(showing, "[id^=oneWay]");
  seen.stored = Array.from(document.querySelectorAll("[id^=oneWayStored]"), (select) => select.getAttribute("value"));
  await renderAgain("1");
  await renderAgain("2");
  seen.options = ofSelects((select) => Array.from(select.options, (option) => option.value).join(" "));
  seen.shown = ofSelects((select) => select.value);
  seen.signals = Array.from(document.querySelectorAll(".signal"), (el) => el.textContent);
} catch (error) {
  seen.failure = String(error);
}
seen.consoleErrors = globalThis.e2eErrors;

const out = document.createElement("pre");
out.id = "e2e";
out.textContent = JSON.stringify(seen);
document.body.append(out);
