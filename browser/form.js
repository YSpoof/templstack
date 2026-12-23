// Forms submitted in place (add-forms): the state of each form instance of a
// page (errors, pending, failed, the upload's progress), which expressions
// read through a form capture ([NAME, ERRORS] in a payload, [NAME, KEY,
// ERRORS] for an instance with a key, add-form-instances), and the
// submission of a <form> that carries the marker data-ts-form="[NAME]", or
// "[NAME, LIMIT]" for a multipart form (form-uploads), or
// "[NAME, LIMIT, KEY]" for an instance with a key, or "[NAME, 0, KEY,
// FIELDS]" for a form whose stored file fields upload straight to storage
// (formDirect.js), or "[NAME, LIMIT, KEY, FIELDS, SENSITIVE]" for a form
// with sensitive fields (ui.Sensitive), or "[NAME, LIMIT, KEY, FIELDS,
// SENSITIVE, SHARDS]" for a form that declares the shards whose render its
// stay answer may carry (ui.Refreshes), with RESOURCES after SHARDS for
// one that declares resources too; and the aria attributes of a
// control written by f.Field, whose marker is data-ts-field="[CAPTURE,
// PATH, ID]" or, with hints, "[CAPTURE, PATH, ID, HINTS]", CAPTURE a form
// capture (bindField, formField.js). The limits and the answers are the server's
// (browser/testdata/forms.json).

import { follow, refreshPage, rendersForms } from "./expr.js";
import { withoutHash } from "./prefetch.js";
import { announceFailure, announceFlash, emitOn, emittedEvents, flashOf } from "./appEvents.js";
import { countRequest, handOver } from "./busy.js";
import { envelopeOf, refreshesPage, refreshNames, releaseRides, ridersText, rideShards, settleRides } from "./shardRefresh.js";
import { resourceStamp } from "./resource.js";
import { dropUnobserved, readsText, refreshResources, releaseReads, resourceHeader, rideResources, takeLive } from "./resourceRides.js";
import { limitTimer, noTimeLimit, timeLimit, wordLimit } from "./policy.js";
import { mediaType } from "./shardRequest.js";
import { staleAnswer, staleText } from "./stale.js";
import { bookkeeping, computed, runtimeState, signal, untracked } from "./reactive.js";
import { call, get, getAttribute, has, hasAttribute, listen, set, setAttribute, unlisten } from "./dom.js";
import { formDescriptor, formParts, instanceKey, isName, parseOutcome, tableForm, uploadTexts } from "./signalTable.js";
import { directEntries, directLimits, uploadDirect } from "./formDirect.js";
import { uploadTimer } from "./upload.js";
import { regionOwnerOf } from "./region.js";
import { fixedAction, formLimits, isErrorKey, isMarker, noteForm, rowless, withForm } from "./formMarker.js";
import { emptyField } from "./model.js";
import { askValues, keepPasswords, notePassword, notePasswords, wasPassword } from "./formPasswords.js";

export { formLimits, isErrorKey };

/**
 * isErrors reports whether v is a map of error keys to messages.
 */
export const isErrors = (v) =>
  v !== null && typeof v === "object" && !Array.isArray(v) && Object.entries(v).every(([key, message]) => isErrorKey(key) && typeof message === "string");

/**
 * formState returns the state of the instance key ("" for the form itself)
 * of form name for the page of ctx, created by the first capture of it with
 * the errors the server rendered; later captures (a shard's new content)
 * never change it, and their bindings show it (runtimeState).
 */
export const formState = (name, key, errors, ctx) => {
  const id = instanceKey(name, key);
  const known = ctx.forms.get(id);
  if (known) return known;
  const shown = runtimeState(signal(errors));
  const sending = runtimeState(signal(0));
  const failed = runtimeState(signal(""));
  const pending = computed(() => sending.get() > 0, `form ${name}`);
  /**
   * sent and total are the bytes of the upload under way; controller
   * aborts the request under way, until its answer was read.
   */
  const sent = runtimeState(signal(0));
  const total = runtimeState(signal(0));
  // The failed submission the page shows, whose errors shown are: what a
  // render in the browser gives back. It is member o of the page's table,
  // then of each 422 in place, until an answer shows another state.
  const o = ctx.signalTable?.problem === null ? ctx.signalTable.outcome : null;
  const outcome = runtimeState(signal(o?.name === name && o.key === key ? o : null));
  // passwords are the names of its password inputs (formPasswords.js).
  const state = { name, shown, sending, failed, pending, sent, total, controller: null, outcome, passwords: new Map() };
  ctx.forms.set(id, state);
  return state;
};

