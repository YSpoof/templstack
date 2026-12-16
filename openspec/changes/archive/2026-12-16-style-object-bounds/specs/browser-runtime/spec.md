## MODIFIED Requirements

### Requirement: Kept style through the style object
When a shard answer changes the `style` attribute of a kept element with a
`Style` marker of the answer's token, the runtime SHALL set its declarations
through the style object when the text is in the server's form, and leave it
otherwise. Any other kept element SHALL get the attribute written.

#### Scenario: Strict policy, new width
- **WHEN** a kept element with a `Style` marker changes from `width:10px;` to `width:20px;` in a shard answer under `style-src 'self'`
- **THEN** the element is 20 pixels wide and no policy violation is reported

#### Scenario: Element without a marker
- **WHEN** a kept plain element's `style` changes in a shard answer under `style-src 'self'`
- **THEN** its computed style is unchanged and the policy reports a violation
