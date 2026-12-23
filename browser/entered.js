// What the visitor entered into a field: whether it holds something its
// markup does not give it, and the property that holds it.

import { call, get, getAttribute, has, hasAttribute, localName, ownerDocument, setAttribute } from "./dom.js";

/** typeOf returns the type of an input in lower case, the element's name for any other. */
export const typeOf = (el) => (localName(el) === "input" ? (getAttribute(el, "type") ?? "text").toLowerCase() : localName(el));

/** checked are the inputs that hold a mark. */
export const checked = new Set(["checkbox", "radio"]);

/** dated are the inputs whose value is typed part by part, or picked. */
export const dated = new Set(["date", "time", "datetime-local", "month", "week"]);

/** untyped are the inputs a visitor picks a value of, or presses; any other takes typed text. */
const untyped = new Set([...checked, ...dated, "range", "color", "file", "hidden", "button", "submit", "reset", "image"]);

/** takesTyping reports whether el is a field text is typed into. */
export const takesTyping = (el) => localName(el) === "textarea" || (localName(el) === "input" && !untyped.has(typeOf(el)));

/**
 * lagsBehind reports whether the page may lag behind what is typed into el: a
 * field of text, but no number, whose digits name other records on the way.
 */
export const lagsBehind = (el) => takesTyping(el) && typeOf(el) !== "number";

/** unread reports whether the field el shows text its type does not take, which no script can read. */
export const unread = (el) => has(el, "validity") && get(el, "validity")?.badInput === true;

/** holds names the property that holds what is entered into the field el, null for one no script puts back. */
export const holds = (el) => {
  const type = typeOf(el);
  if (type === "file" || (type === "select" && hasAttribute(el, "multiple"))) return null;
  return checked.has(type) ? "checked" : "value";
};

/** given are the attributes that give an input its value when it is made: a clone would take its live one. */
const given = ["type", "min", "max", "step", "multiple", "value", "checked"];

/**
 * edited reports whether the field el holds something else than a new one of
 * its markup: a range without a value holds the middle, a select its first
 * option or none.
 */
export const edited = (el) => {
  switch (localName(el)) {
    case "textarea":
      return get(el, "value") !== get(el, "defaultValue");
    case "select": {
      const chosen = (select) => [...call(select, "querySelectorAll", "option")].map((option) => get(option, "selected")).join();
      return chosen(el) !== chosen(call(el, "cloneNode", true));
    }
  }
  const fresh = call(ownerDocument(el), "createElement", "input");
  for (const name of given) if (hasAttribute(el, name)) setAttribute(fresh, name, getAttribute(el, name));
  const name = checked.has(typeOf(el)) ? "checked" : "value";
  return get(el, name) !== get(fresh, name);
};
