// The shapes of a form in place (add-forms): the limits of a submission, the
// grammar of a field path, the marker data-ts-form of a <form> (isMarker),
// whose shapes form.js lists, and the address a submission posts to
// (withForm, or fixedAction for a form declared with ui.Action). The limits
// and the answers are the server's (browser/testdata/forms.json).

import { formAction } from "./formAction.js";
import { isDeclared, isShardNames, isTimeLimit } from "./policy.js";
import { isName } from "./signalTable.js";

/**
 * The limits of a submission, the server's. A multipart form's limit of its
 * body comes with its marker.
 */
export const formLimits = { bodyBytes: 1048576, pairs: 1000, nameBytes: 256, fileNameBytes: 255, rows: 1000 };

/**
 * A field path: up to 8 exported ASCII identifiers joined by dots, with at
 * most one row index (decimal without leading zeros, below formLimits.rows)
 * between two of them, at most 256 bytes; "" names the form's own error.
 */
const segment = /^[A-Z][A-Za-z0-9_]*$/;
const rowIndex = /^(0|[1-9][0-9]*)$/;
export const isErrorKey = (key) => {
  if (key === "") return true;
  if (typeof key !== "string" || key.length > formLimits.nameBytes) return false;
  const segments = key.split(".");
  let index = -1; // the place of the row index, the one between two names
  for (const [i, s] of segments.entries()) {
    if (segment.test(s)) continue;
    if (index >= 0 || i === 0 || i === segments.length - 1 || !rowIndex.test(s) || Number(s) >= formLimits.rows) return false;
    index = i;
  }
  const names = index < 0 ? segments.length : segments.length - 1;
  return names <= 8;
};

/**
 * rowless returns the field path without a row's index, Items.3.Pin is
 * Items.Pin, as a form's sensitive fields name a row's field (the server's
 * rowless); anything else as it is.
 */
export const rowless = (path) => (isErrorKey(path) ? path.split(".").filter((s) => !rowIndex.test(s)).join(".") : path);

/**
 * withForm returns the document's URL without its hash, with _form set to
 * name and _key to key, or without _key for the form itself (key "").
 */
export const withForm = (location, name, key) => {
  const url = new URL(location.href);
  url.hash = "";
  url.searchParams.set("_form", name);
  url.searchParams.delete("_key");
  if (key !== "") url.searchParams.set("_key", key);
  return url.href;
};

/**
 * isFixedAction reports whether action has the shape of the action of a
 * form declared with ui.Action as a marker carries it: a path of the
 * page's origin, one / first and no backslash, of printable ASCII without
 * #, at most 4096 bytes (the server's ValidFixedAction). A forged marker
 * never makes the runtime post to another origin.
 */
export const isFixedAction = (action) => typeof action === "string" && action.length <= 4096 && /^\/(?!\/)[!-~]*$/.test(action) && !/[\\#]/.test(action);

/**
 * fixedAction returns the action of the instance key ("" for the form
 * itself) of the form name declared with the action action: the action
 * with _form and _key appended, as formAction appends them to an address
 * (the server's FixedFormAction).
 */
export const fixedAction = (action, name, key) => {
  const at = action.indexOf("?");
  const parts = at < 0 ? { pathname: action, search: "" } : { pathname: action.slice(0, at), search: action.slice(at) };
  return formAction(parts, name, key);
};

/**
 * isPaths reports whether list is an array of unique field paths, not
 * empty.
 */
const isPaths = (list) =>
  Array.isArray(list) && list.length > 0 && list.every((field) => field !== "" && isErrorKey(field)) && new Set(list).size === list.length;

/**
 * isMarker reports whether parsed is a form marker: [NAME], [NAME, LIMIT]
 * with a limit above 0, [NAME, LIMIT, KEY] with a limit of 0 or more,
 * [NAME, 0, KEY, FIELDS] with KEY "" or a key and FIELDS unique field
 * paths, [NAME, LIMIT, KEY, FIELDS, SENSITIVE] with FIELDS [] or, for a
 * limit of 0, such paths, and SENSITIVE unique field paths, or [NAME,
 * LIMIT, KEY, FIELDS, SENSITIVE, SHARDS] with SENSITIVE [] or such paths
 * and SHARDS unique shard names, or [NAME, LIMIT, KEY, FIELDS, SENSITIVE,
 * SHARDS, RESOURCES] with SHARDS [] or such names and RESOURCES unique
 * resource names, or [NAME, LIMIT, KEY, FIELDS, SENSITIVE, SHARDS,
 * RESOURCES, TIMELIMIT] with RESOURCES [] or such names and the time limit
 * of the answer (ui.TimeLimit, policy.js isTimeLimit: 0 for none), or
 * [NAME, LIMIT, KEY, FIELDS, SENSITIVE, SHARDS, RESOURCES, TIMELIMIT,
 * ACTION] with TIMELIMIT that or null for the default, and the action of a form declared with ui.Action (isFixedAction),
 * or [NAME, LIMIT, KEY, FIELDS, SENSITIVE, SHARDS, RESOURCES, TIMELIMIT,
 * ACTION, HOOKLIMIT] with ACTION that or null for none and the time limit
 * of each direct-upload hook's answer (ui.DirectUpload's HookLimit).
 */
export const isMarker = (parsed) => {
  if (!Array.isArray(parsed) || !isName(parsed[0])) return false;
  const [, limit, key, fields, sensitive, shards, resources] = parsed;
  // The settings a marker of five to seven elements starts with.
  const settings = () =>
    Number.isSafeInteger(limit) && limit >= 0 && (key === "" || isName(key)) && Array.isArray(fields) && (fields.length === 0 || (limit === 0 && isPaths(fields)));
  const someSensitive = () => Array.isArray(sensitive) && (sensitive.length === 0 || isPaths(sensitive));
  switch (parsed.length) {
    case 1:
      return true;
    case 2:
      return Number.isSafeInteger(limit) && limit > 0;
    case 3:
      return Number.isSafeInteger(limit) && limit >= 0 && isName(key);
    case 4:
      return limit === 0 && (key === "" || isName(key)) && isPaths(fields);
    case 5:
      return settings() && isPaths(sensitive);
    case 6:
      return settings() && someSensitive() && isShardNames(shards);
    case 7:
      return settings() && someSensitive() && isDeclared(shards) && isShardNames(resources);
    case 8:
      return settings() && someSensitive() && isDeclared(shards) && isDeclared(resources) && isTimeLimit(parsed[7]);
    case 9:
      return settings() && someSensitive() && isDeclared(shards) && isDeclared(resources) && (parsed[7] === null || isTimeLimit(parsed[7])) && isFixedAction(parsed[8]);
    case 10:
      return settings() && someSensitive() && isDeclared(shards) && isDeclared(resources) && (parsed[7] === null || isTimeLimit(parsed[7])) && (parsed[8] === null || isFixedAction(parsed[8])) && isTimeLimit(parsed[9]);
  }
  return false;
};
