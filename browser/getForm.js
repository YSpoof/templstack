// GET forms followed in place (add-navigation-hooks): the rule that decides
// whether a submission is shown in place, and where, pinned by
// testdata/getforms.json. POST forms belong to add-forms.

import { call, get, getAttribute, hasAttribute, parseUrl } from "./dom.js";
import { entryPairs } from "./formExchange.js";
import { noscrollAttribute, reloadAttribute, replaceAttribute } from "./navigateLinks.js";

/**
 * getFormDestination returns the URL a GET form submission is followed in
 * place to, or null when it is left to the browser. submission holds:
 * method, target and action, the form's attributes (null when absent);
 * formMethod, formTarget and formAction, the submitter's (null when absent);
 * baseTarget, the first base element's target ("" without one); base, the
 * document's base URL; reload, whether the form or an ancestor carries
 * data-templstack-reload; fields, the entries of FormData(form, submitter),
 * [name, value] with value a string or a file ({ name }). location holds the
 * document's href; follows(link) is followsInPlace with the page list.
 */
export const getFormDestination = (submission, location, follows) => {
  /**
   * As HTML: the submitter's attribute first; a missing or unknown method
   * is GET.
   */
  const method = (submission.formMethod ?? submission.method ?? "get").toLowerCase();
  if (method === "post" || method === "dialog") return null;
  const target = submission.formTarget ?? submission.target ?? submission.baseTarget;
  const written = submission.formAction ?? submission.action ?? "";
  const url = parseUrl(written === "" ? location.href : written, submission.base);
  if (url === null) return null;
  // The query is the fields as the browser sends them (entryPairs); an empty
  // one stays "?", as browsers write it. The fragment is kept.
  url.search = `?${new URLSearchParams(entryPairs(submission.fields))}`;
  const link = { href: url.href, reload: submission.reload, preload: null, rel: "", download: false, target };
  return follows(link) ? url : null;
};

/**
 * submissionOf reads what getFormDestination takes from the submission of
 * form by submitter (null for none) in document, and the options that apply
 * to it: replace and noscroll, as on a link.
 */
export const submissionOf = (form, submitter, document) => {
  const own = (el, name) => (el !== null && hasAttribute(el, name) ? getAttribute(el, name) : null);
  const base = call(document, "querySelector", "base[target]");
  const { FormData } = get(document, "defaultView");
  const within = (name) => call(form, "closest", `[${name}]`) !== null;
  return {
    method: own(form, "method"),
    formMethod: own(submitter, "formmethod"),
    target: own(form, "target"),
    formTarget: own(submitter, "formtarget"),
    baseTarget: base === null ? "" : getAttribute(base, "target"),
    action: own(form, "action"),
    formAction: own(submitter, "formaction"),
    base: get(document, "baseURI"),
    reload: within(reloadAttribute),
    fields: Array.from(submitter === null ? new FormData(form) : new FormData(form, submitter)),
    replace: within(replaceAttribute),
    noscroll: within(noscrollAttribute),
  };
};

/**
 * submittedForm returns the GET form a submit event submits in place, as a
 * link the drivers follow ({ element, href, replace, noscroll }), or null.
 * The drivers listen on the document, after the application's own
 * listeners: a cancelled submission, and those add-forms takes, are left;
 * so is a submit event a script dispatched, which loads nothing in a
 * browser (requestSubmit fires a trusted one).
 */
export const submittedForm = (event, document, location, follows) => {
  if (event.defaultPrevented || event.isTrusted !== true) return null;
  const form = event.target;
  const submission = submissionOf(form, event.submitter ?? null, document);
  const url = getFormDestination(submission, location, follows);
  return url === null ? null : { element: form, href: url.href, replace: submission.replace, noscroll: submission.noscroll };
};
