// The forms and raw HTML of a render the browser makes (design-universal-
// forms 1.2 and 3): what the block builder (blockRender.js) writes for
// { f.Attrs()... }, { f.Field(path)... }, { f.ErrorFor(path)... } and
// @templ.Raw(s), byte for byte as the server's templ code writes them
// (browser/testdata/formrender.json); on a page that shows a failed
// submission, the controls' values come from what the page's table holds
// of it (member o). The static part of a form's marker is its descriptor,
// which the page's table carries (signalTable.js formDescriptor); the
// action is built from the page's address (formAction.js), or from the one
// the form declares (ui.Action, formMarker.js fixedAction).

import { formAction, queryEscape } from "./formAction.js";
import { fixedAction } from "./formMarker.js";
import { formDescriptor } from "./signalTable.js";
import { untracked } from "./reactive.js";
import { Panic, registerForms, text } from "./expr.js";
import { decodeValue, parseValueType } from "./wireValues.js";
import { isErrorKey } from "./form.js";

/**
 * sortedErrors returns errors with its keys in sorted order, as the server
 * writes a form's errors (json.Deterministic).
 */
const sortedErrors = (errors) => Object.fromEntries(Object.keys(errors).sort().map((path) => [path, errors[path]]));

/**
 * markerEntry returns the entry of the marker data-ts-form of the instance
 * key of the form of descriptor d, [NAME, MULTIPART, LIMIT, FIELDS,
 * SENSITIVE, SHARDS, RESOURCES, TIMELIMIT?, ACTION?, HOOKLIMIT?] with null
 * for a list the form does not declare: [NAME] growing to [NAME, LIMIT,
 * KEY, FIELDS, SENSITIVE, SHARDS, RESOURCES, TIMELIMIT, ACTION, HOOKLIMIT]
 * only as far as the form needs, as the server's FormDescriptor.Marker
 * writes it.
 */
export const markerEntry = ([name, multipart, limit, direct, sensitive, shards, resources, ...rest], key) => {
  if (rest.length > 0) return [name, limit, key, direct ?? [], sensitive ?? [], shards ?? [], resources ?? [], ...rest];
  const entry = [name];
  const declares = shards !== null || resources !== null;
  const lists = direct !== null || sensitive !== null || declares;
  if (multipart || key !== "" || lists) entry.push(limit);
  if (key !== "" || lists) entry.push(key);
  if (lists) entry.push(direct ?? []);
  if (sensitive !== null || declares) entry.push(sensitive ?? []);
  if (declares) entry.push(shards ?? []);
  if (resources !== null) entry.push(resources);
  return entry;
};

/**
 * errorId returns the id of the element that shows the error of the field
 * path of the instance key of the form name, as the server's FormErrorID
 * writes it.
 */
const errorId = (name, key, path) => (key === "" ? `ts:${name}:${path}` : `ts:${name}:${queryEscape(key)}:${path}`);

/**
 * fieldPath panics, naming the form and method, as the server's Field and
 * ErrorFor do, for a path outside the grammar of a field path (form.js
 * isErrorKey, the server's ValidFieldPath), which is no field of any input.
 * A path of that form the input does not have, the server alone knows.
 */
const fieldPath = (form, method, path) => {
  if (typeof path !== "string" || path === "" || !isErrorKey(path)) throw new Panic(`ui: form ${JSON.stringify(form.name)}: ${method}: ${JSON.stringify(path)} is no field of the input`);
};

