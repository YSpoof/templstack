## MODIFIED Requirements

### Requirement: URL state in the page is checked strictly
The browser SHALL bind a signal to the URL only from an entry of a signal
table that carries the page's token, or the token of the shard answer it came
with, or from an entry inside a marker that carries that token, and that names the key, a scalar type and an initial value of that
type. It SHALL refuse a second signal bound to the same key and an entry
that binds a known signal differently; an entry without a binding SHALL
reuse the signal as it is.

#### Scenario: Forged binding
- **WHEN** content placed as data carries a marker or a signal table without the token that binds a signal to `q`
- **THEN** the address bar never follows that signal

#### Scenario: Shard content
- **WHEN** a shard rendered again writes the entry of its argument `q` without a binding
- **THEN** `q` stays bound to the URL
