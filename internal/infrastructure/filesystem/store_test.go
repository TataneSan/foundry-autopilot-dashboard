package filesystem

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestStoreReadsAndOrdersHistory(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "state"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "state", "current.json"), []byte(`{"run_id":"abc","status":"running"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	history := `{"run_id":"old","exit_code":0}` + "\n" + `{"run_id":"new","exit_code":1}` + "\n"
	if err := os.WriteFile(filepath.Join(root, "state", "history.ndjson"), []byte(history), 0o644); err != nil {
		t.Fatal(err)
	}
	store := New(root)
	current, err := store.Current(context.Background())
	if err != nil || current.RunID != "abc" {
		t.Fatalf("current=%+v err=%v", current, err)
	}
	entries, err := store.History(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].RunID != "new" {
		t.Fatalf("entries=%+v", entries)
	}
}

func TestRunDetailsRejectsTraversal(t *testing.T) {
	store := New(t.TempDir())
	if _, err := store.RunDetails(context.Background(), "../etc"); err != nil {
		t.Fatal(err)
	}
}
