package domain

import "time"

type CurrentState struct {
	RunID          string `json:"run_id"`
	Branch         string `json:"branch"`
	Phase          string `json:"phase"`
	Status         string `json:"status"`
	StartedAt      string `json:"started_at,omitempty"`
	FinishedAt     string `json:"finished_at,omitempty"`
	PRNumber       string `json:"pr_number,omitempty"`
	ReviewDecision string `json:"review_decision,omitempty"`
	Decision       string `json:"decision,omitempty"`
	ExitCode       int    `json:"exit_code,omitempty"`
	Merged         bool   `json:"merged,omitempty"`
	Closed         bool   `json:"closed,omitempty"`
}

type HistoryEntry struct {
	Timestamp string `json:"timestamp"`
	RunID     string `json:"run_id"`
	Branch    string `json:"branch"`
	ExitCode  int    `json:"exit_code"`
	PRNumber  string `json:"pr_number"`
	Merged    bool   `json:"merged"`
	Result    string `json:"result"`
}

type RunDetails struct {
	Result        string `json:"result,omitempty"`
	SessionID     string `json:"session_id,omitempty"`
	DurationMS    int64  `json:"duration_ms,omitempty"`
	Turns         int    `json:"num_turns,omitempty"`
	ReviewResult  string `json:"review_result,omitempty"`
	ReviewSession string `json:"review_session_id,omitempty"`
}

type PullRequest struct {
	Number         int        `json:"number"`
	Title          string     `json:"title"`
	State          string     `json:"state"`
	URL            string     `json:"url"`
	Head           string     `json:"head_ref_name"`
	MergeState     string     `json:"merge_state_status"`
	ReviewDecision string     `json:"review_decision"`
	UpdatedAt      time.Time  `json:"updated_at"`
	MergedAt       *time.Time `json:"merged_at,omitempty"`
	Checks         []Check    `json:"checks"`
}

type Check struct {
	Name       string `json:"name"`
	Status     string `json:"status"`
	Conclusion string `json:"conclusion"`
}

type ServiceState struct {
	Active       bool   `json:"active"`
	Enabled      bool   `json:"enabled"`
	SubState     string `json:"sub_state"`
	MainPID      string `json:"main_pid"`
	MemoryBytes  uint64 `json:"memory_bytes"`
	CPUUsageNSec uint64 `json:"cpu_usage_nsec"`
}

type ActivityEvent struct {
	Timestamp string `json:"timestamp"`
	Level     string `json:"level"`
	Message   string `json:"message"`
}

type Metrics struct {
	Cycles      int     `json:"cycles"`
	Merged      int     `json:"merged"`
	Features    int     `json:"features"`
	Failed      int     `json:"failed"`
	SuccessRate float64 `json:"success_rate"`
}

type Snapshot struct {
	GeneratedAt  time.Time       `json:"generated_at"`
	Current      CurrentState    `json:"current"`
	Details      RunDetails      `json:"details"`
	Service      ServiceState    `json:"service"`
	Metrics      Metrics         `json:"metrics"`
	History      []HistoryEntry  `json:"history"`
	PullRequests []PullRequest   `json:"pull_requests"`
	Activity     []ActivityEvent `json:"activity"`
}
