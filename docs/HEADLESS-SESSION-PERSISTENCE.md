# Headless session persistence

The `web --no-tui` server has no Bubble Tea event loop to own and persist the
in-memory session registry. Every web lifecycle mutation therefore follows one
serialized transaction:

1. hydrate the complete current registry from SQLite;
2. mutate the selected session;
3. persist the complete registry and group tree before returning success.

This is especially important for `Restart`: recreating a dead session generates
a new tmux name. The persisted `instances.tmux_session` value must equal the
live tmux name before the HTTP request succeeds, or the terminal bridge will
attach to a nonexistent session and display “Terminal disconnected.”

`WebMutator.headlessTxMu` serializes concurrent HTTP mutations. Live TUI mode
does not persist through this path because its own event loop remains the
single writer. Regression coverage lives in
`internal/ui/issue1397_headless_mutator_test.go` and must exercise a real,
isolated tmux socket rather than mocking away the identity change.
