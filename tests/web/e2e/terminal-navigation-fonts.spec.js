import { test, expect } from '@playwright/test'

async function waitForAppMount(page) {
  // Session rows are intentionally hidden on phone; Tweaks is present on
  // every viewport and proves the Preact shell has mounted.
  await page.waitForSelector('button[aria-label="Tweaks"]', { timeout: 5000 })
}

async function focusXterm(page) {
  await page.getByRole('button', { name: 'Terminal', exact: true }).click()
  await page.waitForSelector('.xterm-helper-textarea', { state: 'attached', timeout: 5000 })
  // Clicking the visible xterm screen exercises xterm's own focus path and
  // transfers keyboard ownership to its off-screen helper textarea.
  await page.locator('.xterm-screen').click({ position: { x: 20, y: 20 } })
  expect(await page.evaluate(() => document.activeElement?.classList.contains('xterm-helper-textarea'))).toBe(true)
}

async function selectedTitle(page) {
  return page.locator('.sess.sel .tt').textContent()
}

test.describe('terminal-safe navigation shortcuts', () => {
  test.skip(({ viewport }) => (viewport?.width || 1280) < 768, 'physical-keyboard navigation is desktop/tablet only')

  test.beforeEach(async ({ page, request }) => {
    await request.post('/__fixture/reset')
    await page.goto('/s/sess-001')
    await waitForAppMount(page)
    await focusXterm(page)
  })

  test('Alt+ArrowDown switches sessions while xterm owns focus', async ({ page }) => {
    expect(await selectedTitle(page)).toBe('agent-deck')
    await page.keyboard.press('Alt+ArrowDown')
    await expect(page.locator('.sess.sel .tt')).toHaveText('frontend')
  })

  test('Alt+ArrowUp wraps to the previous session while xterm owns focus', async ({ page }) => {
    await page.keyboard.press('Alt+ArrowUp')
    await expect(page.locator('.sess.sel .tt')).toHaveText('scratch')
  })

  test('Alt+Shift+ArrowDown jumps to the first session in the next group', async ({ page }) => {
    await page.keyboard.press('Alt+Shift+ArrowDown')
    await expect(page.locator('.sess.sel .tt')).toHaveText('innotrade-api')
  })

  test('Alt+number jumps to the numbered session in the current group', async ({ page }) => {
    await page.keyboard.press('Alt+2')
    await expect(page.locator('.sess.sel .tt')).toHaveText('frontend')
  })
})

test.describe('font size customization', () => {
  test.beforeEach(async ({ page, request }) => {
    await request.post('/__fixture/reset')
    await page.goto('/s/sess-001')
    await waitForAppMount(page)
    await page.locator('button[aria-label="Tweaks"]').click()
  })

  test('UI and terminal font sizes apply independently and persist', async ({ page }) => {
    const ui = page.locator('[data-testid="tweaks-ui-font-size"]')
    const terminal = page.locator('[data-testid="tweaks-terminal-font-size"]')
    const sessionTitle = page.locator('.sess .tt').first()
    const before = Number.parseFloat(await sessionTitle.evaluate(el => getComputedStyle(el).fontSize))

    await ui.fill('16')
    await terminal.fill('18')

    await expect(page.locator('html')).toHaveAttribute('data-ui-font-size', '16')
    await expect(page.locator('.term-frame')).toHaveAttribute('data-terminal-font-size', '18')
    const after = Number.parseFloat(await sessionTitle.evaluate(el => getComputedStyle(el).fontSize))
    expect(after).toBeCloseTo(before + 3, 1)
    expect(await page.evaluate(() => localStorage.getItem('agentdeck.uiFontSize'))).toBe('16')
    expect(await page.evaluate(() => localStorage.getItem('agentdeck.terminalFontSize'))).toBe('18')

    await page.reload()
    await waitForAppMount(page)
    await expect(page.locator('html')).toHaveAttribute('data-ui-font-size', '16')
    await expect(page.locator('.term-frame')).toHaveAttribute('data-terminal-font-size', '18')
  })
})

