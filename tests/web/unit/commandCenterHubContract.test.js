import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { describe, expect, it } from 'vitest'

const appShell = readFileSync(resolve(process.cwd(), '../../internal/web/static/app/AppShell.js'), 'utf8')
const topbar = readFileSync(resolve(process.cwd(), '../../internal/web/static/app/Topbar.js'), 'utf8')

describe('Command Center relay hub contract', () => {
  it('selects only the dedicated locked hub identity', () => {
    expect(appShell).toContain("session.group === 'GLaDOS' && session.title === 'Command Center Hub'")
    expect(appShell).toContain("activeTab === 'command-center' && hubSession")
    expect(appShell).toContain('selectedIdSignal.value = hubSession.id')
  })

  it('renders the hub as a terminal and archives the previous status board', () => {
    expect(appShell).toContain("tab === 'command-center' && hubSelected")
    expect(appShell).toContain("tab === 'status-archive' && html`<${CommandCenterPane}/>`")
    expect(topbar).toContain("{ id: 'status-archive', label: 'Status Archive' }")
    expect(topbar).toContain("t.id === 'status-archive' && needsUserBadge")
  })
})
