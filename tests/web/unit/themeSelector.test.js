import { beforeEach, describe, expect, it } from 'vitest'
import { cleanup, fireEvent, render } from '@testing-library/preact'

import { TweaksPanel } from '../../../internal/web/static/app/TweaksPanel.js'
import {
  COLOR_THEME_IDS, colorThemeSignal, tweaksOpenSignal,
  uiFontSizeSignal, terminalFontSizeSignal,
} from '../../../internal/web/static/app/uiState.js'

describe('full color theme selector', () => {
  beforeEach(() => {
    cleanup()
    localStorage.clear()
    colorThemeSignal.value = 'tokyo-night'
    uiFontSizeSignal.value = 13
    terminalFontSizeSignal.value = 13
    tweaksOpenSignal.value = true
  })

  it('renders every supported full theme', () => {
    const view = render(TweaksPanel())
    for (const id of COLOR_THEME_IDS) {
      expect(view.getByTestId(`tweaks-theme-${id}`)).toBeTruthy()
    }
  })

  it('applies and persists a selection', () => {
    const view = render(TweaksPanel())
    fireEvent.click(view.getByTestId('tweaks-theme-gruvbox-dark'))
    expect(colorThemeSignal.value).toBe('gruvbox-dark')
    expect(document.documentElement.dataset.colorTheme).toBe('gruvbox-dark')
    expect(localStorage.getItem('agentdeck.colorTheme')).toBe('"gruvbox-dark"')
  })

  it('updates and persists independent UI and terminal font sizes', () => {
    const view = render(TweaksPanel())
    fireEvent.input(view.getByTestId('tweaks-ui-font-size'), { target: { value: '16' } })
    fireEvent.input(view.getByTestId('tweaks-terminal-font-size'), { target: { value: '18' } })

    expect(uiFontSizeSignal.value).toBe(16)
    expect(terminalFontSizeSignal.value).toBe(18)
    expect(document.documentElement.style.getPropertyValue('--ui-font-delta')).toBe('3px')
    expect(localStorage.getItem('agentdeck.uiFontSize')).toBe('16')
    expect(localStorage.getItem('agentdeck.terminalFontSize')).toBe('18')
  })
})
