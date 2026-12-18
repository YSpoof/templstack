// The style object of elements with the framework's Style marker (rx.Style,
// style-object-bounds). A content security policy with style-src 'self'
// and no style-src-attr 'unsafe-inline' makes the browser ignore the style
// attribute of the markup and blocks setAttribute("style", ...), while the
// style object stays writable. So the runtime writes the styles of a Style
// element through the style object, from the server's own form of the
// attribute, and of no other element: any other style attribute is written
// as an attribute, which such a policy blocks, as its operator asked.

import { attributeList, call, get, getAttribute } from "./dom.js";

/**
 * serverForm is the style attribute as the server writes it (StyleRef in
 * rx/ref, render.StaticDeclarations): "name:value;" for each declaration,
 * no space around the colon, every one ended by a semicolon. A name is a
 * lower-case property or a custom one (--x, any case, safeStyleProperty);
 * a value holds letters, digits, space and . % # + _ - ( ) , only, never
 * url(, its parentheses balanced (render.StaticDeclarations), and may be
 * empty.
 */
const serverForm = /^(?:(?:[a-z][a-z0-9-]*|--[A-Za-z0-9_-]+):[A-Za-z0-9 .%#+_(),-]*;)*$/;

/**
 * parseStyle returns the declarations of text in the server's form, as
 * [name, value] pairs in order, or null for text in any other form, which
 * the runtime then leaves alone.
 */
export const parseStyle = (text) => {
  if (!serverForm.test(text) || /url\(/i.test(text)) return null;
  const declarations = text
    .split(";")
    .slice(0, -1)
    .map((declaration) => {
      const colon = declaration.indexOf(":");
      return [declaration.slice(0, colon), declaration.slice(colon + 1)];
    });
  return declarations.every(([, value]) => balanced(value)) ? declarations : null;
};

/**
 * balanced reports whether every parenthesis of value closes one opened
 * before it, and every one opened is closed.
 */
const balanced = (value) => {
  let depth = 0;
  for (const c of value) {
    if (c === "(") depth++;
    else if (c === ")" && --depth < 0) return false;
  }
  return depth === 0;
};

/**
 * styled reports whether el carries a Style marker (data-ts-REF="TOKEN y
 * ...") of token, the token of the render it came with. A marker without
 * it, which content from user data may hold, does not count.
 */
export const styled = (el, token) =>
  token !== null && token !== undefined && attributeList(el).some((a) => a.name.startsWith("data-ts-") && a.value.startsWith(`${token} y `));

/**
 * applied holds, per element, the names of the properties the runtime
 * answers for: those of the server's text it last took, and those its
 * bindings set since. Only these are removed or compared: a transition's
 * temporary view-transition-name, or what the application's own script
 * set, stays.
 */
const applied = new WeakMap(); // el -> Set of names

/**
 * owned returns the names el's style object holds for the runtime: at
 * first, those of its attribute, the server's text, whether the browser or
 * the runtime applied it.
 */
const owned = (el) => {
  let names = applied.get(el);
  if (names === undefined) {
    names = new Set((parseStyle(getAttribute(el, "style") ?? "") ?? []).map(([name]) => name));
    applied.set(el, names);
  }
  return names;
};

/**
 * applyDeclarations gives the style object of el declarations, in order, an
 * empty value left out, in place of the properties the runtime answers for:
 * what a browser makes of the server's attribute, other properties left.
 */
const applyDeclarations = (el, declarations) => {
  const style = get(el, "style");
  for (const name of owned(el)) if (call(style, "getPropertyValue", name) !== "") call(style, "removeProperty", name);
  for (const [name, value] of declarations) if (value !== "") call(style, "setProperty", name, value);
  applied.set(el, new Set(declarations.map(([name]) => name)));
};

/**
 * answered holds, per element the morph kept, the style text of the answer
 * it took: the morph writes its declarations to the style object, not the
 * attribute, and the new render's bindings read it here.
 */
const answered = new WeakMap(); // el -> text

/**
 * answerStyle gives el, a kept element with a Style marker, the style text of
 * a shard answer: its declarations, when in the server's form, become the
 * style object's. Text equal to the last the element took, from the server
 * or an answer, writes nothing.
 */
export const answerStyle = (el, text) => {
  if ((answered.get(el) ?? getAttribute(el, "style")) === text) return;
  answered.set(el, text);
  const declarations = parseStyle(text);
  if (declarations !== null) applyDeclarations(el, declarations);
};

/**
 * forgetAnswer is told that the morph writes or removes the style attribute
 * of el itself: the text el took through its style object no longer holds,
 * and the properties the runtime set from it go, as a strict policy leaves
 * an element without a marker unstyled.
 */
export const forgetAnswer = (el) => {
  answered.delete(el);
  if (applied.has(el)) applyDeclarations(el, []);
  applied.delete(el);
};

/**
 * elements holds, per element with Style bindings, the state of its
 * render's bindings: owner, the render's owner; declarations, the server's
 * attribute parsed ([] when not in its form); props, the bindings in marker
 * order, each { name, server, value }.
 */
const elements = new WeakMap();

/**
 * styleProp returns the state of a new Style binding of property name on
 * el, in the render of owner. The first binding of an element in a render
 * gives the element the server's declarations through its style object
 * when that holds none of their properties: a policy without
 * 'unsafe-inline' for style attributes made the browser ignore the
 * attribute. Where the attribute applied, nothing is written.
 */
export const styleProp = (el, name, owner) => {
  let state = elements.get(el);
  if (state?.owner !== owner) {
    const declarations = parseStyle(answered.get(el) ?? getAttribute(el, "style") ?? "") ?? [];
    state = { owner, declarations, props: [] };
    elements.set(el, state);
    owned(el);
    const style = get(el, "style");
    if (declarations.length > 0 && declarations.every(([name]) => call(style, "getPropertyValue", name) === "")) applyDeclarations(el, declarations);
  }
  const prop = { name, server: undefined, value: "", state };
  state.props.push(prop);
  return prop;
};

/**
 * statics returns the static declarations of a Style element: its server
 * declarations without the trailing ones its bindings wrote. A binding's
 * value at render (server) is known when its first run read no state the
 * browser changed since; an unknown one is taken to have written the last
 * declaration of its name.
 */
const statics = ({ declarations, props }) => {
  let end = declarations.length;
  for (const prop of props.toReversed()) {
    const [name, value] = declarations[end - 1] ?? [];
    if (name === prop.name && (prop.server === undefined || prop.server === value)) end--;
  }
  return declarations.slice(0, end);
};

/**
 * related reports whether one property sets the other: the same name, or a
 * shorthand and one of its longhands (margin and margin-left).
 */
const related = (a, b) => a === b || a.startsWith(`${b}-`) || b.startsWith(`${a}-`);

/**
 * setStyle sets prop's property of el to next, a value the rules allow, as
 * the server would render the same state: a value is set; an empty one
 * removes the property, then the static declarations that set it come back,
 * and the values of the element's other bindings they set, in the server's
 * order.
 */
export const setStyle = (el, prop, next) => {
  prop.value = next;
  const style = get(el, "style");
  if (next !== "") {
    owned(el).add(prop.name);
    if (call(style, "getPropertyValue", prop.name) !== next) call(style, "setProperty", prop.name, next);
    return;
  }
  call(style, "removeProperty", prop.name);
  const back = statics(prop.state).filter(([name]) => related(name, prop.name));
  for (const [name, value] of back) call(style, "setProperty", name, value);
  for (const other of prop.state.props) {
    if (other !== prop && other.value !== "" && back.some(([name]) => related(name, other.name))) call(style, "setProperty", other.name, other.value);
  }
};
