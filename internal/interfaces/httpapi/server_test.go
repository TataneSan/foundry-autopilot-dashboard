package httpapi

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/TataneSan/foundry-autopilot-dashboard/internal/domain"
)

type fakeDashboard struct{}

func (fakeDashboard) Snapshot(context.Context) (domain.Snapshot, error) {
	return domain.Snapshot{Current: domain.CurrentState{RunID: "live"}}, nil
}

func TestSnapshotEndpoint(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/snapshot", nil)
	New(fakeDashboard{}, slog.New(slog.NewTextHandler(io.Discard, nil))).Handler().ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d", recorder.Code)
	}
	if recorder.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("security headers missing")
	}
	if body := recorder.Body.String(); body == "" || body == "{}\n" {
		t.Fatalf("empty body: %q", body)
	}
}

func TestHealthEndpoint(t *testing.T) {
	recorder := httptest.NewRecorder()
	New(fakeDashboard{}, slog.Default()).Handler().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d", recorder.Code)
	}
}
