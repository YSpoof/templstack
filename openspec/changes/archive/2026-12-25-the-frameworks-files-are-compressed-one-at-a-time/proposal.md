## Why

A browser asks for every module of the runtime at once right after a program
starts. Each request compressed its file with a compressor of its own, and
every module was also held on the heap beside the program's embedded bytes,
so the program's resident memory rose far above what it needs later.

## What Changes

- One compression runs at a time in the whole program, with one compressor
  that the garbage collector takes when idle (`ui/encoding.go`). The bytes and
  ETags are unchanged.
- The runtime's modules are read from the program's embedded bytes on each
  answer; no uncompressed copy is kept (`ui/assets.go`).
- A compressed copy is kept at its own length.
- `docs/reference.md` says how the framework's files use memory.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `page-rendering`: MODIFIED "Compressed framework files" (compressed once,
  one at a time; the modules served from the embedded bytes).
- `application-files`: MODIFIED "Text files compressed" (the text files of a
  `ui.Files` set are compressed by the same code, so they take their turn
  too).

## Impact

`ui/encoding.go`, `ui/assets.go`, `ui/build.go`, `ui/preload.go`,
`ui/serviceworker.go`, `docs/reference.md`. No change to any answer.
