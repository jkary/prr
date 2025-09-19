package github

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

type PullRequest struct {
	Number    int       `json:"number"`
	Title     string    `json:"title"`
	Author    Author    `json:"author"`
	URL       string    `json:"url"`
	CreatedAt time.Time `json:"createdAt"`
	State     string    `json:"state"`
}

type Author struct {
	Login string `json:"login"`
}

type Issue struct {
	Number    int       `json:"number"`
	Title     string    `json:"title"`
	Author    Author    `json:"author"`
	URL       string    `json:"url"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
	State     string    `json:"state"`
	Labels    []Label   `json:"labels"`
}

type Label struct {
	Name string `json:"name"`
}

func GetRecentPullRequests(repoPath string, since time.Time) ([]PullRequest, error) {
	cmd := exec.Command("gh", "pr", "list", "--json", "number,title,author,url,createdAt,state", "--limit", "50")
	cmd.Dir = repoPath
	
	output, err := cmd.Output()
	if err != nil {
		if exitError, ok := err.(*exec.ExitError); ok {
			if strings.Contains(string(exitError.Stderr), "not a git repository") ||
			   strings.Contains(string(exitError.Stderr), "not found") {
				return []PullRequest{}, nil
			}
		}
		return nil, fmt.Errorf("failed to run gh pr list: %w", err)
	}
	
	var allPRs []PullRequest
	if err := json.Unmarshal(output, &allPRs); err != nil {
		return nil, fmt.Errorf("failed to parse gh pr list output: %w", err)
	}
	
	var recentPRs []PullRequest
	for _, pr := range allPRs {
		if pr.CreatedAt.After(since) {
			recentPRs = append(recentPRs, pr)
		}
	}
	
	return recentPRs, nil
}

func GetRecentIssues(repoPath string, since time.Time) ([]Issue, error) {
	cmd := exec.Command("gh", "issue", "list", "--json", "number,title,author,url,createdAt,updatedAt,state,labels", "--limit", "100")
	cmd.Dir = repoPath
	
	output, err := cmd.Output()
	if err != nil {
		if exitError, ok := err.(*exec.ExitError); ok {
			if strings.Contains(string(exitError.Stderr), "not a git repository") ||
			   strings.Contains(string(exitError.Stderr), "not found") {
				return []Issue{}, nil
			}
		}
		return nil, fmt.Errorf("failed to run gh issue list: %w", err)
	}
	
	var allIssues []Issue
	if err := json.Unmarshal(output, &allIssues); err != nil {
		return nil, fmt.Errorf("failed to parse gh issue list output: %w", err)
	}
	
	var recentIssues []Issue
	for _, issue := range allIssues {
		if issue.CreatedAt.After(since) || issue.UpdatedAt.After(since) {
			recentIssues = append(recentIssues, issue)
		}
	}
	
	return recentIssues, nil
}

func IsGitHubRepository(repoPath string) bool {
	cmd := exec.Command("gh", "repo", "view", "--json", "name")
	cmd.Dir = repoPath
	return cmd.Run() == nil
}