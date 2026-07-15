# Project Status Board

## Purpose

The Project Status Board replaces the Command Center's conductor-specific
"Needs you" column with an auditable status card for every Agent Deck group.
Coding agents maintain project state; the project goal remains user-owned.
Project status is opt-in: a group appears on the board and receives lifecycle
instructions only after it has a goal or accepted status event (`version > 0`).
Ordinary management/session-only groups therefore remain outside the board.

## Ownership contract

| Field | Owner | Mutation rule |
|---|---|---|
| Goal | User | Separate `set-goal` command/API only |
| Current status | Coding agents | Required in every accepted patch |
| Completed work | Coding agents | Append-only, host timestamped |
| Pending work | Coding agents | Stable-ID upsert/remove operations |
| Blockers | Coding agents | Stable-ID upsert/remove operations |
| Event metadata | Agent Deck | IDs, timestamps, versions, traces |

Deterministic code does not invent semantic status. Agents produce typed
semantic patches; Agent Deck validates and applies them.

## Concurrency contract

Every read returns a monotonically increasing `version`. A commit must include
that value as `base_version`. A mismatched version is a hard conflict: the agent
must reread, semantically rebase its proposed update, and retry. Agent Deck does
not silently use last-writer-wins.

## Storage

State lives below `$XDG_DATA_HOME/agent-deck/project-status/` (default
`~/.local/share/agent-deck/project-status/`). Group paths are encoded into safe
directory names. Each group contains:

- `current.json`: materialized dashboard state.
- `events.jsonl`: append-only accepted updates, including the resulting state.
- `.lock`: cross-process serialization lock.

Files are mode `0600`; directories are mode `0700`. Events are fsync'd before
the current-state snapshot is atomically replaced.

## Agent lifecycle

On start or resume, supported coding agents receive the group reporting
contract. They read current state before making project-level decisions and
report after meaningful completion, pending-work changes, or blocker discovery.
The contract is delivered exactly once per process start/resume. Ordinary
running-to-waiting/idle transitions do not inject recurring checkpoint prompts;
the agent retains responsibility for applying meaningful updates under the
launch contract.

Crashes create no semantic completion. Missing, malformed, or stale state is
surfaced explicitly; it is never replaced with inferred status.

## Contract/code relationships

These surfaces form one contract and must change together:

- `internal/projectstatus/types.go`: canonical state, patch, and event schema.
- `internal/projectstatus/store.go`: validation, concurrency, persistence, and
  the agent instruction generated from that schema.
- `cmd/agent-deck/project_status_cmd.go`: agent/user CLI boundary and patch
  template.
- `internal/session/instance.go`: start/resume contract delivery.
- `internal/session/transition_daemon.go`: transition monitoring only; it must
  not inject project-status checkpoint prompts.
- `internal/web/handlers_project_status.go`: read-only dashboard projection.
- `internal/web/static/app/panes/CommandCenterPane.js`: human rendering of the
  same canonical fields.

Schema changes require a version bump, migration/recovery tests, CLI contract
updates, lifecycle-prompt updates, API tests, and rendering updates. Prompt-only
field renames are forbidden because they create prompt/schema drift.
