package github

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

type PullRequest struct {
	Number         int             `json:"number"`
	Title          string          `json:"title"`
	Author         Author          `json:"author"`
	URL            string          `json:"url"`
	CreatedAt      time.Time       `json:"createdAt"`
	UpdatedAt      time.Time       `json:"updatedAt"`
	State          string          `json:"state"`
	Additions      int             `json:"additions"`
	Deletions      int             `json:"deletions"`
	ChangedFiles   int             `json:"changedFiles"`
	Files          []PRFile        `json:"files"`
	Comments       []Comment       `json:"comments"`
	IsDraft        bool            `json:"isDraft"`
	ReviewDecision string          `json:"reviewDecision"`
	ReviewRequests []ReviewRequest `json:"reviewRequests"`
	// Computed fields
	IsNewInPeriod     bool `json:"-"`
	IsUpdatedInPeriod bool `json:"-"`
	IsMine            bool `json:"-"`
	IsFollowing       bool `json:"-"`
	HasNewActivity    bool `json:"-"`
}

type ReviewRequest struct {
	Login string `json:"login"`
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
	Comments  []Comment `json:"comments"`
	// Computed fields
	IsNewInPeriod     bool `json:"-"`
	IsUpdatedInPeriod bool `json:"-"`
}

type Label struct {
	Name string `json:"name"`
}

type PRFile struct {
	Path      string `json:"path"`
	Additions int    `json:"additions"`
	Deletions int    `json:"deletions"`
	Status    string `json:"status"`
}

