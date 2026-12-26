// The expression table of pressWrite_e2e_test.go, whose signals are the text
// a Lazy or Debounce field holds back, and a radio button's choice.
[
  // 0 and 1: the handlers, which note the text they read.
  [(s, name) => () => { e2eWrite.note(`${name}:${s.get()}`); }, ["st", "t"]],
  [(s, name) => () => { e2eWrite.note(`${name}:${s.get()}`); }, ["st", "t"]],
  // 2: the block, whose content the text moves or takes away.
  [(s, pick, kind, done) => (b) => {
    const typed = s.get() !== "";
    const on = (ref, name) => b.on("e", "click", `e2e5a7f8.${ref}`, [s, name]);
    const two = kind.startsWith("two");
    const button = `<button id="press" type="button"${on(0, "first")}${two ? on(1, "second") : ""}>press</button>`;
    const above = `<div style="height:${typed ? 120 : 0}px"></div>`;
    switch (kind) {
      case "gone":
      case "outsideGone":
      case "twoGone":
        return typed ? "" : button;
      case "radio":
      case "outsideRadio":
        return `${above}<input id="press" type="radio" name="pick"${b.bind("group", pick, "x", "")}>`;
      case "wayBox":
        return `<input id="press" type="checkbox"${b.attr("checked", false, "e2e5a7f8.6", [done])}${b.on("e", "change", "e2e5a7f8.7", [done])}><p>${typed}</p>`;
      case "plainBox":
        return `<input id="press" type="checkbox" name="sent" value="on"${b.attr("checked", false, "e2e5a7f8.6", [done])}><p>${typed}</p>`;
      case "plainRadios":
        return ["y", "x"].map((v) => `<input${v === "x" ? ' id="press"' : ""} type="radio" name="sent" value="${v}"${b.attr("checked", false, "e2e5a7f8.8", [pick, v])}>`).join("") + `<p>${typed}</p>`;
      case "refusedBox":
        return `<input id="press" type="checkbox"${b.attr("checked", false, "e2e5a7f8.6", [done])}${b.on("e", "change", "e2e5a7f8.15", [pick])}><p>${typed}${pick.get()}</p>`;
      case "refusedRadios":
        return ["y", "x"].map((v) => `<input${v === "x" ? ' id="press"' : ""} type="radio" name="pick" value="${v}"${b.attr("checked", false, "e2e5a7f8.8", [pick, v])}${b.on("e", "change", "e2e5a7f8.15", [pick])}>`).join("") + `<p>${typed}${pick.get()}</p>`;
      case "wayRadios":
        return ["y", "x"].map((v) => `<input${v === "x" ? ' id="press"' : ""} type="radio" name="pick" value="${v}"${b.attr("checked", false, "e2e5a7f8.8", [pick, v])}${b.on("e", "change", "e2e5a7f8.9", [pick, v])}>`).join("") + `<p>${typed}</p>`;
      case "boundRadios":
        return ["y", "x"].map((v) => `<input${v === "x" ? ' id="press"' : ""} type="radio" name="pick"${b.bind("group", pick, v, "")}>`).join("") + `<p>${typed}</p>`;
      case "cancelled":
      case "outsideCancelled":
        return `<input id="press" type="checkbox"${b.bind("checked", done, "", "")}${b.on("e", "click/prevent", "e2e5a7f8.10", [])}><p>${typed}</p>`;
      case "twoStill":
        return `${button}<p>${typed}</p>`;
      case "inner":
        return `${above}<div${on(1, "second")}>${button}</div>`;
      case "innerStill":
        return `<div${on(1, "second")}>${button}</div><p>${typed}</p>`;
      case "rows":
      case "rowsDebounced":
      case "rowsChange":
      case "rowsFocusout": {
        // The pick is the rows' order, which the test writes by itself: a
        // handler that wrote it would make the field's waiting write first.
        e2eWrite.pick = pick;
        const option = kind === "rowsDebounced" ? "debounce:20000" : "lazy";
        let o = `<ul>${b.list()}`;
        for (const key of (pick.get() || "abc").replace("!", "")) {
          b.row(o.length, key);
          o += `<li data-templstack-key="${key}"><input${key === "c" ? ` id="field"${b.bind("value", s, "", option)}` : ""}></li>`;
          b.rowEnd(o.length);
        }
        return `${o}${b.listEnd()}</ul>`;
      }
    }
    return above + button;
  }, ["st", "st", "t", "sb"]],
  // 3: the text of a signal, which tells when it is written.
  [(s, name) => { e2eWrite.wrote(name, s.get()); return s.get(); }, ["st", "t"]],
  // 4: the condition of a leave guard; 5: a value.
  [(s) => s.get() !== "", ["st"]],
  [(s) => s.get(), ["st"]],
  // 6 and 7: a box checked one way, and its change; 8 and 9: a radio button's.
  [(done) => done.get(), ["sb"]],
  [(done) => (e) => { done.set(e.checked()); }, ["sb"]],
  [(pick, value) => pick.get() === value, ["st", "t"]],
  [(pick, value) => () => { pick.set(value); }, ["st", "t"]],
  // 10: a handler that does nothing; 11: one that submits the page's form.
  [() => () => {}, []],
  [() => () => { document.querySelector("#sender").requestSubmit(); }, []],
  // 12 and 13: the effect that keeps the text with an exclamation mark in
  // another signal; 14: the text of a bool.
  [(s) => s.get(), ["st"]],
  [(kept) => (text) => { kept.set(`${text}!`); }, ["st"]],
  [(done) => String(done.get()), ["sb"]],
  // 15: a change that is refused: it sets what the block shows, "z".
  [(pick) => () => { pick.set("z"); }, ["st"]],
]
