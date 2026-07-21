package web

import (
	"log/slog"
	"net/http"

	"github.com/asheshgoplani/agent-deck/internal/logging"
)

func (s *Server) handleInvestmentDashboard(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeAPIError(w, http.StatusMethodNotAllowed, ErrCodeMethodNotAllowed, "method not allowed")
		return
	}
	if !s.authorizeRequest(r) {
		writeAPIError(w, http.StatusUnauthorized, ErrCodeUnauthorized, "unauthorized")
		return
	}
	if s.investmentDashboardErr != nil {
		writeAPIError(w, http.StatusInternalServerError, ErrCodeInternalError, s.investmentDashboardErr.Error())
		return
	}
	if s.investmentDashboardStore == nil {
		writeAPIError(w, http.StatusInternalServerError, ErrCodeInternalError, "investment dashboard store is unavailable")
		return
	}
	document, err := s.investmentDashboardStore.Load()
	if err != nil {
		logging.ForComponent(logging.CompWeb).Error("investment_dashboard_read_failed", slog.String("error", err.Error()))
		writeAPIError(w, http.StatusInternalServerError, ErrCodeInternalError, err.Error())
		return
	}
	logging.ForComponent(logging.CompWeb).Info("investment_dashboard_read", slog.Int("investment_count", len(document.Investments)))
	writeJSON(w, http.StatusOK, document)
}
