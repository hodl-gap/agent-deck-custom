// uiState.js -- UI-only signals for the redesigned shell.
// Keeps state.js (data signals) clean from view-state churn.
//
// Persistence: tab/accent/density/rail/font sizes/rightRailPanels persist to localStorage
// so a reload restores the user's chosen layout. Status filters and palette
// open/close are session-scoped (don't persist).
import { signal, effect } from '@preact/signals'

function loadJSON(key, fallback) {
  try {
    const raw = localStorage.getItem(key)
    if (raw == null) return fallback
    return JSON.parse(raw)
  } catch (_) {
    return fallback
  }
}
function persist(sig, key) {
  effect(() => {
    try { localStorage.setItem(key, JSON.stringify(sig.value)) } catch (_) { /* private mode */ }
  })
}

function loadBoundedNumber(key, fallback, min, max) {
  const value = Number(loadJSON(key, fallback))
  if (!Number.isFinite(value)) return fallback
  return Math.min(max, Math.max(min, Math.round(value)))
}

// Active tab in main work surface.
// Main tabs include the relay Command Center, investment Dashboard, fleet,
// terminal, MCP/skills information, costs, search, and archived sessions.
// Only `fleet | terminal | costs | search` have data (search filters local sessions only).
// MCP/Skills render informative stubs because the API doesn't expose them.
export const activeTabSignal = signal(loadJSON('agentdeck.tab', 'fleet'))
persist(activeTabSignal, 'agentdeck.tab')

// Command palette + tweaks panel open/close.
export const paletteOpenSignal = signal(false)
export const tweaksOpenSignal = signal(false)

// Accent color (drives body[data-accent]).
export const accentSignal = signal(loadJSON('agentdeck.accent', 'blue'))
persist(accentSignal, 'agentdeck.accent')

// Full color theme: surfaces, text, borders, statuses, and terminal colors.
export const COLOR_THEME_IDS = ['tokyo-night', 'catppuccin-mocha', 'gruvbox-dark', 'nord', 'oled-black', 'light']
const storedColorTheme = loadJSON('agentdeck.colorTheme', 'tokyo-night')
export const colorThemeSignal = signal(COLOR_THEME_IDS.includes(storedColorTheme) ? storedColorTheme : 'tokyo-night')
persist(colorThemeSignal, 'agentdeck.colorTheme')

// Density (drives body[data-density]).
export const densitySignal = signal(loadJSON('agentdeck.density', 'balanced'))
persist(densitySignal, 'agentdeck.density')

// Font sizing is independent for dashboard chrome and xterm. The dashboard
// value is expressed relative to the original 13px design baseline; terminal
// sizing is passed directly to xterm and triggers a fit/PTY resize in place.
export const UI_FONT_SIZE_MIN = 11
export const UI_FONT_SIZE_MAX = 18
export const TERMINAL_FONT_SIZE_MIN = 10
export const TERMINAL_FONT_SIZE_MAX = 24
export const uiFontSizeSignal = signal(loadBoundedNumber(
  'agentdeck.uiFontSize', 13, UI_FONT_SIZE_MIN, UI_FONT_SIZE_MAX,
))
export const terminalFontSizeSignal = signal(loadBoundedNumber(
  'agentdeck.terminalFontSize', 13, TERMINAL_FONT_SIZE_MIN, TERMINAL_FONT_SIZE_MAX,
))
persist(uiFontSizeSignal, 'agentdeck.uiFontSize')
persist(terminalFontSizeSignal, 'agentdeck.terminalFontSize')

// Right rail visible/hidden (drives body[data-rail] and grid-template-columns).
export const railSignal = signal(loadJSON('agentdeck.rail', 'visible'))
persist(railSignal, 'agentdeck.rail')

// Right rail panel toggles (which cards are shown).
export const rightRailPanelsSignal = signal(loadJSON('agentdeck.rightRailPanels', {
  overview: true, usage: true, mcps: true, skills: true, children: true, events: true,
}))
persist(rightRailPanelsSignal, 'agentdeck.rightRailPanels')

// Sidebar status filter chips (running/waiting/error/idle).
export const statusFiltersSignal = signal([])

// Mobile bottom tab (mirror of activeTab on phones).
export const mobileTabSignal = signal('fleet')

// Sidebar column show/hide menu state.
export const showColsSignal = signal(loadJSON('agentdeck.showCols', {
  tool: true, cost: true, branch: false, attach: false, sandbox: false, lastSeen: false,
}))
persist(showColsSignal, 'agentdeck.showCols')

// Profile selector. Initialized to empty so cold loads don't flash a
// hardcoded default before /api/profiles resolves. AppShell seeds this
// from `current` on the first /api/profiles response; consumers
// (Topbar, Footer, AppShell.WorkHead) treat empty as "not yet known"
// and render a neutral placeholder.
export const profileSignal = signal('')

// Apply accent/density/rail dataset attributes for CSS variable swap.
// design-tokens.css uses `:root[data-*]` selectors; we also mirror to
// <body> so bundle-derived rules using `body[data-rail="hidden"]` still match.
effect(() => {
  if (typeof document === 'undefined') return
  document.documentElement.dataset.accent = accentSignal.value
  document.documentElement.dataset.colorTheme = colorThemeSignal.value
  document.documentElement.dataset.density = densitySignal.value
  document.documentElement.dataset.rail = railSignal.value
  document.documentElement.dataset.uiFontSize = String(uiFontSizeSignal.value)
  document.documentElement.style.setProperty('--ui-font-delta', `${uiFontSizeSignal.value - 13}px`)
  document.body.dataset.accent = accentSignal.value
  document.body.dataset.colorTheme = colorThemeSignal.value
  document.body.dataset.density = densitySignal.value
  document.body.dataset.rail = railSignal.value
  document.body.dataset.uiFontSize = String(uiFontSizeSignal.value)
})
