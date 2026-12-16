// What the tests of leaving a page in place (add-leave-hook) share: the
// expression table of leave handlers, a page that holds one, and both
// drivers' fakes behind one surface.
import { setImmediate } from "node:timers/promises";
import * as $ from "../expr.js";
import { fakeFetch, h } from "./fakeDom.mjs";
import { forgetPages } from "../prefetch.js";
import { start } from "./testStart.mjs";
import { setup as setupHistory } from "./navigateHistoryFake.mjs";
import { back, link, setup as setupApi } from "./navigateApiFake.mjs";

export const settle = async () => {
  for (let i = 0; i < 8; i++) await setImmediate();
};

/**
 * views holds the procedure objects the leave handler c5.0 was bound with,
 * for their Failed().
 */
export const views = [];

/**
 * The translated forms of `on.Leave(func() { save.Call(n.Get()) })`, of a
 * leave handler that throws, of a click handler that calls save too, and of
 * a leave handler that navigates with ui.Go("/c"), of a click handler
 * that renders a shard again, and of `ui.Go("/b"); n.Set(9)` in a click
 * handler.
 */
export const table = {
  c5: [
    [(n, save) => (views.push(save), async () => { await save.call(n.get()); }), "sp"],
    [() => () => { throw new Error("broken"); }, ""],
    [(n, save) => async () => { await save.call(n.get()); }, "sp"],
    [() => () => { $.go("/c", false); }, ""],
    [(panel) => () => { panel.refresh(); }, "h"],
    [(n) => () => { $.go("/b", false); n.set(9n); }, "s"],
  ],
};
export const leaveMarker = (ref, payload, field = "leave") => ({ [`data-ts-${ref}`]: `t ${field} ${JSON.stringify(payload)}` });

/**
 * leaving binds a form with a leave handler that calls save with value into
 * the page on screen (an int signal, or of type). log records, in order, what the event's listener and
 * the handler's call saw: the body's class (the page) when each happened.
 * Procedure calls (and shard requests) go to their own fake fetch,
 * unanswered until the test answers them, unless answer does; around each,
 * the fetched pages are forgotten, as the runtime's fetch does
 * (runtime.js, boot). field is the trigger's (leave/beforeFetch for
 * on.BeforeFetch); onCall runs as each call is sent.
 */
export const leaving = (doc, extra = [], { type = "i", value = "7", answer, field, onCall, entry = "app.save" } = {}) => {
  const log = [];
  const calls = fakeFetch((request) => {
    if (Array.isArray(request.body)) log.push(["call", doc.body.getAttribute("class"), request.body]);
    onCall?.(request);
    return answer?.(request);
  });
  const fetch = async (...args) => {
    forgetPages(doc);
    try {
      return await calls.fetch(...args);
    } finally {
      forgetPages(doc);
    }
  };
  doc.body.appendChild(h("form", { id: "draft", ...leaveMarker("c5.0", [[0, type, value], entry], field) }, ...extra));
  doc.addEventListener("templstack:leave", (event) => log.push(["leave", doc.body.getAttribute("class"), event.detail.url, doc.getElementById("draft") !== null]));
  const owner = start(doc.body, table, { fetch });
  return { log, owner, calls: calls.requests, save: views.at(-1) };
};

export const answer = (request, headers = {}) => request.respond(200, "application/json", JSON.stringify(["b", true]), "", headers);

/**
 * drivers: [name, setup(t, options), click on the link to /b, back].
 */
export const drivers = [
  ["history", (t, options) => setupHistory(t, "/a", options), (s) => s.click("to/b"), (s) => s.history.back()],
  ["api", (t, options) => setupApi(t, options), (s) => s.window.go({ url: "/b", sourceElement: link(s.doc, "toB") }), (s) => back(s.window)],
];