/**
 * renderedErrors returns the errors the signal table of ctx's render holds
 * for the instance key of form name, {} without an entry: the state starts
 * from them whatever binds first, the <form> marker, which the walk meets
 * before every capture, included.
 */
const renderedErrors = (name, key, ctx) => (ctx.signalTable?.problem === null ? ctx.signalTable.forms.get(instanceKey(name, key)) : undefined) ?? {};

/**
 * clearErrors clears the errors and failed() of a form, in one batch.
 */
const clearErrors = (state) =>
  bookkeeping(() => {
    state.shown.set({});
    state.failed.set("");
  });

/**
 * showAnswer shows what an answer says of the form, in one batch: the
 * errors, and the failed submission outcome, null for none.
 */
const showAnswer = (state, errors, outcome) =>
  bookkeeping(() => {
    state.shown.set(errors);
    state.outcome.set(outcome);
    state.failed.set("");
  });

/**
 * captured returns [NAME, KEY, ERRORS] of a form capture: [NAME, ERRORS] or
 * [NAME, KEY, ERRORS] inline, or a reference to the render's signal table
 * (signalTable.js), NAME or [NAME, KEY]; KEY is "" for the form itself.
 */
export const captured = (capture, ctx) => {
  if (isName(capture)) return [capture, "", tableForm(ctx, capture)];
  if (Array.isArray(capture) && capture.length === 2 && capture.every(isName)) return [...capture, tableForm(ctx, instanceKey(...capture))];
  return formParts(capture);
};

/**
 * form decodes a form capture (captured) into the object translated code
 * reads: error(field), pending(), failed(), progress(), sent() and total(),
 * and the handler statements reset() and cancel(); a render in the browser
 * (formRender.js) reads its name, key, errors() and outcome(), the failed
 * submission the page shows ({ texts, input }) or null, and at(key).
 */
export const form = (capture, ctx) => {
  const value = captured(capture, ctx);
  if (value === null || !isErrors(value[2])) {
    throw new Error("form capture expected, [NAME, ERRORS] or [NAME, KEY, ERRORS]");
  }
  const state = formState(...value, ctx);
  return {
    name: value[0],
    key: value[1],
    errors: () => state.shown.get(),
    outcome: () => state.outcome.get(),
    /**
     * at returns the instance key of the form itself (formRender.js formAt),
     * starting from the errors the page's table holds for it.
     */
    at: (key) => form([value[0], key, renderedErrors(value[0], key, ctx)], ctx),
    error: (field) => {
      const errors = state.shown.get();
      return Object.hasOwn(errors, field) ? errors[field] : "";
    },
    pending: () => state.pending.get(),
    failed: () => state.failed.get(),
    /**
     * f.Reset() in a handler: the errors and failed() only, the controls'
     * values stay; a submission under way is not stopped.
     */
    reset: () => clearErrors(state),
    /**
     * The bytes are Go ints: BigInts, as translated code computes with.
     */
    progress: () => {
      const total = state.total.get();
      return total > 0 ? state.sent.get() / total : 0;
    },
    sent: () => BigInt(state.sent.get()),
    total: () => BigInt(state.total.get()),
    /**
     * f.Cancel() in a handler: the request under way stops, and its
     * submission ends without failing.
     */
    cancel: () => state.controller?.abort(),
  };
};

/**
 * leftToBrowser reports a submit the runtime leaves to the browser: one
 * whose default was prevented, of a form whose method is not post, whose
 * submitter names its own action, method (formmethod="get" included),
 * encoding or target, or whose form has a target of its own.
 */
