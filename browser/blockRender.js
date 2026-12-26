// The render context of a block's function (block.js): what the generated
// JavaScript of a block calls to write markup as the server's templ code
// writes it, byte for byte, for the same values. The markers it writes are
// the server's, with the same names and targets; only their payload differs:
// @N, entry N of the render's list of live values (wire.js liveEntry),
// instead of JSON.

import { formMethods, text } from "./expr.js";
import { url } from "./format.js";
import { attributeText, mayBind, safeStyleValue } from "./bind.js";
import { browserRefId, decodeRef, refIdentity } from "./refs.js";
import { computed, isNotYet, signal, untracked } from "./reactive.js";
import { lookup, registryKey, signalInfo, varied } from "./wire.js";
import { encodeArgument, encodeValue, parseValueType } from "./wireValues.js";
import { resourceName } from "./resource.js";
import { formDescriptor } from "./signalTable.js";
import { rowless } from "./formMarker.js";

/**
 * markerMethods makes the builder's field bindings and leave guard
 * (blockMarkers.js markerMethods) once that module loaded: a module of
 * generated code that calls one imports it (ui/assets.go builderImports), so
 * an application without them never loads it.
 */
let markerMethods = null;

/** registerMarkers is called by blockMarkers.js as it loads. */
export const registerMarkers = (methods) => {
  markerMethods = methods;
};

const escapes = { "&": "&amp;", "'": "&#39;", "<": "&lt;", ">": "&gt;", '"': "&#34;" };

/**
 * esc is templ.EscapeString, Go's html.EscapeString.
 */
