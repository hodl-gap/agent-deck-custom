package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/asheshgoplani/agent-deck/internal/projectstatus"
)

type projectStatusMenuLoader struct{}

func (projectStatusMenuLoader) LoadMenuSnapshot() (*MenuSnapshot, error) {
	return &MenuSnapshot{Items: []MenuItem{
		{Type: MenuItemTypeGroup, Group: &MenuGroup{Name: "Alpha", Path: "alpha", SessionCount: 2}},
		{Type: MenuItemTypeGroup, Group: &MenuGroup{Name: "Beta", Path: "beta", SessionCount: 1}},
	}}, nil
}

func TestProjectStatusCollectionReturnsOnlyEnrolledGroups(t *testing.T) {
	root := t.TempDir()
	store, err := projectstatus.NewStore(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.SetGoal("alpha", "Ship alpha", "user"); err != nil {
		t.Fatal(err)
	}
	s := NewServer(Config{MenuData: projectStatusMenuLoader{}, ProjectStatusRoot: root})
	req := httptest.NewRequest(http.MethodGet, "/api/project-status", nil)
	w := httptest.NewRecorder()
	s.handleProjectStatusCollection(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var got projectStatusListResponse
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Groups) != 1 {
		t.Fatalf("groups=%d", len(got.Groups))
	}
	if got.Groups[0].State.Goal.Text != "Ship alpha" {
		t.Fatalf("goal=%q", got.Groups[0].State.Goal.Text)
	}
	if time.Since(got.GeneratedAt) > time.Minute {
		t.Fatalf("generatedAt=%v", got.GeneratedAt)
	}
}

func TestProjectStatusCollectionRejectsMutation(t *testing.T) {
	s := NewServer(Config{MenuData: projectStatusMenuLoader{}, ProjectStatusRoot: t.TempDir()})
	req := httptest.NewRequest(http.MethodPost, "/api/project-status", nil)
	w := httptest.NewRecorder()
	s.handleProjectStatusCollection(w, req)
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status=%d", w.Code)
	}
}
