// The password controls of a form: what the server never gives back
// (docs/forms.md, "What a refused form writes back"). A form remembers the
// names of its password inputs, not only their elements: a show-password
// toggle changes the type of one, or a block writes a text input of the
// name in its place. The state of the form holds them (form.js formState),
// so they last while the page does, whatever renders the form again.

import { get, getAttribute, has, localName } from "./dom.js";
import { isErrorKey, rowless } from "./formMarker.js";

/** noted are the elements that were password inputs when noted, one without a name among them. */
const noted = new WeakSet();

/** passwords holds, by form element, its form's names: the first path noted, by the path without a row's index. */
const passwords = new WeakMap();

/** isPassword reports whether control, any element the walk meets, is an input of type password now. */
const isPassword = (control) => localName(control) === "input" && (getAttribute(control, "type") ?? "").toLowerCase() === "password";

/**
 * notePassword notes control when it is a password input now, and its name
 * in its form. The runtime calls it for every element it binds, those a
 * render inserted or changed among them (bind.js bindElement).
 */
export const notePassword = (control) => {
  if (!isPassword(control)) return;
  noted.add(control);
  const names = passwords.get(has(control, "form") ? get(control, "form") : null);
  const path = getAttribute(control, "name");
  if (names !== undefined && path !== null && path !== "" && isErrorKey(path) && !names.has(rowless(path))) names.set(rowless(path), path);
};

/** keepPasswords makes names, of the state of its form, those of the form element el. */
export const keepPasswords = (el, names) => {
  passwords.set(el, names);
  notePasswords(el);
};

/** notePasswords notes the controls of the form element el. */
export const notePasswords = (el) => {
  for (const control of get(el, "elements")) notePassword(control);
};

/** wasPassword reports whether control is or was a password input, or its name is one's of a form whose names are names. */
export const wasPassword = (control, names) => isPassword(control) || noted.has(control) || names.has(rowless(getAttribute(control, "name")));

/**
 * askValues returns the value of the header by which a submission asks for
 * what a failure gives back: 1, then the paths among names that the form's
 * sensitive fields do not name, a row's once for all rows: only the page
 * knows them, and the answer leaves them out as it leaves out the others.
 */
export const askValues = (names, sensitive) => ["1", ...[...names].filter(([name]) => !sensitive.includes(name)).map(([, path]) => path)].join(" ");
