# Tasks

- [x] 1 The generator keeps the forms of every package of a run, and a block or a view calls a component of another package of the module, built from its form (`TestForeignComponents`, `TestBlocksCoherence` cases `PackageComponents`, `PackageStruct`, `PackageHandle`, `TestPagesCoherence` page `PackageComponents`)
- [x] 2 The file of a block registers the tables it uses by entry, each with the fingerprint of its source (`TestForeignComponents`: `RegisterUses` with kit's table; `TestRegisterUses`)
- [x] 3 A callee that stops, a component written in Go, a component of another module and a generic one stop the block, named with their stops and places (`TestForeignComponents` golden `warnings.golden`: `Greet`, `GoBadge`; `TestWarnings/blockstops`: `templ.Raw`, `gen`)
- [x] 4 A procedure, a stream or a resource named as an argument is passed as its handle (`TestBlocksCoherence` case `PackageHandle`, `TestPagesCoherence` page `PackageComponents`, `TestForeignComponents` block `Favs`)
- [x] 5 The publicity check follows struct arguments by field name (`TestForeignComponents`: `People` stops, `Contacts` builds; `TestBlocksCoherence` case `PackageStruct`; `TestUnreadFieldsStayOnTheServer` case `UnreadKit`)
- [x] 6 A guarded callee keeps a block on the server with the warning naming the middleware; a page's view stops (`TestForeignGuarded`)
- [x] 7 A block checks, where it opens, the tables it uses (`rx/ref/blockuses_test.go`: `TestBlockChecksTheTablesItUses`)
- [x] 8 A package outside the run is generated in memory; stale files are refused (`TestForeignPartial`, `TestForeignKitOnDisk`, `TestForeignStale`)
- [x] 9 Form fingerprints: registered by each package, checked at start-up (`TestFormPrints`, `TestRegisterUsesForms`, `TestForeignKitOnDisk`)
- [x] 10 A page's view calls components of other packages (`TestPagesCoherence`, `TestForeignComponents` verdicts by `TestExplainComponents`, `TestForeignGuarded` verdicts)
- [x] 11 `-explain`'s components section (`TestExplainComponents`)
- [x] 12 `-explain=all`, its stops, the components it follows, and its classes (`TestExplainAll`, `TestExplainAllFollowsComponents`, `TestExamplesExplainAll`)
- [x] 13 Documentation: `docs/structure.md`, `docs/pageviews.md`, `docs/middleware.md`, `docs/reference.md`
