// The choice of a control the visitor picks from (a select, a checkbox, a
// radio button, a range, a color, a date, a number), put back when it was a
// move (navigateMove.js): the page on screen, and so the control, stays what
// it was until the next one is shown. And whether the choice is made yet
// (isMade).

import { call, get, getAttribute, has, listen, localName, ownerDocument, set } from "./dom.js";
import { dated, lagsBehind, typeOf } from "./entered.js";
import { runWaiting } from "./handlers.js";
import { bindingOf } from "./model.js";

/** before holds, per control, what puts back the choice it had as the visitor turned to it. */
const before = new WeakMap();
/** choosing are the controls changed since, whose choice is not made. */
const choosing = new WeakSet();
/** keyed are the controls a key was pressed in since they got the focus. */
const keyed = new WeakSet();

const isPicker = (el) => has(el, "localName") && ["input", "select"].includes(localName(el)) && !lagsBehind(el);

/** isKeyed reports whether el is a date or a time typed part by part: the browser says change at the first digit of the year. */
export const isKeyed = (el) => dated.has(typeOf(el)) && keyed.has(el);

/**
 * isLeft reports whether the control el, which tells focusout, lost the focus
 * to something else in the page: a window that loses it tells focusout too.
 */
export const isLeft = (el) => get(ownerDocument(el), "activeElement") !== el;

/**
 * isMade reports whether the choice of the visitor's event, input or change,
 * in the control el is over as a handler of it writes, maybe delayed: a
 * range dragged, a number typed and a color say each step as input and the
 * end as change; a date typed ends when it is left, or with Enter.
 */
export const isMade = (el, event) => (event.type !== "input" && !isKeyed(el)) || !choosing.has(el);

/** group returns the radio buttons of el's group. */
const group = (el) => {
  const form = has(el, "form") ? get(el, "form") : null;
  const same = (other) => typeOf(other) === "radio" && getAttribute(other, "name") === getAttribute(el, "name") && (has(other, "form") ? get(other, "form") : null) === form;
  return [...call(ownerDocument(el), "querySelectorAll", "input")].filter(same);
};

const options = (el) => [...call(el, "querySelectorAll", "option")];

/** choice returns what gives el the choice it has now, or, with written true, the one its markup gives it. */
const choice = (el, written = false) => {
  const marked = (of, name, attribute) => get(of, written ? attribute : name) === true;
  switch (typeOf(el)) {
    case "file":
      return () => {}; // no script chooses a file
    case "select": {
      const chosen = options(el).filter((option) => marked(option, "selected", "defaultSelected"));
      return () => options(el).forEach((option) => set(option, "selected", chosen.includes(option)));
    }
    case "radio": {
      const chosen = group(el).filter((radio) => marked(radio, "checked", "defaultChecked"));
      return () => group(el).forEach((radio) => set(radio, "checked", chosen.includes(radio)));
    }
    case "checkbox": {
      const on = marked(el, "checked", "defaultChecked");
      return () => set(el, "checked", on);
    }
    default: {
      const value = get(el, written ? "defaultValue" : "value");
      return () => set(el, "value", value);
    }
  }
};

/** over ends the choice being made in el: a delayed handler of it that still waits runs now, so its move is no later than the choice. */
const over = (el) => {
  choosing.delete(el);
  runWaiting(el);
};

/** noteChoices notes the choice of each control of document as the visitor turns to it, before a press or a key changes it. */
export const noteChoices = (document) => {
  const on = (types, run) => types.forEach((type) => listen(document, type, (event) => isPicker(event.target) && run(event.target, event), { capture: true, passive: true }));
  on(["focusin", "pointerdown", "keydown"], (target) => {
    if (choosing.has(target)) return;
    const back = choice(target);
    for (const el of typeOf(target) === "radio" ? group(target) : [target]) before.set(el, back);
  });
  on(["keydown"], (target, { key }) => {
    keyed.add(target);
    if (key === "Enter" && dated.has(typeOf(target))) over(target);
  });
  on(["input"], (target) => choosing.add(target));
  // A delayed handler of the change itself is left waiting by a listener that
  // runs after this one: it runs once the event is over.
  on(["change"], (target) => isKeyed(target) || (over(target), setTimeout(() => runWaiting(target))));
  on(["focusout"], (target) => isLeft(target) && (over(target), keyed.delete(target)));
};

/** putBack gives el the choice of the page on screen: a bound one its signal's, any other the one noted, or its markup's. */
export const putBack = (el) => {
  const binding = bindingOf(el);
  if (binding !== undefined) binding.show();
  else (before.get(el) ?? choice(el, true))();
};
