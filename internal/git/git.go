package git

import (
	"bufio"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

type Commit struct {
	Hash      string
	Author    string
	Date      time.Time
	Message   string
	ShortHash string
}

func GetRecentCommits(repoPath string, since time.Time) ([]Commit, error) {
	sinceStr := since.Format("2006-01-02 15:04:05")
	
	cmd := exec.Command("git", "log", "--pretty=format:%H|%an|%ad|%s", "--date=iso", "--since="+sinceStr)
	cmd.Dir = repoPath
	
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to run git log: %w", err)
	}
	
	var commits []Commit
	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		
		parts := strings.Split(line, "|")
		if len(parts) != 4 {
			continue
		}
		
		hash := parts[0]
		author := parts[1]
		dateStr := parts[2]
		message := parts[3]
		
		date, err := time.Parse("2006-01-02 15:04:05 -0700", dateStr)
		if err != nil {
			continue
		}
		
		shortHash := hash
		if len(hash) > 7 {
			shortHash = hash[:7]
		}
		
		commits = append(commits, Commit{
			Hash:      hash,
			Author:    author,
			Date:      date,
			Message:   message,
			ShortHash: shortHash,
		})
	}
	
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error scanning git log output: %w", err)
	}
	
	return commits, nil
}

func FetchAllRemotes(repoPath string) error {
	cmd := exec.Command("git", "fetch", "--all")
	cmd.Dir = repoPath
	
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to fetch from all remotes: %w", err)
	}
	
	return nil
}

func IsGitRepository(path string) bool {
	cmd := exec.Command("git", "rev-parse", "--git-dir")
	cmd.Dir = path
	return cmd.Run() == nil
}