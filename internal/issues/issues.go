package issues

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Issue struct {
	FilePath    string
	Name        string
	ModTime     time.Time
	Size        int64
	IsNew       bool
	IsModified  bool
}

func GetRecentIssues(issuesDir string, since time.Time) ([]Issue, error) {
	if _, err := os.Stat(issuesDir); os.IsNotExist(err) {
		return []Issue{}, nil
	}
	
	var issues []Issue
	
	err := filepath.Walk(issuesDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		
		if info.IsDir() {
			return nil
		}
		
		if !isIssueFile(path) {
			return nil
		}
		
		if info.ModTime().After(since) {
			relPath, _ := filepath.Rel(issuesDir, path)
			
			issue := Issue{
				FilePath: path,
				Name:     relPath,
				ModTime:  info.ModTime(),
				Size:     info.Size(),
			}
			
			createdAfterSince := info.ModTime().After(since.Add(time.Minute))
			if createdAfterSince {
				issue.IsNew = true
			} else {
				issue.IsModified = true
			}
			
			issues = append(issues, issue)
		}
		
		return nil
	})
	
	if err != nil {
		return nil, fmt.Errorf("failed to walk issues directory: %w", err)
	}
	
	return issues, nil
}

func isIssueFile(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return ext == ".md" || ext == ".txt" || ext == ".issue"
}

func GetIssueContent(issuePath string, maxLines int) ([]string, error) {
	content, err := os.ReadFile(issuePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read issue file: %w", err)
	}
	
	lines := strings.Split(string(content), "\n")
	if maxLines > 0 && len(lines) > maxLines {
		lines = lines[:maxLines]
		lines = append(lines, "...")
	}
	
	return lines, nil
}