package filesystem

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"github.com/TataneSan/foundry-autopilot-dashboard/internal/domain"
)

var validRunID = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

type Store struct{ Root string }

func New(root string) *Store { return &Store{Root: root} }

func (s *Store) Current(_ context.Context) (domain.CurrentState, error) {
	var state domain.CurrentState
	if err := readJSON(filepath.Join(s.Root, "state", "current.json"), &state); err != nil {
		return state, fmt.Errorf("read current state: %w", err)
	}
	return state, nil
}

func (s *Store) History(_ context.Context, limit int) ([]domain.HistoryEntry, error) {
	file, err := os.Open(filepath.Join(s.Root, "state", "history.ndjson"))
	if errors.Is(err, os.ErrNotExist) {
		return []domain.HistoryEntry{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("open history: %w", err)
	}
	defer file.Close()

	entries := make([]domain.HistoryEntry, 0, limit)
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), 2*1024*1024)
	for scanner.Scan() {
		var entry domain.HistoryEntry
		if json.Unmarshal(scanner.Bytes(), &entry) == nil {
			entries = append(entries, entry)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan history: %w", err)
	}
	if limit > 0 && len(entries) > limit {
		entries = entries[len(entries)-limit:]
	}
	for left, right := 0, len(entries)-1; left < right; left, right = left+1, right-1 {
		entries[left], entries[right] = entries[right], entries[left]
	}
	return entries, nil
}

func (s *Store) RunDetails(_ context.Context, runID string) (domain.RunDetails, error) {
	if runID == "" || !validRunID.MatchString(runID) {
		return domain.RunDetails{}, nil
	}
	dir := filepath.Join(s.Root, "runs", runID)
	var result struct {
		Result     string `json:"result"`
		SessionID  string `json:"session_id"`
		DurationMS int64  `json:"duration_ms"`
		Turns      int    `json:"num_turns"`
	}
	var review struct {
		Result    string `json:"result"`
		SessionID string `json:"session_id"`
	}
	_ = readJSON(filepath.Join(dir, "result.json"), &result)
	_ = readJSON(filepath.Join(dir, "review-result.json"), &review)
	return domain.RunDetails{Result: result.Result, SessionID: result.SessionID, DurationMS: result.DurationMS, Turns: result.Turns, ReviewResult: review.Result, ReviewSession: review.SessionID}, nil
}

func readJSON(path string, target any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if len(data) == 0 {
		return nil
	}
	return json.Unmarshal(data, target)
}
