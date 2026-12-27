// Bindings on elements: reactive attributes, class and style toggles, event
// handlers and two-way bindings of form fields.

import { text, toLower, url } from "./expr.js";
import { setStyle, styleProp } from "./style.js";
import { attributeList, get, getAttribute, getAttributeNames, hasAttribute, localName, removeAttribute, setAttribute } from "./dom.js";
import { bind, isIdentity, own, readsKept, reference } from "./wire.js";
import { handlerTargets, listen } from "./handlers.js";
import { isSettling } from "./waitingWrites.js";
import { bindModel, choosing, isHtml, writeSelect } from "./model.js";
import { bindTrigger } from "./triggers.js";
import { bindRef } from "./refs.js";
import { forgetMark, markCurrent } from "./current.js";
import { bindForm } from "./form.js";
import { bindField } from "./formField.js";
import { notePassword } from "./formPasswords.js";
import { bindGuard } from "./guard.js";
import { lastingOwner } from "./procedure.js";
import { quietOwner } from "./appEvents.js";
import { createOwner } from "./reactive.js";
import { pageTimers } from "./device.js";

// ---------------------------------------------------------------------------
// URL attributes

// The URL rule: which attributes hold a URL, by templ's classification
// (Classify in github.com/a-h/templ/internal/htmlattr), plus ping. The
// server has the same rule (URLAttr and SrcsetAttr in
// internal/render/url.go); testdata/names.json pins both.
//
// What an unsafe value becomes: on the server, the attribute is written as
// # (attr in rx/ref/forms.go) and templ then sanitizes it again by its own
// rules. Here, the first run keeps what the server wrote and each update
// writes # and then applies templ's rule too (applyAttribute, updatedText).
// A srcset attribute may not be reactive: the
// server panics, and here the binding is skipped and the rendered value
// stays (mayBind).

/**
 * The names that hold one URL after localAttributeName.
 */
const urlAttributes = new Set(["action", "archive", "background", "cite", "classid", "codebase", "data", "formaction", "href", "icon", "longdesc", "manifest", "poster", "profile", "src", "usemap", "xmlns", "ping"]);
const srcsetAttributes = new Set(["srcset", "imagesrcset"]);
const safeSchemes = new Set(["http", "https", "mailto", "tel"]);
/**
 * localAttributeName returns name in lower case, as Go's strings.ToLower
 * lowers it (expr.js toLower: U+0130 is i), without data- or a namespace
 * prefix; any name with the prefix xmlns becomes xmlns. xlink:href is href.
 */
const localAttributeName = (name) => localOf(toLower(name));
const localOf = (lower) => {
  if (lower.startsWith("data-")) return lower.slice("data-".length);
  const colon = lower.indexOf(":");
  if (colon < 0) return lower;
  if (lower.slice(0, colon) === "xmlns") return "xmlns";
  return lower.slice(colon + 1);
};
/**
 * isSrcsetAttribute reports whether name holds a list of URLs.
 */
const isSrcsetAttribute = (name) => srcsetAttributes.has(localAttributeName(name));
/**
 * isDocumentAttribute reports whether name holds a whole document, behind
 * data- or a prefix too: templ escapes its value twice.
 */
const isDocumentAttribute = (name) => localAttributeName(name) === "srcdoc";
/**
 * holdsUrl reports whether the local name holds one URL: one of
 * urlAttributes, or a name containing src, uri or url; no list of URLs.
 */
const holdsUrl = (local) => !srcsetAttributes.has(local) && (urlAttributes.has(local) || /src|uri|url/.test(local));
/**
 * isUrlAttribute reports whether name holds one URL (holdsUrl), after
 * localAttributeName.
 */
export const isUrlAttribute = (name) => holdsUrl(localAttributeName(name));

/**
 * safeUrl reports whether url is relative or has a safe scheme. It reads the
 * scheme as browsers do, so "java\tscript:" is not taken for a relative URL:
 * leading spaces and control characters are skipped, tabs and line breaks
 * ignored, case ignored. Same rule as SafeURL in internal/render/url.go.
 */
export const safeUrl = (url) => {
  const cleaned = url.replace(/^[\0-\x20]+/, "").replace(/[\t\n\r]/g, "");
  const scheme = /^([a-z][a-z0-9+.-]*):/i.exec(cleaned);
  return scheme === null || safeSchemes.has(scheme[1].toLowerCase());
};

