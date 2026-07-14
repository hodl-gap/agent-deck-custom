package web

import (
	"net/http"
	"time"

	"github.com/asheshgoplani/agent-deck/internal/projectstatus"
)

type projectStatusGroupResponse struct {
	Name         string              `json:"name"`
	Path         string              `json:"path"`
	SessionCount int                 `json:"sessionCount"`
	State        projectstatus.State `json:"state"`
}

type projectStatusListResponse struct {
	GeneratedAt time.Time                    `json:"generatedAt"`
	Groups      []projectStatusGroupResponse `json:"groups"`
}

// handleProjectStatusCollection returns one strict, versioned project-status
// record per registered Agent Deck group. A malformed state is a hard endpoint
// failure; the UI must surface it rather than silently pretending the group has
// no status.
func (s *Server) handleProjectStatusCollection(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeAPIError(w, http.StatusMethodNotAllowed, ErrCodeMethodNotAllowed, "method not allowed")
		return
	}
	if !s.authorizeRequest(r) {
		writeAPIError(w, http.StatusUnauthorized, ErrCodeUnauthorized, "unauthorized")
		return
	}
	if s.projectStatusErr != nil {
		writeAPIError(w, http.StatusInternalServerError, ErrCodeInternalError, s.projectStatusErr.Error())
		return
	}
	if s.projectStatusStore == nil {
		writeAPIError(w, http.StatusInternalServerError, ErrCodeInternalError, "project-status store is unavailable")
		return
	}
	snapshot, err := s.menuData.LoadMenuSnapshot()
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, ErrCodeInternalError, "failed to load group data")
		return
	}
	resp := projectStatusListResponse{GeneratedAt: time.Now().UTC(), Groups: []projectStatusGroupResponse{}}
	for _, item := range snapshot.Items {
		if item.Type != MenuItemTypeGroup || item.Group == nil {
			continue
		}
		state, err := s.projectStatusStore.Load(item.Group.Path)
		if err != nil {
			writeAPIError(w, http.StatusInternalServerError, ErrCodeInternalError, "load project status for "+item.Group.Path+": "+err.Error())
			return
		}
		// Project status is opt-in. A synthesized version-zero state has no
		// user goal and no agent-authored history, so it is not a project card.
		if state.Version == 0 {
			continue
		}
		resp.Groups = append(resp.Groups, projectStatusGroupResponse{Name: item.Group.Name, Path: item.Group.Path, SessionCount: item.Group.SessionCount, State: state})
	}
	writeJSON(w, http.StatusOK, resp)
}
