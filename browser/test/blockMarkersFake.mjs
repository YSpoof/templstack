// What the tests of the markers of browser/blockMarkers.js share: the twin
// table browser/testdata/markertwins.json (rx/ref TestMarkersTwins holds it
// to the server's render), its expression table and each case's page body,
// written by hand in the form the generator emits, and the render of a body
// as a page view renders it.
import { readFileSync } from "node:fs";
import { renderContext } from "../blockRender.js";
import { pageSlots } from "../blockSlots.js";
import "../blockMarkers.js"; // as a module of generated code that calls its methods does

export const { cases } = JSON.parse(readFileSync(new URL("../testdata/markertwins.json", import.meta.url), "utf8"));

/** awkward is the Go test's: what an attribute escapes, é and U+2028. */
export const awkward = "a\"b<c>&'é ";

export const personType = "{Name:t,Age:i,Score:f,Admin:b}";
export const person = (Name, Age = 0n, Score = 0, Admin = false) => Object.freeze({ Name, Age, Score, Admin });
export const intRowsType = "[{Key:i,Note:t,Cost:t,Qty:i,Price:f,Done:b}]";
export const strRowsType = "[{Key:t,Note:t,Cost:t,Qty:i,Price:f,Done:b}]";
export const row = (Key, fields = {}) => Object.freeze({ Key, Note: "", Cost: "", Qty: 0n, Price: 0, Done: false, ...fields });
export const rows = (...list) => Object.freeze(list);

/**
 * The expression table of the cases: c.0 and c.8 a guard's condition
 * dirty.Get(), c.7 p.Get().Admin; c.1 and c.9 on.Leave(func() {
 * last.Set("left") }), c.2 on.Flash, c.3 on.Failure; c.4, c.5 and c.6 the
 * blocks of BindAtRows, BindFieldRows and Block.
 */
export const table = {
  c: [
    [(dirty) => dirty.get(), "s"], // c.0
    [(last) => () => last.set("left"), "s"], // c.1
    [(last) => (f) => last.set(f.Kind + ":" + f.Text), "s"], // c.2
    [(last) => (f) => last.set(f.Kind + ":" + f.Name), "s"], // c.3
    // c.4: for _, r := range list.Get() { <li key={ r.Key }><input { BindAt(list, r.Key, "Note")... }><input type="checkbox" { BindAt(list, r.Key, "Done")... }></li> }
    [
      (v_list) => (b) => {
        let o = b.list();
        for (const v_r of v_list.get()) {
          b.row(o.length, v_r.Key);
          o += `<li data-templstack-key="${b.esc(String(v_r.Key))}"><input${b.bindAt("field", v_list, v_r.Key, "Note", "")}><input type="checkbox"${b.bindAt("field", v_list, v_r.Key, "Done", "")}></li>`;
          b.rowEnd(o.length);
        }
        return o + b.listEnd();
      },
      "s",
    ],
    // c.5: for _, r := range list.Get() { <li key={ r }>{{ p := State(ctx, person{Name: r}) }}<input { BindField(p, "Name")... }><form { ConfirmLeave(p.Get().Admin, "Row " + r)... } { on.Leave(...)... }></form></li> }
    [
      (v_list, v_last) => (b) => {
        let o = b.list();
        for (const v_r of v_list.get()) {
          b.row(o.length, v_r);
          const v_p = b.state(personType, person(v_r));
          o += `<li data-templstack-key="${b.esc(v_r)}"><input${b.bindField("field", v_p, "Name", "")}><form${b.guard("c.7", [v_p], "Row " + v_r)}${b.on("t", "leave", "c.1", [v_last])}></form></li>`;
          b.rowEnd(o.length);
        }
        return o + b.listEnd();
      },
      "ss",
    ],
    // c.6: if show.Get() { <form { ConfirmLeave(...)... } { on.Leave }{ on.Flash }{ on.Failure }><input { BindField(p, "Name")... }><input type="number" { BindField(p, "Age")... }></form> }
    [
      (v_show, v_dirty, v_p, v_last) => (b) => {
        if (!v_show.get()) return "";
        return (
          `<form${b.guard("c.0", [v_dirty], "Block " + awkward)}${b.on("t", "leave", "c.1", [v_last])}${b.on("t", "flash", "c.2", [v_last])}${b.on("t", "failure", "c.3", [v_last])}>` +
          `<input${b.bindField("field", v_p, "Name", "")}><input type="number"${b.bindField("field", v_p, "Age", "")}></form>`
        );
      },
      "ssss",
    ],
    [(p) => p.get().Admin, "s"], // c.7
    [(dirty) => dirty.get(), "s"], // c.8
    [(last) => () => last.set("left"), "s"], // c.9
  ],
};