type Comment struct {
	Author    Author    `json:"author"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func GetRecentPullRequests(repoPath string, since time.Time) ([]PullRequest, error) {
	cmd := exec.Command("gh", "pr", "list", "--json", "number,title,author,url,createdAt,updatedAt,state,additions,deletions,changedFiles", "--limit", "50")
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
		pr.IsNewInPeriod = pr.CreatedAt.After(since)
		pr.IsUpdatedInPeriod = pr.UpdatedAt.After(since)

		if pr.IsNewInPeriod || pr.IsUpdatedInPeriod {
			// Fetch detailed information for recent PRs
			enhanced, err := GetPullRequestDetails(repoPath, pr.Number, since)
			if err != nil {
				// If we can't get details, use what we have
				recentPRs = append(recentPRs, pr)
			} else {
				recentPRs = append(recentPRs, enhanced)
			}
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
		issue.IsNewInPeriod = issue.CreatedAt.After(since)
		issue.IsUpdatedInPeriod = issue.UpdatedAt.After(since)

		if issue.IsNewInPeriod || issue.IsUpdatedInPeriod {
			// Fetch detailed information for recent issues
			enhanced, err := GetIssueDetails(repoPath, issue.Number, since)
			if err != nil {
				// If we can't get details, use what we have
				recentIssues = append(recentIssues, issue)
			} else {
				recentIssues = append(recentIssues, enhanced)
			}
		}
	}

	return recentIssues, nil
}

func GetMyPullRequests(repoPath string) ([]PullRequest, error) {
	cmd := exec.Command("gh", "pr", "list", "--author", "@me", "--state", "all", "--limit", "50",
		"--json", "number,title,author,url,createdAt,updatedAt,state,additions,deletions,changedFiles,isDraft,reviewDecision,reviewRequests")
	cmd.Dir = repoPath

	output, err := cmd.Output()
	if err != nil {
		if exitError, ok := err.(*exec.ExitError); ok {
			if strings.Contains(string(exitError.Stderr), "not a git repository") ||
				strings.Contains(string(exitError.Stderr), "not found") {
				return []PullRequest{}, nil
			}
		}
		return nil, fmt.Errorf("failed to run gh pr list --author @me: %w", err)
	}

	var prs []PullRequest
	if err := json.Unmarshal(output, &prs); err != nil {
		return nil, fmt.Errorf("failed to parse gh pr list output: %w", err)
	}

	for i := range prs {
		prs[i].IsMine = true
	}

	return prs, nil
}

func GetFollowedPullRequests(repoPath string) ([]PullRequest, error) {
	cmd := exec.Command("gh", "pr", "list", "--search", "commenter:@me", "--state", "all", "--limit", "50",
		"--json", "number,title,author,url,createdAt,updatedAt,state,isDraft,reviewDecision")
	cmd.Dir = repoPath

	output, err := cmd.Output()
	if err != nil {
		if exitError, ok := err.(*exec.ExitError); ok {
			if strings.Contains(string(exitError.Stderr), "not a git repository") ||
				strings.Contains(string(exitError.Stderr), "not found") {
				return []PullRequest{}, nil
			}
		}
		return nil, fmt.Errorf("failed to run gh pr list --search commenter:@me: %w", err)
	}

	var prs []PullRequest
	if err := json.Unmarshal(output, &prs); err != nil {
		return nil, fmt.Errorf("failed to parse gh pr list output: %w", err)
	}

	var followed []PullRequest
	for _, pr := range prs {
		// Fetch full comment history (not time-windowed) so state diffing can
		// tell whether anyone replied since the user's own last comment.
		enhanced, err := GetPullRequestDetails(repoPath, pr.Number, time.Time{})
		if err != nil {
			enhanced = pr
		}
		enhanced.IsFollowing = true
		followed = append(followed, enhanced)
	}

	return followed, nil
}

// CurrentUser returns the login of the authenticated gh user, used only to
// distinguish the viewer's own comments from others' when diffing followed PRs.
func CurrentUser() (string, error) {
	cmd := exec.Command("gh", "api", "user", "--jq", ".login")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get current gh user: %w", err)
	}
	return strings.TrimSpace(string(output)), nil
}

func GetPullRequestDetails(repoPath string, prNumber int, since time.Time) (PullRequest, error) {
	cmd := exec.Command("gh", "pr", "view", fmt.Sprintf("%d", prNumber),
		"--json", "number,title,author,url,createdAt,updatedAt,state,additions,deletions,changedFiles,files,comments")
	cmd.Dir = repoPath

	output, err := cmd.Output()
	if err != nil {
		return PullRequest{}, fmt.Errorf("failed to get PR details: %w", err)
	}

	var pr PullRequest
	if err := json.Unmarshal(output, &pr); err != nil {
		return PullRequest{}, fmt.Errorf("failed to parse PR details: %w", err)
	}

	// Filter comments to only recent ones
	var recentComments []Comment
	for _, comment := range pr.Comments {
		if comment.CreatedAt.After(since) || comment.UpdatedAt.After(since) {
			recentComments = append(recentComments, comment)
		}
	}
	pr.Comments = recentComments

	pr.IsNewInPeriod = pr.CreatedAt.After(since)
	pr.IsUpdatedInPeriod = pr.UpdatedAt.After(since)

	return pr, nil
}

func GetIssueDetails(repoPath string, issueNumber int, since time.Time) (Issue, error) {
	cmd := exec.Command("gh", "issue", "view", fmt.Sprintf("%d", issueNumber),
		"--json", "number,title,author,url,createdAt,updatedAt,state,labels,comments")
	cmd.Dir = repoPath

	output, err := cmd.Output()
	if err != nil {
		return Issue{}, fmt.Errorf("failed to get issue details: %w", err)
	}

	var issue Issue
	if err := json.Unmarshal(output, &issue); err != nil {
		return Issue{}, fmt.Errorf("failed to parse issue details: %w", err)
	}

	// Filter comments to only recent ones
	var recentComments []Comment
	for _, comment := range issue.Comments {
		if comment.CreatedAt.After(since) || comment.UpdatedAt.After(since) {
			recentComments = append(recentComments, comment)
		}
	}
	issue.Comments = recentComments

	issue.IsNewInPeriod = issue.CreatedAt.After(since)
	issue.IsUpdatedInPeriod = issue.UpdatedAt.After(since)

	return issue, nil
}

func IsGitHubRepository(repoPath string) bool {
	cmd := exec.Command("gh", "repo", "view", "--json", "name")
	cmd.Dir = repoPath
	return cmd.Run() == nil
}
