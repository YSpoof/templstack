# Spec Delta

## ADDED Requirements

### Requirement: A view's handles are read at first use and checked at start-up
The generated registration of a page's view, `gen.RegisterView(key, source,
reads, names, handles)`, SHALL read no package-level value in `init`: `names`
SHALL be the handles' variables as the page writes them (`"save"`, and `"kit.listen"`
for a handle of another package that the registry gives), and `handles` a
function that returns them, both `nil` for a view with none. The view's
payload of handles (each form as its capture) and the names of the forms among
them SHALL be computed once, at the view's first use, so that a handle whose
declaration reads a variable that another `init` assigns (`ui.Refreshes(&list)`)
is read once every `init` ran. `RegisterHandles`, which the forms file of a
package calls from `init`, SHALL record a pointer to each handle's variable, and
`gen.Handle` SHALL read the variable at each call. `ui.Assets()` SHALL check
every registered view once every package's `init` ran, and SHALL panic with
`ui: the view of page KEY: its handle NAME was never created: assign it in its
declaration, or in an init function of its package` for a procedure, a stream,
a shard, a resource or a form of no name (`NAME` the variable as written, or the position of the
handle from 1 for an unnamed one), and with `ui: the view of page KEY: its
handle NAME: ERR` for a handle the wire format cannot write.

#### Scenario: A handle another init assigns
- **WHEN** a view is registered with the procedure `add`, declared with `ui.Refreshes(&list)`, and `list` is assigned afterwards
- **THEN** the view's module, built after the assignment, lists the procedure with the shard: `export const handles = [["uiViewTest.lateAdd","overlap",["uiViewTest.lateList"]]];` (`ui` `TestViewHandlesReadAtFirstUse`)

#### Scenario: A handle never created
- **WHEN** a view is registered with `save`, a `Proc0[int]` never assigned, and `ui.Assets()` is called
- **THEN** it panics with a message that names the view's key, `save` and `never created` (`ui` `TestViewHandleNeverCreated`)

#### Scenario: Every kind of handle never created
- **WHEN** a view's second handle is a `Proc0`, a `Stream0`, a `Shard0`, a `Resource0` or a `Form` that was never assigned, named `late` or unnamed
- **THEN** the handles' check fails for each kind with `ui: the view of page KEY: its handle late was never created: assign it in its declaration, or in an init function of its package`, and unnamed with `its handle 2 was never created`; a procedure, a stream, a shard, a resource and a form that were created pass (`ui` `TestViewHandleOfEachKindNeverCreated`)

#### Scenario: A shard never created
- **WHEN** a view is registered with `list`, a `Shard1[int]` never assigned, and `ui.Assets()` is called
- **THEN** it panics at start-up, not at the view's first use, with a message that names the view's key and `its handle list was never created` (`ui` `TestViewShardNeverCreatedAtStartUp`)

#### Scenario: A handle the wire cannot write
- **WHEN** a view is registered with a function as its first handle and the views are checked
- **THEN** the check panics naming the view and `handle 1` (`ui` `TestViewHandleNeverCreated`)

#### Scenario: Forms among the handles
- **WHEN** a view's handles are `formRenderSecret.At("x")`, a resource, `formRenderPlain` and `formRenderSecret`
- **THEN** the payload names each form as its capture, `[["uiFormRender.secret","x",{}],"uiResourceTest.how",["uiFormRender.plain",{}],["uiFormRender.secret",{}]]`, and the view's forms are `uiFormRender.plain` and `uiFormRender.secret`, each once, sorted (`ui` `TestViewHandlesForms`)

#### Scenario: The generated registration
- **WHEN** the pages of `testdata/pageviews` and `testdata/formhandles` are generated
- **THEN** a page with no handle registers `, nil, nil)`, a page with `listRows` registers `[]string{"listRows"}, func() []any { return []any{listRows} }`, one that also takes `kit`'s `listen` by the registry registers `[]string{"save", "kit.listen"}` and a function (`func() []any {`), and `kit`'s forms file registers its handles as `"PKGPATH.name": &name` (`internal/templgen` `TestPageViewsChangeOnlyTheirLines`, `TestFormHandles`)

#### Scenario: A late capture in a view
- **WHEN** the case page `/latecapture` captures `lateAdd`, declared with `ui.Refreshes(&lateList)`, `lateList` assigned by the `init` of `zz_late.go`, which runs after the init of the page's generated file
- **THEN** the view's handles are read after that init, and its region, with the state identities, equals the server's (`internal/coherence/pages` `TestPagesCoherence`, page `/latecapture`)

#### Scenario: The refresh example
- **WHEN** the page `/{$}` of `examples/refresh`, which registers its procedure `add` and places the shard `list`, is rendered by the server and by the browser
- **THEN** the pages look the same after a server navigation, a navigation the browser renders and an interaction (`examples/refresh` `TestDifferRefresh`, with the `e2e` build tag)

## MODIFIED Requirements

### Requirement: The pages coherence suite
For every case page of `internal/coherence/pages`, the view SHALL write the
server's region, payloads aside, with the same reads and the same state
identities: both renderers take an identity at each declaration of state, shown
or not, and the server's region lists only those something shows (a marker's
payload, a block's end comment, a reference), so every identity the server
lists SHALL be one the view took, and an identity only the view took SHALL be
one that nothing the view wrote shows, neither the signals its markers capture
nor its markup. A counter one apart, in either direction, SHALL fail the suite.

#### Scenario: Every case page
- **WHEN** the suite renders each case page in development and its view in Node
- **THEN** markup, identities and reads agree

#### Scenario: A state only components' arguments read
- **WHEN** the case page `/argstate` declares a state that only components' arguments read, then a state a text shows, and the block case `ArgState` does the same inside a block
- **THEN** the view numbers the second state as the server does, and its first identity, which the server does not list, is shown by nothing the view wrote (`internal/coherence/pages` `TestPagesCoherence`, page `/argstate`; `internal/coherence/blocks` `TestBlocksCoherence`, cases `ArgState`)

#### Scenario: The identity rule
- **WHEN** the view takes `0:0` and `0:1` and the server lists `0:1`; or the view takes `0:0` and `0:1`, the server lists `0:0` and the view shows `0:1` in a marker's capture or in a block's end comment; or the view takes `0:0` and the server lists `0:1`
- **THEN** the first agrees; the second, in either form, fails with `0:1 is shown by the view but not listed by the server`, and the third with `0:1 is the server's only` (`internal/coherence/pages` `TestSameIDs`)