export const esc = (s) => s.replace(/[&'<>"]/g, (c) => escapes[c]);

/**
 * textEsc is the escaping of a reactive text (rx/ref TextRef): & < > only.
 */
const textEsc = (s) => s.replace(/[&<>]/g, (c) => escapes[c]);

export { url };

/**
 * float writes a float64 as Go's fmt.Sprint does (%v): the shortest digits,
 * in exponent form when the exponent is below -4 or from 6 on, with at least
 * two exponent digits.
 */
export const float = (x) => {
  switch (true) {
    case Number.isNaN(x):
      return "NaN";
    case x === Infinity:
      return "+Inf";
    case x === -Infinity:
      return "-Inf";
    case Object.is(x, -0):
      return "-0";
  }
  const [mantissa, exponent] = x.toExponential().split("e");
  const n = Number(exponent);
  if (n >= -4 && n < 6) return String(x);
  return `${mantissa}e${n < 0 ? "-" : "+"}${String(Math.abs(n)).padStart(2, "0")}`;
};

/**
 * attribute writes the attribute name with value v as rx/ref's attr and
 * templ's RenderAttributes write it: a bool as present or absent, any other
 * value as its text, # where the framework's URL rule refuses it, sanitized
 * again by templ.URL when templURL (templ's classification of the attribute
 * on its element says URL), escaped. A name the server's rx.Attr refuses
 * (checkAttrName: bind.js mayBind) throws, as the server's render panics.
 */
const attribute = (name, templURL, v) => {
  if (!mayBind(name)) throw new Error(`rx.Attr: attribute ${JSON.stringify(name)} cannot be reactive`);
  if (v === true) return ` ${esc(name)}`;
  if (v === false) return "";
  const value = attributeText(name, v);
  return ` ${esc(name)}="${esc(templURL ? url(value) : value)}"`;
};

/**
 * cls writes class={ ... } as templ does (templ.CSSClasses String, runtime.go
 * cssProcessor): items are [name, on] pairs in order; the last flag of a
 * name wins, and each name that is on is written once, at its first place,
 * joined by one space. The attribute is written also when empty.
 */
export const cls = (items) => {
  const on = new Map(items);
  const names = new Set(items.map(([name]) => name).filter((name) => on.get(name)));
  return ` class="${esc([...names].join(" "))}"`;
};

/**
 * renderContext returns the context b of one run of a block's function:
 * ctx is the block's binding context; slots keeps the state of the body
 * (blockState). b.live is the list the markers' @N name outside rows; each
 * row of b.lists, the lists of rows in the order the function wrote them,
 * has a list of its own, { key, start, end, live }, where start and end are
 * the row's offsets in the markup (blockRows.js). With flat, the rows'
 * markers name b.live too, as markup that is not split into rows.
 */
export const renderContext = (ctx, slots, flat = false) => {
  const live = [];
  const lists = [];
  let current = live; // the list the markers being written name
  const token = ctx.token;
  // A block binds only on a page with a token (textMarker.js commentMarker).
  const marker = (fields) => `${token} ${fields}`;
  const push = (entry) => {
    current.push(entry);
    return `@${current.length - 1}`;
  };
  /** pushExpr adds the live entry of the expression ref with its captures. */
  const pushExpr = (ref, captures) => push({ ref, fn: fn(ref), captures });
  // Each function is looked up once per render.
  const functions = new Map();
  const fn = (ref) => {
    if (!functions.has(ref)) functions.set(ref, lookup(ref, ctx.table)[0]);
    return functions.get(ref);
  };
  /**
   * value is a marker's value, read untracked: the marker's own binding
   * follows it. One that waits for a resource stops the run; read again
   * tracked, its reads up to the wait run the block again when it lands.
   */
  const value = (ref, captures) => {
    try {
      return untracked(() => fn(ref)(...captures));
    } catch (error) {
      if (isNotYet(error)) fn(ref)(...captures);
      throw error;
    }
  };
  /**
   * markerAttr writes data-ts-REF="TOKEN KIND TARGET @N" for the expression
   * ref with its live captures.
   */
  const markerAttr = (kind, target, ref, captures) => ` data-ts-${ref}="${esc(marker(`${kind} ${target} ${pushExpr(ref, captures)}`))}"`;
  /**
   * modelAttr writes data-ts-model for a two-way binding whose live entry
   * holds payload, the marker's, with option, Lazy's or Debounce's text or "".
   */
  const modelAttr = (payload, option) => {
    const model = push({ ref: "model", model: payload });
    return ` data-ts-model="${esc(marker(option === "" ? model : `${model} ${option}`))}"`;
  };
  /**
   * choice is what the render knows of the select or textarea it binds, as
   * the server's render (render.Context.Bound): the value of the last
   * binding that writes the marker alone, known unless a form's field shows
   * no failed submission, values, every text shown for a form's field,
   * given when the page gives them back, and while a bound select's options
   * are written, open, multiple and disabled for a form's multiple one, with
   * matched once one of them was marked and blocks, the blocks under way
   * around the select.
   */
  let choice = { value: "", known: false, values: [], given: false, open: false, matched: false, multiple: false, disabled: false, last: false, blocks: 0 };
  const bound = (value, known, values = [], given = false) => {
    choice = { value, known, values, given, open: false, matched: false, multiple: false, disabled: false, last: false, blocks: 0 };
  };
  /**
   * chosen reports whether the option of value v is one the open bound
   * select marks: the first that holds its value, each that holds one of
   * the values in a multiple one, which marks while its texts are given;
   * none of a block inside the select, which renders again alone; last
   * records the answer (render.Context.Chosen). matched is
   * render.Context.Matched: the author's selected gives way.
   */
  const openChoice = (multiple, disabled) => Object.assign(choice, { open: true, matched: false, multiple, disabled, blocks });
  const marking = () => choice.open && (choice.multiple ? choice.given : choice.known) && blocks === choice.blocks;
  const matched = () => marking() && (choice.matched || (choice.multiple && !choice.disabled));
  const choose = (v) => {
    if (!marking()) return false;
    if (choice.multiple) return choice.values.includes(v);
    if (choice.matched || v !== choice.value) return false;
    choice.matched = true;
    return true;
  };
  const chosen = (v) => (choice.last = choose(v));
  const placed = new Set(); // the refs this render put on an element
  let blocks = 0; // the blocks under way
  /**
   * part is the part name of a page view's slots (blockIsland.js viewSlots):
   * an island, URL state, a storage or snapshot signal. Inside a block, or
   * in a render without a page view's slots, it throws: a block renders
   * again in the browser, so the generator stops such a page.
   */
  const part =
    (name) =>
    (...args) => {
      if (blocks > 0 || slots.parts === undefined) throw new Error(`b.${name} inside a block, which renders again in the browser: the generator stops such a page`);
      return slots.parts[name](b, ...args);
    };
  const b = {
    live,
    lists,
    /** head holds the view's ui.Head blocks, [[KEY, HTML], …] each (viewHead.js). */
    head: [],
    esc,
    url,
    float,
    cls,
    /** text writes a reactive text: TextRef's comments around its value. */
    text(ref, captures) {
      const shown = textEsc(text(value(ref, captures)));
      return `<!--ts$ ${marker(`${ref} ${pushExpr(ref, captures)}`)}-->${shown}<!--/ts$ ${token}-->`;
    },
    /** plain writes a text that reads no state: StaticText. */
    plain: (v) => textEsc(text(v)),
    /** attr writes a reactive attribute: AttrRef. */
    attr: (name, templURL, ref, captures) => attribute(name, templURL, value(ref, captures)) + markerAttr("b", name, ref, captures),
    /** attrValue writes an attribute that reads no state: StaticAttr. */
    attrValue: attribute,
    /** on writes a handler (kind e, w, d) or a trigger (t) on its field. */
    on: markerAttr,
    /**
     * classes writes ClassRef: the static names and the names that are on,
     * then a marker per toggle with a reference. A toggle is [name, ref,
     * captures], or [name, null, on] for a condition that reads no state.
     */
    classes(names, toggles) {
      const on = names === "" ? [] : [names];
      let markers = "";
      for (const [name, ref, captures] of toggles) {
        if ((ref === null ? captures : value(ref, captures)) === true) on.push(name);
        if (ref !== null) markers += markerAttr("c", name, ref, captures);
      }
      return (on.length > 0 ? ` class="${esc(on.join(" "))}"` : "") + markers;
    },
    /**
     * styles writes StyleRef: the static declarations and each property
     * with a value the rule allows, then a marker per property with a
     * reference. A property is [name, ref, captures], or [name, null, value].
     */
    styles(css, props) {
      let markers = "";
      for (const [name, ref, captures] of props) {
        const v = text(ref === null ? captures : value(ref, captures));
        if (v !== "" && safeStyleValue(v)) css += `${name}:${v};`;
        if (ref !== null) markers += markerAttr("y", name, ref, captures);
      }
      return (css !== "" ? ` style="${esc(css)}"` : "") + markers;
    },
    /**
     * bind writes a two-way binding of signal s in the form the generator
     * chose for its element: value (BindRef), checked (a bool's BindRef),
     * open (OpenRef), content (BindContentRef) or group (BindGroupRef, with
     * the radio button's value). option is Lazy's or Debounce's text, or "".
     */
    bind(form, s, radio, option) {
      const now = untracked(() => s.get());
      let attrs = "";
      switch (form) {
        case "content":
          bound(text(now), true);
          break;
        case "value":
          attrs = attribute("value", false, text(now));
          break;
        case "checked":
        case "open":
          attrs = attribute(form, false, now);
          break;
        case "group":
          attrs = attribute("value", false, radio) + attribute("checked", false, now === radio);
          break;
      }
      return attrs + modelAttr(form === "group" ? [s, radio] : [s], option);
    },
    /**
     * openSelect and closeSelect are OpenSelectRef and CloseSelectRef around
     * the options of a bound select.
     */
    openSelect: () => openChoice(false, false),
    /**
     * openMultiple is OpenMultipleRef before the options of a multiple
     * select with a form's Field: each option among the texts given is
     * marked; a disabled one keeps its author's selected beside them.
     */
    openMultiple: (disabled) => openChoice(true, disabled),
    closeSelect() {
      choice.open = false;
    },
    /**
     * option writes OptionValueRef: value, then selected on the first option
     * of the open bound select that holds its value.
     */
    option(v) {
      const value = text(v);
      return attribute("value", false, value) + (chosen(value) ? " selected" : "");
    },
    /**
     * optionSelected writes OptionSelectedRef: selected alone, for an option
     * whose constant value attribute is v, compared as written.
     */
    optionSelected: (v) => (chosen(v) ? " selected" : ""),
    /**
     * optionText writes OptionTextRef: selected alone, for an option whose
     * value is its text v, stripped and collapsed as HTML does.
     */
    optionText: (v) => (chosen(text(v).split(/[\t\n\f\r ]+/).filter((part) => part !== "").join(" ")) ? " selected" : ""),
    /**
     * optionInitial writes OptionInitialRef: selected, the author's on an
     * option of a form's select, when on and no earlier option holds the
     * value sent for its field.
     */
    optionInitial: (on) => (on && !matched() ? " selected" : ""),
    /**
     * multipleInitial writes MultipleInitialRef: selected, the author's on
     * an option of a form's multiple select, when on and the option or the
     * select is disabled, or the texts of its field are not given; once on
     * an option its mark selected already.
     */
    multipleInitial: (on, disabled) => (on && !choice.last && (disabled || !matched()) ? " selected" : ""),
    /**
     * checkedInitial writes CheckedInitialRef: checked, the author's on a
     * radio of a form's Field, when on and no text was sent for its field.
     */
    checkedInitial: (on) => (on && !choice.known ? " checked" : ""),
    /**
     * checkboxInitial writes CheckboxInitialRef: checked, the author's on a
     * checkbox of a form's Field, when on and the box is written disabled
     * or the page shows no outcome of its form.
     */
    checkboxInitial: (on, disabled) => (on && (disabled || !choice.shown) ? " checked" : ""),
    /**
     * boundText is BoundTextRef: the value of a bound textarea's binding,
     * with one \n in front of a value that starts with a line break.
     */
    boundText: () => (/^[\n\r]/.test(choice.value) ? `\n${choice.value}` : choice.value),
    /**
     * formBound records, for the select, textarea, checkbox or radio of
     * f.Field(path), the texts the failed submission the page shows sent
     * for path, whatever the field's type, the first of which a select
     * shows and every one a multiple select, given unless the form's
     * descriptor names the field sensitive (a row's field without its
     * index, in every row), or that it knows none for a
     * field not sent, and whether the page shows an outcome of the form, as
     * FormField of kind select, textarea or checked does
     * (FormOutcome.FieldTexts).
     */
    formBound(form, path) {
      const outcome = untracked(() => form.outcome());
      const sent = outcome?.texts[path] ?? [];
      bound(sent[0] ?? "", sent.length > 0, sent, Boolean(outcome) && !(formDescriptor(form.name)?.[4] ?? []).includes(rowless(path)));
      choice.shown = Boolean(outcome);
    },
    /**
     * effect writes EffectRef's comment. The entry's path names the scopes
     * around the call (blockState): two call sites of one component have
     * equal references, and different paths. A row named by its index, not
     * by a key, is "#0" there, not "r0": another item's row may take its
     * place. So a path holds ["# or ,"# where such a row is around the call,
     * and nowhere else, whatever a key holds. It is undefined, unknown,
     * unless scoped: code of an older generator names the scopes only where
     * a State may run, so its call sites may share a path.
     */
    effect(computeRef, applyRef, computeCaptures, applyCaptures, scoped = false) {
      const pairs = [
        [fn(computeRef), computeCaptures],
        [fn(applyRef), applyCaptures],
      ];
      return `<!--ts! ${marker(`${computeRef} ${applyRef} ${push({ ref: `${computeRef} ${applyRef}`, pairs, path: scoped ? slots.path() : undefined })}`)}-->`;
    },
    /** keep writes KeepRef's attribute; names are joined by spaces. */
    keep: (names) => ` data-templstack-keep="${esc(marker(names).trimEnd())}"`,
    /**
     * headBlock keeps the elements of one ui.Head call, [[KEY, HTML], …], as a
     * block of b.head; it writes nothing where the call stands.
     */
    headBlock(elements) {
      b.head.push(elements);
      return "";
    },
    /**
     * component renders the component of the table entry ref, or the
     * component ref itself, a function: one a page view holds (blockPage.js).
     */
    component: (ref, ...args) => (typeof ref === "function" ? ref : fn(ref))()(b, ...args),
    /**
     * block writes a block of a page view (pageSlots) as the server writes
     * it in the page region: BlockOpen's comment with a live payload, the
     * block's markup, and BlockClose's comment with the identities of the
     * State calls the block made, if any.
     */
    block(ref, captures) {
      const at = slots.ids().length;
      const open = `<!--ts% ${marker(`${ref} ${pushExpr(ref, captures)}`)}-->`;
      let body;
      blocks++;
      try {
        body = fn(ref)(...captures)(b);
      } finally {
        blocks--;
      }
      const ids = slots.ids().slice(at);
      return `${open}${body}<!--/ts% ${ids.length === 0 ? token : marker(JSON.stringify(ids))}-->`;
    },
    /** state, enter and leave: the body's State (blockState); enterCall and leaveCall: its Effects alone. */
    state: (typeText, initial) => slots.state(typeText, initial),
    /**
     * vary is the start (1) or the end (-1) of a body of an if, an else, a
     * for or a switch case that holds a State, a component call or the
     * children (internal/templgen/statekeys.go markVarying): a page view's
     * render counts them (pageSlots).
     */
    vary: (by) => slots.vary?.(by),
    /**
     * derived is the body's Derived: the value of the expression ref over
     * captures, recomputed as a server's derived entry is (wire.js
     * decodeComputed), under the identity its slots give it, if any.
     */
    derived(ref, captures) {
      const id = slots.derived();
      const c = computed(() => fn(ref)(...captures), `computed ${ref}`);
      if (id !== null) ctx.signals.set(registryKey(id), c);
      return c;
    },
    /** ref is the body's Ref: an element reference with its slot's identity. */
    ref: () => decodeRef(slots.ref(), ctx),
    /**
     * refAttr writes r.Attr(): data-ts-ref with the ref's identity, as the
     * server writes it. A second placement of one ref in a render throws, as
     * the server's panics.
     */
    refAttr(r) {
      const id = String(r[refIdentity]);
      if (placed.has(id)) throw new Error(`rx.Ref: ref ${id} is already on an element; a ref names one element, so create one per element`);
      placed.add(id);
      return ` data-ts-ref="${esc(marker(id))}"`;
    },
    island: part("island"),
    query: part("query"),
    queryFlag: part("queryFlag"),
    stored: part("stored"),
    snapshot: part("snapshot"),
    enter: (key, index) => slots.enter(key, index),
    leave: () => slots.leave(),
    enterCall: (key, index) => slots.enterCall(key, index),
    leaveCall: () => slots.leaveCall(),
    /** list writes RowsOpen's comment and opens a list of rows. */
    list() {
      lists.push([]);
      return `<!--ts%r ${marker("")}-->`;
    },
    /** listEnd writes RowsClose's comment. */
    listEnd: () => `<!--/ts%r ${token}-->`,
    /** row starts the row of key, its index with index, at offset at: its state and live list. */
    row(at, key, index) {
      slots.enter(`r${key}`, index);
      const row = { key, start: at, end: at, live: flat ? live : [] };
      lists.at(-1).push(row);
      current = row.live;
    },
    /** rowEnd ends the row under way at offset at. */
    rowEnd(at) {
      slots.leave();
      lists.at(-1).at(-1).end = at;
      current = live;
    },
  };
  // b.formAttrs, b.formField, b.errorFor and b.raw, once a module that
  // writes them loaded formRender.js (expr.js formMethods).
  Object.assign(b, formMethods(ctx, esc));
  // b.bindField, b.bindAt and b.guard, once blockMarkers.js loaded.
  if (markerMethods !== null) Object.assign(b, markerMethods(b, { marker, push, fn, modelAttr, bound }));
  return b;
};

/**
 * segment sets b.skeleton, the markup of the render b without its rows, and
 * each row's html, its range of the markup.
 */
export const segment = (b) => {
  let skeleton = "";
  let at = 0;
  for (const rows of b.lists) {
    for (const row of rows) {
      skeleton += b.html.slice(at, row.start);
      row.html = b.html.slice(row.start, row.end);
      at = row.end;
    }
  }
  b.skeleton = skeleton + b.html.slice(at);
};

/**
 * makeState makes the signal of a State call of a body the browser renders,
 * with identity id, under which ctx.signals holds it, or null for none.
 */
const makeState = (ctx, id, typeText, initial) => {
  const type = parseValueType(typeText);
  const s = signal(initial);
  signalInfo.set(s, { id, type, typeText, initial: encodeValue(type, initial) });
  if (id !== null) ctx.signals.set(registryKey(id), s);
  return s;
};

/**
 * pageSlots keeps the state of a page view's render (blockPage.js): each
 * State, Ref and Derived call, of the page, a block or a row, takes the
 * next identity of the page region's scope in render order, "0:N" from 0,
 * as the server's region numbers them (internal/render/scope.go), so a
 * region the view renders binds as the server's does; a State made inside
 * a body of an if, a for or a switch case (vary) is varied (wire.js), as
 * the server's member k lists it unknown. The scopes do nothing, so path is
 * unknown; ids returns the identities of the State and Ref calls so
 * far, those a block's end comment lists.
 */
export const pageSlots = (ctx) => {
  const ids = [];
  let count = 0;
  let varying = 0; // the bodies of an if, a for or a switch case under way (vary)
  const next = () => `0:${count++}`;
  const listed = () => {
    const id = next();
    ids.push(id);
    return id;
  };
  return {
    state(typeText, initial) {
      const s = makeState(ctx, listed(), typeText, initial);
      if (varying > 0) varied.add(s);
      return s;
    },
    vary: (by) => (varying += by),
    ref: listed,
    derived: next,
    enter() {},
    leave() {},
    enterCall() {},
    leaveCall() {},
    path: () => undefined,
    ids: () => ids,
  };
};

/**
 * blockState keeps the signals of the State calls of a block's body, and
 * the identities of its Ref calls, across its renders. A slot is the path
 * of the call, the names of the scopes around it, and its ordinal there: a
 * scope is a branch, a loop or a call site, named by the generator uniquely
 * in its function (internal/templgen/blockjs.go scope), or a row of a loop,
 * named by its key. adopt holds the identities the server's end
 * comment listed, State's and Ref's in call order, for the first render
 * only: each State then takes the signal the server's markers declared, or
 * creates it under that identity, and each Ref the identity. A row first
 * made in the browser gets a signal of its own, with no identity, and a ref
 * identity of the browser's (refs.js browserRefId); a slot no render
 * reached is dropped. A Derived takes no identity: nothing adopts one.
 *
 * An Effect is told apart by its path, the scopes of a slot and those that
 * enterCall opened, which name no slot: the generator writes them where it
 * sees an Effect and no State. A State that runs there all the same, one it
 * does not see, has the slot it had before the Effect was written.
 */
export const blockState = (ctx) => {
  let slots = new Map();
  let next = null; // the slots of the run under way
  let path = [];
  let calls = []; // an Effect's path (b.effect): path, index rows marked, with the scopes of enterCall
  let counts = new Map();
  let adopt = null;
  const make = (id, typeText, initial) => makeState(ctx, id, typeText, initial);
  const enterCall = (key, index = false) => calls.push(index ? `#${text(key).slice(1)}` : text(key));
  const leaveCall = () => calls.pop();
  // nextSlot returns the slot of the next call: its path and ordinal there.
  // The path as JSON: a row's key is data, and may hold any separator.
  const nextSlot = () => {
    const at = JSON.stringify(path);
    const n = counts.get(at) ?? 0;
    counts.set(at, n + 1);
    return `${at}#${n}`;
  };
  return {
    /** begin starts a run; ids are the identities to adopt, or null. */
    begin(ids) {
      next = new Map();
      path = [];
      calls = [];
      counts = new Map();
      adopt = ids === null ? null : [...ids];
    },
    /** end keeps the slots of a run that completed. */
    end() {
      slots = next;
    },
    /** signals returns the signals of the last run that completed. */
    signals: () => [...slots.values()].filter((s) => signalInfo.has(s)),
    enter(key, index) {
      path.push(text(key));
      enterCall(key, index);
    },
    leave() {
      path.pop();
      leaveCall();
    },
    enterCall,
    leaveCall,
    /** path returns the path of an Effect called now, "" outside any scope. */
    path: () => (calls.length === 0 ? "" : JSON.stringify(calls)),
    state(typeText, initial) {
      const slot = nextSlot();
      let s = slots.get(slot);
      if (adopt !== null) {
        const id = adopt.shift() ?? null;
        const declared = id === null ? undefined : ctx.signals.get(registryKey(id));
        s = declared !== undefined && signalInfo.get(declared)?.typeText === typeText ? declared : make(id, typeText, initial);
      } else if (signalInfo.get(s)?.typeText !== typeText) {
        s = make(null, typeText, initial);
      }
      next.set(slot, s);
      return s;
    },
    ref() {
      const slot = nextSlot();
      let kept = slots.get(slot);
      if (adopt !== null) kept = { ref: adopt.shift() ?? browserRefId(ctx) };
      else if (kept?.ref === undefined) kept = { ref: browserRefId(ctx) };
      next.set(slot, kept);
      return kept.ref;
    },
    derived: () => null,
  };
};

/**
 * watchReads returns captures, a page view's, with types their capture
 * types and payload their payloads: each resource's wrapped so that its
 * get calls onRead(name, encoded) first, with the resource's name and the
 * arguments encoded as the resource cache keys them.
 */
export const watchReads = (captures, types, payload, onRead) =>
  captures.map((capture, i) => {
    if (types[i].kind !== "resource") return capture;
    const name = resourceName(payload[i]);
    const get = (...args) => {
      onRead(name, args.map(encodeArgument));
      return capture.get(...args);
    };
    return { ...capture, get };
  });
