package repository

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWalkHistory(t *testing.T) {
	dir := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		out, err := executeCmd("git", append([]string{"-C", dir}, args...)...)
		if err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
		return out
	}
	git("init", "-q")
	git("config", "user.name", "Test")
	git("config", "user.email", "test@example.org")
	git("config", "commit.gpgsign", "false")
	for i, name := range []string{"file", "other", "file", "file"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte{byte(i)}, 0600); err != nil {
			t.Fatal(err)
		}
		git("add", name)
		git("commit", "-qm", name)
	}

	r, err := OpenRepo(filepath.Join(dir, "file"))
	if err != nil {
		t.Fatal(err)
	}
	var batches [][]CommitData
	err = r.WalkHistory(t.Context(), func(batch []CommitData) {
		batches = append(batches, batch)
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(batches) < 2 || len(batches[0]) != 1 {
		t.Fatal("expected the first match separately")
	}
	var hashes []string
	for _, batch := range batches {
		for _, c := range batch {
			hashes = append(hashes, c.Hash)
		}
	}
	if got, want := strings.Join(hashes, "\n"), git("log", "--format=%H", "--", "file"); got != want {
		t.Fatalf("history = %q, want %q", got, want)
	}

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	count := 0
	err = r.WalkHistory(ctx, func(batch []CommitData) {
		count += len(batch)
		cancel()
	})
	if err != context.Canceled || count != 1 {
		t.Fatalf("cancel after first match: got %d commits, error %v", count, err)
	}

	r.relativeFile = "untracked"
	if err := r.WalkHistory(t.Context(), func([]CommitData) {
		t.Fatal("emitted history for an untracked file")
	}); err != nil {
		t.Fatal(err)
	}
}
