// The controls of a form's sensitive fields (ui.Sensitive) and its password
// inputs across a submission in place: what each holds as the body is built
// (sentSensitive), and what it gets back once the answer shows, the server's
// page of that answer, never what was sent (restoreSensitive); split from
// form.js.

import { call, get, getAttribute, hasAttribute, set } from "./dom.js";
import { dated, unread } from "./entered.js";
import { rowless } from "./formMarker.js";
import { wasPassword } from "./formPasswords.js";
import { emptyField } from "./model.js";
import { give } from "./morphChoice.js";

/** typeAttribute returns the type attribute of control in lower case, "" without one. */
const typeAttribute = (control) => (getAttribute(control, "type") ?? "").toLowerCase();

/**
 * heldOf returns what control holds of what it sends: its checked state for
 * a checkbox or radio, its selected options for a select-multiple, its
 * value for the others.
 */
const heldOf = (control) => {
  const type = typeAttribute(control);
  if (type === "checkbox" || type === "radio") return get(control, "checked");
  if (get(control, "localName") === "select" && getAttribute(control, "multiple") !== null) return [...get(control, "selectedOptions")];
  return get(control, "value");
};

/**
 * sentSensitive maps each control of the form el named by one of the
 * sensitive fields names (a row's field without its index: Users.Pin
 * names Users.0.Pin, in every row), and each one that is or was a password
 * input or has the name of one, among passwords (formPasswords.js), which
 * the server never gives back either, to what it
 * holds, taken as a submission's body is built. Only an input, a select or a textarea
 * holds what is sent: a button, a fieldset or an output of that name is
 * left out.
 */
export const sentSensitive = (el, names, passwords) => {
  const sent = new Map();
  for (const control of get(el, "elements")) {
    const tag = get(control, "localName");
    if (tag !== "input" && tag !== "select" && tag !== "textarea") continue;
    if (wasPassword(control, passwords) || names.includes(rowless(getAttribute(control, "name")))) sent.set(control, heldOf(control));
  }
  return sent;
};

/**
 * same reports whether a control holds what it held: the same value, or the
 * same options selected.
 */
const same = (now, held) => (Array.isArray(held) ? now.length === held.length && held.every((option, i) => now[i] === option) : now === held);

/**
 * restoreSensitive gives each control of a sensitive field that still holds
 * what was submitted, sent as sentSensitive took it, what the server's page
 * of the answer shows for it: what its author wrote, never what was sent
 * (internal/coherence/blocks TestSecretKinds422Page). A text-like input and
 * a textarea get their default value (none for a password input whose
 * author wrote none), a hidden input none (its default is its live value,
 * which a script such as a challenge widget writes), a radio and each
 * option of a select their author's checked and selected: a single select
 * none of whose options its author selected shows its first enabled one, as
 * HTML's selectedness rule picks for a page parsed fresh. A checkbox written
 * with Field (data-ts-field) and not disabled is unchecked after a 422
 * (outcome), as the server writes it on a page that shows an outcome
 * (CheckboxInitialRef); after a stay it gets its author's checked, as any
 * checkbox. A control a signal writes (data-ts-model: Bind, BindAt,
 * BindField, BindGroup) holds the signal's state in its attributes, which a
 * block's render writes, so it is emptied instead (unchecked; a select
 * shows its option of "", else what the server's page shows for a value no
 * option holds), and its signal follows; a number or
 * range input over a number, whose model refuses an empty field, shows its
 * signal's zero, which the signal gets (model.js emptyField); a template that itself writes a
 * sensitive control's value from a signal it fills in a handler shows what
 * that template writes, in the browser as on the server. The radios of one
 * name are one control. A control written again while the request was in
 * flight (by the visitor, or by a script renewing a token) holds what was
 * never sent and is left, its radio group too, as is one added since. Each
 * control that changes then gets input and change, as after an edit, so a
 * signal bound to it (lazy or debounced too) follows. The radio or the option
 * an unbound one shows then is not the visitor's: it gives way to the mark of a
 * later answer (give), which is told after those events, as they would undo it.
 */
export const restoreSensitive = (sent, outcome) => {
  const radio = (control) => typeAttribute(control) === "radio";
  const moved = new Set(); // the names of the radio groups written again
  for (const [control, held] of sent) if (radio(control) && !same(heldOf(control), held)) moved.add(getAttribute(control, "name"));
  const kept = [...sent].filter(([control, held]) => same(heldOf(control), held) && !(radio(control) && moved.has(getAttribute(control, "name"))));
  for (const [control] of kept) restore(control, outcome);
  const shown = kept.flatMap(([control]) => choiceOf(control));
  for (const [control, held] of kept) {
    if (same(heldOf(control), held)) continue; // shows the same: no edit to announce
    for (const name of ["input", "change"]) call(control, "dispatchEvent", new Event(name, { bubbles: true }));
  }
  for (const choice of shown) give(...choice);
};

/**
 * choiceOf returns, in a list, what give takes for the member the unbound
 * control shows: a checked radio, or a single select's option; else [].
 */
const choiceOf = (control) => {
  if (hasAttribute(control, "data-ts-model")) return [];
  if (typeAttribute(control) === "radio") return get(control, "checked") ? [[control, control, "click"]] : [];
  if (get(control, "localName") !== "select" || hasAttribute(control, "multiple")) return [];
  return [...get(control, "selectedOptions")].map((option) => [option, control, "input"]);
};

/**
 * put writes a property of the live state only when it differs: a write makes
 * the control dirty, and a dirty one no longer follows its default.
 */
const put = (el, name, value) => {
  if (get(el, name) !== value) set(el, name, value);
};

/**
 * mayHide reports whether the input control, of type, may show text its value
 * does not tell of: "4111-22" in a number, a date with only its month, whose
 * value is "". Not every browser reports each such state (unread), so these
 * types count always. What is typed into any other one is in its value, but
 * for spaces and line breaks.
 */
const mayHide = (control, type) => type === "number" || dated.has(type) || unread(control);

/**
 * restore gives control what restoreSensitive gives it, after a 422 when
 * outcome is true, after a stay otherwise.
 */
const restore = (control, outcome) => {
  const type = typeAttribute(control);
  const bound = hasAttribute(control, "data-ts-model");
  if (type === "checkbox" || type === "radio") {
    const field = outcome && type === "checkbox" && hasAttribute(control, "data-ts-field") && !hasAttribute(control, "disabled");
    put(control, "checked", !bound && !field && get(control, "defaultChecked"));
  } else if (bound) {
    if (!emptyField(control)) set(control, "value", "");
  } else if (get(control, "localName") !== "select") {
    // Written also where the value is the same: what was typed must go.
    const write = mayHide(control, type) ? set : put;
    write(control, "value", type === "hidden" ? "" : get(control, "defaultValue"));
  }
  else for (const option of get(control, "options")) put(option, "selected", get(option, "defaultSelected"));
};
