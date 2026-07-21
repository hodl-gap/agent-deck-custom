package web

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInvestmentDashboardReturnsStrictDocument(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "current.json"), []byte(`{"schema_version":1,"investments":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	s := NewServer(Config{InvestmentDashboardRoot: root})
	req := httptest.NewRequest(http.MethodGet, "/api/investment-dashboard", nil)
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, req)
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), `"schema_version":1`) {
		t.Fatalf("status=%d body=%s", rr.Code, rr.Body.String())
	}
}

func TestInvestmentDashboardHardFailsMalformedDocument(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "current.json"), []byte(`{"schema_version":1,"investments":null}`), 0o600); err != nil {
		t.Fatal(err)
	}
	s := NewServer(Config{InvestmentDashboardRoot: root})
	req := httptest.NewRequest(http.MethodGet, "/api/investment-dashboard", nil)
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, req)
	if rr.Code != http.StatusInternalServerError || !strings.Contains(rr.Body.String(), "investments must be an array") {
		t.Fatalf("status=%d body=%s", rr.Code, rr.Body.String())
	}
}
