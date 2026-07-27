package application

import (
	"context"
	"regexp"
	"strings"
	"time"

	"github.com/TataneSan/foundry-autopilot-dashboard/internal/domain"
)

type StateRepository interface {
	Current(context.Context) (domain.CurrentState, error)
	History(context.Context, int) ([]domain.HistoryEntry, error)
	RunDetails(context.Context, string) (domain.RunDetails, error)
}

type ServiceReader interface {
	State(context.Context) (domain.ServiceState, error)
	Activity(context.Context, int) ([]domain.ActivityEvent, error)
}

type PullRequestReader interface {
	List(context.Context, int) ([]domain.PullRequest, error)
}

type Dashboard struct {
	states  StateRepository
	service ServiceReader
	prs     PullRequestReader
	now     func() time.Time
}

func NewDashboard(states StateRepository, service ServiceReader, prs PullRequestReader) *Dashboard {
	return &Dashboard{states: states, service: service, prs: prs, now: time.Now}
}

func (d *Dashboard) Snapshot(ctx context.Context) (domain.Snapshot, error) {
	current, err := d.states.Current(ctx)
	if err != nil {
		return domain.Snapshot{}, err
	}
	history, err := d.states.History(ctx, 80)
	if err != nil {
		return domain.Snapshot{}, err
	}
	details, _ := d.states.RunDetails(ctx, current.RunID)
	service, _ := d.service.State(ctx)
	activity, _ := d.service.Activity(ctx, 100)
	prs, _ := d.prs.List(ctx, 20)
	details.Result = redact(details.Result)
	details.ReviewResult = redact(details.ReviewResult)
	for i := range history {
		history[i].Result = redact(history[i].Result)
	}
	for i := range activity {
		activity[i].Message = redact(activity[i].Message)
	}

	return domain.Snapshot{
		GeneratedAt: d.now().UTC(), Current: current, Details: details,
		Service: service, Metrics: calculateMetrics(history), History: history,
		PullRequests: prs, Activity: activity,
	}, nil
}

var sensitiveValues = []*regexp.Regexp{
	regexp.MustCompile(`(?i)(authorization:\s*(?:bearer|basic)\s+)[^\s]+`),
	regexp.MustCompile(`(?i)((?:api[_-]?key|access[_-]?token|secret)\s*[=:]\s*)[^\s,;]+`),
	regexp.MustCompile(`\b(?:sk|ghp|glpat)-?[A-Za-z0-9_-]{16,}\b`),
	regexp.MustCompile(`\bgithub_pat_[A-Za-z0-9_]{16,}\b`),
	regexp.MustCompile(`https?://[^\s/:]+:[^\s/@]+@`),
}

func redact(value string) string {
	for index, pattern := range sensitiveValues {
		switch {
		case index < 2:
			value = pattern.ReplaceAllString(value, `${1}[REDACTED]`)
		case index == 4:
			value = pattern.ReplaceAllString(value, "https://[REDACTED]@")
		default:
			value = pattern.ReplaceAllString(value, "[REDACTED]")
		}
	}
	return value
}

func calculateMetrics(history []domain.HistoryEntry) domain.Metrics {
	m := domain.Metrics{Cycles: len(history)}
	for _, entry := range history {
		if entry.Merged {
			m.Merged++
		}
		if entry.ExitCode != 0 {
			m.Failed++
		}
		if strings.Contains(strings.ToUpper(entry.Result), "AUTOPILOT_TASK_TYPE: FEATURE") {
			m.Features++
		}
	}
	if m.Cycles > 0 {
		m.SuccessRate = float64(m.Cycles-m.Failed) / float64(m.Cycles) * 100
	}
	return m
}
