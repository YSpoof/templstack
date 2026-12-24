## MODIFIED Requirements

### Requirement: Warnings about resource reads
The generator SHALL warn at a resource read in a component's argument
outside a block, at a read, in a handler, an Effect's function or a
`ui.After` function, of a derived value of a resource that the file reads
nowhere else, and at a resource read in a `{{ }}` statement outside every
block whose argument, outside function literals and markers, reads state that
is not a `Get` of URL state the page declares, nor a read of a value `Derived`
from such a key (`count.Get()`, `Derived` values of other state, `State`
signals): nothing renders that read again when the state changes. The
text SHALL be `READ takes STATE, which is state, outside every block: it is
read once per render and never follows STATE; read READ in the markup that
shows it, or pass the signal to a component that reads it there`, READ being
the resource read and STATE the first read of state in its arguments. A `Get`
of URL state the page declares in that argument SHALL NOT warn: its key is a
render key (capability `url-state`), which a navigation renders again.

The warning at a component's argument SHALL be `READ is read once here: a
component given the value does not show a later refresh or argument change;
read the resource in the component, or keep the first value with {{ v := READ
}}`. It SHALL NOT be made in a function whose markup the browser never renders,
and in a component, a layout or a `csr=false` page that other markup places it
SHALL go on with `; nothing to do where every page that shows it is marked
csr=false (the browser renders nothing again there)`, as "A value read once is not warned where the browser renders nothing"
(capability `templ-integration`)
says.

#### Scenario: A component's argument
- **WHEN** a template calls `@List(posts.Get(ctx, 1))` outside a block
- **THEN** the generator warns that `posts.Get(ctx, 1)` is read once here

#### Scenario: A derived value read in a handler only
- **WHEN** a handler reads `cost.Get()` of `Derived(ctx, price.Get(ctx, id.Get()))` and nothing else reads `cost`
- **THEN** the generator warns that the read stops the function while the value waits

#### Scenario: A statement's read from local state
- **WHEN** a page declares `{{ page := State(ctx, 1) }}` and reads `{{ list := items.Get(ctx, page.Get()) }}` outside every block
- **THEN** the warning is `app.templ:77:13: items.Get(ctx, page.Get()) takes page.Get(), which is state, outside every block: it is read once per render and never follows page.Get(); read items.Get(ctx, page.Get()) in the markup that shows it, or pass the signal to a component that reads it there` (`internal/templgen` `TestRenderKeys`, `testdata/renderkeys/renderkeys.golden`)

#### Scenario: A statement's read from URL state
- **WHEN** a page declares `{{ page := Query(ctx, "page", 1) }}` and reads `{{ list := items.Get(ctx, page.Get()) }}` outside every block
- **THEN** no warning is made for the read and `page` is a render key (`internal/templgen` `TestRenderKeys`: `Statement`)

#### Scenario: A component's argument in a component
- **WHEN** a component gives `posts.Get(ctx, 1)` to another outside a block
- **THEN** the warning at the read goes on after `{{ v := posts.Get(ctx, 1) }}` with `; nothing to do where every page that shows it is marked csr=false (the browser renders nothing again there)` (`internal/templgen` `TestWarnings`, case `waits`)

#### Scenario: A component's argument where the browser renders nothing
- **WHEN** a `csr=false` page, or an unexported component that only such pages place, gives `posts.Get(ctx, 1)` to a component
- **THEN** no warning is made for it (`internal/templgen` `TestReadOnceOnPages`, `TestReadOnceInComponents`)
