// The fake of an element's style object, for fakeDom.mjs: properties in a
// map, with the methods on the prototype, where the runtime reaches them
// (dom.js), and every write recorded in styleWrites. A browser also
// reflects the properties into the style attribute; the fake does not, so
// a test sees what was written to the attribute itself.

// styleWrites records ["setProperty", name, value] and ["removeProperty",
// name] for each write, in order.
export const styleWrites = [];

/**
 * parseStyle reads a style attribute's text as a browser does: each "name:
 * value" pair, a later one of a name winning; a declaration without a value
 * ("color:") is invalid, so it is dropped.
 */
export const parseStyle = (text) =>
  new Map(
    text
      .split(";")
      .map((part) => part.split(/:(.*)/s, 2).map((s) => s.trim()))
      .filter(([name, value]) => name && value),
  );

export class StyleDeclaration {
  properties = new Map();

  get length() {
    return this.properties.size;
  }

  item(i) {
    return [...this.properties.keys()][i] ?? "";
  }

  setProperty(name, value) {
    styleWrites.push(["setProperty", name, String(value)]);
    this.properties.set(name, String(value));
  }

  removeProperty(name) {
    styleWrites.push(["removeProperty", name]);
    this.properties.delete(name);
  }

  getPropertyValue(name) {
    return this.properties.get(name) ?? "";
  }
}

/**
 * blocked empties el's style object, as a browser does for a style attribute
 * that a content security policy without 'unsafe-inline' for style
 * attributes refuses: the attribute stays, its declarations do not apply.
 */
export const blocked = (el) => {
  el.style.properties = new Map();
  return el;
};
