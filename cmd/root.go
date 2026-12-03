package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"prr/internal/config"
	"prr/internal/git"
	"prr/internal/github"
	"prr/internal/issues"
	"prr/internal/report"
	"prr/internal/state"
)

var (
	cfgFile     string
	duration    string
	directories []string
	issuesDir   string
	prOnly      bool
	issueOnly   bool
	repoFilter  string
	mine        bool
	following   bool
)

var rootCmd = &cobra.Command{
	Use:   "prr",
	Short: "Pull Request Reporter - Monitor repository changes",
	Long: `A CLI tool to gather all new changes in repositories within a specified duration.
It checks for new commits, pull requests, and issues.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runReport()
	},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	cobra.OnInitialize(initConfig)

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.prr.yaml)")
	rootCmd.PersistentFlags().StringVarP(&duration, "duration", "d", "24h", "duration to look back for changes")
	rootCmd.PersistentFlags().StringSliceVar(&directories, "dir", []string{}, "additional repository directories to check")
	rootCmd.PersistentFlags().StringVar(&issuesDir, "issues-dir", "", "directory to scan for issues")
	rootCmd.PersistentFlags().BoolVar(&prOnly, "pr-only", false, "show only pull requests and highlight changes within the period")
	rootCmd.PersistentFlags().BoolVar(&issueOnly, "issues-only", false, "show only issues and highlight changes within the period")
	rootCmd.PersistentFlags().StringVar(&repoFilter, "repo", "", "filter to a specific configured repository")
	rootCmd.PersistentFlags().BoolVar(&mine, "mine", false, "show your open pull requests needing attention, ignoring --duration")
	rootCmd.PersistentFlags().BoolVar(&following, "following", false, "show pull requests you've commented on with new activity since you last checked")
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error getting home directory: %v\n", err)
			os.Exit(1)
		}

		viper.AddConfigPath(home)
		viper.AddConfigPath(".")
		viper.SetConfigType("yaml")
		viper.SetConfigName(".prr")
	}

	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err == nil {
		fmt.Fprintf(os.Stderr, "Using config file: %s\n", viper.ConfigFileUsed())
	} else {
		if cfgFile == "" {
			if err := config.CreateDefaultConfig(); err == nil {
				viper.ReadInConfig()
			}
		}
	}
}

func runReport() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	dur, err := parseDuration(duration)
	if err != nil {
		return fmt.Errorf("invalid duration format: %w", err)
	}

	if len(directories) > 0 {
		cfg.Repositories = append(cfg.Repositories, directories...)
	}

	if issuesDir != "" {
		cfg.IssuesDirectory = issuesDir
	}

	// Validate and filter repository if --repo flag is specified
	if repoFilter != "" {
		found := false
		for _, repo := range cfg.Repositories {
			if repo == repoFilter {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("repository '%s' not found in configuration. Available repositories: %v", repoFilter, cfg.Repositories)
		}
		// Filter to only the specified repository
		cfg.Repositories = []string{repoFilter}
	}

	since := time.Now().Add(-dur)

	rpt := &report.Report{
		Since:     since,
		Duration:  dur,
		Generated: time.Now(),
	}

	st, err := state.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Failed to load state file: %v\n", err)
		st = &state.State{Items: map[string]state.Item{}}
	}

	var myLogin string
	if following {
		myLogin, err = github.CurrentUser()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: Failed to determine current gh user, --following will skip new-activity detection: %v\n", err)
		}
	}

	for _, repoDir := range cfg.Repositories {
		// Combine root directory with repository path
		fullPath := filepath.Join(cfg.RootDirectory, repoDir)
		absPath, err := filepath.Abs(fullPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: Could not resolve path %s: %v\n", fullPath, err)
			continue
		}

		if _, err := os.Stat(absPath); os.IsNotExist(err) {
			fmt.Fprintf(os.Stderr, "Warning: Repository directory %s does not exist\n", absPath)
			continue
		}

		if git.IsGitRepository(absPath) {
			if err := git.FetchAllRemotes(absPath); err != nil {
				fmt.Fprintf(os.Stderr, "Warning: Failed to fetch from remotes in %s: %v\n", absPath, err)
			}
		}

		commits, err := git.GetRecentCommits(absPath, since)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: Failed to get commits from %s: %v\n", absPath, err)
		} else {
			rpt.AddRepository(repoDir, commits)
		}

		prs, err := github.GetRecentPullRequests(absPath, since)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: Failed to get pull requests from %s: %v\n", absPath, err)
		} else {
			rpt.AddPullRequests(repoDir, prs)
		}

		ghIssues, err := github.GetRecentIssues(absPath, since)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: Failed to get GitHub issues from %s: %v\n", absPath, err)
		} else {
			rpt.AddGitHubIssues(repoDir, ghIssues)
		}

		if mine && !issueOnly {
			myPRs, err := github.GetMyPullRequests(absPath)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Warning: Failed to get your pull requests from %s: %v\n", absPath, err)
			} else {
				rpt.AddMyPullRequests(repoDir, myPRs)
			}
		}

		if following && !issueOnly {
			followedPRs, err := github.GetFollowedPullRequests(absPath)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Warning: Failed to get followed pull requests from %s: %v\n", absPath, err)
			} else {
				for i := range followedPRs {
					key := state.Key(repoDir, followedPRs[i].Number)
					if myLogin != "" {
						followedPRs[i].HasNewActivity = state.HasNewActivity(followedPRs[i], st.Items[key], myLogin)
					}
				}
				rpt.AddFollowedPullRequests(repoDir, followedPRs)
			}
		}
	}

	if cfg.IssuesDirectory != "" {
		// If issues directory is relative, combine with root directory
		issuesPath := cfg.IssuesDirectory
		if !filepath.IsAbs(issuesPath) {
			issuesPath = filepath.Join(cfg.RootDirectory, issuesPath)
		}
		absIssuesPath, err := filepath.Abs(issuesPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: Could not resolve issues directory path %s: %v\n", issuesPath, err)
		} else {
			// Check if issues directory is also a git repository
			if git.IsGitRepository(absIssuesPath) {
				if err := git.FetchAllRemotes(absIssuesPath); err != nil {
					fmt.Fprintf(os.Stderr, "Warning: Failed to fetch from remotes in issues directory %s: %v\n", absIssuesPath, err)
				}

				commits, err := git.GetRecentCommits(absIssuesPath, since)
				if err != nil {
					fmt.Fprintf(os.Stderr, "Warning: Failed to get commits from issues directory %s: %v\n", absIssuesPath, err)
				} else if len(commits) > 0 {
					rpt.AddRepository(cfg.IssuesDirectory, commits)
				}

				prs, err := github.GetRecentPullRequests(absIssuesPath, since)
				if err != nil {
					fmt.Fprintf(os.Stderr, "Warning: Failed to get pull requests from issues directory %s: %v\n", absIssuesPath, err)
				} else if len(prs) > 0 {
					rpt.AddPullRequests(cfg.IssuesDirectory, prs)
				}

				ghIssues, err := github.GetRecentIssues(absIssuesPath, since)
				if err != nil {
					fmt.Fprintf(os.Stderr, "Warning: Failed to get GitHub issues from issues directory %s: %v\n", absIssuesPath, err)
				} else if len(ghIssues) > 0 {
					rpt.AddGitHubIssues(cfg.IssuesDirectory, ghIssues)
				}
			}

			// Also check for file-based issues
			issueFiles, err := issues.GetRecentIssues(absIssuesPath, since)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Warning: Failed to get file-based issues from %s: %v\n", absIssuesPath, err)
			} else {
				rpt.AddIssues(issueFiles)
			}
		}
	}

	// Create print options based on flags
	printOpts := report.PrintOptions{
		PROnly:    prOnly,
		IssueOnly: issueOnly,
	}

	if err := report.PrintReportWithOptions(rpt, printOpts); err != nil {
		return err
	}

	if following && myLogin != "" {
		for repoDir, data := range rpt.Repositories {
			for _, pr := range data.FollowedPullRequests {
				key := state.Key(repoDir, pr.Number)
				st.Items[key] = state.NextItem(pr, myLogin, st.Items[key])
			}
		}
		if err := state.Save(st); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: Failed to save state file: %v\n", err)
		}
	}

	return nil
}

// parseDuration extends Go's time.ParseDuration to support additional units:
// - d for days (24 hours)
// - w for weeks (7 days)
func parseDuration(s string) (time.Duration, error) {
	// First try the standard parser
	if d, err := time.ParseDuration(s); err == nil {
		return d, nil
	}

	// Pattern to match number followed by unit
	re := regexp.MustCompile(`^(\d+(?:\.\d+)?)\s*([dw])$`)
	matches := re.FindStringSubmatch(strings.TrimSpace(s))

	if len(matches) != 3 {
		// If it doesn't match our extended pattern, fall back to standard parser
		// to get the proper error message
		return time.ParseDuration(s)
	}

	value, err := strconv.ParseFloat(matches[1], 64)
	if err != nil {
		return 0, fmt.Errorf("invalid number in duration: %s", matches[1])
	}

	unit := matches[2]

	var multiplier time.Duration
	switch unit {
	case "d":
		multiplier = 24 * time.Hour
	case "w":
		multiplier = 7 * 24 * time.Hour
	default:
		return 0, fmt.Errorf("unknown unit %q in duration %q", unit, s)
	}

	return time.Duration(value * float64(multiplier)), nil
}
