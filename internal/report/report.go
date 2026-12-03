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
	Since        time.Time
	Duration     time.Duration
	Generated    time.Time
	Repositories map[string]RepositoryData
	Issues       []issues.Issue
}

type RepositoryData struct {
	Commits              []git.Commit
	PullRequests         []github.PullRequest
	Issues               []github.Issue
	MyPullRequests       []github.PullRequest
	FollowedPullRequests []github.PullRequest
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

func (r *Report) AddMyPullRequests(name string, prs []github.PullRequest) {
	if r.Repositories == nil {
		r.Repositories = make(map[string]RepositoryData)
	}

	data := r.Repositories[name]
	data.MyPullRequests = prs
	r.Repositories[name] = data
}

func (r *Report) AddFollowedPullRequests(name string, prs []github.PullRequest) {
	if r.Repositories == nil {
		r.Repositories = make(map[string]RepositoryData)
	}

	data := r.Repositories[name]
	data.FollowedPullRequests = prs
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

type PrintOptions struct {
	PROnly    bool
	IssueOnly bool
}

func PrintReport(r *Report) error {
	return PrintReportWithOptions(r, PrintOptions{})
}

func reviewAttentionStatus(pr github.PullRequest) string {
	if !strings.EqualFold(pr.State, "open") {
		return ""
	}
	if pr.IsDraft {
		return color.New(color.FgWhite).Sprint("⚪ DRAFT")
	}
	switch pr.ReviewDecision {
	case "CHANGES_REQUESTED":
		return color.New(color.FgRed, color.Bold).Sprint("🔴 CHANGES REQUESTED")
	case "APPROVED":
		return color.New(color.FgGreen, color.Bold).Sprint("🟢 APPROVED — ready to merge")
	default:
		if len(pr.ReviewRequests) > 0 {
			return color.New(color.FgYellow, color.Bold).Sprint("🟡 AWAITING REVIEW")
		}
		return ""
	}
}

func PrintReportWithOptions(r *Report, opts PrintOptions) error {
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
	totalMine := 0
	totalFollowing := 0

	for repoName, data := range r.Repositories {
		// Filter data based on options
		filteredData := data
		if opts.PROnly {
			filteredData.Commits = nil
			filteredData.Issues = nil
		} else if opts.IssueOnly {
			filteredData.Commits = nil
			filteredData.PullRequests = nil
			filteredData.MyPullRequests = nil
			filteredData.FollowedPullRequests = nil
		}

		if len(filteredData.Commits) == 0 && len(filteredData.PullRequests) == 0 && len(filteredData.Issues) == 0 &&
			len(filteredData.MyPullRequests) == 0 && len(filteredData.FollowedPullRequests) == 0 {
			continue
		}

		totalRepos++
		totalCommits += len(filteredData.Commits)
		totalPRs += len(filteredData.PullRequests)
		totalGitHubIssues += len(filteredData.Issues)
		totalMine += len(filteredData.MyPullRequests)
		totalFollowing += len(filteredData.FollowedPullRequests)

		headerColor.Printf("📁 Repository: %s\n", repoName)
		fmt.Println(strings.Repeat("─", 50))

		if len(filteredData.Commits) > 0 && !opts.PROnly && !opts.IssueOnly {
			successColor.Printf("  📝 Commits (%d):\n", len(filteredData.Commits))
			for _, commit := range filteredData.Commits {
				fmt.Printf("    • %s %s by %s (%s)\n",
					infoColor.Sprint(commit.ShortHash),
					commit.Message,
					warningColor.Sprint(commit.Author),
					commit.Date.Format("Jan 2 15:04"))
			}
			fmt.Println()
		}

		if len(filteredData.PullRequests) > 0 {
			successColor.Printf("  🔀 Pull Requests (%d):\n", len(filteredData.PullRequests))
			for _, pr := range filteredData.PullRequests {
				// Determine status indicators
				status := ""
				if pr.IsNewInPeriod {
					status = color.New(color.FgGreen, color.Bold).Sprint("🆕 NEW")
				} else if pr.IsUpdatedInPeriod {
					status = color.New(color.FgYellow, color.Bold).Sprint("📝 UPDATED")
				}

				statusText := ""
				if status != "" {
					statusText = fmt.Sprintf(" %s", status)
				}

				// Enhanced display for new PRs
				if pr.IsNewInPeriod {
					fmt.Printf("    🎉 #%d %s by %s (%s)%s\n",
						pr.Number,
						color.New(color.FgGreen, color.Bold).Sprint(pr.Title),
						warningColor.Sprint(pr.Author.Login),
						pr.CreatedAt.Format("Jan 2 15:04"),
						statusText)
					fmt.Printf("      🔗 State: %s\n", color.New(color.FgCyan).Sprint(strings.ToUpper(pr.State)))
				} else {
					fmt.Printf("    • #%d %s by %s (%s)%s\n",
						pr.Number,
						pr.Title,
						warningColor.Sprint(pr.Author.Login),
						pr.CreatedAt.Format("Jan 2 15:04"),
						statusText)
				}

				if pr.IsUpdatedInPeriod && !pr.IsNewInPeriod {
					fmt.Printf("      Last updated: %s\n", color.New(color.FgYellow).Sprint(pr.UpdatedAt.Format("Jan 2 15:04")))
				}

				// Show code changes summary
				if pr.ChangedFiles > 0 || pr.Additions > 0 || pr.Deletions > 0 {
					fmt.Printf("      📊 Changes: %s files, %s additions, %s deletions\n",
						successColor.Sprint(pr.ChangedFiles),
						color.New(color.FgGreen).Sprint(fmt.Sprintf("+%d", pr.Additions)),
						color.New(color.FgRed).Sprint(fmt.Sprintf("-%d", pr.Deletions)))
				}

				// Show modified files
				if len(pr.Files) > 0 {
					fmt.Printf("      📁 Modified files:\n")
					for _, file := range pr.Files {
						statusIcon := "📝"
						switch file.Status {
						case "added":
							statusIcon = "➕"
						case "removed":
							statusIcon = "➖"
						case "renamed":
							statusIcon = "📝"
						case "modified":
							statusIcon = "✏️"
						}

						fmt.Printf("        %s %s (%s, %s)\n",
							statusIcon,
							infoColor.Sprint(file.Path),
							color.New(color.FgGreen).Sprint(fmt.Sprintf("+%d", file.Additions)),
							color.New(color.FgRed).Sprint(fmt.Sprintf("-%d", file.Deletions)))
					}
				}

				// Show recent comments
				if len(pr.Comments) > 0 {
					fmt.Printf("      💬 Recent comments (%d):\n", len(pr.Comments))
					for _, comment := range pr.Comments {
						// Truncate long comments
						body := strings.TrimSpace(comment.Body)
						if len(body) > 100 {
							body = body[:97] + "..."
						}
						// Replace newlines with spaces for single-line display
						body = strings.ReplaceAll(body, "\n", " ")

						fmt.Printf("        💬 %s (%s): %s\n",
							warningColor.Sprint(comment.Author.Login),
							comment.CreatedAt.Format("Jan 2 15:04"),
							body)
					}
				}

				fmt.Printf("      %s\n", infoColor.Sprint(pr.URL))
				fmt.Println(strings.Repeat("┈", 40))
			}
			fmt.Println()
		}

		if len(filteredData.MyPullRequests) > 0 {
			successColor.Printf("  👤 My Pull Requests (%d):\n", len(filteredData.MyPullRequests))
			for _, pr := range filteredData.MyPullRequests {
				attention := reviewAttentionStatus(pr)

				fmt.Printf("    • #%d %s (%s) %s\n",
					pr.Number,
					pr.Title,
					strings.ToUpper(pr.State),
					attention)
				fmt.Printf("      %s\n", infoColor.Sprint(pr.URL))
			}
			fmt.Println()
		}

		if len(filteredData.FollowedPullRequests) > 0 {
			successColor.Printf("  👁️  Following (%d):\n", len(filteredData.FollowedPullRequests))
			for _, pr := range filteredData.FollowedPullRequests {
				statusText := ""
				if pr.HasNewActivity {
					statusText = fmt.Sprintf(" %s", color.New(color.FgGreen, color.Bold).Sprint("🆕 NEW REPLY"))
				}

				fmt.Printf("    • #%d %s by %s (%s)%s\n",
					pr.Number,
					pr.Title,
					warningColor.Sprint(pr.Author.Login),
					strings.ToUpper(pr.State),
					statusText)

				if len(pr.Comments) > 0 {
					fmt.Printf("      💬 Recent comments (%d):\n", len(pr.Comments))
					for _, comment := range pr.Comments {
						body := strings.TrimSpace(comment.Body)
						if len(body) > 100 {
							body = body[:97] + "..."
						}
						body = strings.ReplaceAll(body, "\n", " ")

						fmt.Printf("        💬 %s (%s): %s\n",
							warningColor.Sprint(comment.Author.Login),
							comment.CreatedAt.Format("Jan 2 15:04"),
							body)
					}
				}

				fmt.Printf("      %s\n", infoColor.Sprint(pr.URL))
			}
			fmt.Println()
		}

		if len(filteredData.Issues) > 0 {
			successColor.Printf("  🐛 GitHub Issues (%d):\n", len(filteredData.Issues))
			for _, issue := range filteredData.Issues {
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

				// Determine change status
				changeStatus := ""
				if issue.IsNewInPeriod {
					changeStatus = fmt.Sprintf(" %s", color.New(color.FgGreen, color.Bold).Sprint("🆕 NEW"))
				} else if issue.IsUpdatedInPeriod {
					changeStatus = fmt.Sprintf(" %s", color.New(color.FgYellow, color.Bold).Sprint("📝 UPDATED"))
				}

				// Enhanced display for new issues
				if issue.IsNewInPeriod {
					fmt.Printf("    ✨ %s #%d %s by %s%s%s\n",
						status,
						issue.Number,
						color.New(color.FgGreen, color.Bold).Sprint(issue.Title),
						warningColor.Sprint(issue.Author.Login),
						infoColor.Sprint(labels),
						changeStatus)
					fmt.Printf("      🔗 State: %s\n", color.New(color.FgCyan).Sprint(strings.ToUpper(issue.State)))
				} else {
					fmt.Printf("    • %s #%d %s by %s%s%s\n",
						status,
						issue.Number,
						issue.Title,
						warningColor.Sprint(issue.Author.Login),
						infoColor.Sprint(labels),
						changeStatus)
				}

				if issue.IsUpdatedInPeriod && !issue.IsNewInPeriod {
					fmt.Printf("      Created: %s, Updated: %s\n",
						issue.CreatedAt.Format("Jan 2 15:04"),
						color.New(color.FgYellow).Sprint(issue.UpdatedAt.Format("Jan 2 15:04")))
				} else {
					fmt.Printf("      Created: %s, Updated: %s\n",
						issue.CreatedAt.Format("Jan 2 15:04"),
						issue.UpdatedAt.Format("Jan 2 15:04"))
				}

				// Show recent comments
				if len(issue.Comments) > 0 {
					fmt.Printf("      💬 Recent comments (%d):\n", len(issue.Comments))
					for _, comment := range issue.Comments {
						// Truncate long comments
						body := strings.TrimSpace(comment.Body)
						if len(body) > 100 {
							body = body[:97] + "..."
						}
						// Replace newlines with spaces for single-line display
						body = strings.ReplaceAll(body, "\n", " ")

						fmt.Printf("        💬 %s (%s): %s\n",
							warningColor.Sprint(comment.Author.Login),
							comment.CreatedAt.Format("Jan 2 15:04"),
							body)
					}
				}

				fmt.Printf("      %s\n", infoColor.Sprint(issue.URL))
			}
			fmt.Println()
		}

		fmt.Println()
	}

	// Only show file-based issues if not in PR-only mode
	if len(r.Issues) > 0 && !opts.PROnly {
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

	fileBasedIssuesCount := 0
	if !opts.PROnly {
		fileBasedIssuesCount = len(r.Issues)
	}

	if totalRepos == 0 && fileBasedIssuesCount == 0 {
		warningColor.Println("No changes found in the specified time range.")
		return nil
	}

	headerColor.Printf("📈 Summary:\n")
	fmt.Println(strings.Repeat("─", 30))
	fmt.Printf("  Repositories with changes: %s\n", successColor.Sprint(totalRepos))

	if !opts.PROnly && !opts.IssueOnly {
		fmt.Printf("  Total commits: %s\n", successColor.Sprint(totalCommits))
	}
	if !opts.IssueOnly {
		fmt.Printf("  Total pull requests: %s\n", successColor.Sprint(totalPRs))
	}
	if totalMine > 0 {
		fmt.Printf("  My pull requests: %s\n", successColor.Sprint(totalMine))
	}
	if totalFollowing > 0 {
		fmt.Printf("  Following: %s\n", successColor.Sprint(totalFollowing))
	}
	if !opts.PROnly {
		fmt.Printf("  Total GitHub issues: %s\n", successColor.Sprint(totalGitHubIssues))
		fmt.Printf("  Total file-based issues: %s\n", successColor.Sprint(fileBasedIssuesCount))
	}

	return nil
}
