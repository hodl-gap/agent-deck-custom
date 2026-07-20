# Web Terminal Compatibility Contract

Agent Deck's web terminal is an xterm.js client attached to each managed tmux
session. It is not an embedded copy of the host terminal window. Pointer and
history behavior therefore has to assign one unambiguous owner for each tool.

## Tool contracts

### Codex

- Codex launches with `--no-alt-screen` so tmux retains its transcript.
- The web xterm rejects DECSET 47/1047/1049 for Codex, preventing a tmux attach
  client from hiding restored history in a zero-scrollback alternate buffer.
- On web attach, the browser first applies its fitted geometry to the tmux PTY.
  The server then captures retained history with one bounded `capture-pane`
  call (never a separate, race-prone history-size query), restores it into
  xterm, reserves the full browser viewport, and explicitly refreshes only
  that tmux attach client.
  The snapshot never concatenates `capture-pane`'s visible pane: that pane
  excludes tmux status rows and would let the subsequent redraw overwrite the
  history/current-screen boundary.
- xterm owns ordinary left-button selection and wheel scrolling.
- Holding a selection within 24 pixels of the first or last visible row is
  translated into xterm's native out-of-bounds autoscroll gesture, matching
  Claude's inner-edge behavior.
- A completed selection is copied through the browser Clipboard API.
- Wheel events must not reach tmux. tmux otherwise enters copy mode and hides
  the xterm history that the web client restored.
- A persistent vertical history control directly calls xterm's `scrollToLine`;
  it must remain usable independently of wheel and drag-selection behavior.
- `Ctrl+C` remains process input; it is never repurposed as Copy.

### Claude

- Claude owns its alternate-screen transcript, pointer input, and scrolling.
- The web terminal must not force xterm selection or intercept wheel events.
- tmux commonly has no retained history while Claude's alternate screen is
  active, so Codex's history reconstruction is not a semantic fallback.

## Failure ownership

- A failed history capture is reported as `SCROLLBACK_RESTORE_FAILED`; live
  terminal attachment continues but the failure is not silent.
- An invalid or unavailable browser viewport is reported as
  `SCROLLBACK_VIEWPORT_INVALID`; the terminal remains live, but history
  restoration is not guessed.
- A failure to repaint the live pane/status area after restoration is reported
  as `SCROLLBACK_REDRAW_FAILED` rather than leaving a silently blank viewport.
- A browser clipboard denial produces a visible error toast.
- Tool resolution is taken from the selected session record. Unknown tools use
  native agent/TUI pointer ownership and never inherit Codex behavior.

## Regression gates

- `tests/web/e2e/terminal-navigation-fonts.spec.js` verifies that Codex wheel
  events are captured before the attached tmux client and that Claude retains
  native wheel ownership.
- `internal/web/terminal_bridge_test.go` verifies tmux history capture,
  normalization, bounds, and alternate-buffer exit.
