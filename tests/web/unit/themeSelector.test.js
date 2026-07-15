import { beforeEach, describe, expect, it } from 'vitest'
import { cleanup, fireEvent, render } from '@testing-library/preact'

import { TweaksPanel } from '../../../internal/web/static/app/TweaksPanel.js'
import {
  COLOR_THEME_IDS, colorThemeSignal, tweaksOpenSignal,
} from '../../../internal/web/static/app/uiState.js'

describe('full color theme selector', () => {
  beforeEach(() => {
    cleanup()
    localStorage.clear()
    colorThemeSignal.value = 'tokyo-night'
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
})
