import { test, expect } from '@playwright/test'

test.describe('investment dashboard', () => {
  test.beforeEach(async ({ page, request }) => {
    await request.post('/__fixture/reset')
    await page.goto('/')
  })

  test('is plain, empty, and does not expose retired orchestration tabs', async ({ page }) => {
    const viewport = page.viewportSize()
    if (viewport && viewport.width < 768) {
      await page.locator('[data-testid="mobile-tab-dashboard"]').click()
    } else {
      await page.locator('[data-tab="dashboard"]').click()
    }
    await expect(page.locator('[data-testid="investment-dashboard-pane"]')).toBeVisible()
    await expect(page.locator('.investment-table')).toBeVisible()
    await expect(page.locator('.investment-table th')).toHaveCount(7)
    await expect(page.locator('.investment-dashboard-empty')).toContainText('No investments ingested')
    await expect(page.locator('[data-tab="conductor"]')).toHaveCount(0)
    await expect(page.locator('[data-tab="watchers"]')).toHaveCount(0)
  })
})
