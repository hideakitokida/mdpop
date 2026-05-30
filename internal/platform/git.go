package platform

import (
	"os/exec"
	"strings"
)

// IsGitTracked returns true if path is tracked by git.
func IsGitTracked(path string) bool {
	return exec.Command("git", "ls-files", "--error-unmatch", "--", path).Run() == nil
}

// GitFileChanged returns true if path has uncommitted changes relative to HEAD.
func GitFileChanged(path string) bool {
	out, err := exec.Command("git", "diff", "--name-only", "HEAD", "--", path).Output()
	if err == nil && strings.TrimSpace(string(out)) != "" {
		return true
	}
	// Also check unstaged changes (working tree vs index)
	out, err = exec.Command("git", "diff", "--name-only", "--", path).Output()
	return err == nil && strings.TrimSpace(string(out)) != ""
}

// GitDiffUnified returns the unified diff output for path relative to HEAD.
func GitDiffUnified(path string) (string, error) {
	out, err := exec.Command("git", "diff", "HEAD", "--", path).Output()
	if err == nil && strings.TrimSpace(string(out)) != "" {
		return string(out), nil
	}
	out, err = exec.Command("git", "diff", "--", path).Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}
