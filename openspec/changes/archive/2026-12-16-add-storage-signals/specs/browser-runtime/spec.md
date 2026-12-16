# Spec Delta

## MODIFIED Requirements

### Requirement: First run never rewrites server output
The first run of a binding SHALL NOT rewrite the text or attributes the
server wrote. It SHALL only set the live `value`, `checked` and `selected`
state of form fields from the binding's value, since the browser may have
restored a different state. A binding that reads a storage signal
(`storage-signals`) SHALL write on its first run, because the server
rendered its initial value.

#### Scenario: Text left as rendered
- **WHEN** the runtime starts on a page whose reactive text the server rendered
- **THEN** the text node is the same node with the same content

#### Scenario: Restored input value
- **WHEN** the browser restored an input bound to `value` with text that differs from the server's value
- **THEN** after start the input shows the binding's value and its `value` attribute is unchanged

#### Scenario: Stored value
- **WHEN** a reactive text reads a `LocalStorage` signal whose stored value differs from its initial value
- **THEN** after start the text shows the stored value
