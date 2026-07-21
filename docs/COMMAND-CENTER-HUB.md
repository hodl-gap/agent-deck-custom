# Command Center Relay Hub

The Command Center tab is backed by one dedicated Agent Deck Codex session
named `Command Center Hub` in the `GLaDOS` group. Its job is message routing,
not project execution.

## Capability boundary

The hub uses a dedicated `CODEX_HOME`; it does not inherit the user's normal
Codex MCP servers, plugins, skills, or project configuration. Its configuration
disables native shell, unified execution, shell snapshots, apps, plugins,
multi-agent spawning, browser/computer use, image generation, hooks, tool
suggestion, and web search. It launches in read-only/no-approval mode as a
second enforcement layer.

Exactly one required MCP server is configured: `agent-deck hub-relay-mcp`.
That server exposes only:

| Tool | Authority |
|---|---|
| `list_sessions` | List non-archived, currently open Agent Deck sessions; excludes the hub itself |
| `read_session_output` | Read the latest assistant response from an exact open session id |
| `send_message` | Deliver one message asynchronously to an exact open session id |

Targets are revalidated against the live registry on every read or send. The
relay invokes Agent Deck with an argv array and never interpolates user input
through a shell. Empty/oversized messages and closed, archived, unknown, or
self targets hard fail.

## Runtime files

- Hub workspace: `~/.local/share/agent-deck/command-center-hub/`
- Isolated Codex home: `~/.local/share/agent-deck/command-center-codex/`
- Authentication: a local symlink to the user's existing Codex `auth.json`;
  credentials are not copied into the repository or relay responses.

The frontend identifies the hub by the locked title `Command Center Hub` in
the `GLaDOS` group. Selecting Command Center selects that session and renders
the existing xterm terminal. The previous project/fleet summary implementation
is retained for reference but is no longer mounted in the main web UI.

## Tracing and failure ownership

Every relay tool invocation writes the tool name, destination session id,
success state, duration, and SHA-256 of any message to Agent Deck's structured
logs. Raw message text is deliberately not duplicated into infrastructure
logs; it remains in the source and destination conversation transcripts.

The MCP server is marked `required`. If it cannot initialize, Codex session
startup fails explicitly instead of silently becoming an unprivileged but
misleading generic chat.
