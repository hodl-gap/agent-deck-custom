# Chrome CDP autostart contract

Agent Deck's desktop launch path must establish the Windows Chrome DevTools
endpoint before it restores coding sessions. This prevents a restored Claude
session from starting with an unavailable `chrome-win` MCP backend.

## Startup sequence

`Agent Deck Dashboard.cmd` invokes `agent-deck-restore-sessions`, which now runs
`~/.local/bin/agent-deck-ensure-chrome-cdp` before reading or mutating session
state.

The restore script closes its flock descriptor around every Agent Deck command.
This is required because a newly created tmux server otherwise inherits the
descriptor and can hold the restore lock for its entire lifetime, causing later
desktop launches to incorrectly report that restoration is already running.

The helper:

1. Derives the Windows host gateway from WSL's default route.
2. Hard-fails unless Windows `portproxy` maps `<gateway>:9111` to
   `127.0.0.1:9111`.
3. Reuses a healthy CDP endpoint when one is already running.
4. Otherwise starts Windows Chrome with the dedicated `C:\chrome` profile and
   remote debugging bound to Windows loopback on port 9111.
5. Polls `/json/version` and requires `webSocketDebuggerUrl` before allowing
   Agent Deck session restoration to continue.

The dedicated profile is intentional. Modern Chrome does not permit remote
debugging against its default profile, and sharing a profile between concurrent
Chrome processes risks profile corruption.

## Failure ownership

There is no silent fallback. If Chrome, the port proxy, the profile state, or the
readiness contract fails, saved coding sessions are not restarted. The desktop
launcher remains open and directs the operator to the restore log.

Trace artifacts:

- `~/.local/state/agent-deck/chrome-cdp.log`
- `~/.local/state/agent-deck/chrome-cdp.endpoint`
- `~/.local/state/agent-deck/session-restore.log`

If WSL's Windows gateway changes, recreate the persistent bridge from an
elevated Windows PowerShell:

```powershell
netsh interface portproxy delete v4tov4 listenaddress=<old-gateway> listenport=9111
netsh interface portproxy add v4tov4 listenaddress=<new-gateway> listenport=9111 connectaddress=127.0.0.1 connectport=9111
```

The Claude user MCP named `chrome-win` must use the same gateway:

```bash
claude mcp remove chrome-win -s user
claude mcp add chrome-win -s user -- npx -y chrome-devtools-mcp@latest --browserUrl=http://<new-gateway>:9111
```
