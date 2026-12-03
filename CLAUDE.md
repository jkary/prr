# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build and Development Commands

- **Build**: `go build`
- **Install**: `go install` (builds and installs to $GOPATH/bin)
- **Run**: `prr` (after installation) or `go run .`
- **Testing**: `go test ./...` (currently only `internal/state` has unit tests)

## Project Architecture

PRR (Pull Request Reporter) is a CLI tool that monitors repository changes across multiple Git repositories and generates comprehensive reports. The architecture follows Go's standard project layout:

### Core Components

- **main.go**: Entry point that delegates to the cobra command framework
- **cmd/root.go**: Main CLI command logic using cobra, handles argument parsing and orchestrates the reporting process
- **internal/config/**: Configuration management using Viper, supports YAML config files
- **internal/git/**: Git repository operations (commit history, remote fetching)
- **internal/github/**: GitHub API integration for pull requests and issues via `gh` CLI
- **internal/issues/**: File-based issue tracking (scans directories for modified files)
- **internal/report/**: Report generation and colorized terminal output
- **internal/state/**: Persistent last-seen tracking (`~/.prr-state.yaml`) used by `--following` to detect new activity across runs

### Data Flow

1. Load configuration from `~/.prr.yaml` or specified config file
2. Parse duration and repository directories (supports relative paths via `root_directory`)
3. For each repository:
   - Fetch git remotes and get recent commits
   - Query GitHub for recent PRs and issues using `gh` CLI
   - Collect file-based issues from specified directories
4. Generate colorized terminal report with filtering options

### Key Features

- **Extended duration parsing**: Supports `d` (days) and `w` (weeks) in addition to Go's standard time units (implemented in `cmd/root.go:parseDuration`)
- **Multi-repository support**: Monitors multiple repositories from a configurable root directory
- **GitHub integration**: Uses `gh` CLI for authenticated GitHub API access (requires `gh` to be installed and authenticated)
- **Flexible filtering**: `--pr-only` and `--issues-only` flags for focused reports
- **File-based issues**: Scans directories for recently modified `.md`, `.txt`, and `.issue` files
- **Colorized output**: Rich terminal formatting with status indicators for new/updated items
- **Two-phase GitHub queries**: Lists PRs/issues first, then fetches detailed view (files, comments) for each recent item via `gh pr view` / `gh issue view`
- **Repo filtering**: `--repo` requires an exact match against a configured repository name
- **My PRs**: `--mine` lists your open PRs (via `gh pr list --author @me`) in configured repos regardless of `--duration`, flagged by review status (awaiting review, changes requested, approved, draft)
- **Following**: `--following` lists PRs you've commented on (via `gh pr list --search "commenter:@me"`) and flags ones with new replies since you last ran `prr`, using a small state file (`~/.prr-state.yaml`) rather than the duration window

### CLI Usage

Common usage patterns:
- `prr -d 7d` - Show changes from last 7 days
- `prr --pr-only -d 2w` - Show only PRs from last 2 weeks  
- `prr --issues-only -d 48h` - Show only issues from last 48 hours
- `prr --repo myrepo` - Filter to a specific configured repository only
- `prr --dir additional/repo --issues-dir issues/` - Add extra repository and issues directory
- `prr --mine` - Show your open pull requests needing attention, across configured repos
- `prr --following` - Show pull requests you've commented on, flagging new replies since your last run

### Configuration

Configuration is managed through Viper with defaults and YAML file support. Key settings:
- `root_directory`: Base path for repository references
- `repositories`: List of repository subdirectories to monitor
- `issues_directory`: Directory to scan for file-based issues
- `duration`: Default lookback period

### Dependencies

- **cobra**: CLI framework for commands and flags
- **viper**: Configuration management
- **fatih/color**: Terminal color output
- **gh CLI**: Required external dependency for GitHub operations