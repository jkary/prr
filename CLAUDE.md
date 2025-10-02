# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build and Development Commands

- **Build**: `go build` or `go install` 
- **Run**: `prr` (after installation) or `go run .`
- **Install**: `go install` (builds and installs to $GOPATH/bin)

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

### Data Flow

1. Load configuration from `~/.prr.yaml` or specified config file
2. Parse duration and repository directories (supports relative paths via `root_directory`)
3. For each repository:
   - Fetch git remotes and get recent commits
   - Query GitHub for recent PRs and issues using `gh` CLI
   - Collect file-based issues from specified directories
4. Generate colorized terminal report with filtering options

### Key Features

- **Extended duration parsing**: Supports `d` (days) and `w` (weeks) in addition to Go's standard time units
- **Multi-repository support**: Monitors multiple repositories from a configurable root directory
- **GitHub integration**: Uses `gh` CLI for authenticated GitHub API access
- **Flexible filtering**: `--pr-only` and `--issues-only` flags for focused reports
- **File-based issues**: Scans directories for recently modified files as "issues"
- **Colorized output**: Rich terminal formatting with status indicators for new/updated items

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