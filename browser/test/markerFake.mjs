// Captures and signal tables of test pages (add-signal-table), as the
// server writes them: inline in a render without a table, as references to
// the table in a page or shard answer. A test builds a page with signals
// and forms of one table and places the table with tableComment; the start
// of testStart.mjs gives the table the page's token, as the markers.

import { comment } from "./fakeDom.mjs";

/**
 * pageTable returns the captures of one render: sig(id, type, value
 * [, binding]) and form(name, errors) record the entry and return the
 * reference a marker holds ([id], the name); inline is the same entry as a
 * render without a table writes it; comment() is the table's comment node,
 * text() its HTML.
 */
export const pageTable = () => {
  const signals = [];
  const forms = [];
  const data = () => {
    const table = {};
    if (signals.length > 0) table.s = signals;
    if (forms.length > 0) table.f = forms;
    return JSON.stringify(table);
  };
  return {
    sig: (id, type, value, binding) => {
      signals.push(binding === undefined ? [id, type, value] : [id, type, value, binding]);
      return [id];
    },
    derived: (id, ref, payload) => {
      signals.push([id, "=", ref, payload]);
      return [id];
    },
    form: (name, errors = {}) => {
      forms.push([name, errors]);
      return name;
    },
    data,
    comment: () => comment(`ts= ${data()}`),
    text: (token) => `<!--ts= ${token} ${data()}-->`,
  };
};

/**
 * inline returns the inline entry of a signal, as a render without a table
 * writes it in each marker.
 */
export const inline = (id, type, value, binding) => (binding === undefined ? [id, type, value] : [id, type, value, binding]);
