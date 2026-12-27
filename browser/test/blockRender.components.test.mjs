// Components complete (design-components-complete.md): children, component
// values, refs and derived values in a page view's render, written by hand
// in the form the generator emits, against the server's markup for the same
// template (browser/testdata/components.json, which rx/ref's
// TestComponentsTwins holds to the server's render). Each case compares the
// markup, payloads aside, and the identities it declares.
//
// The forms: a component that writes children takes a last parameter ch,
// a builder function (b) => string, and writes it with o += ch(b) where
// { children... } stands, with the same builder: the caller's markers, rows
// and slots, its identities counted in render order. A component value is
// (b) => b.component(REF, ...args), its args evaluated when it is made; @v
// writes o += v(b).
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { renderContext } from "../blockRender.js";
import { blockState, pageSlots } from "../blockSlots.js";
import { signal } from "../reactive.js";
import { identities, shape } from "./twinIds.mjs";
import { setImmediate as settle } from "node:timers/promises";
import { start } from "./testStart.mjs";
import { comment, h, makeDocument } from "./fakeDom.mjs";
import { parseFake } from "./blockFake.mjs";

const { cases } = JSON.parse(readFileSync(new URL("../testdata/components.json", import.meta.url), "utf8"));

// count writes { s } of an int signal: the reactive text of c.0.
const count = (b, s) => b.text("c.0", [s]);

// card is Card(title string): its state, then its children.
const card = () => (b, v_title, ch) => {
  let o = "";
  const v_n = b.state("i", 2n);
  o += "<section><h2>" + b.esc(v_title) + "</h2>" + count(b, v_n);
  o += ch(b);
  return o + "</section>";
};

// stateChildren is a children block declaring state: <i>{ m }</i>.
const stateChildren = (initial) => (b) => {
  let o = "";
  const v_m = b.state("i", initial);
  o += "<i>" + count(b, v_m) + "</i>";
  return o;
};

// icon is Icon(name string), a component made as a value.
const icon = () => (b, v_name) => {
  const v_s = b.state("i", 3n);
  return "<i>" + b.esc(v_name) + count(b, v_s) + "</i>";
};

const table = {
  c: [
    [(s) => s.get(), ["si"]], // c.0: { s }
    // c.1: if a.Get() > 0 { @Card("b") { ... } }
    [() => (b) => b.component(card, "b", stateChildren(3n)), []],
    // c.2: for _, r := range list.Get() { <li key=r>@Card(r) { ... }</li> }
    [
      (v_list) => (b) => {
        let o = b.list();
        for (const v_r of v_list.get()) {
          b.row(o.length, v_r);
          o += `<li data-templstack-key="${b.esc(v_r)}">` + b.component(card, v_r, stateChildren(3n)) + "</li>";
          b.rowEnd(o.length);
        }
        return o + b.listEnd();
      },
      ["s[t]"],
    ],
    [(r) => () => r.showModal(), ["r"]], // c.3: on.Click(func() { r.ShowModal() })
    // c.4: if c { {{ r := Ref(ctx) }} {{ s := State(ctx, 4) }} <p { r.Attr()... }>{ s }</p> }
    [
      () => (b) => {
        let o = "";
        const v_r = b.ref();
        const v_s = b.state("i", 4n);
        o += "<p" + b.refAttr(v_r) + ">" + count(b, v_s) + "</p>";
        return o;
      },
      [],
    ],
    // c.5: for _, r := range list.Get() { <li key=r>{{ x := Ref(ctx) }}<b { x.Attr()... }>{ r }</b></li> }
    [
      (v_list) => (b) => {
        let o = b.list();
        for (const v_r of v_list.get()) {
          b.row(o.length, v_r);
          const v_x = b.ref();
          o += `<li data-templstack-key="${b.esc(v_r)}"><b${b.refAttr(v_x)}>${b.esc(v_r)}</b></li>`;
          b.rowEnd(o.length);
        }
        return o + b.listEnd();
      },
      ["s[t]"],
    ],
    [(n) => n.get() * 2n, ["si"]], // c.6: Derived(ctx, n.Get() * 2)
    // c.7: if n.Get() > 0 { {{ d := Derived(ctx, n.Get() + 1) }} {{ s := State(ctx, 5) }} <p>{ d }{ s }</p> }
    [
      (v_n) => (b) => {
        let o = "";
        const v_d = b.derived("c.8", [v_n]);
        const v_s = b.state("i", 5n);
        o += "<p>" + b.text("c.0", [v_d]) + count(b, v_s) + "</p>";
        return o;
      },
      ["si"],
    ],
    [(n) => n.get() + 1n, ["si"]], // c.8: Derived(ctx, n.Get() + 1)
  ],
};

