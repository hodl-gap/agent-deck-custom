package projectstatus

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
	"time"
)

func testStore(t *testing.T) *Store {
	t.Helper()
	s, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	s.now = func() time.Time { return time.Date(2026, 7, 15, 2, 30, 0, 0, time.UTC) }
	return s
}

func TestGoalIsSeparateFromAgentPatch(t *testing.T) {
	s := testStore(t)
	state, err := s.SetGoal("alpha", "Ship reliable alpha", "user")
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.Commit(CommitRequest{Group: "alpha", BaseVersion: state.Version, SessionID: "session-1", Tool: "claude", Patch: Patch{CurrentStatus: "Working", SessionSummary: "Implemented parser"}})
	if err != nil {
		t.Fatal(err)
	}
	if got.Goal.Text != "Ship reliable alpha" {
		t.Fatalf("goal mutated: %q", got.Goal.Text)
	}
}

func TestCommitRejectsStaleVersion(t *testing.T) {
	s := testStore(t)
	_, err := s.Commit(CommitRequest{Group: "alpha", BaseVersion: 0, SessionID: "s1", Patch: Patch{CurrentStatus: "one", SessionSummary: "one"}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.Commit(CommitRequest{Group: "alpha", BaseVersion: 0, SessionID: "s2", Patch: Patch{CurrentStatus: "two", SessionSummary: "two"}})
	if !errors.Is(err, ErrVersionConflict) {
		t.Fatalf("got %v, want version conflict", err)
	}
}

func TestCommitAppliesLedgerOperationsAndAudit(t *testing.T) {
	s := testStore(t)
	state, err := s.Commit(CommitRequest{Group: "alpha", BaseVersion: 0, SessionID: "s1", Tool: "codex", Patch: Patch{
		CurrentStatus: "Parser complete; validation next", SessionSummary: "Completed parser",
		Completed:      []CompletedInput{{ID: "done-parser", Description: "Implemented parser", Evidence: []Evidence{{Kind: "session", Ref: "s1"}}}},
		PendingUpserts: []PendingInput{{ID: "validate", Description: "Validate fixtures"}},
		BlockerUpserts: []BlockerInput{{ID: "schema-choice", Description: "Choose schema", NeedsUser: true}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if state.Version != 1 || len(state.Completed) != 1 || len(state.Pending) != 1 || len(state.Blockers) != 1 {
		t.Fatalf("unexpected state: %+v", state)
	}
	history, err := s.History("alpha")
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 1 || history[0].Result.Version != 1 {
		t.Fatalf("unexpected history: %+v", history)
	}
}

func TestCommitCompletesPendingAndRejectsDuplicateCompletion(t *testing.T) {
	s := testStore(t)
	state, err := s.Commit(CommitRequest{Group: "alpha", BaseVersion: 0, SessionID: "s1", Patch: Patch{
		CurrentStatus: "queued", SessionSummary: "queued", PendingUpserts: []PendingInput{{ID: "task-1", Description: "Do it"}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	state, err = s.Commit(CommitRequest{Group: "alpha", BaseVersion: state.Version, SessionID: "s1", Patch: Patch{
		CurrentStatus: "done", SessionSummary: "done", Completed: []CompletedInput{{ID: "task-1", Description: "Did it"}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(state.Pending) != 0 || len(state.Completed) != 1 {
		t.Fatalf("unexpected state: %+v", state)
	}
	_, err = s.Commit(CommitRequest{Group: "alpha", BaseVersion: state.Version, SessionID: "s2", Patch: Patch{
		CurrentStatus: "still done", SessionSummary: "duplicate", Completed: []CompletedInput{{ID: "task-1", Description: "Did it again"}},
	}})
	if err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("got %v, want duplicate completion error", err)
	}
}

func TestLoadRecoversMaterializedViewFromDurableEvent(t *testing.T) {
	s := testStore(t)
	state, err := s.Commit(CommitRequest{Group: "alpha", BaseVersion: 0, SessionID: "s1", Patch: Patch{CurrentStatus: "done", SessionSummary: "done"}})
	if err != nil {
		t.Fatal(err)
	}
	_, current, _, _, err := s.paths("alpha")
	if err != nil {
		t.Fatal(err)
	}
	stale := NewState("alpha")
	b, _ := json.Marshal(stale)
	if err := os.WriteFile(current, b, 0o600); err != nil {
		t.Fatal(err)
	}
	recovered, err := s.Load("alpha")
	if err != nil {
		t.Fatal(err)
	}
	if recovered.Version != state.Version || recovered.CurrentStatus != "done" {
		t.Fatalf("not recovered: %+v", recovered)
	}
}

func TestDecodePatchFailsUnknownOrTrailingFields(t *testing.T) {
	if _, err := DecodePatch(strings.NewReader(`{"current_status":"x","session_summary":"y","goal":"forbidden"}`)); err == nil {
		t.Fatal("expected unknown-field failure")
	}
	if _, err := DecodePatch(strings.NewReader(`{"current_status":"x","session_summary":"y"} {}`)); err == nil {
		t.Fatal("expected trailing-object failure")
	}
}

func TestAgentInstructionNamesGroupAndConflictContract(t *testing.T) {
	got := AgentInstruction("alpha")
	for _, want := range []string{"alpha", "immutable", "version conflict", "semantically rebase"} {
		if !strings.Contains(got, want) {
			t.Fatalf("instruction missing %q: %s", want, got)
		}
	}
}