const leftToBrowser = (event, el) => {
  if (get(event, "defaultPrevented")) return true;
  // A form whose method is no longer post, such as a GET form of the
  // navigation, is not one of these.
  if ((getAttribute(el, "method") ?? "").toLowerCase() !== "post") return true;
  const submitter = get(event, "submitter");
  if (submitter && ["formaction", "formmethod", "formenctype", "formtarget"].some((name) => hasAttribute(submitter, name))) return true;
  const target = getAttribute(el, "target");
  return target !== null && target !== "" && target.toLowerCase() !== "_self";
};

/**
 * crlf writes the line breaks of text as CRLF, as the browser does in a
 * form it sends itself.
 */
const crlf = (text) => text.replace(/\r\n|\r|\n/g, "\r\n");

/**
 * entryPairs returns the entries of a form's data, [name, value] with value
 * a string or a file, as the name-value pairs the browser sends for them
 * itself: a file as its name, line breaks as CRLF.
 */
export const entryPairs = (entries) => entries.map(([name, value]) => [crlf(name), crlf(typeof value === "string" ? value : value.name)]);

/**
 * encodeEntries returns the body of entries, a form's data, as the browser
 * would send them itself, line breaks as CRLF and a file as its name, so
 * the function gets the same text with JavaScript or without; null when it
 * is over the limits.
 */
const encodeEntries = (entries) => {
  const params = new URLSearchParams(entryPairs(entries));
  const names = [...params.keys()];
  const body = params.toString();
  const tooLong = names.some((name) => new TextEncoder().encode(name).length > formLimits.nameBytes);
  return tooLong || names.length > formLimits.pairs || body.length > formLimits.bodyBytes ? null : body;
};

/**
 * partFraming is about the bytes of multipart framing around one entry:
 * its boundary line, its Content-Disposition, Content-Type and blank lines,
 * besides its name and file name. Browsers choose boundaries of 30 to 70
 * characters.
 */
export const partFraming = 200;

/**
 * uploadBody returns the entries of el and submitter, then the text entries
 * extra, as FormData for a multipart submission, files included, or null
 * when they are over the
 * limits: the body's estimate (each entry's framing, name and file name,
 * with the files and the text values) above limit, the text values above
 * the limit of a body, more entries than pairs, or a name or a file's name
 * too long. Text is counted as sent, UTF-8 with CRLF line breaks. The
 * server stays the authority: a body its estimate puts just under the
 * limit may still get a 413.
 */
const uploadBody = (el, submitter, limit, extra = []) => {
  const data = new FormData(el, submitter ?? undefined);
  for (const [name, value] of extra) data.append(name, value);
  const bytes = (text) => new TextEncoder().encode(crlf(text)).length;
  let entries = 0;
  let text = 0;
  let body = 0;
  for (const [name, value] of data) {
    entries++;
    const named = bytes(name);
    if (named > formLimits.nameBytes) return null;
    body += partFraming + named;
    if (typeof value === "string") {
      text += bytes(value);
      continue;
    }
    const fileName = bytes(value.name);
    if (fileName > formLimits.fileNameBytes) return null;
    body += fileName + value.size;
  }
  return entries > formLimits.pairs || text > formLimits.bodyBytes || body + text > limit ? null : data;
};

/**
 * answerOf reads the answer of a submission: { go } for the redirect
 * answer, { stay, keep, refresh, resources, refreshPage, shards, items } for the stay answer
 * (keep when the controls keep their values, refresh, the shards to render
 * again, resources, the resources to ask again, refreshPage, a refresh of
 * the page, shards and items, the render of shards and the items of
 * resources a 200 stay carries, each only when set), { errors, outcome } for a 422 with field
 * errors, outcome the failed submission it carries (parseOutcome), only when
 * it carries one; anything else throws an error whose short text failed() shows,
 * with the answer's status.
 */
