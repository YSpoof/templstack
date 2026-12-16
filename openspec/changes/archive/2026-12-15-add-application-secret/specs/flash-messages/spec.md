## ADDED Requirements

### Requirement: The program's secret
`ui.Secret(key)` SHALL set the program's secret and keep no reference to
key, so a later change to the caller's slice changes nothing. A key shorter than 32 bytes
SHALL be an error and leave the secret in force before the call as it was.
A later call SHALL replace the earlier secret. `ui.Secret` SHALL be safe to
call while requests are served. The framework SHALL read no environment
variable and no file for the secret.

#### Scenario: Short key
- **WHEN** a program calls `ui.Secret` with 31 bytes after an earlier call with 32 bytes
- **THEN** the call returns an error and a flash sealed under the earlier secret still reads

#### Scenario: Key changed by the caller
- **WHEN** a program calls `ui.Secret(key)` and then overwrites the bytes of `key`
- **THEN** a flash sealed after the change reads in another process that set the original bytes

### Requirement: Keys derived from the secret
The framework SHALL NOT use the secret itself as a key. Each use SHALL get
its own key derived from the secret: HMAC-SHA256 under the secret of a
label of the use. The flash's cookie SHALL be sealed with the key of the
label `templstack flash cookie`, computed once per call of `ui.Secret`.
The value, life and checks of the cookie SHALL be the same as with the key
of the process.

#### Scenario: Tag under the secret itself
- **WHEN** a request carries a flash cookie whose tag is made with the secret as the key
- **THEN** `ui.Flashed(ctx)` returns two empty strings and the answer deletes the cookie

## MODIFIED Requirements

### Requirement: A sealed flash cookie
The value of the flash's cookie SHALL be the percent-encoding of
`kind:text`, its expiry and a tag, each after a separator that none of them
can hold. The tag SHALL be a message authentication code of the cookie's
name as sent, the encoded flash and the expiry, under the flash's key. A
tag made for `flash` SHALL NOT verify for `__Host-flash`, nor the reverse.
The value with its name SHALL fit the framework's bound of a cookie for the
longest flash allowed.

#### Scenario: Sealed value
- **WHEN** a form's function calls `ui.Flash(cx, "success", "Saved")` and `cx.Redirect("/items")` in development mode
- **THEN** the 303 sets `flash=success%3ASaved|`, the expiry's digits, `|` and 43 characters of unpadded base64url

#### Scenario: Longest flash
- **WHEN** a flash has a kind of 32 bytes and a text of 1024 bytes whose every byte is percent-encoded
- **THEN** the cookie `__Host-flash` with its sealed value is 3174 bytes, within the bound of 4000

#### Scenario: Planted by a test
- **WHEN** a test calls `uitest.Client.SetCookie("flash", "success:Saved")` and gets a page that calls `ui.Flashed`
- **THEN** the page reads kind `success` and text `Saved`

### Requirement: One key per process
Without a secret set by `ui.Secret`, the flash's key SHALL be 256 random
bits the process makes once: a flash cookie written by another process, or
by this program before a restart, SHALL read as no flash. With a secret,
the flash's key SHALL be the one derived from it: a flash written by a
process with the same secret SHALL read, one written under another secret
SHALL NOT. The handlers of one program SHALL share the key. The flash
header SHALL need no key.

#### Scenario: Flash of another process
- **WHEN** a redirect of one process sets a flash and the destination is rendered by another process of the same program, neither having called `ui.Secret`
- **THEN** the destination's render reads no flash and its answer deletes the cookie

#### Scenario: Two trees of one program
- **WHEN** a flash set before a redirect by one tree's handler reaches another tree's handler of the same program on the same host name
- **THEN** that handler's render reads the flash

#### Scenario: Replicas with one secret
- **WHEN** a redirect of one process sets a flash and the destination is rendered by another process, both having called `ui.Secret` with the same key
- **THEN** the destination's render reads the flash and its answer deletes the cookie

#### Scenario: Replicas with different secrets
- **WHEN** the two processes called `ui.Secret` with different keys
- **THEN** the destination's render reads no flash and its answer deletes the cookie
