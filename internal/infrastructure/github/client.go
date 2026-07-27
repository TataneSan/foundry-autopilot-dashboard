package github

import (
	"context"
	"encoding/json"
	"os/exec"
	"sync"
	"time"

	"github.com/TataneSan/foundry-autopilot-dashboard/internal/domain"
)

type Client struct {
	Repository string
	mu         sync.Mutex
	cached     []domain.PullRequest
	cachedAt   time.Time
}

func New(repository string) *Client { return &Client{Repository: repository} }

type ghPR struct {
	Number     int        `json:"number"`
	Title      string     `json:"title"`
	State      string     `json:"state"`
	URL        string     `json:"url"`
	Head       string     `json:"headRefName"`
	MergeState string     `json:"mergeStateStatus"`
	Review     string     `json:"reviewDecision"`
	UpdatedAt  time.Time  `json:"updatedAt"`
	MergedAt   *time.Time `json:"mergedAt"`
	Checks     []struct {
		Name       string `json:"name"`
		Status     string `json:"status"`
		Conclusion string `json:"conclusion"`
	} `json:"statusCheckRollup"`
}

func (c *Client) List(ctx context.Context, limit int) ([]domain.PullRequest, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if time.Since(c.cachedAt) < 10*time.Second && c.cached != nil {
		return append([]domain.PullRequest(nil), c.cached...), nil
	}
	out, err := exec.CommandContext(ctx, "gh", "pr", "list", "-R", c.Repository, "--state", "all", "--limit", "30", "--json", "number,title,state,url,headRefName,mergeStateStatus,reviewDecision,updatedAt,mergedAt,statusCheckRollup").Output()
	if err != nil {
		return append([]domain.PullRequest(nil), c.cached...), err
	}
	var raw []ghPR
	if err := json.Unmarshal(out, &raw); err != nil {
		return nil, err
	}
	items := make([]domain.PullRequest, 0, len(raw))
	for _, p := range raw {
		checks := make([]domain.Check, 0, len(p.Checks))
		for _, check := range p.Checks {
			checks = append(checks, domain.Check{Name: check.Name, Status: check.Status, Conclusion: check.Conclusion})
		}
		items = append(items, domain.PullRequest{Number: p.Number, Title: p.Title, State: p.State, URL: p.URL, Head: p.Head, MergeState: p.MergeState, ReviewDecision: p.Review, UpdatedAt: p.UpdatedAt, MergedAt: p.MergedAt, Checks: checks})
	}
	if limit > 0 && len(items) > limit {
		items = items[:limit]
	}
	c.cached, c.cachedAt = items, time.Now()
	return append([]domain.PullRequest(nil), items...), nil
}
