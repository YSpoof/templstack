# Tasks

## 1. The view declares an inline page signal

- [x] 1.1 Component argument, read in a statement, flag, storage signal, default that reads a declared signal (`internal/templgen` `TestInlinePageSignals`, `testdata/inlinequery/inlinequery.golden`: `Inline`)
- [x] 1.2 Two calls of one key, two names (`TestInlinePageSignals`: `Twice`)
- [x] 1.3 Switch tag, range operand, nested default, `If`'s arguments, computed key (`TestInlinePageSignalPositions`, `inlinequerypos.golden`: `SwitchTag`, `ForRange`, `Nested`, `Chosen`, `ComputedKey`)
- [x] 1.4 First `if` condition, conditional attribute's condition, shard arguments, component value, class `templ.KV`, spread value, int range, `templ.Raw` (`TestInlinePageSignalMorePositions`, `inlinequerymore.golden`: `FirstIf`, `CondAttr`, `ShardArg`, `ComponentValue`, `ClassKV`, `Spread`, `IntRange`, `Raw`)
- [x] 1.5 A helper's argument and a struct's field stop as the declared ones do (`TestInlinePageSignals`: `Helper`, `HelperDeclared`, `Field`, `FieldDeclared`)

## 2. What stops the view

- [x] 2.1 In a block, as a declaration (`TestInlinePageSignals`: `Blocked`)
- [x] 2.2 The right of `&&` and `||` (`TestInlinePageSignals`: `Partial`)
- [x] 2.3 An `else if`, a `case` value, a loop's condition and body (`TestInlinePageSignalPositions`: `ElseIfStatic`, `SwitchCase`, `ForCond`, `LoopBody`)
- [x] 2.4 An `if` body, an `else`, a `case` body, a component's children, a conditional attribute's branches, a shard's fallback (`TestInlinePageSignalPositions`: `IfBody`, `Children`; `TestInlinePageSignalMorePositions`: `ElseBody`, `CaseBody`, `CondAttrThen`, `Fallback`)
- [x] 2.5 A function literal and an initial statement: the translator's (`TestInlinePageSignalPositions`: `FuncLit`; `TestInlinePageSignalMorePositions`: `IfInit`, `SwitchInit`)
- [x] 2.6 A direct text read, a bool attribute, a `ui.Head` child's attribute and a conditional attribute's values are refused at generation (`TestInlinePageSignalMorePositions`, `testdata/inlinequerytext`)

## 3. Render keys

- [x] 3.1 The server's mark and the view's flag agree for an inline read in a statement (`TestInlinePageSignals`)
- [x] 3.2 Every key a view flags is listed and marked, in every tree (`cmd/templstack` `TestRenderKeysAsListed`)
- [x] 3.3 `/order` of the render-keys tree is `SSR+CSR` and lists `step` (`cmd/templstack` `TestExplainRenderKeys`, `testdata/explain_renderkeys.golden`)
- [x] 3.4 `/queryblock` keeps its `SSR: declares Query inside a block` verdict (`TestExplain`, `testdata/explain.golden`)

## 4. Archive

- [x] 4.1 The change is archived and every spec validates (`openspec validate --all`)
