## MODIFIED Requirements

### Requirement: Initial content of text areas and selects
The signal SHALL be the source of truth for every field bound with `Bind`,
`BindAt` or `BindField`. A `<select>` so bound SHALL mark its first option
whose value equals the bound value `selected`, on the server and in a
browser render alike, byte for byte, so the first paint and a page without
JavaScript show it. A value that no option holds SHALL mark no option on
either side, and as the page starts the runtime SHALL leave such a select and
its signal as they are; after the start a value no option holds SHALL be
written to the select like any other. A bound `<textarea>` whose template
leaves it empty, or white space only, SHALL get the bound value as its
content, as text, on both sides; content the author writes SHALL stay, written
with one line feed in front, on both sides, so that a line break the content
starts with survives (the same holds for a `<textarea>` with a form's `Field`:
`forms`); a `<textarea>` with neither is plain templ and untouched. A bound
value that starts with a line break (`\n` or `\r`) SHALL be written with one
more line feed in front, alike on the server and in the browser, because HTML
drops the first line break after `<textarea>`, so that the textarea holds the
value whole and a submission sends it again as it was. A block that holds such a
`<textarea>` and renders again SHALL leave what the visitor typed in the
textarea it keeps in place, and the line feed written in front SHALL never be
part of a value the textarea shows, before or after the block renders again.
`<select multiple>` SHALL stay unbound.

#### Scenario: Without JavaScript
- **WHEN** a page renders a select bound to a signal holding `b`, with the options `a`, `b` and `c`, and an empty `<textarea>` bound to a signal holding `a < b`, and is loaded with JavaScript disabled
- **THEN** the option `b` is selected and the text area shows `a < b`, escaped (`rx/ref` `TestOptionValueRefMarksTheFirstMatch`, `TestBoundTextRef`)

#### Scenario: Same bytes in the browser
- **WHEN** a block renders bound selects and text areas, with a value some option holds once or twice, a value none holds, values with spaces and hostile texts, in the browser and on the server
- **THEN** both write the same bytes (`internal/coherence/blocks` `TestBlocksCoherence`, case `BoundSelects`; `browser` `boundSelect.test.mjs`)

#### Scenario: Fields of a struct and of a row
- **WHEN** a select is bound with `BindField` to a field of a struct, or with `BindAt` to a field of a keyed row, also in a generic component
- **THEN** it marks its option as one bound with `Bind` does (`internal/templgen` `TestGolden` case `boundselect`; `rx/ref` `TestBoundTextRef`; `internal/coherence/blocks` `TestBlocksCoherence`)

#### Scenario: No option holds the value
- **WHEN** a bound select's value is held by none of its options
- **THEN** no option is marked on the server or in the browser, and as the page starts the select and the signal stay as they are (`rx/ref` `TestOptionValueRefMarksTheFirstMatch`; `browser` `boundSelect.test.mjs`, "as the page starts, a select whose options hold none of the value is left alone")

#### Scenario: Signal wins at start
- **WHEN** a select is bound to a signal holding `sky blue` and one of its options, with no `value`, has the text ` sky\n blue `, and the runtime starts
- **THEN** the runtime writes the select's value once, so the select shows that option (`browser` `boundSelect.test.mjs`, "as the page starts, a select whose options hold none of the value is left alone")

#### Scenario: Written after the start
- **WHEN** the runtime has started and the signal's value becomes one no option holds
- **THEN** the runtime writes it to the select (`browser` `boundSelect.test.mjs`, "after the start a value no option holds is written")

#### Scenario: Text area content
- **WHEN** a template writes `<textarea { Bind(note)... }></textarea>`, one with only white space between its tags, and one whose content is `{ note.Get() }`
- **THEN** the first two get the bound value as their content and the third keeps its own (`rx/ref` `TestBoundTextRef`; `browser` `boundSelect.test.mjs`, "a bound textarea's content is the value of its binding"; `internal/templgen` `TestGolden` case `boundselect`)

#### Scenario: A bound text area with content of its own
- **WHEN** a template writes `<textarea { Bind(note)... }>{ initialNote }</textarea>` or `<textarea { BindAt(rows, key, "Note")... }>{ initialNote }</textarea>` with `initialNote` `\nfirst`, and a plain `<textarea>` with content
- **THEN** each bound one is written with one line feed before its content, as `>\n` in the server's code and in the view's, so its content is `\nfirst` whole, and the plain one is untouched (`internal/templgen` `TestGolden`, the cases `boundselect`, `bindat`, `bindfield` and `formfields`; `browser/e2e/freshload` `TestSelectShowsTheLastSelected`, the subtest `textareas rendered by the server and by the view`)

#### Scenario: A value that starts with a line break
- **WHEN** a bound empty `<textarea>` holds `\nfoo`, `\r\nfoo`, `\n\n`, `\rx`, `a\n` and `""`
- **THEN** its content is `\n\nfoo`, `\n\r\nfoo`, `\n\n\n`, `\n\rx`, `a\n` and `""`, the server's `BoundTextRef` and the browser's `boundText` alike (`rx/ref` `TestBoundTextRefKeepsTheFirstLineBreak`; `browser/test/boundSelect.test.mjs`: `a textarea's content that starts with a line break gets one \n in front, as BoundTextRef writes it`)

#### Scenario: A select with multiple
- **WHEN** a template writes `<select multiple { Bind(color)... }>` with an option that has `selected`
- **THEN** the select is left as written (`internal/templgen` `TestGolden` case `boundselect`)

#### Scenario: Kept in step after start
- **WHEN** the runtime has started on that page and the user chooses the option `c`
- **THEN** the select's signal holds `c` (`browser` `runtime.model.script.test.mjs`)

#### Scenario: A bound text area morphed in place
- **WHEN** a block of two text areas with content of their own renders, the visitor types into the first, and the block renders again from the markup written before the leading line feed existed and from the markup written now, for content `plain` and for content that starts with a line break
- **THEN** both markups give the same values for `plain` (`plain` and `plain`, then the typed text and `plain again`, the same elements kept), and for content that starts with a line break the markup now written shows the content whole (`\nlead`) and keeps the typed text (`typed`) beside the new content `\nnext` (`browser/test/textareaFeed.test.mjs`: `a textarea's content that starts with no line break: the same before and after`, `a textarea's content that starts with a line break keeps it; typed text stays`)

#### Scenario: A block rendered again in Chrome
- **WHEN** the page `/choose` has two bound textareas whose content starts with a line break, the visitor types `typed` into the first and the block renders again twice
- **THEN** the first holds `typed`, the second `\nlead`, whole (`browser/e2e/freshload` `TestSelectShowsTheLastSelected`, the subtest `a block rendered again keeps its textareas' text`)
