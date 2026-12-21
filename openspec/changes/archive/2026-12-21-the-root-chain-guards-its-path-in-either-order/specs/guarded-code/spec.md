## ADDED Requirements

### Requirement: The chain of a root named main guards its import path
The chain a route tree whose root package is named `main` registers under the
key `main` SHALL also guard the root's import path, whichever of the chain and
the tree registers first (Go's package-level initialisation order decides, and
depends on file names). In either order a procedure, form, resource, shard,
stream, server event or expression table SHALL be behind the root's chain when
it is created by the root's own code named by its import path (a test binary
names a root package `main` so), by code of a package below the root that has no
chain of its own (a package the generator did not see), or by frames that name
both `main` and the import path. The root's own expression tables SHALL be in
the code module of `main`, not in `exprs.js`. An item created before the second
of the two registers SHALL be resolved again when it does.

#### Scenario: The chain registers first
- **WHEN** the chain registered as `main` registers, then the root's import path `example.com/mainroot` is recorded, and the root's code creates a procedure, a form, a resource and an expression table named by that path
- **THEN** each is behind the chain of `main`, and the table is in the code module of `main` and not in `exprs.js` (`ui` `TestMainRootChainEitherOrder`, the case `chainFirst`, the rows `procedure`, `form`, `resource` and `table`)

#### Scenario: The tree registers first
- **WHEN** the root's import path is recorded, then the chain registers, and a procedure of the root was created before the root's import path was recorded
- **THEN** each of the same items, the one created first included, is behind the chain of `main`, and the table is in the code module of `main` and not in `exprs.js` (`ui` `TestMainRootChainEitherOrder`, the case `treeFirst`)

#### Scenario: A package below the root with no chain of its own
- **WHEN** a procedure is created by code of `example.com/mainroot/x`, a package below the root that the generator did not see, in either order
- **THEN** it is behind the chain of `main` (`ui` `TestMainRootChainEitherOrder`, the row `x.below`, both cases)

#### Scenario: Frames naming both main and the import path
- **WHEN** a procedure is created by frames that name the root both as `main` and by its import path, in either order
- **THEN** it is behind the chain of `main` (`ui` `TestMainRootChainEitherOrder`, the row `both`, both cases)

#### Scenario: A root named main in an example
- **WHEN** an anonymous visitor calls each resource and the procedure of `examples/gate`, a root named `main` whose `store.go` sorts after `routes_templstack.go`, and requests the code module its public page names
- **THEN** each resource and the procedure answer 401, and the module answers 401 with no body (`examples/gate` `TestResourcesRefuseAnonymous`, `TestPublicPageModes`)
