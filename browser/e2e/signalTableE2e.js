// End-to-end driver for the signal table (add-signal-table).
// signaltable_e2e_test.go adds this script to a page whose table holds
// several megabytes, and whose shard's answer does too; it acts on the page
// and writes what it saw into <pre id="e2e">.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};
const text = (id) => document.getElementById(id).textContent;

// tables counts the ts= comments left in the document.
const tables = () => {
  const walker = document.createTreeWalker(document, NodeFilter.SHOW_COMMENT);
  let count = 0;
  for (let node = walker.nextNode(); node !== null; node = walker.nextNode()) if (node.data.startsWith("ts=")) count++;
  return count;
};

const seen = {};
try {
  seen.ready = await e2eReady();
  seen.length = text("len");
  seen.blob = text("blob");
  seen.tablesAtLoad = tables();
  document.getElementById("grow").click();
  await wait(0);
  seen.grown = text("len");
  document.getElementById("bump").click();
  for (let i = 0; i < 200 && text("blob") === seen.blob; i++) await wait(50);
  seen.blobAfter = text("blob");
  seen.again = text("again");
  seen.tablesAfter = tables();
} catch (error) {
  seen.error = String(error);
}
seen.errors = globalThis.e2eErrors;
const out = document.createElement("pre");
out.id = "e2e";
out.textContent = JSON.stringify(seen);
document.body.append(out);
