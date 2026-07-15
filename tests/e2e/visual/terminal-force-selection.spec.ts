import { test, expect } from '@playwright/test';
import { readFileSync } from 'fs';
import { join } from 'path';

const TERMINAL_PANEL_PATH = join(
  __dirname, '..', '..', '..',
  'internal', 'web', 'static', 'app', 'TerminalPanel.js',
);

test.describe('web terminal pointer-selection contract', () => {
  test('plain primary mousedown is rewritten to xterm force-selection', () => {
    const src = readFileSync(TERMINAL_PANEL_PATH, 'utf-8');

    expect(src).toContain('function installForcedTerminalSelection(container, controller)');
    expect(src).toContain("container.addEventListener('mousedown'");
    expect(src).toContain('event.button !== 0');
    expect(src).toContain('event.stopImmediatePropagation()');
    expect(src).toContain("new EventCtor('mousedown'");
    expect(src).toContain('shiftKey: true');
    expect(src).toContain("if (sessionTool === 'codex')");
    expect(src).toContain('[sessionId, sessionTool, reconnectKey, cleanup]');
    expect(src).toContain('installForcedTerminalSelection(container, controller)');
    expect(src).toContain("ws.send(JSON.stringify({ type: 'scrollback' }))");
    expect(src).toContain("payload.type === 'scrollback'");
    expect(src).toMatch(/capture:\s*true,\s*signal:\s*controller\.signal/);
  });

  test('copies the final pointer selection without installing a Ctrl+C override', () => {
    const src = readFileSync(TERMINAL_PANEL_PATH, 'utf-8');

    expect(src).toContain('function installSelectionClipboard(container, terminal, controller)');
    expect(src).toContain("container.addEventListener('mouseup'");
    expect(src).toContain('terminal.getSelection()');
    expect(src).toContain('navigator.clipboard.writeText(selectedText)');
    expect(src).toContain('installSelectionClipboard(container, terminal, controller)');
    expect(src).not.toContain('attachCustomKeyEventHandler');
    expect(src).not.toContain('terminal.hasSelection()');
  });
});
