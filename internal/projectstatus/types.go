// Package projectstatus owns the durable, agent-maintained status ledger for
// Agent Deck groups. Semantic decisions are supplied by coding agents through
// typed patches; this package only validates, serializes, locks, timestamps,
// and applies those decisions.
package projectstatus

import "time"

const SchemaVersion = 1

type Evidence struct {
	Kind  string `json:"kind"`
	Ref   string `json:"ref"`
	Label string `json:"label,omitempty"`
}

type Goal struct {
	Text      string    `json:"text"`
	UpdatedAt time.Time `json:"updated_at"`
	UpdatedBy string    `json:"updated_by"`
}

type CompletedItem struct {
	ID          string     `json:"id"`
	Description string     `json:"description"`
	CompletedAt time.Time  `json:"completed_at"`
	SessionID   string     `json:"session_id"`
	Tool        string     `json:"tool,omitempty"`
	Evidence    []Evidence `json:"evidence,omitempty"`
}

type PendingItem struct {
	ID          string     `json:"id"`
	Description string     `json:"description"`
	SessionID   string     `json:"session_id"`
	UpdatedAt   time.Time  `json:"updated_at"`
	Evidence    []Evidence `json:"evidence,omitempty"`
}

type Blocker struct {
	ID          string     `json:"id"`
	Description string     `json:"description"`
	NeedsUser   bool       `json:"needs_user"`
	SessionID   string     `json:"session_id"`
	UpdatedAt   time.Time  `json:"updated_at"`
	Evidence    []Evidence `json:"evidence,omitempty"`
}

type SessionUpdate struct {
	SessionID string    `json:"session_id"`
	Tool      string    `json:"tool,omitempty"`
	Summary   string    `json:"summary"`
	UpdatedAt time.Time `json:"updated_at"`
}

type State struct {
	SchemaVersion  int                      `json:"schema_version"`
	Group          string                   `json:"group"`
	Version        uint64                   `json:"version"`
	Goal           Goal                     `json:"goal"`
	CurrentStatus  string                   `json:"current_status"`
	Completed      []CompletedItem          `json:"completed"`
	Pending        []PendingItem            `json:"pending"`
	Blockers       []Blocker                `json:"blockers"`
	SessionUpdates map[string]SessionUpdate `json:"session_updates"`
	UpdatedAt      time.Time                `json:"updated_at"`
}

type CompletedInput struct {
	ID          string     `json:"id"`
	Description string     `json:"description"`
	Evidence    []Evidence `json:"evidence,omitempty"`
}

type PendingInput struct {
	ID          string     `json:"id"`
	Description string     `json:"description"`
	Evidence    []Evidence `json:"evidence,omitempty"`
}

type BlockerInput struct {
	ID          string     `json:"id"`
	Description string     `json:"description"`
	NeedsUser   bool       `json:"needs_user"`
	Evidence    []Evidence `json:"evidence,omitempty"`
}

// Patch is the semantic output contract for a coding agent. Goal is
// intentionally absent: ordinary session reports cannot mutate it.
type Patch struct {
	CurrentStatus    string           `json:"current_status"`
	SessionSummary   string           `json:"session_summary"`
	Completed        []CompletedInput `json:"completed,omitempty"`
	PendingUpserts   []PendingInput   `json:"pending_upserts,omitempty"`
	PendingRemoveIDs []string         `json:"pending_remove_ids,omitempty"`
	BlockerUpserts   []BlockerInput   `json:"blocker_upserts,omitempty"`
	BlockerRemoveIDs []string         `json:"blocker_remove_ids,omitempty"`
}

type CommitRequest struct {
	Group       string `json:"group"`
	BaseVersion uint64 `json:"base_version"`
	SessionID   string `json:"session_id"`
	Tool        string `json:"tool,omitempty"`
	Patch       Patch  `json:"patch"`
}

type Event struct {
	SchemaVersion int       `json:"schema_version"`
	EventID       string    `json:"event_id"`
	Kind          string    `json:"kind"`
	Group         string    `json:"group"`
	Version       uint64    `json:"version"`
	BaseVersion   uint64    `json:"base_version"`
	SessionID     string    `json:"session_id,omitempty"`
	Tool          string    `json:"tool,omitempty"`
	Actor         string    `json:"actor"`
	OccurredAt    time.Time `json:"occurred_at"`
	Patch         *Patch    `json:"patch,omitempty"`
	Goal          *Goal     `json:"goal,omitempty"`
	Result        State     `json:"result"`
}

func NewState(group string) State {
	return State{
		SchemaVersion:  SchemaVersion,
		Group:          group,
		Completed:      []CompletedItem{},
		Pending:        []PendingItem{},
		Blockers:       []Blocker{},
		SessionUpdates: map[string]SessionUpdate{},
	}
}
