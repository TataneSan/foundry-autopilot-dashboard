package system

import (
	"context"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/TataneSan/foundry-autopilot-dashboard/internal/domain"
)

type Reader struct{ Unit string }

func New(unit string) *Reader { return &Reader{Unit: unit} }

func (r *Reader) State(ctx context.Context) (domain.ServiceState, error) {
	out, err := exec.CommandContext(ctx, "systemctl", "--user", "show", r.Unit,
		"-p", "ActiveState", "-p", "SubState", "-p", "MainPID", "-p", "MemoryCurrent", "-p", "CPUUsageNSec").Output()
	if err != nil {
		return domain.ServiceState{}, err
	}
	values := parseProperties(string(out))
	memory, _ := strconv.ParseUint(values["MemoryCurrent"], 10, 64)
	cpu, _ := strconv.ParseUint(values["CPUUsageNSec"], 10, 64)
	enabled := exec.CommandContext(ctx, "systemctl", "--user", "is-enabled", r.Unit).Run() == nil
	return domain.ServiceState{Active: values["ActiveState"] == "active", Enabled: enabled, SubState: values["SubState"], MainPID: values["MainPID"], MemoryBytes: memory, CPUUsageNSec: cpu}, nil
}

func (r *Reader) Activity(ctx context.Context, limit int) ([]domain.ActivityEvent, error) {
	out, err := exec.CommandContext(ctx, "journalctl", "--user-unit", r.Unit, "--no-pager", "-n", strconv.Itoa(limit), "-o", "short-iso").Output()
	if err != nil {
		return nil, err
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	events := make([]domain.ActivityEvent, 0, len(lines))
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, " ", 4)
		timestamp, message := "", line
		if len(parts) == 4 {
			timestamp, message = parts[0], parts[3]
		}
		level := "info"
		lower := strings.ToLower(message)
		if strings.Contains(lower, "failed") || strings.Contains(lower, "error") {
			level = "error"
		} else if strings.Contains(lower, "merged") || strings.Contains(lower, "success") {
			level = "success"
		} else if strings.Contains(lower, "review") || strings.Contains(lower, "pr #") {
			level = "accent"
		}
		events = append(events, domain.ActivityEvent{Timestamp: timestamp, Level: level, Message: message})
	}
	return events, nil
}

func parseProperties(input string) map[string]string {
	values := map[string]string{}
	for _, line := range strings.Split(input, "\n") {
		if key, value, ok := strings.Cut(line, "="); ok {
			values[key] = value
		}
	}
	return values
}

var _ = time.Second
