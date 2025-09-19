package report

import (
	"fmt"
	"strings"
	"time"

	"github.com/fatih/color"

	"prr/internal/git"
	"prr/internal/github"
	"prr/internal/issues"
)

type Report struct {
	Since       time.Time
	Duration    time.Duration
	Generated   time.Time
	Repositories map[string]RepositoryData
	Issues      []issues.Issue
}

type RepositoryData struct {
	Commits      []git.Commit
	PullRequests []github.PullRequest
	Issues       []github.Issue
}

func (r *Report) AddRepository(name string, commits []git.Commit) {
	if r.Repositories == nil {
		r.Repositories = make(map[string]RepositoryData)
	}
	
	data := r.Repositories[name]
	data.Commits = commits
	r.Repositories[name] = data
}

func (r *Report) AddPullRequests(name string, prs []github.PullRequest) {
	if r.Repositories == nil {
		r.Repositories = make(map[string]RepositoryData)
	}
	
	data := r.Repositories[name]
	data.PullRequests = prs
	r.Repositories[name] = data
}

func (r *Report) AddGitHubIssues(name string, ghIssues []github.Issue) {
	if r.Repositories == nil {
		r.Repositories = make(map[string]RepositoryData)
	}
	
	data := r.Repositories[name]
	data.Issues = ghIssues
	r.Repositories[name] = data
}

func (r *Report) AddIssues(issueList []issues.Issue) {
	r.Issues = issueList
}

func PrintReport(r *Report) error {
	titleColor := color.New(color.FgCyan, color.Bold)
	headerColor := color.New(color.FgYellow, color.Bold)
	successColor := color.New(color.FgGreen)
	infoColor := color.New(color.FgBlue)
	warningColor := color.New(color.FgMagenta)
	
	titleColor.Printf("📊 Repository Changes Report\n")
	fmt.Printf("Generated: %s\n", r.Generated.Format("2006-01-02 15:04:05"))
	fmt.Printf("Time Range: %s (last %s)\n\n", r.Since.Format("2006-01-02 15:04:05"), r.Duration)
	
	totalCommits := 0
	totalPRs := 0
	totalGitHubIssues := 0
	totalRepos := 0
	
	for repoName, data := range r.Repositories {
		if len(data.Commits) == 0 && len(data.PullRequests) == 0 && len(data.Issues) == 0 {
			continue
		}
		
		totalRepos++
		totalCommits += len(data.Commits)
		totalPRs += len(data.PullRequests)
		totalGitHubIssues += len(data.Issues)
		
		headerColor.Printf("📁 Repository: %s\n", repoName)
		fmt.Println(strings.Repeat("─", 50))
		
		if len(data.Commits) > 0 {
			successColor.Printf("  📝 Commits (%d):\n", len(data.Commits))
			for _, commit := range data.Commits {
				fmt.Printf("    • %s %s by %s (%s)\n",
					infoColor.Sprint(commit.ShortHash),
					commit.Message,
					warningColor.Sprint(commit.Author),
					commit.Date.Format("Jan 2 15:04"))
			}
			fmt.Println()
		}
		
		if len(data.PullRequests) > 0 {
			successColor.Printf("  🔀 Pull Requests (%d):\n", len(data.PullRequests))
			for _, pr := range data.PullRequests {
				fmt.Printf("    • #%d %s by %s (%s)\n",
					pr.Number,
					pr.Title,
					warningColor.Sprint(pr.Author.Login),
					pr.CreatedAt.Format("Jan 2 15:04"))
				fmt.Printf("      %s\n", infoColor.Sprint(pr.URL))
			}
			fmt.Println()
		}
		
		if len(data.Issues) > 0 {
			successColor.Printf("  🐛 GitHub Issues (%d):\n", len(data.Issues))
			for _, issue := range data.Issues {
				status := "📝"
				if issue.State == "open" {
					status = "🔓"
				} else if issue.State == "closed" {
					status = "🔒"
				}
				
				labels := ""
				if len(issue.Labels) > 0 {
					var labelNames []string
					for _, label := range issue.Labels {
						labelNames = append(labelNames, label.Name)
					}
					labels = fmt.Sprintf(" [%s]", strings.Join(labelNames, ", "))
				}
				
				fmt.Printf("    • %s #%d %s by %s%s\n",
					status,
					issue.Number,
					issue.Title,
					warningColor.Sprint(issue.Author.Login),
					infoColor.Sprint(labels))
				fmt.Printf("      Created: %s, Updated: %s\n",
					issue.CreatedAt.Format("Jan 2 15:04"),
					issue.UpdatedAt.Format("Jan 2 15:04"))
				fmt.Printf("      %s\n", infoColor.Sprint(issue.URL))
			}
			fmt.Println()
		}
		
		fmt.Println()
	}
	
	if len(r.Issues) > 0 {
		headerColor.Printf("📋 Issues (%d):\n", len(r.Issues))
		fmt.Println(strings.Repeat("─", 50))
		
		for _, issue := range r.Issues {
			status := "📝 Modified"
			if issue.IsNew {
				status = "🆕 New"
			}
			
			fmt.Printf("  %s %s (%s)\n",
				status,
				issue.Name,
				issue.ModTime.Format("Jan 2 15:04"))
		}
		fmt.Println()
	}
	
	if totalRepos == 0 && len(r.Issues) == 0 {
		warningColor.Println("No changes found in the specified time range.")
		return nil
	}
	
	headerColor.Printf("📈 Summary:\n")
	fmt.Println(strings.Repeat("─", 30))
	fmt.Printf("  Repositories with changes: %s\n", successColor.Sprint(totalRepos))
	fmt.Printf("  Total commits: %s\n", successColor.Sprint(totalCommits))
	fmt.Printf("  Total pull requests: %s\n", successColor.Sprint(totalPRs))
	fmt.Printf("  Total GitHub issues: %s\n", successColor.Sprint(totalGitHubIssues))
	fmt.Printf("  Total file-based issues: %s\n", successColor.Sprint(len(r.Issues)))
	
	return nil
}