/** scriptStart matches the start of a script element's start tag in HTML. */
const scriptStart = /<script(?=[\t\n\f\r />])/gi;
/** tagAttribute reads the next attribute of a start tag (name and value), or its end (">"). */
const tagAttribute = /[\t\n\f\r /]*(?:(>)|([^\t\n\f\r />][^\t\n\f\r />=]*)(?:[\t\n\f\r ]*=[\t\n\f\r ]*(?:"([^"]*)"|'([^']*)'|([^\t\n\f\r >]*)))?)/y;
/** scriptEnd matches what ends a data block's content. */
const scriptEnd = /<\/script/gi;
/**
 * dataType matches the type of a data block the runtime knows: the HTML
 * standard strips ASCII white space and compares ASCII case-insensitively;
 * such a script element is never executed.
 */
const dataType = /^[\t\n\f\r ]*application\/(?:ld\+)?json[\t\n\f\r ]*$/i;
let scriptReported = false;

/**
 * scriptType returns the value of the first type attribute of the start tag
 * of a script element in s from at, undefined when it has none, with the
 * index after the tag; null for a tag that does not end. A value written
 * with character references is compared as written: such a script counts
 * as executable.
 */
const scriptType = (s, at) => {
  let type;
  for (tagAttribute.lastIndex = at; ; ) {
    const m = tagAttribute.exec(s);
    if (!m) return null;
    if (m[1]) return { type, end: tagAttribute.lastIndex };
    if (type === undefined && m[2].toLowerCase() === "type") type = m[3] ?? m[4] ?? m[5] ?? "";
  }
};

/**
 * executableScript reports whether the HTML s holds a script element a
 * document would execute: any but a data block of type application/ld+json
 * or application/json, whose content runs up to the next "</script". In
 * doubt (a tag that does not end), it does.
 */
export const executableScript = (s) => {
  let after = 0;
  for (const m of s.matchAll(scriptStart)) {
    if (m.index < after) continue;
    const tag = scriptType(s, m.index + m[0].length);
    if (!tag || tag.type === undefined || !dataType.test(tag.type)) return true;
    scriptEnd.lastIndex = tag.end;
    if (!scriptEnd.exec(s)) return false;
    after = scriptEnd.lastIndex;
  }
  return false;
};

/**
 * formMethods returns the methods of the builder b of a render with ctx that
 * write forms and raw HTML; esc is the builder's escaping of an attribute
 * value. A form is the value a form capture decodes to (form.js form), with
 * its name, key and the errors its instance shows. The page's address is
 * ctx.location (in a view navigation, the destination's), else the
 * window's.
 */
export const formMethods = (ctx, esc) => {
  const marker = (fields) => esc(`${ctx.token} ${fields}`);
  // What a control shows is read untracked: the field's binding follows the
  // errors, and the control holds what the visitor sent or typed since.
  /** shown returns the errors the instance of form shows. */
  const shown = (form) => untracked(() => form.errors());
  return {
    /**
     * formAttrs writes { f.Attrs()... }: method, the action (the declared
     * one of ui.Action, else the page's address's), the enctype of a
     * multipart form, and the marker data-ts-form. A form without a
     * descriptor in the page's table throws, which fails the render.
     */
    formAttrs(form) {
      const d = formDescriptor(form.name);
      if (d === undefined) throw new Error(`form ${JSON.stringify(form.name)} has no descriptor in the page's table`);
      const action = (d[8] ?? null) === null ? formAction(ctx.location ?? ctx.view.location, form.name, form.key) : fixedAction(d[8], form.name, form.key);
      const enctype = d[1] ? ` enctype="multipart/form-data"` : "";
      return ` method="post" action="${esc(action)}"${enctype} data-ts-form="${marker(JSON.stringify(markerEntry(d, form.key)))}"`;
    },
    /**
     * formField writes { f.Field(path)... } as the generator chose its kind
     * for the element (value, hidden, checked, name, password or ""; a
     * password input writes what "" writes): the name; on a
     * page that shows a failed submission of the instance (form.outcome),
     * value (kinds value and hidden) from the first text sent, or checked
     * where the texts sent hold own, the element's own value; while the
     * instance shows an error for path, aria-invalid; aria-describedby with
     * hints, the ids of ui.DescribedBy, then the error's id while it shows;
     * then, but for a hidden input and kind name, the marker
     * data-ts-field="[CAPTURE, PATH, ID]", or [CAPTURE, PATH, ID, HINTS]
     * with hints, the capture written inline with the errors shown. A hint
     * that is no id (empty, with ASCII whitespace, a lone surrogate) panics,
     * as the server's does.
     */
    formField(form, path, kind, own, ...hints) {
      fieldPath(form, "Field", path);
      for (const h of hints) {
        if (typeof h !== "string" || h === "" || /[ \t\n\f\r]/.test(h) || !h.isWellFormed()) throw new Panic(`ui: form ${JSON.stringify(form.name)}: Field: ui.DescribedBy: ${JSON.stringify(h)} is no id: write a text without whitespace`);
      }
      let attrs = ` name="${esc(path)}"`;
      const sent = untracked(() => form.outcome())?.texts[path] ?? [];
      if ((kind === "value" || kind === "hidden") && (sent[0] ?? "") !== "") attrs += ` value="${esc(sent[0])}"`;
      if (kind === "checked" && sent.includes(text(own))) attrs += " checked";
      if (kind === "hidden" || kind === "name") return attrs;
      const errors = sortedErrors(shown(form));
      const id = errorId(form.name, form.key, path);
      const members = hints.length === 0 ? [path, id] : [path, id, hints.join(" ")];
      const invalid = Object.hasOwn(errors, path);
      const described = invalid ? [...hints, id] : hints;
      if (invalid) attrs += ` aria-invalid="true"`;
      if (described.length > 0) attrs += ` aria-describedby="${esc(described.join(" "))}"`;
      const capture = form.key === "" ? [form.name, errors] : [form.name, form.key, errors];
      return `${attrs} data-ts-field="${marker(JSON.stringify([capture, ...members]))}"`;
    },
    /**
     * errorFor writes { f.ErrorFor(path)... }: aria-live="polite" and the
     * id, in the order templ writes a map's attributes; quiet, beside a role
     * or aria-live of the element's own, the id alone.
     */
    errorFor(form, path, quiet) {
      fieldPath(form, "ErrorFor", path);
      const id = ` id="${esc(errorId(form.name, form.key, path))}"`;
      return quiet ? id : ` aria-live="polite"${id}`;
    },
    /**
     * raw writes @templ.Raw(s): s unescaped, as templ writes it. A script
     * element in it runs when the server's page loads, never after a render
     * in the browser: in development that is reported, once. A data block
     * (executableScript) never runs, and is not reported.
     */
    raw(s) {
      if (ctx.dev && !scriptReported && executableScript(s)) {
        scriptReported = true;
        console.error("templstack: templ.Raw writes a script element, which runs on a first load but never after a render in the browser");
      }
      return s;
    },
  };
};

/**
 * formValues is f.Values(initial) translated ($.formValues): the input of
 * the failed submission of form the page shows (member o of its table, or
 * of the answer to a submission in place), decoded as the type typeText;
 * else initial. What reads it follows the form's answers.
 */
export const formValues = (form, initial, typeText) => {
  const input = form.outcome()?.input ?? null;
  return input === null ? initial : decodeValue(parseValueType(typeText), input);
};

/**
 * notInKey matches what a key's UTF-8 cannot hold: a character
 * unicode.IsControl reports (C0, DEL and C1), and a lone surrogate, which
 * has no UTF-8.
 */
const notInKey = /[\u0000-\u001f\u007f-\u009f]|[\ud800-\udbff](?![\udc00-\udfff])|(?<![\ud800-\udbff])[\udc00-\udfff]/;

/**
 * formAt is f.At(key) translated as the binding of an instance
 * ($.formAt): the instance key of form, the form itself. A key the server's
 * At refuses (ValidFormKey: 1 to 128 bytes of UTF-8 without control
 * characters, a lone surrogate being no UTF-8) panics, naming the form, as
 * At does, and so does an instance with a key already.
 */
export const formAt = (form, key) => {
  if (form.key !== "") throw new Panic(`ui: form ${JSON.stringify(form.name)}: At on the instance ${JSON.stringify(form.key)}, which has a key already`);
  const bytes = new TextEncoder().encode(key).length;
  if (key === "" || bytes > 128 || notInKey.test(key)) {
    throw new Panic(`ui: form ${JSON.stringify(form.name)}: At: the key is not 1 to 128 bytes of UTF-8 without control characters`);
  }
  return form.at(key);
};

registerForms({ formMethods, formValues, formAt });