export const answerOf = async (response) => {
  const short = (text) => Object.assign(new Error(text), { short: text, status: response.status });
  // Both headers are read by presence: a stay beside any redirect, the
  // empty one included, is no answer the server writes.
  const to = response.headers.get("X-Templstack-Redirect");
  const stay = response.headers.get("X-Templstack-Stay");
  const stayed = () => {
    if ((stay !== "1" && stay !== "keep") || to !== null) throw short("malformed response");
    const answer = { stay: true };
    if (stay === "keep") answer.keep = true;
    const refresh = refreshNames(response);
    if (refresh.length > 0) answer.refresh = refresh;
    const resources = refreshNames(response, resourceHeader);
    if (resources.length > 0) answer.resources = resources;
    if (refreshesPage(response)) answer.refreshPage = true;
    return answer;
  };
  if (response.status === 204) {
    if (stay !== null) return stayed();
    if (to === null || to === "") throw short("malformed response");
    return { go: to };
  }
  // A stay that carries the render of shards or the items of resources
  // (ui.Refreshes): {"shards": ENTRIES, "resources": ITEMS, "live": GENS}.
  if (response.status === 200 && stay !== null) {
    const answer = stayed();
    try {
      if (mediaType(response) !== "application/json") throw new Error("not JSON");
      const [body, live] = takeLive(await response.json());
      const carried = envelopeOf(body, []);
      answer.shards = carried.shards;
      answer.items = carried.resources;
      answer.live = live;
    } catch {
      throw short("malformed response");
    }
    return answer;
  }
  if (response.status === 422) {
    let body;
    try {
      body = await response.json();
    } catch {
      throw short("malformed response");
    }
    const keys = body !== null && typeof body === "object" ? Object.keys(body) : [];
    if (keys.some((key) => key !== "errors" && key !== "o") || !isErrors(body?.errors)) throw short("malformed response");
    if (!Object.hasOwn(body, "o")) return { errors: body.errors };
    try {
      const outcome = parseOutcome(body.o);
      if (outcome !== null) return { errors: body.errors, outcome };
    } catch {
      // Refused below, as an empty list is, which the server never writes.
    }
    throw short("malformed response");
  }
  // A page of another build the visitor kept (add-build-check).
  if (staleAnswer(response)) throw short(staleText);
  if (!response.ok) throw short(`status ${response.status}`);
  throw short("malformed response");
};

/**
 * focusFirst moves focus to the first control of el, in document order,
 * whose name has an error, when focus is in el or on nothing in particular.
 */
const focusFirst = (el, errors) => {
  const document = get(el, "ownerDocument");
  const active = get(document, "activeElement");
  if (active !== null && active !== get(document, "body") && !call(el, "contains", active)) return;
  for (const control of get(el, "elements")) {
    const name = getAttribute(control, "name");
    if (name !== null && name !== "" && Object.hasOwn(errors, name)) {
      call(control, "focus");
      return;
    }
  }
};

/**
 * heldOf returns what control holds of what it sends: its checked state for
 * a checkbox or radio, its selected options for a select-multiple, its
 * value for the others.
 */
const heldOf = (control) => {
  const type = (getAttribute(control, "type") ?? "").toLowerCase();
  if (type === "checkbox" || type === "radio") return get(control, "checked");
  if (get(control, "localName") === "select" && getAttribute(control, "multiple") !== null) return [...get(control, "selectedOptions")];
  return get(control, "value");
};

/**
 * sentSensitive maps each control of the form el named by one of the
 * sensitive fields names (a row's field without its index: Users.Pin
 * names Users.0.Pin, in every row), and each one that is or was a password
 * input or has the name of one, among passwords (formPasswords.js), which
 * the server never gives back either, to what it
 * holds, taken as a submission's body is built. Only an input, a select or a textarea
 * holds what is sent: a button, a fieldset or an output of that name is
 * left out.
 */
const sentSensitive = (el, names, passwords) => {
  const sent = new Map();
  for (const control of get(el, "elements")) {
    const tag = get(control, "localName");
    if (tag !== "input" && tag !== "select" && tag !== "textarea") continue;
    if (wasPassword(control, passwords) || names.includes(rowless(getAttribute(control, "name")))) sent.set(control, heldOf(control));
  }
  return sent;
};

/**
 * same reports whether a control holds what it held: the same value, or the
 * same options selected.
 */
const same = (now, held) => (Array.isArray(held) ? now.length === held.length && held.every((option, i) => now[i] === option) : now === held);

