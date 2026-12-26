// What a single select and a group of radio buttons show once a render
// changed them (morph.js, and blockRows.js for rows): the visitor's choice
// while it is there, whatever other member the answer marks, as a text field
// keeps what was typed; else what a page loaded now shows, the last marked
// member, else a select's first enabled option and no radio button. A control
// a signal writes shows the signal's, and a select whose signal took a value no
// option holds what a page loaded now does (showDefault).
//
// HTML's dirty flags tell a choice from a default: a clean member follows its
// mark (selected, checked), a dirty one does not. So marks are written though
// they do not differ from the answer's, to ask or to move a clean member, and
// end as they were: on an option about to enter, whose selection only the
// parser made (unselect), on an option (isClean, which disables it meanwhile;
// flash) and on a marked radio button (isCleanRadio).
//
// The properties selected and checked are the one live state written here. In
// an unbound group they are written on dirty members only, which no mark moves:
// - true on the visitor's choice, which another member's mark took (settle,
//   settlingRadios);
// - true on the marked member where the choice is gone or never was, and false
//   on the one shown where none is marked (settle, settlingRadios): a member
//   the visitor chose before, or a radio button the browser made dirty as
//   another took its place.
// In a group of radio buttons a signal writes, true is written on the one the
// signal has checked when none such is, or, where no signal says, on the
// visitor's (settlingRadios).
// In a select a signal writes, true is written on the signal's option, or the
// one shown, when it is not selected, clean or dirty (holder), as the binding
// writes it, or, where no option holds the signal's value, on the one a page
// loaded now shows; false on the one shown where that is none (showDefault).
//
// Checked in Chrome only. Firefox may keep one dirty flag for a whole group of
// radio buttons, one added later included: where the answer drops the pick and
// adds a marked radio button, that one may then be dirty, and count as the
// visitor's in later answers.

import { bindingOf, choosing, isHtml, noteRendered, optionValue, renderedFor } from "./model.js";
import { attributeList, call, commentNode, elementNode, get, getAttribute, has, hasAttribute, listen, localName, nodeType, parentNode, removeAttribute, removeChild, set, setAttribute } from "./dom.js";

/**
 * selectAround returns the HTML select that parent is or stands in, or null.
 */
export const selectAround = (parent) => {
  const select = nodeType(parent) === elementNode ? call(parent, "closest", "select") : null;
  return select !== null && isHtml(select) ? select : null;
};

/**
 * optionsIn returns the HTML options that node is or holds, those inside it
 * that match selector.
 */
export const optionsIn = (node, selector = "option") => (nodeType(node) === elementNode ? [node, ...call(node, "querySelectorAll", selector)].filter((el) => localName(el) === "option" && isHtml(el)) : []);

/**
 * flash marks option and takes the mark off: a clean one ends deselected, and
 * the browser then shows the select's first enabled option.
 */
const flash = (option) => {
  setAttribute(option, "selected", "");
  removeAttribute(option, "selected");
};

/**
 * unselect takes node, of the answer, out of the select it was parsed in
 * and ends the selection of its options that carry no selected attribute:
 * the parser selects the first option of a select where none carries it.
 * Setting and removing the attribute does it and, unlike a write of the
 * property, leaves the option clean: a later answer's selected counts. It
 * must be out of that select, which would select an option again.
 */
export const unselect = (node) => {
  const from = parentNode(node);
  if (from !== null) removeChild(from, node);
  for (const option of optionsIn(node)) {
    if (get(option, "selected") && !hasAttribute(option, "selected")) flash(option);
  }
};

/**
 * isClean reports whether option was chosen by neither the visitor nor a
 * script: then it follows its selected attribute, removed and set. It is
 * disabled meanwhile, or the browser, which shows the first enabled option
 * once none is selected, could select it again. Its attributes end as they
 * were; a clean one without a mark ends deselected.
 */
