## MODIFIED Requirements

### Requirement: Results are well-formed text
A procedure result that holds a string that is not valid UTF-8 SHALL fail the
call as a result that cannot be encoded: 500, logged and told to the error hook
with kind `procedure` and the name. No text of the result SHALL be sent, logged
or held by the error. `ui.ValidText` in the function makes such text valid.

#### Scenario: Invalid bytes in a result
- **WHEN** a procedure returns a slice whose second element holds the byte `0xff` in its field `Name`
- **THEN** the answer is 500, the hook is told once with kind `procedure` and an error naming `value[1].Name`, and neither holds the text (`ui` `TestInvalidTextFailsTheEndpoint`)

## ADDED Requirements

### Requirement: A stream value that is not well-formed text
`send` of a value that holds text that is not valid UTF-8 SHALL return the
error and SHALL NOT write the value; the stream SHALL end as failed, logged and
told to the error hook with kind `stream`. After a frame was written it SHALL
end with `["fail"]`, on the live connection `["fail", ID]`. So SHALL a first
value's, when the function returns the error: the answer is 200 holding
`["fail"]` alone. The status told SHALL be 200; only a panic before the first
frame is answered 500.

#### Scenario: A value after a value
- **WHEN** a stream, in its own answer and attached to the live connection, sends a valid value and then one whose `Name` is not UTF-8
- **THEN** the first value arrives, the second is not written, the stream ends with `["fail"]` or `["fail", ID]`, and the hook is told with kind `stream` and status 200 and an error naming `value.Name` (`ui` `TestInvalidTextFailsTheEndpoint`)

#### Scenario: The first value
- **WHEN** a stream's first `send` gets text that is not valid UTF-8 and the function returns its error
- **THEN** the answer is 200 with the one line `["fail"]`, and the hook is told once with kind `stream`, status 200 and an error naming `value` (`ui` `TestInvalidTextFailsTheEndpoint`)