test.describe('tool-specific terminal pointer ownership', () => {
  test.skip(({ viewport }) => (viewport?.width || 1280) < 768, 'terminal pointer policy is exercised on desktop/tablet')

  test.beforeEach(async ({ request }) => {
    await request.post('/__fixture/reset')
  })

  test('Codex wheel is reserved for restored xterm history', async ({ page }) => {
    await page.goto('/s/sess-003')
    await waitForAppMount(page)
    await focusXterm(page)

    await expect(page.locator('.term-frame')).toHaveAttribute('data-terminal-wheel-owner', 'xterm-history')
    await expect(page.getByTestId('codex-history-scrollbar')).toBeVisible()
    await expect(page.getByTestId('codex-history-scrollbar')).toHaveAttribute('aria-label', 'Codex terminal history')
    const bufferTypeAfterAltEntry = await page.evaluate(async () => {
      const { Terminal } = await import('/static/vendor/xterm.mjs')
      const originalScrollToLine = Terminal.prototype.scrollToLine
      let activeTerminal = null
      Terminal.prototype.scrollToLine = function captureTerminal(line) {
        activeTerminal = this
        return originalScrollToLine.call(this, line)
      }
      const scrollbar = document.querySelector('[data-testid="codex-history-scrollbar"]')
      scrollbar.dispatchEvent(new Event('input', { bubbles: true }))
      Terminal.prototype.scrollToLine = originalScrollToLine
      await new Promise(resolve => activeTerminal.write('\x1b[?1049h', resolve))
      return activeTerminal.buffer.active.type
    })
    expect(bufferTypeAfterAltEntry).toBe('normal')
    const reachedTarget = await page.evaluate(() => {
      const screen = document.querySelector('.xterm-screen')
      let reached = false
      screen.addEventListener('wheel', () => { reached = true }, { once: true })
      screen.dispatchEvent(new WheelEvent('wheel', {
        deltaY: -120,
        deltaMode: WheelEvent.DOM_DELTA_PIXEL,
        bubbles: true,
        cancelable: true,
      }))
      return reached
    })
    expect(reachedTarget).toBe(false)

    const bounds = await page.locator('.xterm-screen').boundingBox()
    await page.evaluate(() => {
      window.__terminalEdgeMouseYs = []
      document.querySelector('.xterm-screen').addEventListener('mousemove', event => {
        window.__terminalEdgeMouseYs.push(event.clientY)
      }, { capture: true })
    })
    await page.mouse.move(bounds.x + bounds.width / 2, bounds.y + bounds.height - 40)
    await page.mouse.down()
    await page.mouse.move(bounds.x + bounds.width / 2, bounds.y + 2)
    await page.mouse.up()
    const observedYs = await page.evaluate(() => window.__terminalEdgeMouseYs)
    expect(Math.min(...observedYs)).toBeLessThan(bounds.y)
  })

  test('Claude keeps native agent TUI wheel ownership', async ({ page }) => {
    await page.goto('/s/sess-001')
    await waitForAppMount(page)
    await focusXterm(page)

    await expect(page.locator('.term-frame')).toHaveAttribute('data-terminal-wheel-owner', 'agent-tui')
    await expect(page.getByTestId('codex-history-scrollbar')).toHaveCount(0)

    const bounds = await page.locator('.xterm-screen').boundingBox()
    await page.evaluate(() => {
      window.__terminalEdgeMouseYs = []
      document.querySelector('.xterm-screen').addEventListener('mousemove', event => {
        window.__terminalEdgeMouseYs.push(event.clientY)
      }, { capture: true })
    })
    await page.mouse.move(bounds.x + bounds.width / 2, bounds.y + bounds.height - 40)
    await page.mouse.down()
    await page.mouse.move(bounds.x + bounds.width / 2, bounds.y + 2)
    await page.mouse.up()
    const observedYs = await page.evaluate(() => window.__terminalEdgeMouseYs)
    expect(Math.min(...observedYs)).toBeGreaterThanOrEqual(bounds.y)
  })
})