const isClean = (option) => {
  const [mark, disabled] = ["selected", "disabled"].map((name) => getAttribute(option, name));
  if (disabled === null) setAttribute(option, "disabled", "");
  if (mark === null) setAttribute(option, "selected", "");
  removeAttribute(option, "selected");
  const follows = !get(option, "selected");
  setAttribute(option, "selected", mark ?? "");
  const clean = follows && get(option, "selected");
  if (mark === null) removeAttribute(option, "selected");
  if (disabled === null) removeAttribute(option, "disabled");
  return clean;
};

/**
 * answered holds the options and radio buttons that show though they are dirty
 * because the answer had them shown, or a form gave them back (form.js
 * restoreSensitive), not the visitor: they give way to a later answer as a
 * clean one does. It holds them per field, an option's select or the radio
 * button itself. give adds el until event says that the visitor chose in
 * field: input on a select, click on a radio button, also one that shows
 * already. Both come before change, and capture before the field's own
 * handlers: one may render before change fires. One listener per field, which
 * reaches none of its options: a select nobody touches may be given ever-new
 * ones.
 */
const answered = new WeakMap();
export const give = (el, field, event) => {
  if (!answered.has(field)) {
    answered.set(field, new WeakSet());
    listen(field, event, () => answered.delete(field), { once: true, capture: true });
  }
  answered.get(field).add(el);
};
const isAnswered = (el, field) => answered.get(field)?.has(el) === true;

/**
 * written holds, per select, the option that last showed as its signal's,
 * whoever chose it, until the visitor chooses another. Only showsChoice reads
 * it: given another value in place, such an option is no choice, but settle
 * keeps it like one, for a render that leaves the binding out. One option and
 * one listener per select: a signal may follow ever-new options.
 */
const written = new WeakMap();

/**
 * noteWritten records whether the option the single select shows is its
 * signal's (own), now and as the visitor chooses.
 */
export const noteWritten = (select, own = true) => {
  const [shown] = get(select, "selectedOptions");
  if (!written.has(select)) {
    listen(select, "input", () => {
      const [chosen] = get(select, "selectedOptions");
      noteWritten(select, chosen !== undefined && optionValue(chosen) === signalOf(select).value);
    }, { capture: true });
  }
  written.set(select, own ? shown : undefined);
};

/**
 * settle has the single select show, once its options are the answer's, the
 * visitor's choice, or without one what a page loaded now would. choice is
 * the option it showed before: the visitor's when it is dirty and not answered.
 */
const settle = (select, choice) => {
  const marked = optionsIn(select, "option[selected]").at(-1);
  const [shown] = get(select, "selectedOptions");
  const gone = choice !== undefined && (isAnswered(choice, select) || !call(select, "contains", choice));
  if (marked === undefined) {
    if (shown === undefined) return;
    if (!gone || isClean(shown)) flash(shown);
    else set(shown, "selected", false);
    const [first] = get(select, "selectedOptions");
    if (!gone || first === undefined) return;
    if (isClean(first)) flash(first);
    else give(first, select, "input");
    return;
  }
  if (shown === choice && (shown === marked || shown === undefined)) return;
  if (choice !== undefined && !gone && !isClean(choice)) {
    set(choice, "selected", true);
    return;
  }
  if (isClean(marked)) return; // which had it selected anew
  set(marked, "selected", true);
  give(marked, select, "input");
};

/**
 * settler reads what select shows, before its options change, and returns
 * the function that settles it after. A multiple select needs none.
 */
export const settler = (select) => {
  if (hasAttribute(select, "multiple")) return () => {};
  const [choice] = get(select, "selectedOptions");
  return () => settle(select, choice);
};

/**
 * signalOf returns the value of the signal that writes select, and by, what
 * tells that the select was bound anew or its signal written since: its
 * two-way binding, or the value attribute a one-way binding writes.
 */
const signalOf = (select) => {
  if (!hasAttribute(select, "data-ts-model")) {
    const value = getAttribute(select, "value") ?? "";
    return { by: value, value };
  }
  const by = bindingOf(select);
  return { by, value: by?.shown() };
};