/**
 * attributeText returns the text a reactive attribute name shows for value,
 * neither true nor false: its text, or # where the URL rule refuses it. The
 * bindings' rule (applyAttribute) and the block builder's (blockRender.js).
 */
export const attributeText = (name, value) => {
  const shown = text(value);
  return isUrlAttribute(name) && !safeUrl(shown) ? "#" : shown;
};

/**
 * templUrlAttribute reports whether templ sanitizes the value of the
 * attribute name as one URL (ContextURL of its Classify), for a name
 * mayBind allows: the names of isUrlAttribute but ping, the framework's
 * alone, and a document's (of forbiddenAttributes, which data- or a prefix
 * lets through mayBind: templ escapes it as a document, no URL); templ
 * lowers ASCII letters only.
 */
const templUrlAttribute = (name) => {
  const local = localOf(name.replace(/[A-Z]+/g, (letters) => letters.toLowerCase()));
  return local !== "ping" && !forbiddenAttributes.has(local) && holdsUrl(local);
};

/**
 * updatedText returns the text an update writes into the reactive attribute
 * name for value: attributeText's, sanitized again as templ sanitizes what
 * the server writes (expr.js url, templ.URL), so an update shows what the server
 * renders for the same value, and what a block's render writes (b.attr).
 */
const updatedText = (name, value) => {
  const shown = attributeText(name, value);
  return templUrlAttribute(name) ? url(shown) : shown;
};

// ---------------------------------------------------------------------------
// Attributes, classes and styles

/**
 * Form fields whose live state is a property that the attribute stops
 * driving once the user has interacted: property name -> element names.
 */
const formProperties = new Map([
  ["value", ["input", "textarea", "select"]],
  ["checked", ["input"]],
  ["selected", ["option"]],
]);

/** isOfChoice reports whether el is box, the one chosen, or a radio button of its group, which one without a name has not. */
const isOfChoice = (el, box) => el === box || ([el, box].every((one) => getAttribute(one, "type")?.toLowerCase() === "radio" && getAttribute(one, "name")) && getAttribute(el, "name") === getAttribute(box, "name") && get(el, "form") === get(box, "form"));

/**
 * applyAttribute follows the rendering rules of attr in rx/ref/forms.go. On
 * the first run the attribute is left as the server wrote it, but a form
 * field's property is synced, so state the browser restored on its own
 * agrees with the signal. So is open on details and dialog, which the
 * browser changes on its own and a shard update keeps (morph.js), when its
 * presence differs from the value. A select has rules of its own
 * (writeSelect). While a box is chosen (model.js choosing), checked follows
 * the attribute once the click is over; the first run in the render before
 * the click's handlers (waitingWrites.js isSettling) leaves the choice as it is:
 * no handler took it back yet.
 */
const applyAttribute = (el, name, value, first) => {
  let next = null;
  if (value === true) next = "";
  else if (value !== false) next = updatedText(name, value);
  const liveOpen = name === "open" && isHtml(el) && (localName(el) === "details" || localName(el) === "dialog");
  if (first && liveOpen && hasAttribute(el, name) !== (next !== null)) first = false;
  if (!first && getAttribute(el, name) !== next) {
    if (next === null) removeAttribute(el, name);
    else setAttribute(el, name, next);
    // A link whose destination changed may point at the page on screen now,
    // or no longer.
    if (name.toLowerCase() === "href") markCurrent(el);
  }
  // A binding that decides aria-current makes it the application's, also
  // when it finds the runtime's equal mark there (current.js); once it
  // drops the attribute, the runtime's rule applies again at its next pass.
  if (name.toLowerCase() === "aria-current") forgetMark(el, "aria-current");
  if (!isHtml(el) || !formProperties.get(name)?.includes(localName(el))) return;
  // Written only when it differs, because writing value moves the cursor to
  // the end.
  const live = name === "value" ? (next ?? "") : next !== null;
  if (localName(el) === "select") writeSelect(el, live);
  else if (name === "checked" && choosing() !== null) {
    if (!first || !isSettling() || !isOfChoice(el, choosing())) setTimeout(() => (el.checked = hasAttribute(el, "checked")), 0);
  }
  else if (el[name] !== live) el[name] = live;
};