// field is Field(): <input { f.Attr()... }/> of a ref of its own.
const field = () => (b) => {
  const v_f = b.ref();
  return "<input" + b.refAttr(v_f) + ">";
};

/** views holds each case's page body in the emitted form. */
const views = {
  Children: (b) => {
    let o = "";
    const v_a = b.state("i", 1n);
    o += "<p>" + count(b, v_a) + "</p>";
    o += b.component(card, "t", stateChildren(3n));
    return o;
  },
  ChildrenTwice: (b) => {
    const twice = () => (b, ch) => {
      let o = "";
      for (let i = 0; i < 2; i++) o += "<b>" + ch(b) + "</b>";
      return o;
    };
    let o = b.component(twice, stateChildren(4n));
    const v_z = b.state("i", 5n);
    return o + count(b, v_z);
  },
  ChildrenNone: (b) => {
    const hidden = () => (b, v_show, ch) => (v_show ? ch(b) : "");
    let o = b.component(hidden, false, stateChildren(6n));
    const v_z = b.state("i", 7n);
    return o + count(b, v_z);
  },
  ChildrenNested: (b) => {
    const outer = () => (b, ch) => {
      const v_o = b.state("i", 1n);
      return "<div>" + count(b, v_o) + ch(b) + "</div>";
    };
    const inner = () => (b, ch) => {
      let o = "<b>" + ch(b) + "</b>";
      const v_k = b.state("i", 9n);
      return o + count(b, v_k);
    };
    return b.component(outer, (b) => {
      let o = "";
      o += b.component(inner, stateChildren(8n));
      return o;
    });
  },
  ChildrenForwarded: (b) => {
    const frame = () => (b, ch) => "<div>" + ch(b) + "</div>";
    const panel = () => (b, ch) => {
      let o = "";
      const v_p = b.state("i", 1n);
      o += count(b, v_p);
      o += b.component(frame, (b) => {
        let o = "";
        o += "<em>" + ch(b) + "</em>";
        return o;
      });
      return o;
    };
    return b.component(panel, stateChildren(2n));
  },
  ComponentValue: (b) => {
    const box = () => (b, v_ic) => {
      const v_b = b.state("i", 1n);
      return count(b, v_b) + "<span>" + v_ic(b) + "</span>";
    };
    let o = "";
    const v_ic = ((a0) => (b) => b.component(icon, a0))("x");
    const v_z = b.state("i", 2n);
    o += b.component(box, v_ic);
    return o + count(b, v_z);
  },
  ChildrenInBlock: (b) => {
    const v_a = b.state("i", 1n);
    return count(b, v_a) + b.block("c.1", []);
  },
  ChildrenInRows: (b) => {
    const v_list = b.state("[t]", ["a", "b"]);
    return "<ul>" + b.block("c.2", [v_list]) + "</ul>";
  },
  Refs: (b) => {
    let o = "";
    const v_r = b.ref();
    const v_n = b.state("i", 1n);
    o += "<dialog" + b.refAttr(v_r) + ">" + count(b, v_n) + "</dialog><button" + b.on("e", "click", "c.3", [v_r]) + ">Open</button>";
    return o;
  },
  RefInComponent: (b) => {
    let o = b.component(field) + b.component(field);
    const v_n = b.state("i", 1n);
    return o + count(b, v_n);
  },
  RefInChildren: (b) =>
    b.component(card, "t", (b) => {
      let o = "";
      const v_r = b.ref();
      o += "<i" + b.refAttr(v_r) + "></i>";
      return o;
    }),
  RefInBlock: (b) => b.block("c.4", []),
  RefRows: (b) => {
    const v_list = b.state("[t]", ["a", "b"]);
    return "<ul>" + b.block("c.5", [v_list]) + "</ul>";
  },
  Derived: (b) => {
    let o = "";
    const v_n = b.state("i", 3n);
    const v_d = b.derived("c.6", [v_n]);
    const v_m = b.state("i", 1n);
    o += "<p>" + b.text("c.0", [v_d]) + " " + count(b, v_m) + "</p>";
    return o;
  },
  DerivedInBlock: (b) => {
    const v_n = b.state("i", 3n);
    return b.block("c.7", [v_n]);
  },
};

