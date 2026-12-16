// Which fake elements take the focus, as in browsers: a link with href, a
// button, a select, a textarea, an input that is not hidden, and a summary,
// unless disabled, and anything with a tabindex attribute. Anything else
// ignores focus().

const native = new Set(["button", "input", "select", "textarea", "summary"]);

/**
 * focusable reports whether focus() on el makes it the active element.
 */
export const focusable = (el) => {
  if (el.hasAttribute("tabindex")) return true;
  if (el.hasAttribute("disabled")) return false;
  switch (el.localName) {
    case "a":
      return el.hasAttribute("href");
    case "input":
      return el.getAttribute("type") !== "hidden";
  }
  return native.has(el.localName);
};
