#!/usr/bin/env python3
"""Rewrites templstack templates from the older handler forms to package on.

    onEVENT={ On(handler) }            ->  { on.Event(handler)... }   e.g. on.Click
    { On("click", handler)... }        ->  { on.Click(handler)... }
    { OnEvent("click", handler)... }   ->  { on.Click(handler)... }
    { On("my-event", handler)... }     ->  { on.Event("my-event", handler)... }
    OnClick(h), OnInput(h), OnChange(h)  ->  on.Click(h), on.Input(h), on.Change(h)

The function of each standard event comes from the event table of the
generator, internal/templgen/events.go, next to this script. Explicit type
arguments are kept. Only this framework's names are converted: unqualified
when the file imports package rx (github.com/yspoof/templstack/rx) with a
dot, qualified with the name under which the file imports it. A file that
still imports the earlier module path needs that path rewritten first. An
attribute is converted when its name starts with on (onclick, not
data-onclick) and its whole value is a call of On; any other on... attribute
is templ's own script and stays. Comments and strings are skipped when
brackets are matched.

A converted file gets an import of package on next to its import of rx, and
loses the import of rx when nothing of rx is left in it: for a dot import,
no exported name of rx used as Go outside strings and comments. When a name of rx appears only as a bare word, which may be HTML
text, the import is kept and the file named in a note.
The script reports, and does not guess, when it cannot place the import
(no import of rx it recognizes), when the file already imports package on
under another name, and when the file uses on as a name of its own, which
the import would hide.

All files are converted in memory first. When any file fails, every
failure is reported with its file and no file is written; otherwise the
changed files are written and listed.

Usage, with the files given as arguments and rewritten in place:

    python3 -I internal/templgen/migrate/on_form.py $(find DIR -name '*.templ')

Check the result with `templstack generate`: a form this script does not know
fails there at the template position.
"""

import os
import re
import sys

TABLE = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "events.go")


def load_events():
    """Returns the Go name of each standard event, from the generator's table."""
    with open(TABLE, encoding="utf-8") as f:
        return dict(re.findall(r'\{"([a-z]+)", "([A-Za-z]+)"\}', f.read()))


EVENTS = load_events()

RX_DIR = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "..", "rx")


def load_rx_names():
    """Returns the exported top-level names of package rx, read from its
    sources next to this script, or None when they cannot be read."""
    names = set()
    try:
        for entry in sorted(os.listdir(RX_DIR)):
            if entry.endswith(".go") and not entry.endswith("_test.go"):
                with open(os.path.join(RX_DIR, entry), encoding="utf-8") as f:
                    names.update(re.findall(r"^(?:func|type|var|const)\s+([A-Z]\w*)", f.read(), re.M))
    except OSError:
        return None
    return names or None


RX_NAMES = load_rx_names()

# Go strings and comments, blanked before looking for uses of rx. Rune
# literals are left: an apostrophe in HTML text would be taken for one.
STRINGS = re.compile(r'"(?:[^"\\\n]|\\.)*"|`[^`]*`|//[^\n]*|/\*.*?\*/', re.S)


def matching(s, i):
    """Returns the index after the bracket that closes s[i], skipping Go
    strings, rune literals and comments."""
    stack = []
    j = i
    while j < len(s):
        c = s[j]
        if s.startswith("//", j):
            end = s.find("\n", j)
            j = len(s) if end < 0 else end
            continue
        if s.startswith("/*", j):
            end = s.find("*/", j + 2)
            if end < 0:
                raise ValueError("unclosed comment at %d" % j)
            j = end + 2
            continue
        if c in "\"'`":
            j += 1
            while j < len(s) and s[j] != c:
                if s[j] == "\\" and c != "`":
                    j += 1
                j += 1
            if j >= len(s):
                raise ValueError("unclosed %s at %d" % (c, i))
        elif c in "([{":
            stack.append(")]}"["([{".index(c)])
        elif c in ")]}":
            if not stack or stack.pop() != c:
                raise ValueError("%s does not close the bracket open at %d" % (c, i))
            if not stack:
                return j + 1
        j += 1
    raise ValueError("unbalanced brackets from offset %d" % i)


RX_IMPORT = re.compile(r'^(?P<indent>[ \t]*)(?P<kw>import[ \t]+)?(?:(?P<name>\.|[A-Za-z_]\w*)[ \t]+)?"github\.com/yspoof/templstack/rx"[ \t]*$', re.M)
ON_IMPORT = re.compile(r'^[ \t]*(?:import[ \t]+)?(?:(\.|[A-Za-z_]\w*)[ \t]+)?"github\.com/yspoof/templstack/on"[ \t]*$', re.M)
ON_AS_NAME = re.compile(r'(?<![\w."])on\s*(?::=|,[^=\n]*:=)|[(,]\s*on\s+[\w*\[]')
ATTR = re.compile(r"(?<=\s)on([a-z]+)=\{")


def rx_qualifiers(text):
    """Returns the regular expression of a qualifier of github.com/yspoof/templstack/rx in the
    file, or None when the file does not import github.com/yspoof/templstack/rx."""
    forms = []
    for m in RX_IMPORT.finditer(text):
        forms.append("" if m["name"] == "." else re.escape(m["name"] or "rx") + r"\.")
    if not forms:
        return None
    return r"(?<![\w.])(" + "|".join(sorted(set(forms), reverse=True)) + r")"