// render runs a page body as the page's check does: a render context of
// the region's scope, flat.
const render = (view) => {
  const ctx = { table, token: "T", signals: new Map() };
  const b = renderContext(ctx, pageSlots(ctx), true);
  b.html = view(b);
  return { html: b.html, live: b.live, signals: ctx.signals };
};

/**
 * twins checks each case of names against the server's markup: the same
 * markup, payloads aside, and the same identities in the same places.
 */
const twins = (names) => {
  for (const name of names) {
    const c = cases.find((c) => c.name === name);
    test(`${name}: ${c.templ}`, () => {
      const got = render(views[name]);
      assert.equal(shape(got.html), shape(c.server));
      assert.deepEqual(identities(got.html, got), identities(c.server));
    });
  }
};

/**
 * blockTwins checks the block of each case of names as block.js renders it
 * on its first run: a render of the block's function alone, adopting the
 * identities the server's end comment lists, writes the server's content
 * with the same identities. captures are the block's, made in the test.
 */
const blockTwins = (names, captures) => {
  for (const name of names) {
    const c = cases.find((c) => c.name === name);
    test(`${name}: the block adopts the server's identities`, () => {
      const [, ref, inner, list] = /<!--ts% T (\S+) [^>]*-->(.*)<!--\/ts% T (\[[^\]]*\])-->/.exec(c.server);
      const ctx = { table, token: "T", signals: new Map() };
      const slots = blockState(ctx);
      slots.begin(JSON.parse(list));
      const b = renderContext(ctx, slots, true); // flat: the rows' markers name b.live
      const [fn] = table.c[Number(ref.split(".")[1])];
      const html = fn(...captures[name])(b);
      slots.end();
      assert.equal(shape(html), shape(inner));
      assert.deepEqual(identities(html, { live: b.live, signals: ctx.signals }), identities(inner));
      assert.deepEqual(identities(inner), JSON.parse(list));
    });
  }
};

test("every case of the table has a view, and every view a case", () => {
  assert.deepEqual(Object.keys(views).sort(), cases.map((c) => c.name).sort());
});

twins(cases.map((c) => c.name));
blockTwins(["ChildrenInBlock", "ChildrenInRows", "RefInBlock", "RefRows"], {
  ChildrenInBlock: [],
  ChildrenInRows: [signal(["a", "b"])],
  RefInBlock: [],
  RefRows: [signal(["a", "b"])],
});

test("the identity comparison sees a shifted identity the markup hides", () => {
  const c = cases.find((c) => c.name === "Children");
  const shifted = render((b) => {
    b.state("i", 0n); // one State more, written nowhere
    return views.Children(b);
  });
  assert.equal(shape(shifted.html), shape(c.server));
  assert.notDeepEqual(identities(shifted.html, shifted), identities(c.server));
  assert.deepEqual(identities(c.server), ["0:0", "0:1", "0:2"]);
});

/**
 * bound binds markup as a page region, with the options of start, and
 * returns the page's signals and the region's text.
 */
const bound = (html, options) => {
  const doc = makeDocument(h("html", {}, h("body", {}, comment("ts& T page"), ...parseFake(html), comment("/ts& T"))));
  const owner = start(doc, table, { token: "T", ...options });
  return { signals: owner.signals, text: () => doc.querySelectorAll("p").map((p) => p.textContent) };
};

test("a derived value the view rendered recomputes as the server's does", async () => {
  for (const name of ["Derived", "DerivedInBlock"]) {
    const view = render(views[name]);
    const pages = [bound(cases.find((c) => c.name === name).server, {}), bound(view.html, { signals: view.signals, live: view.live })];
    for (const page of pages) page.signals.get('"0:0"').set(10n);
    await settle();
    const [server, viewed] = pages.map((page) => page.text());
    assert.deepEqual(server, [name === "Derived" ? "20 1" : "115"], name);
    assert.deepEqual(viewed, server, name);
  }
});
