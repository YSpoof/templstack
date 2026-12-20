// The builder's methods (blockRender.js) for the markers whose payload holds
// more than an expression's captures: a two-way binding to a field of the
// struct a signal holds or of a keyed row (rx/ref BindFieldRef, BindAtRef,
// their Content forms and OpenRef around them) and the leave guard
// (ConfirmLeaveRef). Each writes the server's attributes byte for byte, but
// for the payload: @N, an entry of the render's live list, which the bind
// pass reads where the server's page has JSON (model.js, guard.js). The
// triggers on.Leave, on.Flash and on.Failure need nothing here: b.on("t",
// ...) writes TriggerRef's marker. The module loads with a module of
// generated code that calls these methods (ui/assets.go builderImports), and
// registers them with blockRender.js.

import { registerMarkers } from "./blockRender.js";
import { text } from "./expr.js";
import { rowOf, zeros } from "./keyedModel.js";
import { untracked } from "./reactive.js";
import { signalInfo } from "./wire.js";

/**
 * markerMethods returns these methods of the builder b: marker puts the
 * page's token before a marker's fields, push adds an entry to the live list
 * and returns its @N, fn returns the function of an expression, modelAttr
 * writes data-ts-model for a payload and an option, bound records the value
 * of a binding that writes the marker alone, for a select's options and a
 * textarea's content (blockRender.js).
 */
export const markerMethods = (b, { marker, push, fn, modelAttr, bound }) => {
  /**
   * field writes a field binding of value now with payload: in the form
   * field, value, or checked for a bool (fieldAttrs); open, checked written
   * open (OpenRef); content, the marker alone, its value recorded
   * (fieldContent). option is
   * Lazy's or Debounce's text, or "". It throws where the server panics.
   */
  const field = (form, now, payload, option) => {
    const bool = typeof now === "boolean";
    if (bool && option !== "") throw new Error("a checkbox or details element writes its signal at once; Lazy and Debounce apply to text and number fields");
    let attrs = "";
    switch (form) {
      case "field":
        attrs = bool ? b.attrValue("checked", false, now) : b.attrValue("value", false, text(now));
        break;
      case "open":
        if (!bool) throw new Error("ref.OpenRef: a binding on <details> takes a bool: its open state");
        attrs = b.attrValue("open", false, now);
        break;
      case "content":
        bound(text(now), true);
        break;
    }
    return attrs + modelAttr(payload, option);
  };
  return {
    /** bindField writes BindField(s, name, option) in form. */
    bindField: (form, s, name, option) => field(form, untracked(() => s.get())[name], [s, [name]], option),
    /**
     * bindAt writes BindAt(rows, key, name, option) in form: the field of
     * the first row whose Key is key, its zero value when none is.
     */
    bindAt(form, rows, key, name, option) {
      const row = rowOf(untracked(() => rows.get()), key);
      const now = row === undefined ? zeros[new Map(signalInfo.get(rows).type.element.fields).get(name).kind] : row[name];
      return field(form, now, [rows, text(key), name], option);
    },
    /**
     * guard writes ConfirmLeave: the marker of the condition's expression
     * ref over captures; the live entry holds the message.
     */
    guard: (ref, captures, message) => ` data-ts-${ref}="${b.esc(marker(`g leave ${push({ ref, fn: fn(ref), captures, message })}`))}"`,
  };
};

registerMarkers(markerMethods);
