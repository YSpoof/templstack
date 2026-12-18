# Tasks

- [x] 1.1 `./...`, `...`, `dir/...` and `../...` generate the same files, with the same messages and exit status, as their directory; no argument as `.` (`cmd/templstack` `TestGoPatternsAreTheirDirectory`)
- [x] 1.2 `-explain`, `-explain=all`, `-explain=all -json` and `-mark` give the same output for `./...` as for `.` (`cmd/templstack` `TestGoPatternsWithFlags`)
- [x] 1.3 Overlapping arguments generate once and report a problem once (`cmd/templstack` `TestOverlappingArgumentsGenerateOnce`)
- [x] 1.4 `...` anywhere else is wrong usage, nothing generated (`cmd/templstack` `TestOtherPatternsRefused`)
- [x] 2.1 `docs/dev.md` and the command's doc comment describe the arguments