/**
 * restoreSensitive gives each control of a sensitive field that still holds
 * what was submitted, sent as sentSensitive took it, what the server's page
 * of the answer shows for it: what its author wrote, never what was sent
 * (internal/coherence/blocks TestSecretKinds422Page). A text-like input and
 * a textarea get their default value (none for a password input whose
 * author wrote none), a hidden input none (its default is its live value,
 * which a script such as a challenge widget writes), a radio and each
 * option of a select their author's checked and selected: a single select
 * none of whose options its author selected shows its first enabled one, as
 * HTML's selectedness rule picks for a page parsed fresh. A checkbox written
 * with Field (data-ts-field) and not disabled is unchecked after a 422
 * (outcome), as the server writes it on a page that shows an outcome
 * (CheckboxInitialRef); after a stay it gets its author's checked, as any
 * checkbox. A control a signal writes (data-ts-model: Bind, BindAt,
 * BindField, BindGroup) holds the signal's state in its attributes, which a
 * block's render writes, so it is emptied instead (unchecked; a select
 * shows its option of "", or none), and its signal follows; a number or
 * range input over a number, whose model refuses an empty field, shows its
 * signal's zero, which the signal gets (model.js emptyField); a template that itself writes a
 * sensitive control's value from a signal it fills in a handler shows what
 * that template writes, in the browser as on the server. The radios of one
 * name are one control. A control written again while the request was in
 * flight (by the visitor, or by a script renewing a token) holds what was
 * never sent and is left, its radio group too, as is one added since. Each
 * control that changes then gets input and change, as after an edit, so a
 * signal bound to it (lazy or debounced too) follows.
 */
const restoreSensitive = (sent, outcome) => {
  const radio = (control) => (getAttribute(control, "type") ?? "").toLowerCase() === "radio";
  const moved = new Set(); // the names of the radio groups written again
  for (const [control, held] of sent) if (radio(control) && !same(heldOf(control), held)) moved.add(getAttribute(control, "name"));
  const kept = [...sent].filter(([control, held]) => same(heldOf(control), held) && !(radio(control) && moved.has(getAttribute(control, "name"))));
  for (const [control] of kept) restore(control, outcome);
  for (const [control, held] of kept) {
    if (same(heldOf(control), held)) continue; // shows the same: no edit to announce
    for (const name of ["input", "change"]) call(control, "dispatchEvent", new Event(name, { bubbles: true }));
  }
};

/**
 * restore gives control what restoreSensitive gives it, after a 422 when
 * outcome is true, after a stay otherwise.
 */
const restore = (control, outcome) => {
  const type = (getAttribute(control, "type") ?? "").toLowerCase();
  const bound = hasAttribute(control, "data-ts-model");
  if (type === "checkbox" || type === "radio") {
    const field = outcome && type === "checkbox" && hasAttribute(control, "data-ts-field") && !hasAttribute(control, "disabled");
    set(control, "checked", !bound && !field && get(control, "defaultChecked"));
  } else if (bound) {
    if (!emptyField(control)) set(control, "value", "");
  } else if (get(control, "localName") !== "select") set(control, "value", type === "hidden" ? "" : get(control, "defaultValue"));
  else for (const option of get(control, "options")) set(option, "selected", get(option, "defaultSelected"));
};

/**
 * bindForm makes the <form> el, whose marker value is a form marker
 * (isMarker; LIMIT 0 when not multipart), submit in place: the listener
 * runs after the element's own submit handlers (the runtime binds the
 * marker last) and leaves alone what is the browser's.
 */
