package application

import (
	"context"
	"strings"
	"testing"

	"github.com/TataneSan/foundry-autopilot-dashboard/internal/domain"
)

type fakeState struct{}

func (fakeState) Current(context.Context) (domain.CurrentState, error) {
	return domain.CurrentState{RunID: "run-1", Status: "running"}, nil
}
func (fakeState) History(context.Context, int) ([]domain.HistoryEntry, error) {
	return []domain.HistoryEntry{{RunID: "1", Merged: true, Result: "AUTOPILOT_TASK_TYPE: FEATURE"}, {RunID: "2", ExitCode: 1}}, nil
}
func (fakeState) RunDetails(context.Context, string) (domain.RunDetails, error) {
	return domain.RunDetails{Turns: 4}, nil
}

type fakeService struct{}

func (fakeService) State(context.Context) (domain.ServiceState, error) {
	return domain.ServiceState{Active: true}, nil
}
func (fakeService) Activity(context.Context, int) ([]domain.ActivityEvent, error) {
	return []domain.ActivityEvent{{Message: "started"}}, nil
}

type fakePRs struct{}

func (fakePRs) List(context.Context, int) ([]domain.PullRequest, error) {
	return []domain.PullRequest{{Number: 1}}, nil
}

func TestSnapshotCalculatesMetrics(t *testing.T) {
	snapshot, err := NewDashboard(fakeState{}, fakeService{}, fakePRs{}).Snapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.Metrics.Cycles != 2 || snapshot.Metrics.Merged != 1 || snapshot.Metrics.Features != 1 || snapshot.Metrics.Failed != 1 {
		t.Fatalf("unexpected metrics: %+v", snapshot.Metrics)
	}
	if snapshot.Metrics.SuccessRate != 50 {
		t.Fatalf("unexpected success rate: %v", snapshot.Metrics.SuccessRate)
	}
	if !snapshot.Service.Active || snapshot.Details.Turns != 4 || len(snapshot.PullRequests) != 1 {
		t.Fatalf("incomplete snapshot: %+v", snapshot)
	}
}

func TestRedactRemovesCommonCredentials(t *testing.T) {
	input := "Authorization: Bearer sk-abcdefghijklmnop api_key=top-secret github_pat_abcdefghijklmnop"
	got := redact(input)
	if strings.Contains(got, "abcdefghijklmnop") || strings.Contains(got, "top-secret") {
		t.Fatalf("credential was not redacted: %s", got)
	}
}
