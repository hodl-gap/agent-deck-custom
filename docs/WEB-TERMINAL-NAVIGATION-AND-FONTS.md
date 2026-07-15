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

Plain primary-button drag is owned by xterm text selection in every embedded
session. This is enforced at the web-terminal boundary because full-screen
TUIs differ: Codex enables terminal mouse reporting and would otherwise consume
the drag, while Claude currently leaves it to xterm.

The terminal host rewrites an unmodified primary-button `mousedown` as xterm's
Shift-modified force-selection gesture. Xterm continues to own movement,
autoscroll, multi-click selection, and release. Explicitly modified clicks and
non-primary buttons are not rewritten.

When a pointer selection completes, the terminal copies the final xterm
selection to the browser clipboard exactly once on `mouseup`. It does not copy
each intermediate range emitted while dragging. Successful copies produce a
short-lived confirmation toast; an unavailable or denied Clipboard API is a
visible hard failure, not silent degradation.

This policy intentionally does not alter keyboard ownership. In particular,
`Ctrl+C` is still sent to the attached process as an interrupt; there is no
selection-aware keyboard override. The tradeoff is equally explicit: a TUI
cannot use plain left-button click/drag interactions through the web dashboard
because selection has priority there.

The implementation and contract must remain aligned in:

- `internal/web/static/app/TerminalPanel.js`
- `tests/e2e/visual/terminal-force-selection.spec.ts`