export const bindForm = (el, value, ctx) => {
  let name;
  let limit = 0; // the upload limit of a multipart form
  let key = ""; // the instance's key, "" for the form itself
  let direct = null; // the stored file fields of a form with direct uploads
  let sensitive = []; // the sensitive fields (ui.Sensitive)
  let refreshes = []; // the shards the stay answer may render (ui.Refreshes)
  let resources = []; // the resources whose sets it may carry
  let answerLimit = timeLimit; // the wait for the answer (ui.TimeLimit)
  let hookLimit = timeLimit; // the wait for each direct-upload hook's answer (ui.DirectUpload's HookLimit)
  let action = null; // the address it posts to (ui.Action), null for the document's
  try {
    const parsed = JSON.parse(value);
    if (!isMarker(parsed)) throw new Error("[NAME], [NAME, LIMIT], [NAME, LIMIT, KEY], [NAME, 0, KEY, FIELDS], [NAME, LIMIT, KEY, FIELDS, SENSITIVE], [NAME, LIMIT, KEY, FIELDS, SENSITIVE, SHARDS], [NAME, LIMIT, KEY, FIELDS, SENSITIVE, SHARDS, RESOURCES] or the same with TIMELIMIT, then ACTION, then HOOKLIMIT, expected");
    [name, limit = 0, key = "", direct = null, sensitive = [], refreshes = [], resources = []] = parsed;
    answerLimit = wordLimit(parsed[7]);
    hookLimit = wordLimit(parsed[9]);
    action = parsed[8] ?? null;
    if (direct?.length === 0) direct = null;
    // The action is the author's: where the page's table describes the
    // form, a marker's action, or its lack of one, is the descriptor's.
    const d = formDescriptor(name);
    if (d !== undefined && (d[8] ?? null) !== action) throw new Error(`the marker's action ${JSON.stringify(action)} is not its form's ${JSON.stringify(d[8] ?? null)}`);
  } catch (error) {
    console.error("templstack: binding data-ts-form skipped", error);
    return;
  }
  const state = formState(name, key, renderedErrors(name, key, ctx), ctx);
  keepPasswords(el, state.passwords);
  // Also one a script adds, or makes a password input, as it is used.
  const noteAll = () => notePasswords(el);
  if (action === null && ctx.view) noteForm(el, name, key, ctx.location ?? ctx.view.location);
  /**
   * failed sets failed() to reason and tells the page (templstack:error);
   * status is the answer's, 0 when there was none. A page replaced in place
   * meanwhile shows neither: its listeners are the next page's.
   */
  const failed = (reason, status) => {
    if (ctx.page.disposed) return;
    bookkeeping(() => state.failed.set(reason));
    announceFailure(el, "form", name, status, reason);
  };
  const submit = async (event) => {
    if (leftToBrowser(event, el)) return;
    call(event, "preventDefault");
    if (untracked(() => state.pending.get())) return; // one at a time
    const submitter = get(event, "submitter");
    noteAll();
    const sent = sentSensitive(el, sensitive, state.passwords);
    // A form with direct uploads encodes its body once its files are
    // uploaded.
    let body = null;
    let entries = null; // the entries of a URL-encoded body
    if (direct !== null) entries = directEntries(new FormData(el, submitter ?? undefined), direct);
    else if (limit > 0) body = uploadBody(el, submitter, limit);
    else body = encodeEntries((entries = [...new FormData(el, submitter ?? undefined)]));
    if (body === null && (direct === null || entries === null)) {
      failed("too large", 0);
      return;
    }
    /**
     * One controller per submission: f.Cancel() and the page's release
     * abort it until its answer was read. The page's, not the form
     * element's owner: a shard that renders the form again leaves the
     * submission going, and the new element shows its answer (the state is
     * the page's).
     */
    const controller = new AbortController();
    state.controller = controller;
    const unwatch = ctx.page.onDispose(() => controller.abort());
    /**
     * The submission's time limit, armed when its request is sent (after
     * direct uploads): answerLimit until its answer is read whole; with
     * files, directLimits.stallMs without upload progress while the body
     * is sent, then answerLimit. Past it the submission fails "timeout".
     */
    let timer = limitTimer(controller, noTimeLimit);
    /**
     * drop ends what can abort the submission, once its answer was read.
     */
    const drop = () => {
      timer.clear();
      unwatch();
      if (state.controller === controller) state.controller = null;
    };
    bookkeeping(() => {
      state.sending.set(state.sending.get() + 1);
      state.sent.set(0);
      state.total.set(0);
    });
    // The page's busy mark, until the submission ends, by its answer, a
    // cancel or the page's release.
    const done = countRequest(el, ctx.page, `form ${name}`);
    const forget = ctx.page.onDispose(done);
    let failure = null; // [reason, status], set after the bookkeeping
    let rides = []; // of the declared shards' instances (shardRefresh.js)
    let reads = []; // of the declared resources' sets (resourceRides.js)
    // end ends this submission, once: its pending count and its busy
    // count. A stay ends it before its events are dispatched. The upload's
    // bytes are 0 again once no submission is pending.
    let sending = true;
    const end = () => {
      if (!sending) return;
      sending = false;
      bookkeeping(() => {
        state.sending.set(state.sending.get() - 1);
        if (state.sending.get() > 0) return;
        state.sent.set(0);
        state.total.set(0);
      });
      forget();
      done();
    };
    const progress = (sent, total) =>
      bookkeeping(() => {
        state.sent.set(sent);
        state.total.set(total);
      });
    // A multipart body is FormData, whose Content-Type with its boundary
    // the browser writes; its progress is followed.
    const init = {
      method: "POST",
      headers: limit > 0 ? { "X-Templstack-Request": "1" } : { "Content-Type": "application/x-www-form-urlencoded", "X-Templstack-Request": "1" },
      body,
      mode: "same-origin",
      credentials: "same-origin",
      redirect: "error",
      signal: controller.signal,
    };
    if (rendersForms()) init.headers["X-Templstack-Values"] = askValues(state.passwords, sensitive);
    // showErrors shows the field errors of a failed submission, with the
    // submission outcome its answer carries, and ends it.
    const showErrors = (errors, outcome) => {
      restoreSensitive(sent, true);
      showAnswer(state, errors, outcome);
      focusFirst(el, errors);
      end();
    };
    try {
      // The document's URL, or the form's action (ui.Action) on every page.
      const current = get(get(el, "ownerDocument"), "defaultView").location;
      const url = action === null ? withForm(current, name, key) : new URL(fixedAction(action, name, key), current.href).href;
      let dropStored = () => {};
      if (direct !== null) {
        const uploaded = await uploadDirect({ entries, fields: direct, url, hookLimit, texts: uploadTexts(name), ctx, answerOf, state, controller, onProgress: progress });
        if (uploaded.errors !== undefined) {
          showErrors(uploaded.errors, null); // a hook's: the form was not submitted
          return;
        }
        entries = uploaded.entries;
        init.body = encodeEntries(entries);
        if (init.body === null) throw Object.assign(new Error("too large"), { short: "too large" });
        dropStored = uploaded.forget;
      }
      // The declared shards' instances ride along as the pair _shards; a
      // body that does not fit with it goes without, and they ask after.
      // A URL-encoded body's room is what it leaves of its limit, the pair's
      // name and brackets left out, counted as encoded.
      const encoded = (text) => new URLSearchParams([["", text]]).toString().length - 1;
      rides = limit > 0 ? rideShards(ctx, refreshes, formLimits.bodyBytes) : rideShards(ctx, refreshes, formLimits.bodyBytes - init.body.length - "&_shards=".length - encoded("[]"), encoded);
      const shardsBytes = rides.length > 0 ? "&_shards=".length + encoded(ridersText(rides)) : 0;
      // The declared resources' sets as the pair _resources, in the room
      // the shards left.
      reads = limit > 0 ? rideResources(ctx, resources, formLimits.bodyBytes) : rideResources(ctx, resources, formLimits.bodyBytes - init.body.length - shardsBytes - "&_resources=".length - encoded("[]"), encoded);
      const pairs = [];
      if (rides.length > 0) pairs.push(["_shards", ridersText(rides)]);
      if (reads.length > 0) pairs.push(["_resources", readsText(reads)]);
      if (pairs.length > 0) {
        const withPairs = limit > 0 ? uploadBody(el, submitter, limit, pairs) : encodeEntries([...entries, ...pairs]);
        if (withPairs === null) {
          releaseRides(rides);
          releaseReads(reads);
          reads = [];
        } else init.body = withPairs;
      }
      let response;
      try {
        dropUnobserved(ctx); // resource results nothing shows: the submission may change them
        timer = uploadTimer(controller, init, { stallMs: directLimits.stallMs, answerLimit, progress: limit > 0 ? progress : null });
        response = await timer.bound(ctx.fetch(url, init));
      } catch (error) {
        if (controller.signal.aborted) throw error;
        throw Object.assign(new Error("network"), { short: "network" });
      }
      const answer = await timer.bound(answerOf(response));
      // Read whole: from here cancelling and the release do nothing.
      drop();
      // The page was released meanwhile (a navigation in place): its form
      // is gone, so the answer changes and dispatches nothing.
      if (ctx.page.disposed) return;
      // The flash of a 422 or a stay (ui.Flash), dispatched once the form
      // is no longer pending.
      if (answer.errors !== undefined) {
        // Another form's outcome is no answer the server writes.
        const { outcome = null } = answer;
        if (outcome !== null && (outcome.name !== name || outcome.key !== key)) throw Object.assign(new Error("malformed response"), { short: "malformed response", status: response.status });
        showErrors(answer.errors, outcome);
        announceFlash(el, flashOf(response));
        return;
      }
      // The files went with a success: a next submission uploads again.
      dropStored();
      /**
       * The events the form's function emitted (cx.Emit) come with a
       * success, dispatched once its destination is shown, or after a stay
       * once the form is no longer pending.
       */
      const events = emittedEvents(response, `form ${name}`);
      showAnswer(state, {}, null);
      if (answer.stay) {
        // The controls return to the values the page loaded with, unless
        // the function asked to keep them (cx.Stay(ui.KeepValues)).
        if (!answer.keep) call(el, "reset");
        else restoreSensitive(sent, false);
        // The shards' entries land, or their requests are queued: pending
        // from here, their new content arrives later. A refresh of the page
        // renders them all.
        // The resources first: the shards' content, rendered after the
        // submission ran, then fills the cache over the refresh.
        refreshResources(ctx, answer.refreshPage ? [] : (answer.resources ?? []), reads, answer.items ?? [], answer.live ?? []);
        settleRides(ctx, rides, answer.refreshPage ? [] : (answer.refresh ?? []), answer.shards ?? [], resourceStamp(ctx));
        [rides, reads] = [[], []]; // settled: not released below
        if (answer.refreshPage) refreshPage();
        end();
        announceFlash(el, flashOf(response));
        emitOn(ctx.view, events);
        return;
      }
      // Pending until the destination is shown or, loaded as a document,
      // until the page is left (follow).
      const here = withoutHash(get(get(el, "ownerDocument"), "defaultView").location);
      const region = regionOwnerOf(ctx); // a form in a layout: the region it leaves
      handOver(el, done); // the navigation's mark takes over
      const shown = await follow(answer.go, { replace: new URL(answer.go, here).href === here, external: true, redirect: true });
      // The events are for the destination: shown in place, it released
      // this page. A document load, a destination that failed to load or a
      // navigation another one superseded leaves this page on screen, whose
      // handlers must not get them, as for a procedure's redirect.
      if (shown === false) failure = ["redirect refused", response.status];
      else if (shown !== "document" && (ctx.page.disposed || region?.disposed === true)) emitOn(ctx.view, events);
    } catch (error) {
      // A submission cancelled or released is no failure; one past its
      // time limit is, with no status: its answer did not arrive whole.
      if (timer.fired()) failure = ["timeout", 0];
      else if (!controller.signal.aborted) failure = [error?.short ?? "network", error?.status ?? 0];
    } finally {
      releaseRides(rides);
      releaseReads(reads);
      drop();
      end();
    }
    if (failure !== null) failed(...failure);
  };
  // An edit of a control removes the error of its name, the others and the
  // form's own ("") kept: they are about what was not edited. Only a
  // control of this form counts: one inside it that names another form
  // (form="id") is that form's, and a text node is no control.
  const clearOnEdit = (event) => {
    const target = get(event, "target");
    if (!has(target, "form") || get(target, "form") !== el) return;
    notePassword(target);
    const field = getAttribute(target, "name");
    const errors = untracked(() => state.shown.get());
    if (field === null || field === "" || !Object.hasOwn(errors, field)) return;
    const { [field]: _, ...rest } = errors;
    bookkeeping(() => state.shown.set(rest));
  };
  listen(el, "submit", submit);
  listen(el, "focusin", noteAll);
  listen(el, "input", clearOnEdit);
  listen(el, "change", clearOnEdit);
  ctx.owner.onDispose(() => {
    unlisten(el, "submit", submit);
    unlisten(el, "focusin", noteAll);
    unlisten(el, "input", clearOnEdit);
    unlisten(el, "change", clearOnEdit);
  });
};
