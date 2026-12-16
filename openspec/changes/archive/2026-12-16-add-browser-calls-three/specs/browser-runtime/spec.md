## ADDED Requirements

### Requirement: Kept style through the style object
When a shard answer changes the `style` attribute of an element the update
keeps, the runtime SHALL write it through the element's style object
(`cssText`), which a policy without `style-src-attr 'unsafe-inline'` does
not block.

#### Scenario: Strict policy, new width
- **WHEN** a kept element's `style` changes from `width: 10px` to `width: 20px` in a shard answer under `style-src 'self'`
- **THEN** the element is 20 pixels wide and no policy violation is reported
