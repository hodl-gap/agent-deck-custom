import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { describe, expect, it } from 'vitest'

const sourcePath = resolve(process.cwd(), '../../internal/web/static/app/TerminalPanel.js')
const source = readFileSync(sourcePath, 'utf8')

describe('terminal scrollback bootstrap contract', () => {
  it('waits for the server resize acknowledgement before requesting scrollback', () => {
    const attached = source.indexOf("payload.event === 'terminal_attached'")
    const resized = source.indexOf("payload.event === 'terminal_resized'")
    const request = source.indexOf("type: 'scrollback', rows: terminal.rows")

    expect(attached).toBeGreaterThan(-1)
    expect(resized).toBeGreaterThan(attached)
    expect(request).toBeGreaterThan(resized)
  })

  it('does not request scrollback directly from terminal_attached', () => {
    const attached = source.indexOf("payload.event === 'terminal_attached'")
    const resized = source.indexOf("payload.event === 'terminal_resized'")
    const attachedBranch = source.slice(attached, resized)

    expect(attachedBranch).toContain('fitAndSendResize()')
    expect(attachedBranch).toContain('scheduleFitAndResize(50)')
    expect(attachedBranch).not.toContain("type: 'scrollback'")
  })
})
