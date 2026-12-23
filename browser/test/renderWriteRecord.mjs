// The page of a record for the tests of a render key's write
// (urlState.renderWrite{Snapshot,Choice,Script}): page names the record; a
// snapshot, body, the server seeds with it; a draft of a State that starts
// again with each record; a leave guard on 0:41; a Save (id store) that logs
// what it would send, and an autosave, an effect that logs the key. Its
// visitor acts through visit, whose events reach the document first, as in a
// browser.
import { h, comment, on } from "./fakeDom.mjs";
import { log, settle, table } from "./navigateRegionFake.mjs";
import { open } from "./renderWriteFake.mjs";

// e2.16: a Save of the record on screen.
table.e2[16] = [(page, body, draft) => () => void log.push(`save ${page.get()} ${body.get()} ${draft.get()}`), "sss"];
// e2.17: moves, calls and moves on.
table.e2[17] = [(page, q, proc) => async () => {
  page.set(2n);
  await proc.call();
  q.set("z");
}, "ssp"];
// e2.18: on.Input or on.Change of a number box, page.Set(atoi(e.Value())).
table.e2[18] = [(page) => (e) => /^\d+$/.test(e.value()) && page.set(BigInt(e.value())), "s"];
// e2.19: a click that sets the text key to abc.
table.e2[19] = [(q) => () => q.set("abc"), "s"];

/** record returns the page's own nodes; body(params) is what the server seeds the snapshot with, more nodes and entries of the test's. */
export const record = ({ body = (params) => `body ${params.get("page") ?? "1"}`, nodes = () => [], entries = () => [] } = {}) => (params) => ({
  nodes: [
    h("input", { id: "body", value: body(params), "data-ts-model": '[["0:31"]]' }),
    h("input", { id: "draft", value: "", "data-ts-model": '[["0:40"]]' }),
    h("form", { "data-ts-e2.4": `g leave ${JSON.stringify([["0:41"], "Leave?"])}` }),
    h("button", { id: "store", ...on("click", "e2.16", [["0:4"], ["0:31"], ["0:40"]]) }),
    comment(`ts! e2.8 e2.10 ${JSON.stringify([[["0:4"]], ["autosave"]])}`),
    ...nodes(params),
  ],
  entries: [["0:31", "t", body(params), ["s", "body"]], ["0:40", "t", ""], ["0:41", "b", false], ...entries(params)],
  states: [["0:40", "t", "ffff0000:0", null], ["0:41", "b", "ffff0000:1", []]],
});

/** visit sends an event of the visitor's on el, to the document's listeners, then el's. */
export const visit = (el, type, fields = {}) => {
  const event = { type, target: el, isTrusted: true, defaultPrevented: false, preventDefault() {}, stopPropagation() {}, ...fields };
  el.ownerDocument.dispatchEvent(event);
  el.dispatchEvent(event);
};

/** enter has the visitor give the control el the value, as an input event tells it, or change. */
export const enter = (el, value, type = "input") => {
  el.value = value;
  visit(el, type);
};

/** openRecord opens record 1 under driver, with a draft typed and the guard on unless told otherwise; the guard's question is answered with answer. */
export const openRecord = async (t, driver, { answer = true, draft = "typed", guarded = true, page = {}, ...options } = {}) => {
  const s = await open(t, driver, { more: record(page), box: "layout", ...options });
  const asked = [];
  const left = [];
  s.window.confirm = (message) => (asked.push(message), answer);
  s.doc.addEventListener("templstack:leave", () => left.push(1));
  const at = (id) => s.doc.getElementById(id);
  if (guarded) s.signals().get('"0:41"').set(true);
  if (draft !== "") at("draft").typeInto(draft, draft.length);
  await settle();
  log.length = 0;
  const click = async (id) => {
    visit(at(id), "click");
    await s.wait(0);
  };
  /** saved clicks Save and returns what it would send. */
  const saved = async () => {
    await click("store");
    return log.filter((line) => line.startsWith("save ")).at(-1).slice(5);
  };
  return { ...s, asked, left, at, click, saved, autosaved: () => log.filter((line) => line.startsWith("effect autosave")), now: () => [s.address(), String(s.signal("page").value()), at("stPage").textContent] };
};