/** views holds each case's page body in the emitted form. */
export const views = {
  BindField: (b) => {
    const v_p = b.state(personType, person("Ann", 3n, 1.5, true));
    return `<input${b.bindField("field", v_p, "Name", "")}><input type="number"${b.bindField("field", v_p, "Age", "")}><input type="number"${b.bindField("field", v_p, "Score", "")}><input type="checkbox"${b.bindField("field", v_p, "Admin", "")}>`;
  },
  BindFieldForms: (b) => {
    const v_p = b.state(personType, person("Ann", 0n, 0.25));
    return (
      `<input${b.bindField("field", v_p, "Name", "lazy")}><input type="number"${b.bindField("field", v_p, "Score", "debounce:300")}>` +
      `<textarea${b.bindField("content", v_p, "Name", "")}>${b.esc(v_p.get().Name)}</textarea><details${b.bindField("open", v_p, "Admin", "")}></details>`
    );
  },
  BindFieldAwkward: (b) => {
    const v_p = b.state(personType, person(awkward, -7n, 1e21));
    return `<input${b.bindField("field", v_p, "Name", "")}><input${b.bindField("field", v_p, "Age", "")}><input${b.bindField("field", v_p, "Score", "")}><input type="checkbox"${b.bindField("field", v_p, "Admin", "")}>`;
  },
  BindAt: (b) => {
    const v_list = b.state(intRowsType, rows(row(1n, { Note: "x", Qty: 2n, Price: 0.5, Done: true }), row(2n, { Note: "y" })));
    return (
      `<input${b.bindAt("field", v_list, 2n, "Note", "")}><input type="number"${b.bindAt("field", v_list, 9n, "Qty", "")}>` +
      `<input type="checkbox"${b.bindAt("field", v_list, 1n, "Done", "")}><input type="checkbox"${b.bindAt("field", v_list, 9n, "Done", "")}>` +
      `<input type="number"${b.bindAt("field", v_list, 1n, "Price", "debounce:50")}><select${b.bindAt("content", v_list, 2n, "Note", "")}></select>`
    );
  },
  BindAtAwkward: (b) => {
    const v_list = b.state(strRowsType, rows(row(awkward, { Note: awkward })));
    return `<input${b.bindAt("field", v_list, awkward, "Note", "")}><input${b.bindAt("field", v_list, " ", "Note", "")}>`;
  },
  BindAtRows: (b) => {
    const v_list = b.state(intRowsType, rows(row(1n, { Note: "x" }), row(2n, { Note: awkward, Done: true })));
    return "<ul>" + b.block("c.4", [v_list]) + "</ul>";
  },
  BindFieldRows: (b) => {
    const v_list = b.state("[t]", Object.freeze(["a", awkward]));
    const v_last = b.state("t", "");
    return "<ul>" + b.block("c.5", [v_list, v_last]) + "</ul>";
  },
  ConfirmLeave: (b) => {
    const v_dirty = b.state("b", false);
    return `<form${b.guard("c.0", [v_dirty], "Leave? " + awkward)}></form>`;
  },
  ConfirmLeaveTwo: (b) => {
    const v_a = b.state("b", false);
    const v_b = b.state("b", true);
    return `<form${b.guard("c.0", [v_a], "A")}${b.guard("c.8", [v_b], "B")}></form>`;
  },
  Triggers: (b) => {
    const v_last = b.state("t", "");
    return `<form${b.on("t", "leave", "c.1", [v_last])}${b.on("t", "leave/beforeFetch", "c.9", [v_last])}${b.on("t", "flash", "c.2", [v_last])}${b.on("t", "failure", "c.3", [v_last])}></form>`;
  },
  Mixed: (b) => {
    const v_p = b.state(personType, person("M"));
    const v_dirty = b.state("b", true);
    const v_last = b.state("t", "");
    return `<input${b.bindField("field", v_p, "Name", "")}${b.guard("c.0", [v_dirty], "M")}${b.on("t", "flash", "c.2", [v_last])}>`;
  },
  Block: (b) => {
    const v_show = b.state("b", true);
    const v_dirty = b.state("b", false);
    const v_p = b.state(personType, person("Ann", 3n));
    const v_last = b.state("t", "");
    return "<main>" + b.block("c.6", [v_show, v_dirty, v_p, v_last]) + "</main>";
  },
};

/** server returns the server's markup of the case name. */
export const server = (name) => cases.find((c) => c.name === name).server;

/**
 * render runs a page body as a page view's render does: a render context of
 * the region's scope, flat. It returns the markup, the live list and the
 * signals the render declared.
 */
export const render = (view) => {
  const ctx = { table, token: "T", signals: new Map() };
  const b = renderContext(ctx, pageSlots(ctx), true);
  b.html = view(b);
  return { html: b.html, live: b.live, signals: ctx.signals };
};
