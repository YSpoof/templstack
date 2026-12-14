// End-to-end driver for the signal table against hostile content
// (add-signal-table). tableaudit_e2e_test.go adds this script to pages whose
// table holds texts that would end a comment, and to pages with a body end
// tag where it is none; it acts on the page and writes what it saw into
// <pre id="e2e">.

const wait = (ms) => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, ms);
  return promise;
};
const element = (id) => document.getElementById(id);
const text = (id) => element(id)?.textContent ?? null;

// comments returns the data of every comment of the document.
const comments = () => {
  const walker = document.createTreeWalker(document, NodeFilter.SHOW_COMMENT);
  const out = [];
  for (let node = walker.nextNode(); node !== null; node = walker.nextNode()) out.push(node.data);
  return out;
};
// tables counts the comments that hold a table, at their start or inside.
const tables = () => comments().filter((data) => data.includes("ts= ")).length;
// strangers counts the comments that are no marker of the framework.
const strangers = () => comments().filter((data) => !/^\/?ts[$!#^=]/.test(data)).length;
// elements names the elements of the body, in order.
const elements = () => Array.from(document.body.querySelectorAll("*"), (e) => e.localName).join(" ");
// asText counts the starts of a table in the text of the page's elements:
// those a template shows escaped, and a table that reached the page as text.
const asText = () => document.documentElement.textContent.split('{"s":[').length - 1;

const click = async (id) => {
  element(id).click();
  await wait(0);
};

const seen = {};
try {
  seen.ready = await e2eReady();
  seen.tables = tables();
  seen.asText = asText();
  seen.strangers = strangers();
  seen.elements = elements();
  seen.length = text("len");
  await click("grow");
  seen.grown = text("len");
  if (element("read") !== null) {
    await click("read");
    seen.out = text("out");
    await click("dread");
    seen.derived = text("out");
    seen.escaped = text("esc");
    seen.title = element("esc").title;
    seen.area = element("area").value;
    await click("sread");
    seen.shard = text("sout");
    await click("bump");
    for (let i = 0; i < 200 && text("q") === "0"; i++) await wait(50);
    seen.q = text("q");
    await click("sread");
    seen.shardAfter = text("sout");
    seen.tablesAfter = tables();
    seen.elementsAfter = elements();
    seen.strangersAfter = strangers();
  }
} catch (error) {
  seen.error = String(error);
}
seen.errors = globalThis.e2eErrors;
const out = document.createElement("pre");
out.id = "e2e";
out.textContent = JSON.stringify(seen);
document.body.append(out);
