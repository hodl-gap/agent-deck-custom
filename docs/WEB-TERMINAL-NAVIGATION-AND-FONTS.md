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