def handler_of(event, targs):
    """Returns the call of package on that binds event, up to its first
    argument."""
    if event in EVENTS:
        return "on.%s%s(" % (EVENTS[event], targs)
    return 'on.Event%s("%s", ' % (targs, event)


def convert(text):
    qualifier = rx_qualifiers(text)
    if qualifier is None:
        return text, None
    old = text
    wrapper = re.compile(qualifier + r"On(\[[^\]]*\])?\(")
    out, i = [], 0
    while True:
        m = ATTR.search(text, i)
        if not m:
            out.append(text[i:])
            break
        brace = m.end() - 1
        end = matching(text, brace)
        value = text[brace + 1 : end - 1].strip()
        c = wrapper.match(value)
        if c and matching(value, c.end() - 1) == len(value):
            out.append(text[i : m.start()])
            out.append("{ %s%s)... }" % (handler_of(m.group(1), c[2] or ""), value[c.end() : -1]))
        else:
            out.append(text[i:end])
        i = end
    text = "".join(out)
    # On("click", h) and OnEvent("click", h), with a literal name.
    text = re.sub(
        qualifier + r'On(?:Event)?(\[[^\]]*\])?\(\s*"([^"\\]*)"\s*,\s*',
        lambda m: handler_of(m[3], m[2] or ""),
        text,
    )
    # OnEvent(name, h) with any other name.
    text = re.sub(qualifier + r"OnEvent(\[[^\]]*\])?\(", lambda m: "on.Event%s(" % (m[2] or ""), text)
    for name, event in (("OnClick", "click"), ("OnInput", "input"), ("OnChange", "change")):
        text = re.sub(qualifier + name + r"(\[[^\]]*\])?\(", lambda m, e=event: handler_of(e, m[2] or ""), text)
    if text == old:
        return text, None
    return remove_unused_rx(add_import(text))


def remove_unused_rx(text):
    """Removes the import of github.com/yspoof/templstack/rx when the converted file no longer uses
    it, and returns the text with a note, or None. When it cannot tell (a
    bare word that could be a name of rx, as in HTML text, or the names of
    rx cannot be read) it keeps the import and says so in the note."""
    imports = list(RX_IMPORT.finditer(text))
    if len(imports) != 1:
        return text, None
    m = imports[0]
    rest = STRINGS.sub(" ", text[: m.start()] + text[m.end() :])
    if m["name"] == ".":
        if RX_NAMES is None:
            return text, "kept the import of github.com/yspoof/templstack/rx: the names of rx could not be read"
        used = sorted(n for n in RX_NAMES if re.search(r"(?<![\w.])%s\b" % n, rest))
        if used:
            if any(re.search(r"(?<![\w.])%s\s*[(\[{.)\]]" % n, rest) for n in used):
                return text, None  # used as Go
            return text, "kept the import of github.com/yspoof/templstack/rx: %s may be a use or a word of the HTML; check" % ", ".join(used)
    elif re.search(r"(?<![\w.])%s\." % re.escape(m["name"] or "rx"), rest):
        return text, None
    end = m.end() + 1 if text[m.end() : m.end() + 1] == "\n" else m.end()
    return text[: m.start()] + text[end:], "removed the import of github.com/yspoof/templstack/rx, which nothing uses any more"


def add_import(text):
    """Adds import "github.com/yspoof/templstack/on" next to the import of github.com/yspoof/templstack/rx, or raises."""
    existing = ON_IMPORT.search(text)
    if existing:
        if existing[1] not in (None, "on"):
            raise ValueError("the file imports github.com/yspoof/templstack/on as %s; the converted calls write on." % existing[1])
        return text
    if ON_AS_NAME.search(text):
        raise ValueError("the file uses on as a name, which the import of github.com/yspoof/templstack/on would hide; rename it first")
    rx = list(RX_IMPORT.finditer(text))
    if len(rx) != 1:
        raise ValueError("cannot place the import of github.com/yspoof/templstack/on: %d imports of github.com/yspoof/templstack/rx" % len(rx))
    m = rx[0]
    line = m["indent"] + ('import "github.com/yspoof/templstack/on"' if m["kw"] else '"github.com/yspoof/templstack/on"')
    return text[: m.start()] + line + "\n" + text[m.start() :]


def main(paths):
    converted, failures, notes = {}, [], []
    for path in paths:
        try:
            with open(path, encoding="utf-8") as f:
                old = f.read()
            new, note = convert(old)
        except (OSError, UnicodeDecodeError, ValueError) as e:
            failures.append("%s: %s" % (path, e))
            continue
        if note:
            notes.append("%s: %s" % (path, note))
        if new != old:
            converted[path] = new
    if failures:
        for failure in failures:
            print(failure, file=sys.stderr)
        print("no file written", file=sys.stderr)
        return 1
    for path, text in converted.items():
        with open(path, "w", encoding="utf-8") as f:
            f.write(text)
        print(path)
    for note in notes:
        print(note, file=sys.stderr)
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
