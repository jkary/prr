package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"prr/internal/config"
	"prr/internal/git"
	"prr/internal/github"
	"prr/internal/issues"
	"prr/internal/report"
)

var (
	cfgFile     string
	duration    string
	directories []string
	issuesDir   string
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

	dur, err := time.ParseDuration(duration)
	if err != nil {
		return fmt.Errorf("invalid duration format: %w", err)
	}

	if len(directories) > 0 {
		cfg.Repositories = append(cfg.Repositories, directories...)
	}

	if issuesDir != "" {
		cfg.IssuesDirectory = issuesDir
	}

	since := time.Now().Add(-dur)

	rpt := &report.Report{
		Since:     since,
		Duration:  dur,
		Generated: time.Now(),
	}

	for _, repoDir := range cfg.Repositories {
		absPath, err := filepath.Abs(repoDir)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: Could not resolve path %s: %v\n", repoDir, err)
			continue
		}

		if _, err := os.Stat(absPath); os.IsNotExist(err) {
			fmt.Fprintf(os.Stderr, "Warning: Repository directory %s does not exist\n", absPath)
			continue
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
	}

	if cfg.IssuesDirectory != "" {
		issueFiles, err := issues.GetRecentIssues(cfg.IssuesDirectory, since)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: Failed to get issues from %s: %v\n", cfg.IssuesDirectory, err)
		} else {
			rpt.AddIssues(issueFiles)
		}
	}

	return report.PrintReport(rpt)
}