# Web terminal navigation and font-size contract

The embedded xterm terminal owns its hidden textarea and consumes ordinary
keyboard events before bubble-phase dashboard handlers can see them. Dashboard
navigation that must work while Claude, Codex, or a shell has focus therefore
uses a capture-phase `window` listener.

Only these reserved chords are intercepted:

- `Alt+ArrowUp` / `Alt+ArrowDown`: previous / next session globally, wrapping.
- `Alt+Shift+ArrowUp` / `Alt+Shift+ArrowDown`: previous / next populated group,
  selecting its first session and wrapping.
- `Alt+1` through `Alt+9`: numbered session within the selected session's group.

All other keys continue to the terminal. A successful shortcut immediately
selects the target, opens the Terminal pane, and scrolls its sidebar row into
view. The help overlay is the user-visible shortcut contract.

Tweaks exposes two independent persisted settings:

- UI font size: 11–18px around the original 13px design baseline. CSS component
  sizes add `--ui-font-delta`, so the default has no visual change.
- Terminal font size: 10–24px, applied directly to xterm. A change refits xterm
  and sends the resulting rows and columns to the attached tmux PTY without
  reconnecting the WebSocket or losing scrollback.

Values persist in browser local storage as `agentdeck.uiFontSize` and
`agentdeck.terminalFontSize`. Invalid stored values are clamped during load.

## Pointer-selection contract

Plain primary-button drag is owned by xterm text selection in Codex sessions.
This is enforced at the web-terminal boundary because Codex enables terminal
mouse reporting and would otherwise consume the drag. Claude keeps its
transcript inside an alternate-screen TUI and owns its native pointer/scroll
behavior; intercepting its pointer would prevent access to transcript history.

The terminal host rewrites an unmodified primary-button `mousedown` as xterm's
Shift-modified force-selection gesture. Xterm continues to own movement,
autoscroll, multi-click selection, and release. Explicitly modified clicks and
non-primary buttons are not rewritten.

When a pointer selection completes in any embedded agent, the terminal copies
the final xterm selection to the browser clipboard exactly once on `mouseup`.
Claude retains native pointer and transcript scrolling, while this browser-level
copy closes the gap between Claude/tmux's copy acknowledgement and Chrome's
actual system clipboard. Codex supplies the final range through xterm's
selection API. Claude supplies it as a base64 OSC 52 copy payload, which the web
terminal decodes and writes through the same browser Clipboard API without
taking over Claude's pointer or transcript scrolling. The handlers do not copy
intermediate ranges emitted while dragging. Successful copies produce a
short-lived confirmation toast; malformed OSC 52, an unavailable Clipboard API,
or a denied write is a visible hard failure, not silent degradation. OSC 52
clipboard-read requests remain unsupported and are not treated as copies.

Every web attach creates a fresh xterm instance. Once the live bridge is
attached, the browser requests a serialized scrollback snapshot. Under the
same writer lock used by live PTY output, the server captures up to 2,000
retained tmux history lines (excluding the visible pane) plus the current pane,
normalizes them to PTY-style CRLF, and sends one ordered reconstruction frame.
The frame first exits the tmux attach client's alternate screen (`CSI ? 1049
l`), then clears only the visible display (`CSI 2 J`, never the scrollback-
destroying `CSI 3 J`), writes history, and writes a full visible pane so all
history is pushed into xterm scrollback without a timing-based redraw. Capture
failures are logged and surfaced as `SCROLLBACK_RESTORE_FAILED`; live attachment
continues explicitly instead of silently pretending history was restored.
Codex is launched with `--no-alt-screen` in the local Agent Deck configuration
so its transcript is eligible for tmux history retention.

This policy intentionally does not alter keyboard ownership. In particular,
`Ctrl+C` is still sent to the attached process as an interrupt; there is no
selection-aware keyboard override. The tradeoff is equally explicit: a TUI
cannot use plain left-button click/drag interactions through the web dashboard
because selection has priority there.

The implementation and contract must remain aligned in:

- `internal/web/static/app/TerminalPanel.js`
- `internal/web/handlers_ws.go`
- `internal/web/terminal_bridge.go`
- `tests/e2e/visual/terminal-force-selection.spec.ts`
