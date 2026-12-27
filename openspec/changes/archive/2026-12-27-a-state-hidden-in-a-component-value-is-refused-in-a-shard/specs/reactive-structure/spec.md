## MODIFIED Requirements

### Requirement: Rows and state in a body
Rows SHALL keep their elements across renders by their `data-templstack-key`
or `id`. `State` declared in a block's body SHALL keep its signal per row key
and branch across renders; a row that leaves loses it. `State` SHALL be
refused in a row whose element has no key, and in a block inside a shard.

A block is inside a shard, for this refusal, when it stands in the template of a
shard component (`shards`) or in a helper of it: a component of the package that
only that template and other helpers of it call, each call passing one of the
shard's arguments on, as it is, at the same parameter. A block of any other
component the shard calls, one it gives no argument of its own or one of another
package, is not checked: it SHALL be built without a warning, and its state can
show another value after an answer.

The generator SHALL refuse a block inside a shard that holds a `State` or a
`Ref`, declared in the block, in a component it calls, or in a component value
that the block or such a component makes, in the package or in another of the
module. The block SHALL be rendered once on the server with a warning that its
body declares state inside a shard; where the state is hidden in a component
value that a called component makes, the warning SHALL name the component the
block calls. A component value that holds neither, and a parameter that takes
one, SHALL NOT stop the block, and outside a shard a `State` hidden in a
component value SHALL stop nothing. The reason: the server numbers a shard's
state at each answer while a block's follows its branches and rows, so after
the browser closes and reopens a branch, or removes a row, the next answer of
the shard would give a `State` another one's value.

#### Scenario: Row state kept across a filter
- **WHEN** rows keyed by id each declare `{{ n := State(ctx, 0) }}`, row 2 is clicked to 1, and the list is filtered so row 2 moves
- **THEN** row 2 still shows 1

#### Scenario: Row that comes back
- **WHEN** row 2 leaves the list and comes back
- **THEN** its state starts from its initial value

#### Scenario: A State hidden in a called component
- **WHEN** a shard's block calls a component that gives `ui.NotFound` a component with a `State` or a `Ref`, gives it to a component that renders it, holds it in a struct or a local, or gives `ui.NotFound` a component whose body does so
- **THEN** the block is rendered once on the server with the warning `calls X, whose body declares state inside a shard`, X being the component the block calls (`internal/templgen` `TestHiddenStateInShards`: `a State given to ui.NotFound`, `a Ref given to ui.NotFound`, `a State given on`, `a State in a struct`, `a State in a local`, `a State in the body of a value`)

#### Scenario: Hidden by another package
- **WHEN** a component of another package of the module gives `ui.NotFound` a component with a `State`, and a shard's block calls it, or calls a component that calls it
- **THEN** the block stops with the same warning, naming the component the block calls (`TestHiddenStateInShards`: `a State another package hides`, `one another package hides, called`)

#### Scenario: A value the block makes
- **WHEN** a shard's block gives a component of another package a call of one with a `State`
- **THEN** the block stops with `declares state inside a shard`, naming no component (`TestHiddenStateInShards`: `a State seen in the block's value`)

#### Scenario: Component values without state
- **WHEN** a shard's block, or a component it calls, gives a component without a `State` or a `Ref` to `ui.NotFound`, to a component that renders its parameter or in a struct, also through another package
- **THEN** the block is built without a warning (`TestHiddenStateInShards`: `no State given to ui.NotFound`, `no State given on`, `no State given in the block`, `no State in a struct in the block`, `no State in another package`)

#### Scenario: The same calls outside a shard
- **WHEN** a page's block calls what stops a shard's block in the scenarios above
- **THEN** it is built without a warning (`TestHiddenStateInShards`, each case outside a shard)

#### Scenario: A stale package's component given on
- **WHEN** a shard's block calls a component that gives `ui.NotFound` a component of a package whose generated files are stale
- **THEN** generation fails with the error of the stale file, as outside a shard, and not with this warning (`TestHiddenStateOfStalePackage`)

#### Scenario: Why the block is refused
- **WHEN** a block the generator does not check holds a `State` in a component value, and the visitor counts to 5, closes its branch, opens it, counts to 7 and the shard answers; or, with rows keyed by their element's id, counts 5 in row a and 7 in row b, removes row a and the shard answers
- **THEN** the branch shows 5 where 7 was counted, and row b shows 7 until the shard's next answer and row a's 5 after it (`browser/test` `runtime.shardBlockState.test.mjs`: the cases `known: ...`)

#### Scenario: Known limit: a component the shard merely calls
- **WHEN** a shard's template calls, with none of its arguments, a component of the package whose block holds a `State`, called or in a component value, or calls such a component of another package
- **THEN** that block is built without a warning (`internal/templgen` `TestHiddenStateUnderShardUnseen`: `known limit: a State seen`, `known limit: a State hidden`, `known limit: of another package`)

#### Scenario: A helper given an argument
- **WHEN** the shard's template passes its argument on to a component of the package whose block calls a component with a `State`
- **THEN** that block stops with `declares state inside a shard` (`TestHiddenStateUnderShardUnseen`: `a helper given an argument`)