/**
 * A class toggle shows the class name when the value is true; a style toggle
 * sets the property name to the value's text and removes it for "".
 */
const applyClass = (el, name, value) => {
  get(el, "classList").toggle(name, value === true);
};

/**
 * The rules below are the server's too (the same expressions on both sides).
 * A class name: printable ASCII without quotes, backtick, backslash and <, as
 * Tailwind writes its variants and arbitrary values ("2xl:flex",
 * "[&>p]:mt-2"); it is applied with classList, never in a selector.
 */
const className = /^[\x21-\x7E]+$/;
export const safeClassName = (name) => className.test(name) && !/["'`\\<]/.test(name);

/**
 * A style property: a lower-case CSS property, or a custom property (--x)
 * of ASCII letters in either case, digits, hyphens and underscores, set
 * with its case kept (--cardId and --cardid are two).
 */
export const safeStyleProperty = (name) => /^(?:[a-z][a-z0-9-]*|--[A-Za-z0-9_-]+)$/.test(name);

/**
 * A style value: plain words, numbers, units, colours and percentages, at
 * most 200 characters. No parentheses, quotes, colons, semicolons or
 * backslashes, so no url(), no expression and no escape can appear.
 */
export const safeStyleValue = (value) => value.length <= 200 && /^[A-Za-z0-9 .%#+_-]+$/.test(value);

/**
 * applyStyle reports false, and leaves the style alone, for a value the
 * rules refuse; prop is the binding's state (style.js), which writes the
 * value through the style object as the server would render it.
 */
const applyStyle = (el, name, value, prop) => {
  const next = text(value);
  if (next !== "" && !safeStyleValue(next)) return false;
  setStyle(el, prop, next);
  return true;
};

/**
 * bindValue binds an expression whose value apply writes to el. Its first
 * run writes nothing, as the server rendered the same value, except that a
 * form field's live state is synced and that a run that reads state the
 * browser changed since the render writes. A Style binding keeps its state
 * in prop (style.js), made before it first runs.
 */
const bindValue = (el, name, spec, ctx, apply) => {
  const prop = apply === applyStyle ? styleProp(el, name, ctx.owner) : null;
  bind(spec, ctx, (ref, fn, captures) => {
    let first = true;
    let refused = false;
    own(
      ctx,
      () => {
        let initial = first;
        first = false;
        const value = fn(...captures);
        // Where the server rendered a value the browser has changed since (a
        // shard rendered again), the first run writes too.
        if (initial && readsKept(ctx)) initial = false;
        if (initial && prop !== null) {
          // The server's value, left out when the rules refuse it.
          const shown = text(value);
          prop.server = prop.value = safeStyleValue(shown) ? shown : "";
        }
        if (apply === applyAttribute) applyAttribute(el, name, value, initial);
        else if (!initial && apply(el, name, value, prop) === false && !refused) {
          // Once per binding, and never the value: it may be what an
          // attacker wrote.
          refused = true;
          console.error(`templstack: ${ref} refused a style value`);
        }
      },
      ref,
    );
  });
};

// ---------------------------------------------------------------------------
// Markers

/**
 * A binding on an element is announced by an attribute named data-ts-REF,
 * whose value is "TOKEN KIND NAME PAYLOAD" (decision 6 of use-templ; TOKEN
 * is the page's, markerBody): kind b a reactive attribute, c a class toggle,
 * y a style toggle, e an event handler, w and d an event handler on the
 * window or the document of the element (add-window-events), t a trigger
 * (add-triggers), g a leave guard (guard.js). The kinds are the server's too
 * (browser/testdata/markers.json). The HTML parser lowercases attribute
 * names, which is harmless here: a reference holds only lower-case
 * hexadecimal digits, a dot and decimal digits. NAME keeps its case
 * (viewBox), because it travels in the value. data-ts-model (model.js),
 * data-ts-form (form.js), data-ts-field (formField.js), data-ts-ref
 * (refs.js) and data-ts-debug (debug.js) are the markers without a
 * reference.
 */
const markerPrefix = "data-ts-";
const markerValue = /^([a-z]) (\S+) ([^]*)$/;

/**
 * Attributes a reactive value may not set, the server's rule (checkAttrName
 * in rx/ref/forms.go) to the letter: a name that is not a valid attribute
 * name (white space and controls, " ' > / = < ` &); event handler
 * attributes, which run their value as script (on..., and htmx's hx-on...
 * and data-hx-on...); srcdoc, a whole document, behind data- or a prefix
 * too (isDocumentAttribute); the SVG animation
 * attributes to, from, values and by, which can set an href to a script
 * URL; style and class, which change through their toggles, which check
 * each value; srcset attributes (isSrcsetAttribute), lists of URLs that
 * safeUrl does not check; and the framework's own data-ts- markers.
 */
const forbiddenAttributes = new Set(["to", "from", "values", "by", "style", "class"]);
const forbiddenPrefixes = ["on", "hx-on", "data-hx-on", "data-ts-"];
const validAttributeName = (name) => name !== "" && !/[\0-\x20\x7f-\x9f"'>/=<`&]/.test(name);
/**
 * mayBind reports whether a reactive attribute may have name.
 */
export const mayBind = (name) => {
  const lower = name.toLowerCase();
  return validAttributeName(name) && !forbiddenAttributes.has(lower) && !isDocumentAttribute(name) && !isSrcsetAttribute(name) && !forbiddenPrefixes.some((prefix) => lower.startsWith(prefix));
};
/**
 * loadingAttributes lists the "element attribute" pairs whose reactive
 * value would load code or a document: a reactive attribute is refused
 * there and the value the server rendered stays. Elements compare by
 * localName, attributes in lower case; "svg ..." pairs count on SVG elements
 * only. The generator refuses the same list in templates
 * (internal/templgen/check.go); this one covers markers that reach the
 * browser another way.
 */
const loadingAttributes = new Set(["script src", "iframe src", "embed src", "link href", "base href", "object data", "svg script href", "svg script xlink:href"]);
const svgNamespace = "http://www.w3.org/2000/svg";
const loads = (el, name) => {
  const pair = `${localName(el)} ${name.toLowerCase()}`;
  return loadingAttributes.has(pair) || (get(el, "namespaceURI") === svgNamespace && loadingAttributes.has(`svg ${pair}`));
};
const appliers = { b: applyAttribute, c: applyClass, y: applyStyle };
export const isMarkerKind = (kind) => Object.hasOwn(appliers, kind) || Object.hasOwn(handlerTargets, kind) || kind === "t" || kind === "g";

/**
 * refusedName returns why a marker of kind on el may not name target, or
 * null.
 */
const refusedName = (kind, target, el) => {
  if (kind === "b" && (!mayBind(target) || loads(el, target))) return `attribute ${target} may not be bound`;
  if (kind === "c" && !safeClassName(target)) return `${JSON.stringify(target)} is not an allowed class name`;
  if (kind === "y" && !safeStyleProperty(target)) return `${JSON.stringify(target)} is not an allowed style property`;
  return null;
};

/**
 * markerBody returns a marker attribute's value without the token, or null
 * when the marker does not carry the page's token. ctx.token is the token,
 * null for none valid.
 */
const markerBody = (el, name, value, ctx) => {
  if (ctx.token !== null && value.startsWith(`${ctx.token} `)) return value.slice(ctx.token.length + 1);
  // Silent on purpose: a hostile page could flood the console. In
  // development a real bug should show, once per element.
  if (ctx.dev && !reportedElements.has(el)) {
    reportedElements.add(el);
    console.error(`templstack: ${name} without the page's token ignored`);
  }
  return null;
};
const reportedElements = new WeakSet();

/**
 * markerRanks orders the markers of one element: the two-way binding first,
 * the form's submission last, every other marker between, as written.
 */
const markerRanks = new Map([
  ["data-ts-model", 0],
  ["data-ts-form", 2],
]);

/**
 * triggerContext returns the context a trigger NAME binds in. A leave
 * handler gets an owner of its own, whose procedure calls survive the
 * release of the page (procedure.js); a flash or failure handler too, whose
 * calls' flashes and failures call no such handler (appEvents.js), and
 * whose refs are those its render bound (refs.js). The run of mount, flash
 * and failure, which nothing starts again, belongs to the page (life): a
 * render of its part does not stop it at a call (procedure.js). The new
 * content runs visible, size and interval again.
 */
const triggerContext = (name, ctx) => {
  switch (name) {
    case "leave":
      return { ...ctx, owner: lastingOwner(createOwner(ctx.signals, ctx.owner)) };
    case "flash":
    case "failure":
      return { ...ctx, owner: quietOwner(createOwner(ctx.signals, ctx.owner)), refOwner: ctx.owner, life: ctx.page };
    case "mount":
      return { ...ctx, life: ctx.page };
    default:
      return ctx;
  }
};

export const bindElement = (el, ctx) => {
  notePassword(el); // also one without a marker, which a render inserted
  // Most elements carry no marker: their names tell, without a copy of
  // their attributes.
  if (!getAttributeNames(el).some((name) => name.startsWith(markerPrefix))) return;
  // A copy, because a binding may change the list. The two-way binding
  // goes first, whatever the attribute order: its listeners then run before
  // every handler's, so a handler for input or change sees the signal
  // already updated.
  // The form's submission goes last, so the element's own submit handlers
  // run before it and can prevent it.
  const rank = (name) => markerRanks.get(name) ?? 1;
  const markers = attributeList(el).sort((a, b) => rank(a.name) - rank(b.name));
  for (const { name, value: written } of markers) {
    if (!name.startsWith(markerPrefix)) continue;
    const value = markerBody(el, name, written, ctx);
    if (value === null) continue;
    if (name === "data-ts-model") {
      bindModel(el, value, ctx);
      continue;
    }
    if (name === "data-ts-form") {
      bindForm(el, value, ctx);
      continue;
    }
    if (name === "data-ts-field") {
      bindField(el, value, ctx);
      continue;
    }
    if (name === "data-ts-debug") {
      // The debug list (rx/debug): its module is loaded only on a page that
      // announces development mode, never on another.
      if (ctx.dev && value === "signals") {
        import("./debug.js").then(
          (debug) => debug.showSignals(el, ctx),
          (error) => console.error("templstack: debug list skipped", error),
        );
      }
      continue;
    }
    if (name === "data-ts-ref") {
      // "ID": N, or INSTANCE:N inside a shard, as signal identities; bN
      // for a ref first made by a render in the browser (refs.js).
      const id = /^[0-9]+$/.test(value) ? Number(value) : value;
      if (isIdentity(id) || /^b[0-9]+$/.test(id)) bindRef(el, id, ctx);
      else console.error("templstack: binding data-ts-ref skipped", new Error("malformed element reference"));
      continue;
    }
    const ref = name.slice(markerPrefix.length);
    const parts = markerValue.exec(value);
    const known = parts !== null && isMarkerKind(parts[1]);
    if (!reference.test(ref) || !known) {
      // The value stays out of the console: it may hold a token.
      console.error(`templstack: binding ${reference.test(ref) ? ref : name} skipped`, new Error(`malformed marker ${name}`));
      continue;
    }
    const [, kind, target, payload] = parts;
    const refusal = refusedName(kind, target, el);
    if (refusal !== null) {
      console.error(`templstack: binding ${ref} skipped`, new Error(refusal));
      continue;
    }
    // A leave guard (guard.js) has a payload of its own.
    if (kind === "g") {
      bindGuard(el, target, payload, ref, ctx);
      continue;
    }
    const spec = `${ref} ${payload}`;
    if (kind === "t") {
      // target is NAME[/OPTIONS].
      const context = triggerContext(target.split("/")[0], ctx);
      // A run of the page keeps its ui.After timers per element (device.js).
      bind(spec, context, (ref, fn, captures) => bindTrigger(el, target, ref, fn(...captures), context.owner, context.life && pageTimers(el, ref, ctx.page)));
    }
    else if (Object.hasOwn(handlerTargets, kind)) {
      // An event handler's run belongs to the page, as a mount's.
      const run = { ...ctx, life: ctx.page };
      bind(spec, run, (ref, fn, captures) => listen(el, kind, target, ref, fn(...captures), ctx.owner, pageTimers(el, ref, ctx.page), ctx));
    }
    else bindValue(el, target, spec, ctx, appliers[kind]);
  }
};
