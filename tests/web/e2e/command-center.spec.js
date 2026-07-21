// e2e/command-center.spec.js -- Command Center navigation contract.
import { test, expect } from '@playwright/test'

test.describe('Command Center navigation', () => {
  test.beforeEach(async ({ page, request }) => {
    await request.post('/__fixture/reset')
    await page.goto('/')
  })

  test('does not expose the retired project-status surface', async ({ page }) => {
    await expect(page.locator('[data-tab="status-archive"]')).toHaveCount(0)
    await expect(page.locator('[data-testid="mobile-tab-status-archive"]')).toHaveCount(0)
    await expect(page.locator('[data-testid="command-center-pane"]')).toHaveCount(0)
  })
})
