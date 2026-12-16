# Tasks

## 1. The secret and the flash's key

- [x] 1.1 Tests in `ui/secret_test.go`: a flash sealed under a secret opens in a simulated new process with the same secret; not with another secret; not after a simulated restart without a secret; a short key is an error and keeps the earlier key; `Secret` keeps no reference to key; a tag under the raw secret does not verify; concurrent `Secret` and requests under `-race`; a redirect answered by one handler and the destination by another handler in a simulated new process with the same secret shows the flash. Verify each fails before the code.
- [x] 1.2 `ui/secret.go`: `Secret`, `derivedKey`, the atomic key; `ui/flash.go`: `flashKey()` reads it, else the random key of the process. Verify: `PKGS=./ui/... scripts/test.sh -race -count=1` passes.

## 2. Documentation and example

- [x] 2.1 `docs/sessions.md`: the flash section's key bullet, where a flash does not reach, and a "Several instances" paragraph. Verify: `wc -l docs/sessions.md` under 800.
- [x] 2.2 `examples/forms/main.go` calls `ui.Secret` when its environment variable is set; its README says so. Verify: `scripts/test.sh -count=1` passes for the example.
- [x] 2.3 Edits to hot files written in `.templstack/hotfile-edits.md` for the integrator (`docs/reference.md`, `docs/server.md`).

## 3. Integration

- [x] 3.1 `openspec validate --all --strict` and `scripts/test.sh -count=1` on the whole repository pass.
