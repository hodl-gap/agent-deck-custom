package projectstatus

import (
	"bufio"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/google/uuid"

	"github.com/asheshgoplani/agent-deck/internal/agentpaths"
	"github.com/asheshgoplani/agent-deck/internal/atomicfile"
)

var ErrVersionConflict = errors.New("project status version conflict")

type VersionConflictError struct {
	Expected uint64
	Actual   uint64
}

func (e *VersionConflictError) Error() string {
	return fmt.Sprintf("%v: base_version=%d current_version=%d; reread and rebase", ErrVersionConflict, e.Expected, e.Actual)
}

func (e *VersionConflictError) Unwrap() error { return ErrVersionConflict }

type Store struct {
	root string
	now  func() time.Time
	mu   sync.Mutex
}

func NewStore(root string) (*Store, error) {
	root = strings.TrimSpace(root)
	if root == "" {
		dataDir, err := agentpaths.DataDir()
		if err != nil {
			return nil, fmt.Errorf("resolve project-status data dir: %w", err)
		}
		root = filepath.Join(dataDir, "project-status")
	}
	if !filepath.IsAbs(root) {
		return nil, fmt.Errorf("project-status root must be absolute: %q", root)
	}
	if err := os.MkdirAll(root, 0o700); err != nil {
		return nil, fmt.Errorf("create project-status root: %w", err)
	}
	return &Store{root: root, now: func() time.Time { return time.Now().UTC() }}, nil
}

func groupKey(group string) (string, error) {
	group = strings.TrimSpace(group)
	if group == "" {
		return "", errors.New("group is required")
	}
	if len(group) > 512 || strings.ContainsAny(group, "\x00\r\n") {
		return "", errors.New("group contains invalid characters or is too long")
	}
	return base64.RawURLEncoding.EncodeToString([]byte(group)), nil
}

func (s *Store) paths(group string) (dir, current, events, lock string, err error) {
	key, err := groupKey(group)
	if err != nil {
		return "", "", "", "", err
	}
	dir = filepath.Join(s.root, key)
	return dir, filepath.Join(dir, "current.json"), filepath.Join(dir, "events.jsonl"), filepath.Join(dir, ".lock"), nil
}

type fileLock struct{ f *os.File }

func (l *fileLock) close() {
	if l == nil || l.f == nil {
		return
	}
	_ = syscall.Flock(int(l.f.Fd()), syscall.LOCK_UN)
	_ = l.f.Close()
}

func acquireFileLock(path string) (*fileLock, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		_ = f.Close()
		return nil, err
	}
	return &fileLock{f: f}, nil
}

func normalizeState(state *State, group string) error {
	if state.SchemaVersion != SchemaVersion {
		return fmt.Errorf("unsupported project-status schema_version=%d", state.SchemaVersion)
	}
	if state.Group != group {
		return fmt.Errorf("project-status group mismatch: file=%q requested=%q", state.Group, group)
	}
	if state.Completed == nil {
		state.Completed = []CompletedItem{}
	}
	if state.Pending == nil {
		state.Pending = []PendingItem{}
	}
	if state.Blockers == nil {
		state.Blockers = []Blocker{}
	}
	if state.SessionUpdates == nil {
		state.SessionUpdates = map[string]SessionUpdate{}
	}
	return nil
}

func readCurrent(path, group string) (State, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return NewState(group), nil
	}
	if err != nil {
		return State{}, fmt.Errorf("read current project status: %w", err)
	}
	var state State
	if err := json.Unmarshal(b, &state); err != nil {
		return State{}, fmt.Errorf("decode current project status: %w", err)
	}
	if err := normalizeState(&state, group); err != nil {
		return State{}, err
	}
	return state, nil
}

