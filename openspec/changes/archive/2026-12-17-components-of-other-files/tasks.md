# Tasks

- [x] 1 The rewrite of a package in phases and the component forms (`internal/templgen/phases.go`, `componentform.go`)
- [x] 2 Blocks and views call components of other files, built as if in one file (`TestOtherFileAsOneFile`, `TestGolden/othercomponents`, `TestBlocksCoherence` cases `OtherFileComponents`, `OtherFileRows`, `OtherFileStruct`, `OtherFileSignal`)
- [x] 3 A signal passed to a component works; a procedure passed to one stops the block (`TestBlocksCoherence` case `SignalParams`, `TestStoppedBlocksStayOnTheServer` case `OtherHandleParams`)
- [x] 4 A callee that stops, and a component written in Go, are named with their stops and places (`TestWarnings/blockstops`, `TestWarnings/othercomponents`, `TestStoppedBlocksStayOnTheServer` case `OtherFileStops`)
- [x] 5 Recursion across files stops, naming the cycle (`TestWarnings/othercomponents`: `ping` and `pong`; `TestWarnings/blockstops`: `rec`)
- [x] 6 The publicity check follows the components of every file (`TestWarnings/othercomponents`: `People`; `TestUnreadFieldsStayOnTheServer` case `UnreadOther`; `TestBlocksCoherence` case `OtherFileStruct`)
- [x] 7 Results do not depend on file order (`TestOtherFileOrder`)
- [x] 8 A page's view calls components of other files (`TestPagesCoherence` path `/others`, `TestPagesWithoutView`, the views goldens of `pageview_test.go` with `OtherFile`)
