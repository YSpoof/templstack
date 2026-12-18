// The browser's side of a form submission for the node tests of forms: the
// events a form receives, the FormData the runtime builds from it and the
// Response fetch resolves to.

/**
 * SubmitEvent stands for the browser's: members on the prototype, as the
 * runtime reads them.
 */
export class SubmitEvent {
  #prevented = false;
  #submitter;
  constructor(submitter = null) {
    this.#submitter = submitter;
  }
  get type() {
    return "submit";
  }
  get defaultPrevented() {
    return this.#prevented;
  }
  get submitter() {
    return this.#submitter;
  }
  preventDefault() {
    this.#prevented = true;
  }
}

/**
 * EditEvent stands for an input or change event of a control.
 */
export class EditEvent {
  #type;
  #target;
  constructor(type, target) {
    this.#type = type;
    this.#target = target;
  }
  get type() {
    return this.#type;
  }
  get target() {
    return this.#target;
  }
}

/**
 * FakeFormData reads the named inputs of a form, a checkbox only when it is
 * checked, then the submitter.
 */
export class FakeFormData {
  #pairs = [];
  constructor(form, submitter) {
    for (const el of form.querySelectorAll("input")) {
      if (el.getAttribute("type") === "checkbox" && !el.checked) continue;
      this.#pairs.push([el.getAttribute("name"), el.value ?? ""]);
    }
    if (submitter?.getAttribute("name")) this.#pairs.push([submitter.getAttribute("name"), submitter.getAttribute("value") ?? ""]);
  }
  append(name, value) {
    this.#pairs.push([name, value]);
  }
  [Symbol.iterator]() {
    return this.#pairs[Symbol.iterator]();
  }
}

/**
 * EmptyFormData is the FormData of a form that sends no field.
 */
export class EmptyFormData {
  *[Symbol.iterator]() {}
}

/** json is the headers of an answer that carries JSON. */
export const json = { "Content-Type": "application/json" };

/**
 * response builds what fetch resolves to.
 */
export const response = (status, headers = {}, body = "") => ({
  status,
  ok: status >= 200 && status < 300,
  headers: { get: (name) => Object.entries(headers).find(([key]) => key.toLowerCase() === name.toLowerCase())?.[1] ?? null },
  json: async () => JSON.parse(body),
});
