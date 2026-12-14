# Spec Delta

## ADDED Requirements

### Requirement: Ref marker and methods
The runtime SHALL bind `data-ts-ref="TOKEN ID"` to the element under the
element's owner and SHALL decode a capture of type `r` to an object whose
methods call the DOM method on the element the identity names when the
method runs. A method SHALL do nothing, and throw nothing, when that element
is not in the page, lacks the method, or the method refuses the element's
state; in development mode the last two SHALL be logged once per ref and
method.

#### Scenario: Element gone
- **WHEN** a handler calls a ref's `Focus` after its element's part of the page was released
- **THEN** nothing happens and nothing is thrown

#### Scenario: Method the element refuses
- **WHEN** a handler calls `menu.ShowPopover()` and then sets a signal, and the element has no `popover` attribute
- **THEN** nothing is shown, the signal is set and no failure is reported in production

#### Scenario: Shard rendered again
- **WHEN** a shard whose content holds a ref's element is rendered again and a handler of the new content calls `Focus`
- **THEN** the element of the new content gets the focus

#### Scenario: Forged ref marker
- **WHEN** a `data-ts-ref` attribute without the page's token stands on another element
- **THEN** the ref still names the element the server rendered
