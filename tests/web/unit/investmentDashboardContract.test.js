import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { describe, expect, it } from 'vitest'

const pane = readFileSync(resolve(process.cwd(), '../../internal/web/static/app/panes/InvestmentDashboardPane.js'), 'utf8')
const topbar = readFileSync(resolve(process.cwd(), '../../internal/web/static/app/Topbar.js'), 'utf8')

describe('investment dashboard contract', () => {
  it('shows exactly the requested seven columns', () => {
    for (const column of ['Investment', 'Instrument', 'Thesis', 'Ingested date', 'Price at ingestion', 'Price now', 'Source']) {
      expect(pane).toContain(`<th>${column}</th>`)
    }
  })

  it('does not advertise automatic prices or orchestration placeholders', () => {
    expect(pane).toContain('Automatic quote refresh is off')
    expect(topbar).not.toContain("id: 'conductor'")
    expect(topbar).not.toContain("id: 'watchers'")
  })
})
