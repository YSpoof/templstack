// A tokenizer of the runtime's modules for the source tests (imports,
// Trusted Types sinks): it knows strings, template literals, comments and
// regular expression literals, enough for the code of browser/.

// A token: { kind: "name" | "string" | "punct" | "regexp" | "template", text,
// line }, line counted from 1. Comments are no tokens.
// A slash starts a regular expression unless the token before it ends an
// expression: a name that is not a keyword, a string, a number, ")" or "]".
const keywordsBeforeExpression = new Set(["return", "typeof", "instanceof", "in", "of", "new", "delete", "void", "throw", "case", "do", "else", "yield", "await"]);

export const tokenize = (source) => {
  const tokens = [];
  let i = 0;
  let start = 0; // where the token being read starts
  let line = 1;
  let counted = 0; // source[0, counted) is counted in line
  const push = (token) => {
    for (; counted < start; counted++) if (source[counted] === "\n") line++;
    tokens.push({ ...token, line });
  };
  const endsExpression = () => {
    const last = tokens.at(-1);
    if (last === undefined) return false;
    if (last.kind === "name") return !keywordsBeforeExpression.has(last.text);
    if (last.kind === "punct") return last.text === ")" || last.text === "]" || last.text === "}";
    return true;
  };
  // skipQuoted moves past a quoted string or a template literal starting
  // at i, with its ${ } parts read as code, and leaves i after its closing
  // quote.
  const skipQuoted = (quote) => {
    i++;
    while (i < source.length && source[i] !== quote) {
      if (source[i] === "\\") i++;
      else if (quote === "`" && source.startsWith("${", i)) {
        i += 2;
        let depth = 1;
        while (i < source.length && depth > 0) {
          if (source[i] === '"' || source[i] === "'" || source[i] === "`") {
            // skipQuoted leaves i after the closing quote.
            skipQuoted(source[i]);
            continue;
          }
          if (source[i] === "{") depth++;
          else if (source[i] === "}") depth--;
          i++;
        }
        // i is after the closing brace: look at it again.
        continue;
      }
      i++;
    }
    i++;
  };
  while (i < source.length) {
    const c = source[i];
    start = i;
    if (/\s/.test(c)) {
      i++;
    } else if (source.startsWith("//", i)) {
      while (i < source.length && source[i] !== "\n") i++;
    } else if (source.startsWith("/*", i)) {
      const end = source.indexOf("*/", i + 2);
      i = end < 0 ? source.length : end + 2;
    } else if (c === '"' || c === "'" || c === "`") {
      skipQuoted(c);
      push({ kind: c === "`" ? "template" : "string", text: source.slice(start + 1, i - 1) });
    } else if (c === "/" && !endsExpression()) {
      i++;
      let inClass = false;
      while (i < source.length && (inClass || source[i] !== "/")) {
        if (source[i] === "\\") i++;
        else if (source[i] === "[") inClass = true;
        else if (source[i] === "]") inClass = false;
        i++;
      }
      i++;
      while (/[a-z]/.test(source[i] ?? "")) i++;
      push({ kind: "regexp", text: "" });
    } else if (/[A-Za-z_$0-9]/.test(c)) {
      while (/[A-Za-z_$0-9]/.test(source[i] ?? "")) i++;
      push({ kind: "name", text: source.slice(start, i) });
    } else {
      push({ kind: "punct", text: c });
      i++;
    }
  }
  return tokens;
};
