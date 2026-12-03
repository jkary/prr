package state

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"prr/internal/github"
)

func withTempHome(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	return dir
}

func TestLoadMissingFile(t *testing.T) {
	withTempHome(t)

	s, err := Load()
	if err != nil {
		t.Fatalf("Load() returned error for missing file: %v", err)
	}
	if s.Items == nil || len(s.Items) != 0 {
		t.Fatalf("expected empty Items map, got %#v", s.Items)
	}
}

func TestSaveThenLoad(t *testing.T) {
	home := withTempHome(t)

	want := &State{Items: map[string]Item{
		"ovn-kubernetes#6055": {
			Kind:             "pr",
			LastSeenAt:       time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
			LastCommentCount: 3,
			LastMyCommentAt:  time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		},
	}}

	if err := Save(want); err != nil {
		t.Fatalf("Save() error: %v", err)
	}

	if _, err := os.Stat(filepath.Join(home, ".prr-state.yaml")); err != nil {
		t.Fatalf("expected state file to exist: %v", err)
	}

	got, err := Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	item, ok := got.Items["ovn-kubernetes#6055"]
	if !ok {
		t.Fatalf("expected key ovn-kubernetes#6055 in loaded state, got %#v", got.Items)
	}
	if !item.LastSeenAt.Equal(want.Items["ovn-kubernetes#6055"].LastSeenAt) {
		t.Errorf("LastSeenAt = %v, want %v", item.LastSeenAt, want.Items["ovn-kubernetes#6055"].LastSeenAt)
	}
	if item.LastCommentCount != 3 {
		t.Errorf("LastCommentCount = %d, want 3", item.LastCommentCount)
	}
}

func TestKey(t *testing.T) {
	if got := Key("ovn-kubernetes", 6055); got != "ovn-kubernetes#6055" {
		t.Errorf("Key() = %q, want %q", got, "ovn-kubernetes#6055")
	}
}

func TestHasNewActivity(t *testing.T) {
	now := time.Now()
	lastSeen := now.Add(-time.Hour)

	pr := github.PullRequest{
		Author: github.Author{Login: "jkary"},
		Comments: []github.Comment{
			{Author: github.Author{Login: "jkary"}, CreatedAt: now.Add(-50 * time.Minute)},
			{Author: github.Author{Login: "reviewer"}, CreatedAt: now.Add(-10 * time.Minute)},
		},
	}

	item := Item{LastSeenAt: lastSeen, LastMyCommentAt: now.Add(-50 * time.Minute), LastCommentCount: 1}

	if !HasNewActivity(pr, item, "jkary") {
		t.Errorf("expected new activity: reviewer commented after my last comment and last seen time")
	}

	// No new activity: nothing from anyone else since last seen/last my comment.
	item2 := Item{LastSeenAt: now.Add(-5 * time.Minute), LastMyCommentAt: now.Add(-50 * time.Minute), LastCommentCount: 2}
	if HasNewActivity(pr, item2, "jkary") {
		t.Errorf("expected no new activity when reviewer's comment predates last seen")
	}
}

func TestNextItem(t *testing.T) {
	now := time.Now()
	pr := github.PullRequest{
		Author: github.Author{Login: "jkary"},
		Comments: []github.Comment{
			{Author: github.Author{Login: "jkary"}, CreatedAt: now.Add(-time.Hour)},
			{Author: github.Author{Login: "reviewer"}, CreatedAt: now.Add(-time.Minute)},
		},
	}

	next := NextItem(pr, "jkary", Item{})

	if next.LastCommentCount != 2 {
		t.Errorf("LastCommentCount = %d, want 2", next.LastCommentCount)
	}
	if !next.LastMyCommentAt.Equal(now.Add(-time.Hour)) {
		t.Errorf("LastMyCommentAt = %v, want %v", next.LastMyCommentAt, now.Add(-time.Hour))
	}
	if next.Kind != "pr" {
		t.Errorf("Kind = %q, want %q", next.Kind, "pr")
	}
}