// reconcileCurrent repairs the materialized view when a process died after
// fsyncing an event but before replacing current.json. The event ledger is the
// source of truth; malformed or non-contiguous data is an explicit failure.
func reconcileCurrent(currentPath, eventsPath, group string) (State, error) {
	state, err := readCurrent(currentPath, group)
	if err != nil {
		return State{}, err
	}
	f, err := os.Open(eventsPath)
	if errors.Is(err, os.ErrNotExist) {
		return state, nil
	}
	if err != nil {
		return State{}, fmt.Errorf("open project-status event ledger: %w", err)
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 64*1024), 8*1024*1024)
	var latest *Event
	line := 0
	for scanner.Scan() {
		line++
		var event Event
		if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
			return State{}, fmt.Errorf("decode event line %d: %w", line, err)
		}
		if event.SchemaVersion != SchemaVersion || event.Group != group || event.Version != event.Result.Version {
			return State{}, fmt.Errorf("invalid project-status event at line %d", line)
		}
		if latest != nil && event.Version != latest.Version+1 {
			return State{}, fmt.Errorf("non-contiguous project-status event versions at line %d", line)
		}
		copy := event
		latest = &copy
	}
	if err := scanner.Err(); err != nil {
		return State{}, fmt.Errorf("scan project-status event ledger: %w", err)
	}
	if latest == nil || latest.Version == state.Version {
		return state, nil
	}
	if latest.Version < state.Version {
		return State{}, fmt.Errorf("current project status version %d is ahead of event ledger %d", state.Version, latest.Version)
	}
	if state.Version != 0 && latest.BaseVersion < state.Version {
		return State{}, fmt.Errorf("cannot reconcile project status from version %d to %d", state.Version, latest.Version)
	}
	recovered := latest.Result
	if err := normalizeState(&recovered, group); err != nil {
		return State{}, fmt.Errorf("invalid recovered project status: %w", err)
	}
	if err := persistState(currentPath, recovered); err != nil {
		return State{}, fmt.Errorf("recover current project status from event ledger: %w", err)
	}
	return recovered, nil
}