/**
 * defaultOf returns the option the single select shows on a page the server
 * renders for a value no option holds: the last its author marked, else the
 * first enabled one, or undefined, in a list box (size above 1) too. A mark on
 * the option of the value the select was rendered with (renderedFor) is the
 * framework's, which that page does not have.
 */
const defaultOf = (select) => {
  const rendered = hasAttribute(select, "data-ts-model") ? renderedFor(select) : undefined;
  const marked = optionsIn(select, "option[selected]").findLast((option) => optionValue(option) !== rendered);
  if (marked !== undefined || parseInt(getAttribute(select, "size"), 10) > 1) return marked;
  return optionsIn(select).find((option) => !hasAttribute(option, "disabled") && call(option, "closest", "optgroup[disabled]") === null);
};

/**
 * defaulted holds the selects showDefault wrote since a holder last read what
 * they show.
 */
const defaulted = new WeakSet();

/**
 * showDefault has the single select show what a page loaded now would
 * (defaultOf), also in place of the visitor's choice: its signal took a value
 * no option holds (model.js writeSelect). The option is no choice of the
 * visitor's (give).
 */
export const showDefault = (select) => {
  defaulted.add(select);
  const [shown] = get(select, "selectedOptions");
  const option = defaultOf(select);
  if (option === undefined) {
    if (shown !== undefined) set(shown, "selected", false);
    return;
  }
  if (shown !== option) set(option, "selected", true);
  give(option, select, "input");
};

/**
 * showsChoice reports whether the single select shows the visitor's choice: a
 * dirty option that no answer or showDefault had shown and that is not its
 * signal's (written). Where it does not, a clean option without a mark may end
 * deselected (isClean).
 */
export const showsChoice = (select) => {
  const [shown] = get(select, "selectedOptions");
  return shown !== undefined && !isAnswered(shown, select) && written.get(select) !== shown && !isClean(shown);
};

/**
 * holdsRegion reports whether a block or a shard stands inside node, which a
 * block's render never writes: its comments name each (<!--ts% and <!--ts#).
 */
