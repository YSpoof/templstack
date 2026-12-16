// getComputedStyle for the window of the fakes (navigateRegionFake.mjs):
// an element's overflow-x and overflow-y from its style attribute, which
// overflow sets both of, visible when unset; computed records the elements
// whose style was read.
export const computed = [];

/**
 * withOverflow gives window its getComputedStyle.
 */
export const withOverflow = (window) => {
  window.getComputedStyle = (el) => {
    computed.push(el);
    const declared = new Map(
      (el.getAttribute("style") ?? "")
        .split(";")
        .map((part) => part.split(":").map((s) => s.trim()))
        .filter(([name]) => name),
    );
    const overflow = (axis) => declared.get(`overflow-${axis}`) ?? declared.get("overflow") ?? "visible";
    const values = { "overflow-x": overflow("x"), "overflow-y": overflow("y") };
    return { getPropertyValue: (name) => values[name] ?? "" };
  };
  return window;
};