func (s *Store) Load(group string) (State, error) {
	_, current, events, lockPath, err := s.paths(group)
	if err != nil {
		return State{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	lock, err := acquireFileLock(lockPath)
	if err != nil {
		return State{}, fmt.Errorf("lock project status: %w", err)
	}
	defer lock.close()
	return reconcileCurrent(current, events, strings.TrimSpace(group))
}

func validateText(field, value string, required bool, max int) error {
	v := strings.TrimSpace(value)
	if required && v == "" {
		return fmt.Errorf("%s is required", field)
	}
	if len(v) > max {
		return fmt.Errorf("%s exceeds %d bytes", field, max)
	}
	return nil
}

func validateID(field, value string) error {
	if err := validateText(field, value, true, 160); err != nil {
		return err
	}
	if strings.ContainsAny(value, "\x00\r\n\t") {
		return fmt.Errorf("%s contains control characters", field)
	}
	return nil
}

func validateEvidence(items []Evidence) error {
	if len(items) > 20 {
		return errors.New("an item may contain at most 20 evidence references")
	}
	for i, e := range items {
		if err := validateText(fmt.Sprintf("evidence[%d].kind", i), e.Kind, true, 80); err != nil {
			return err
		}
		if err := validateText(fmt.Sprintf("evidence[%d].ref", i), e.Ref, true, 2048); err != nil {
			return err
		}
		if err := validateText(fmt.Sprintf("evidence[%d].label", i), e.Label, false, 300); err != nil {
			return err
		}
	}
	return nil
}

func validatePatch(p Patch) error {
	if err := validateText("current_status", p.CurrentStatus, true, 4000); err != nil {
		return err
	}
	if err := validateText("session_summary", p.SessionSummary, true, 2000); err != nil {
		return err
	}
	if len(p.Completed) > 50 || len(p.PendingUpserts) > 50 || len(p.BlockerUpserts) > 50 {
		return errors.New("a patch may mutate at most 50 items of each kind")
	}
	seen := map[string]string{}
	check := func(kind, id, description string, evidence []Evidence) error {
		if err := validateID(kind+".id", id); err != nil {
			return err
		}
		if prior, ok := seen[id]; ok {
			return fmt.Errorf("duplicate item id %q in %s and %s", id, prior, kind)
		}
		seen[id] = kind
		if err := validateText(kind+".description", description, true, 2000); err != nil {
			return err
		}
		return validateEvidence(evidence)
	}
	for _, item := range p.Completed {
		if err := check("completed", item.ID, item.Description, item.Evidence); err != nil {
			return err
		}
	}
	for _, item := range p.PendingUpserts {
		if err := check("pending", item.ID, item.Description, item.Evidence); err != nil {
			return err
		}
	}
	for _, item := range p.BlockerUpserts {
		if err := check("blocker", item.ID, item.Description, item.Evidence); err != nil {
			return err
		}
	}
	for _, id := range append(append([]string{}, p.PendingRemoveIDs...), p.BlockerRemoveIDs...) {
		if err := validateID("remove id", id); err != nil {
			return err
		}
	}
	return nil
}

func upsertPending(items []PendingItem, input PendingInput, sessionID string, now time.Time) []PendingItem {
	for i := range items {
		if items[i].ID == input.ID {
			items[i] = PendingItem{ID: input.ID, Description: strings.TrimSpace(input.Description), SessionID: sessionID, UpdatedAt: now, Evidence: input.Evidence}
			return items
		}
	}
	return append(items, PendingItem{ID: input.ID, Description: strings.TrimSpace(input.Description), SessionID: sessionID, UpdatedAt: now, Evidence: input.Evidence})
}

func upsertBlocker(items []Blocker, input BlockerInput, sessionID string, now time.Time) []Blocker {
	for i := range items {
		if items[i].ID == input.ID {
			items[i] = Blocker{ID: input.ID, Description: strings.TrimSpace(input.Description), NeedsUser: input.NeedsUser, SessionID: sessionID, UpdatedAt: now, Evidence: input.Evidence}
			return items
		}
	}
	return append(items, Blocker{ID: input.ID, Description: strings.TrimSpace(input.Description), NeedsUser: input.NeedsUser, SessionID: sessionID, UpdatedAt: now, Evidence: input.Evidence})
}

func removePending(items []PendingItem, ids []string) []PendingItem {
	remove := map[string]bool{}
	for _, id := range ids {
		remove[id] = true
	}
	out := items[:0]
	for _, item := range items {
		if !remove[item.ID] {
			out = append(out, item)
		}
	}
	return out
}

func removeBlockers(items []Blocker, ids []string) []Blocker {
	remove := map[string]bool{}
	for _, id := range ids {
		remove[id] = true
	}
	out := items[:0]
	for _, item := range items {
		if !remove[item.ID] {
			out = append(out, item)
		}
	}
	return out
}

func applyPatch(state State, req CommitRequest, now time.Time) State {
	state.Version++
	state.CurrentStatus = strings.TrimSpace(req.Patch.CurrentStatus)
	state.UpdatedAt = now
	state.SessionUpdates[req.SessionID] = SessionUpdate{SessionID: req.SessionID, Tool: strings.TrimSpace(req.Tool), Summary: strings.TrimSpace(req.Patch.SessionSummary), UpdatedAt: now}
	completedIDs := append([]string{}, req.Patch.PendingRemoveIDs...)
	for _, item := range req.Patch.Completed {
		completedIDs = append(completedIDs, item.ID)
	}
	state.Pending = removePending(state.Pending, completedIDs)
	state.Blockers = removeBlockers(state.Blockers, req.Patch.BlockerRemoveIDs)
	for _, item := range req.Patch.PendingUpserts {
		state.Pending = upsertPending(state.Pending, item, req.SessionID, now)
	}
	for _, item := range req.Patch.BlockerUpserts {
		state.Blockers = upsertBlocker(state.Blockers, item, req.SessionID, now)
	}
	for _, item := range req.Patch.Completed {
		state.Completed = append(state.Completed, CompletedItem{ID: item.ID, Description: strings.TrimSpace(item.Description), CompletedAt: now, SessionID: req.SessionID, Tool: strings.TrimSpace(req.Tool), Evidence: item.Evidence})
	}
	if len(state.Completed) > 500 {
		state.Completed = state.Completed[len(state.Completed)-500:]
	}
	sort.SliceStable(state.Pending, func(i, j int) bool { return state.Pending[i].UpdatedAt.After(state.Pending[j].UpdatedAt) })
	sort.SliceStable(state.Blockers, func(i, j int) bool { return state.Blockers[i].UpdatedAt.After(state.Blockers[j].UpdatedAt) })
	return state
}

func appendEvent(path string, event Event) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(f)
	if err := enc.Encode(event); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

func persistState(path string, state State) error {
	b, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	return atomicfile.WriteFileDurable(path, b, 0o600)
}

func (s *Store) Commit(req CommitRequest) (State, error) {
	req.Group = strings.TrimSpace(req.Group)
	req.SessionID = strings.TrimSpace(req.SessionID)
	req.Tool = strings.TrimSpace(req.Tool)
	if _, err := groupKey(req.Group); err != nil {
		return State{}, err
	}
	if err := validateID("session_id", req.SessionID); err != nil {
		return State{}, err
	}
	if err := validateText("tool", req.Tool, false, 80); err != nil {
		return State{}, err
	}
	if err := validatePatch(req.Patch); err != nil {
		return State{}, err
	}
	_, current, events, lockPath, err := s.paths(req.Group)
	if err != nil {
		return State{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	lock, err := acquireFileLock(lockPath)
	if err != nil {
		return State{}, fmt.Errorf("lock project status: %w", err)
	}
	defer lock.close()
	state, err := reconcileCurrent(current, events, req.Group)
	if err != nil {
		return State{}, err
	}
	if req.BaseVersion != state.Version {
		return State{}, &VersionConflictError{Expected: req.BaseVersion, Actual: state.Version}
	}
	for _, incoming := range req.Patch.Completed {
		for _, existing := range state.Completed {
			if existing.ID == incoming.ID {
				return State{}, fmt.Errorf("completed item id %q already exists", incoming.ID)
			}
		}
	}
	now := s.now()
	next := applyPatch(state, req, now)
	event := Event{SchemaVersion: SchemaVersion, EventID: uuid.NewString(), Kind: "agent_commit", Group: req.Group, Version: next.Version, BaseVersion: req.BaseVersion, SessionID: req.SessionID, Tool: req.Tool, Actor: "agent", OccurredAt: now, Patch: &req.Patch, Result: next}
	if err := appendEvent(events, event); err != nil {
		return State{}, fmt.Errorf("append project-status event: %w", err)
	}
	if err := persistState(current, next); err != nil {
		return State{}, fmt.Errorf("persist current project status after durable event %s: %w", event.EventID, err)
	}
	return next, nil
}

func (s *Store) SetGoal(group, text, actor string) (State, error) {
	group = strings.TrimSpace(group)
	text = strings.TrimSpace(text)
	actor = strings.TrimSpace(actor)
	if _, err := groupKey(group); err != nil {
		return State{}, err
	}
	if err := validateText("goal", text, true, 8000); err != nil {
		return State{}, err
	}
	if err := validateText("actor", actor, true, 160); err != nil {
		return State{}, err
	}
	_, current, events, lockPath, err := s.paths(group)
	if err != nil {
		return State{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	lock, err := acquireFileLock(lockPath)
	if err != nil {
		return State{}, fmt.Errorf("lock project status: %w", err)
	}
	defer lock.close()
	state, err := reconcileCurrent(current, events, group)
	if err != nil {
		return State{}, err
	}
	now := s.now()
	state.Version++
	state.Goal = Goal{Text: text, UpdatedAt: now, UpdatedBy: actor}
	state.UpdatedAt = now
	event := Event{SchemaVersion: SchemaVersion, EventID: uuid.NewString(), Kind: "goal_set", Group: group, Version: state.Version, BaseVersion: state.Version - 1, Actor: actor, OccurredAt: now, Goal: &state.Goal, Result: state}
	if err := appendEvent(events, event); err != nil {
		return State{}, fmt.Errorf("append goal event: %w", err)
	}
	if err := persistState(current, state); err != nil {
		return State{}, fmt.Errorf("persist goal after durable event %s: %w", event.EventID, err)
	}
	return state, nil
}

func (s *Store) History(group string) ([]Event, error) {
	_, _, events, lockPath, err := s.paths(group)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	lock, err := acquireFileLock(lockPath)
	if err != nil {
		return nil, err
	}
	defer lock.close()
	f, err := os.Open(events)
	if errors.Is(err, os.ErrNotExist) {
		return []Event{}, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	result := []Event{}
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 64*1024), 8*1024*1024)
	line := 0
	for scanner.Scan() {
		line++
		var event Event
		if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
			return nil, fmt.Errorf("decode event line %d: %w", line, err)
		}
		result = append(result, event)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

func DecodePatch(r io.Reader) (Patch, error) {
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	var patch Patch
	if err := dec.Decode(&patch); err != nil {
		return Patch{}, fmt.Errorf("decode project-status patch: %w", err)
	}
	var trailing any
	if err := dec.Decode(&trailing); err != io.EOF {
		return Patch{}, errors.New("project-status patch must contain exactly one JSON object")
	}
	if err := validatePatch(patch); err != nil {
		return Patch{}, err
	}
	return patch, nil
}

func AgentInstruction(group string) string {
	group = strings.TrimSpace(group)
	if group == "" {
		return ""
	}
	return fmt.Sprintf("Agent Deck project-status contract for group %q: before making project-level decisions, run `agent-deck project-status read %q --json` and treat the user-owned goal as immutable. Inspect the strict patch shape with `agent-deck project-status template`. After meaningful completion, pending-work changes, or discovering a blocker—and before ending or waiting when state changed—submit a typed patch with `agent-deck project-status commit %q --base-version <version> --input <json-file>`. Use stable semantic item IDs and evidence references. If the commit reports a version conflict, reread, semantically rebase, and retry. Never call set-goal unless the user explicitly instructs you to change the project goal.", group, group, group)
}
