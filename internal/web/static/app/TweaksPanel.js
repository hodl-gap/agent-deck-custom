// TweaksPanel.js -- Floating panel for accent / density / right-rail toggles.
// Slides in over the bottom-right corner. Close with × or `?`.
import { html } from 'htm/preact'
import { Icon, ICONS } from './icons.js'
import {
  tweaksOpenSignal, accentSignal, colorThemeSignal, densitySignal, railSignal,
} from './uiState.js'

const THEMES = [
  { id: 'tokyo-night', label: 'Tokyo Night', colors: ['#1a1b26', '#24283b', '#7aa2f7'] },
  { id: 'catppuccin-mocha', label: 'Catppuccin Mocha', colors: ['#1e1e2e', '#313244', '#cba6f7'] },
  { id: 'gruvbox-dark', label: 'Gruvbox', colors: ['#282828', '#3c3836', '#d79921'] },
  { id: 'nord', label: 'Nord', colors: ['#2e3440', '#3b4252', '#88c0d0'] },
  { id: 'oled-black', label: 'OLED Black', colors: ['#000000', '#111111', '#7dcfff'] },
  { id: 'light', label: 'Light', colors: ['#f5f7fb', '#ffffff', '#2959aa'] },
]

const SWATCHES = [
  { id: 'blue',   color: 'var(--tn-blue)' },
  { id: 'amber',  color: 'var(--tn-yellow)' },
  { id: 'green',  color: 'var(--tn-green)' },
  { id: 'purple', color: 'var(--tn-purple)' },
]

export function TweaksPanel() {
  if (!tweaksOpenSignal.value) return null
  const accent = accentSignal.value
  const colorTheme = colorThemeSignal.value
  const density = densitySignal.value
  const rail = railSignal.value
  const close = () => (tweaksOpenSignal.value = false)

  return html`
    <div class="tweaks" role="dialog" aria-label="Tweaks" data-testid="tweaks-panel">
      <div class="th">
        <${Icon} d=${ICONS.settings} size=${14}/>
        <div class="t">Tweaks</div>
        <button class="icon-btn" data-testid="tweaks-close" onClick=${close} aria-label="Close tweaks">
          <${Icon} d=${ICONS.x}/>
        </button>
      </div>
      <div class="tb">
        <div>
          <label>THEME</label>
          <div class="theme-grid">
            ${THEMES.map(theme => html`
              <button key=${theme.id}
                      data-testid=${`tweaks-theme-${theme.id}`}
                      class=${`theme-choice ${colorTheme === theme.id ? 'on' : ''}`}
                      onClick=${() => (colorThemeSignal.value = theme.id)}>
                <span class="theme-preview">
                  ${theme.colors.map(color => html`<i key=${color} style=${{ background: color }}/>`)}
                </span>
                <span>${theme.label}</span>
              </button>
            `)}
          </div>
        </div>
        <div>
          <label>ACCENT</label>
          <div class="swatch-row">
            ${SWATCHES.map(s => html`
              <div key=${s.id}
                   data-testid=${`tweaks-accent-${s.id}`}
                   class=${`swatch ${accent === s.id ? 'on' : ''}`}
                   style=${{ background: s.color }}
                   onClick=${() => (accentSignal.value = s.id)}/>
            `)}
          </div>
        </div>
        <div>
          <label>DENSITY</label>
          <div class="seg-row">
            ${['compact','balanced','comfortable'].map(d => html`
              <button key=${d}
                      data-testid=${`tweaks-density-${d}`}
                      class=${`seg-btn ${density === d ? 'on' : ''}`}
                      onClick=${() => (densitySignal.value = d)}>${d}</button>
            `)}
          </div>
        </div>
        <div>
          <label>RIGHT RAIL</label>
          <div style="display: flex; align-items: center; gap: 8px;">
            <div class=${`switch ${rail === 'visible' ? 'on' : ''}`}
                 data-testid="tweaks-rail-switch"
                 onClick=${() => (railSignal.value = rail === 'visible' ? 'hidden' : 'visible')}/>
            <span style="font-family: var(--mono); font-size: 11px; color: var(--text-dim);">
              ${rail === 'visible' ? 'visible' : 'hidden'}
            </span>
          </div>
        </div>
      </div>
    </div>
  `
}
