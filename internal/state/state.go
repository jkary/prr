package state

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"

	"prr/internal/github"
)

type Item struct {
	Kind             string    `yaml:"kind"`
	LastSeenAt       time.Time `yaml:"last_seen_at"`
	LastCommentCount int       `yaml:"last_comment_count"`
	LastMyCommentAt  time.Time `yaml:"last_my_comment_at"`
}

type State struct {
	Items map[string]Item `yaml:"items"`
}

func filePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("unable to get home directory: %w", err)
	}
	return filepath.Join(home, ".prr-state.yaml"), nil
}

func Load() (*State, error) {
	path, err := filePath()
	if err != nil {
		return &State{Items: map[string]Item{}}, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &State{Items: map[string]Item{}}, nil
		}
		return &State{Items: map[string]Item{}}, err
	}

	var s State
	if err := yaml.Unmarshal(data, &s); err != nil {
		return &State{Items: map[string]Item{}}, err
	}
	if s.Items == nil {
		s.Items = map[string]Item{}
	}
	return &s, nil
}

func Save(s *State) error {
	path, err := filePath()
	if err != nil {
		return err
	}

	data, err := yaml.Marshal(s)
	if err != nil {
		return fmt.Errorf("unable to marshal state: %w", err)
	}

	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return fmt.Errorf("unable to write temp state file: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("unable to rename temp state file: %w", err)
	}
	return nil
}

func Key(repoName string, number int) string {
	return fmt.Sprintf("%s#%d", repoName, number)
}

// HasNewActivity reports whether a followed PR has activity the user hasn't seen yet:
// someone other than myLogin commented after the user's own last known comment and
// after the last time the report was run for this item.
func HasNewActivity(pr github.PullRequest, item Item, myLogin string) bool {
	for _, c := range pr.Comments {
		if c.Author.Login == myLogin {
			continue
		}
		if c.CreatedAt.After(item.LastMyCommentAt) && c.CreatedAt.After(item.LastSeenAt) {
			return true
		}
	}
	return false
}

// NextItem computes the updated state Item for a followed PR after a report run.
func NextItem(pr github.PullRequest, myLogin string, previous Item) Item {
	lastMyCommentAt := previous.LastMyCommentAt
	for _, c := range pr.Comments {
		if c.Author.Login == myLogin && c.CreatedAt.After(lastMyCommentAt) {
			lastMyCommentAt = c.CreatedAt
		}
	}

	return Item{
		Kind:             "pr",
		LastSeenAt:       time.Now(),
		LastCommentCount: len(pr.Comments),
		LastMyCommentAt:  lastMyCommentAt,
	}
}
