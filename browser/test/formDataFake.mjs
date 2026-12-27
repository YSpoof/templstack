// FormData stands for the browser's in the navigation tests, set on the fake
// window (s.window.FormData): the name and value attributes of the form's
// inputs, then the submitter's.
export class FormData {
  constructor(form, submitter) {
    this.entries = form.querySelectorAll("input[name]").map((input) => [input.getAttribute("name"), input.getAttribute("value") ?? ""]);
    if (submitter?.hasAttribute("name")) this.entries.push([submitter.getAttribute("name"), submitter.getAttribute("value") ?? ""]);
  }
  [Symbol.iterator]() {
    return this.entries[Symbol.iterator]();
  }
}