const holdsRegion = (node) => Array.from(get(node, "childNodes")).some((child) => (nodeType(child) === commentNode ? /^ts[%#] /.test(child.data) : nodeType(child) === elementNode && holdsRegion(child)));

/**
 * holder is settler for a select a signal writes. The marks of a render
 * inside the select do not know the signal: after it the select shows the
 * option of the signal's value, as its binding would write, also one that
 * just arrived; without one, what a page loaded now does (showDefault). The
 * visitor's choice stays: in a select bound one way, or one no option of whose
 * value was in from the start, a dirty option that no binding wrote and no
 * answer or showDefault had shown (answered). So does another option than the
 * signal's that a form's reset set, which its two-way binding reads a task
 * later. A binding that wrote the select in this render, for the options as
 * they were, ends the choice.
 */
const holder = (select) => {
  const [choice] = get(select, "selectedOptions");
  const optionsOf = (value) => optionsIn(select).filter((option) => optionValue(option) === value);
  const before = signalOf(select);
  const held = optionsOf(before.value);
  const twoWay = hasAttribute(select, "data-ts-model");
  const given = held.length > 0 ? held.includes(choice) : isAnswered(choice, select); // not by the visitor
  defaulted.delete(select);
  return () => {
    if (!signalWrites(select, "value")) {
      settle(select, choice);
      return;
    }
    const now = signalOf(select);
    const stays = choice !== undefined && call(select, "contains", choice);
    // A two-way select whose binding could not be made has no value to show:
    // it keeps its option.
    if (now.by === undefined) {
      if (!stays) settle(select, choice);
      else if (!get(choice, "selected")) set(choice, "selected", true);
      return;
    }
    // The rows of a block around the select were marked for this value, which
    // a binding made for an earlier one does not know. Inside the select a
    // block or a shard marks none.
    if (twoWay && !holdsRegion(select)) noteRendered(select, now.value);
    const own = optionsOf(now.value);
    const chosen = () => stays && !given && !isClean(choice);
    if (own.length === 0 && (defaulted.has(select) || !chosen())) {
      showDefault(select);
      return;
    }
    const apart = () => now.by === before.by && !given && (held.length > 0 || (!twoWay && chosen()));
    const option = own.length === 0 || (stays && (own.includes(choice) || apart())) ? choice : own[0];
    if (!get(option, "selected")) set(option, "selected", true);
    noteWritten(select, own.includes(option));
  };
};

/**
 * settling returns null when parent neither is nor stands in a select; else
 * it is called before the children of parent change, and the function it
 * returns after. Every change of a select's options goes between the two
 * (morph, and blockRows.js show for rows).
 */
export const settling = (parent) => {
  const select = selectAround(parent);
  if (select === null) return null;
  return signalWrites(select, "value") && !hasAttribute(select, "multiple") ? holder(select) : settler(select);
};

/**
 * signalWrites reports whether el has the marker of a two-way binding
 * (model.js) or of a reactive attribute property (bind.js, "TOKEN b value
 * PAYLOAD"). A value attribute alone, which HTML ignores on a select, is no
 * signal's.
 */
const signalWrites = (el, property) => hasAttribute(el, "data-ts-model") || attributeList(el).some(({ name, value }) => name.startsWith("data-ts-") && value.slice(value.indexOf(" ") + 1).startsWith(`b ${property} `));

/**
 * radiosIn returns the HTML radio buttons with a name that node, an element
 * or the root of a tree, is or holds. One without a name is in no group.
 */
const radiosIn = (node) => {
  const inputs = [...call(node, "querySelectorAll", "input[type=radio]")];
  if (nodeType(node) === elementNode && localName(node) === "input" && getAttribute(node, "type")?.toLowerCase() === "radio") inputs.push(node);
  return inputs.filter((el) => isHtml(el) && nameOf(el));
};

const nameOf = (radio) => getAttribute(radio, "name");
const formOf = (radio) => (has(radio, "form") ? get(radio, "form") : null);

/**
 * groupsOf returns the groups of the radio buttons under root whose name is
 * among names: those of one name and one form owner, in document order.
 */
const groupsOf = (root, names) => {
  const radios = radiosIn(root).filter((radio) => names.has(nameOf(radio)));
  return [...Map.groupBy(radios, nameOf).values()].flatMap((named) => [...Map.groupBy(named, formOf).values()]);
};

const shownOf = (group) => group.find((radio) => get(radio, "checked"));
const markedOf = (group) => group.findLast((radio) => hasAttribute(radio, "checked"));

/**
 * isCleanRadio is isClean for a marked radio button. A clean one ends
 * checked; one that was checked leaves its group as it was, since taking the
 * mark off checks no other.
 */
const isCleanRadio = (radio) => {
  const mark = getAttribute(radio, "checked");
  removeAttribute(radio, "checked");
  const follows = !get(radio, "checked");
  setAttribute(radio, "checked", mark);
  return follows && get(radio, "checked");
};

/**
 * signalSays returns whether the signal that writes radio has it checked, or
 * undefined where none writes it or that is not known yet. A one-way binding
 * keeps the mark at its value, and a block's render ("@N", wire.js liveEntry)
 * writes it so; the mark of a shard's answer, on a radio button that changed,
 * is the server's until the new binding runs. One gap, rare: a binding's first
 * run that differs from the server's mark, and read nothing the browser had
 * changed (wire.js readsKept), writes the property alone (bind.js
 * applyAttribute), so the mark is wrong until the value changes. A value the
 * binding recorded would be the cleaner truth.
 */
const signalSays = (radio, changed) => {
  const binding = hasAttribute(radio, "data-ts-model") ? bindingOf(radio) : undefined;
  if (binding !== undefined) return binding.shown() === getAttribute(radio, "value");
  const oneWay = attributeList(radio).find(({ name, value }) => name.startsWith("data-ts-") && /^\S+ b checked /.test(value));
  if (oneWay === undefined || (changed && !/^\S+ b checked @/.test(oneWay.value))) return undefined;
  return hasAttribute(radio, "checked");
};

/**
 * settlingRadios is settling for radio buttons: null when neither olds, the
 * nodes under parent that change or go, nor nodes, the new ones, hold one,
 * else it is called before they change, and the function it returns after.
 * Only the groups of their names are looked at, in the whole tree: a group may
 * reach into another shard. Which checked ones are the visitor's is asked
 * before, since a browser may make dirty the one whose place another takes.
 * One without a mark is dirty, or it would not be checked. A marked one is
 * asked unless every radio button of its name that the answer marks, in any
 * form, has its value: nothing then takes its place but the same choice, and
 * should its mark go while it stays checked, it is dirty and so the visitor's.
 * One a script checked is dirty too and kept like a pick: nothing tells them
 * apart.
 * A group that showed none though one was marked (a script emptied it) stays
 * so while that mark does.
 * A group a signal writes, be it one radio button of it, shows the signal's,
 * asked after: a block's new bindings may have run by then (blockRows.js
 * reshape), and those of a row that is kept do not run again. The visitor's
 * stays only where no signal says otherwise.
 * A radio button being chosen (model.js choosing) stays checked: what writes
 * its signal has not read it yet.
 */
export const settlingRadios = (parent, olds, nodes) => {
  const radiosOf = (list) => list.filter((node) => nodeType(node) === elementNode).flatMap(radiosIn);
  const coming = radiosOf(nodes);
  const names = new Set([...radiosOf(olds), ...coming].map(nameOf));
  if (names.size === 0) return null;
  let root = parent;
  while (parentNode(root) !== null) root = parentNode(root);
  const marks = Map.groupBy(coming.filter((radio) => hasAttribute(radio, "checked")), nameOf);
  const sameChoice = (radio) => marks.get(nameOf(radio))?.every((other) => getAttribute(other, "value") === getAttribute(radio, "value")) === true;
  const own = new Set();
  const emptied = new Set();
  for (const group of groupsOf(root, names)) {
    const [shown, marked] = [shownOf(group), markedOf(group)];
    if (shown === undefined && marked !== undefined) emptied.add(marked);
    if (shown === undefined || isAnswered(shown, shown) || (shown === marked && sameChoice(shown))) continue;
    if (!hasAttribute(shown, "checked") || !isCleanRadio(shown)) own.add(shown);
  }
  const changed = new Set([...radiosOf(olds), ...coming]);
  return () => {
    const chosen = choosing();
    for (const group of groupsOf(root, names)) {
      if (group.includes(chosen)) {
        set(chosen, "checked", true);
        continue;
      }
      const pick = group.findLast((radio) => own.has(radio));
      if (group.some((radio) => signalWrites(radio, "checked"))) {
        const says = new Map(group.map((radio) => [radio, signalSays(radio, changed.has(radio))]));
        const right = group.filter((radio) => says.get(radio) === true);
        if (right.length === 0 && pick !== undefined && says.get(pick) === undefined) right.push(pick);
        if (right.length > 0 && !right.some((radio) => get(radio, "checked"))) set(right.at(-1), "checked", true);
        continue;
      }
      if (pick !== undefined && !get(pick, "checked")) set(pick, "checked", true);
      const [shown, marked] = [shownOf(group), markedOf(group)];
      const picked = shown !== undefined && (own.has(shown) || (!hasAttribute(shown, "checked") && !isAnswered(shown, shown)));
      if (shown === marked || picked || emptied.has(marked)) continue;
      if (marked === undefined) set(shown, "checked", false);
      else if (!isCleanRadio(marked)) {
        set(marked, "checked", true);
        give(marked, marked, "click");
      }
    }
  };
};
