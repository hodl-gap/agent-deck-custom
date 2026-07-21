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

  it('renders the hub as a terminal and keeps the retired status board off the main screen', () => {
    expect(appShell).toContain("tab === 'command-center' && hubSelected")
    expect(appShell).not.toContain("tab === 'status-archive'")
    expect(topbar).not.toContain("id: 'status-archive'")
  })
})
