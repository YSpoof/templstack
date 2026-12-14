# Spec Delta

## ADDED Requirements

### Requirement: Cookies follow the host name, not the listener
A cookie the framework sets SHALL be bound to the host name only, never to a
port or listener: every listener of one host name, whatever its port, SHALL
receive and may overwrite it. The documentation SHALL require one host name
per listener.

#### Scenario: Two ports of localhost
- **WHEN** in development mode a visitor starts a session through `web.Handler()` on `localhost:8080`, then opens a page of `lan.Handler()` on `localhost:8081`
- **THEN** `ui.Session` on the second listener reads the session started on the first

#### Scenario: Attributes of a cookie
- **WHEN** a handler on port 8081 sets `theme` outside development mode
- **THEN** the `Set-Cookie` header carries no `Domain` and nothing that names the port
