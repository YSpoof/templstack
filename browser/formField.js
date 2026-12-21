// The aria attributes of a control written by f.Field, which follow the
// errors of its form instance in place (bindField); split from form.js.
import { effect } from "./reactive.js";
import { removeAttribute, setAttribute } from "./dom.js";
import { captured, formState, isErrorKey, isErrors, notePassword } from "./form.js";

/**
 * bindField makes the aria attributes of the control el, written by
 * f.Field with the marker value [CAPTURE, PATH, ID] or [CAPTURE, PATH, ID,
 * HINTS], HINTS the ids of ui.DescribedBy between single spaces, follow
 * the errors of its form instance: while PATH has an error,
 * aria-invalid="true" and aria-describedby="HINTS ID", else
 * aria-describedby="HINTS" alone (neither without hints). HINTS is read
 * once from the marker: a block that renders again rebuilds the element,
 * and binds its new marker. The first run only subscribes: the server
 * rendered them for the errors it shows, as for a reactive text.
 */
export const bindField = (el, value, ctx) => {
  let state;
  let path;
  let id;
  let hints;
  try {
    const parsed = JSON.parse(value);
    if (!Array.isArray(parsed) || parsed.length < 3 || parsed.length > 4) throw new Error("[CAPTURE, PATH, ID] or [CAPTURE, PATH, ID, HINTS] expected");
    const instance = captured(parsed[0], ctx);
    [, path, id, hints] = parsed;
    if (instance === null || !isErrors(instance[2]) || path === "" || !isErrorKey(path) || typeof id !== "string" || id === "") throw new Error("[CAPTURE, PATH, ID] or [CAPTURE, PATH, ID, HINTS] expected");
    if (parsed.length === 4 && (typeof hints !== "string" || !/^[^ \t\n\f\r]+( [^ \t\n\f\r]+)*$/.test(hints))) throw new Error("[CAPTURE, PATH, ID, HINTS] expected, HINTS ids between single spaces");
    state = formState(...instance, ctx);
  } catch (error) {
    console.error("templstack: binding data-ts-field skipped", error);
    return;
  }
  notePassword(el); // also one a render added to its form later
  let first = true;
  const stop = effect(() => {
    const invalid = Object.hasOwn(state.shown.get(), path);
    if (first) {
      first = false;
      return;
    }
    if (invalid) {
      setAttribute(el, "aria-invalid", "true");
      setAttribute(el, "aria-describedby", hints === undefined ? id : `${hints} ${id}`);
      return;
    }
    removeAttribute(el, "aria-invalid");
    if (hints === undefined) removeAttribute(el, "aria-describedby");
    else setAttribute(el, "aria-describedby", hints);
  }, `field ${path}`);
  ctx.owner.onDispose(stop);
};
