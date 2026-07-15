# Frontend themes

Agent Deck exposes six complete frontend themes through **Tweaks → Theme**:
Tokyo Night, Catppuccin Mocha, Gruvbox Dark, Nord, OLED Black, and Light.
The selection is stored in browser-local storage as `agentdeck.colorTheme`.

## Contract

`uiState.js` owns the allowed theme IDs and applies `data-color-theme` to the
document root and body. `design-tokens.css` is the canonical palette source.
Every theme must define coherent values for:

- background, panel, card, border, and text tokens;
- the eight `--tn-*` semantic colors used by statuses and roles; and
- terminal background, foreground, cursor, and selection colors.

`TweaksPanel.js` supplies the human label and preview swatches. Its IDs must
match `COLOR_THEME_IDS`. `TerminalPanel.js` reads the terminal tokens and
updates xterm in place so a theme change never reconnects a session or loses
scrollback. Accent remains an independent preference, but resolves through the
active theme’s color family.

Adding or renaming a theme requires synchronized changes to the allowed IDs,
Tweaks selector, token definitions, and selector tests. Unknown persisted IDs
fall back to Tokyo Night.
