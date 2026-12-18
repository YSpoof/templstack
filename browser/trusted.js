// The runtime's Trusted Types policy, templstack (add-trusted-types-policy).
// Under require-trusted-types-for 'script' a sink that parses HTML or loads
// a script takes only a policy's objects. The policy vouches for three
// things, each through one helper:
//
//   - answerHtml: HTML the server answered to a same-origin request of the
//     runtime, a shard's render (parseHtml) or a page fetched for a
//     navigation in place (parsePage.js). It passes the text unchanged: the
//     server's render is what the application already trusts with the page,
//     and parsing it there runs no script.
//   - renderedHtml: HTML the runtime built in the browser from a translated
//     template, a block's render (block.js, through parseRendered). It
//     passes the text unchanged too: its safety rests on the translated
//     template, which writes every dynamic value through esc or url
//     (blockRender.js), as templ escapes it on the server, except the
//     string of a templ.Raw, written unescaped as on the server
//     (formRender.js raw).
//   - workerUrl: the service worker's one address on the runtime's origin,
//     the built-in worker or the application's own (ui.Worker's Source).
//     The policy refuses every other script URL, and has no createScript:
//     no script text is ever blessed.
//
// browser/test/trusted.scan.test.mjs fails on a sink of the runtime that
// does not take its value from these helpers, and on a block module that
// parses markup other than through parseRendered.
//
// Any script that runs on the page can import this module and get any HTML
// accepted, as it could call parseHtml or parseRendered, which are exported
// anyway: the policy keeps injected markup from reaching a sink, not a
// script already running.
// The policy is created once per document, when the module is evaluated. A
// refused creation (a trusted-types list without templstack) is reported
// once, and the helpers then return plain strings, which the sinks refuse.
// Without Trusted Types (and in Node) they return plain strings too.

const policyName = "templstack";

// On the runtime's origin: this module sits beside runtime.js.
const workerAddress = new URL("/_templstack/serviceWorker.js", import.meta.url).href;

const create = (factory) => {
  if (typeof factory?.createPolicy !== "function") return null;
  const createScriptURL = (url) => {
    if (url !== workerAddress) throw new TypeError(`templstack: ${String(url)} is not the service worker's address ${workerAddress}`);
    return url;
  };
  try {
    return factory.createPolicy(policyName, { createHTML: (html) => html, createScriptURL });
  } catch (error) {
    console.error(`templstack: the Trusted Types policy ${policyName} was refused; add it to the Content-Security-Policy as trusted-types ${policyName}, and load the runtime once per document. Shards, navigation in place and the service worker need it.`, error);
    return null;
  }
};

const policy = create(globalThis.trustedTypes);

/**
 * answerHtml returns html, the text of a same-origin text/html answer to a
 * request of the runtime, as the policy's TrustedHTML. Every sink of the
 * runtime that parses HTML takes its value from here or from renderedHtml.
 */
export const answerHtml = (html) => (policy === null ? html : policy.createHTML(html));

/**
 * renderedHtml returns html, markup the runtime built in the browser from a
 * translated template (a block's render), as the policy's TrustedHTML. Its
 * safety rests on the template's escaping: every dynamic value in it went
 * through esc or url (blockRender.js), except the string of a templ.Raw,
 * written unescaped as on the server (formRender.js raw).
 */
export const renderedHtml = (html) => (policy === null ? html : policy.createHTML(html));

/**
 * workerUrl returns the service worker's address, as the policy's
 * TrustedScriptURL.
 */
export const workerUrl = () => (policy === null ? workerAddress : policy.createScriptURL(workerAddress));
