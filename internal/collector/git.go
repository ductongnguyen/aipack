package collector

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

func GitFiles() ([]string, error) {
	return gitLines("ls-files", "-c", "-o", "--exclude-standard")
}

func GitBranch() string {
	return gitOneLine("branch", "--show-current")
}

func GitCommit() string {
	return gitOneLine("rev-parse", "HEAD")
}

func GitDiff(paths []string) string {
	if len(paths) == 0 {
		return ""
	}
	args := make([]string, 0, len(paths)+3)
	args = append(args, "diff", "--no-ext-diff", "--")
	args = append(args, paths...)
	text, err := runGit(args...)
	if err != nil {
		return ""
	}
	return text
}

func gitLines(args ...string) ([]string, error) {
	text, err := runGit(args...)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	var out []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			out = append(out, line)
		}
	}
	return out, nil
}

func gitOneLine(args ...string) string {
	lines, err := gitLines(args...)
	if err != nil || len(lines) == 0 {
		return ""
	}
	return lines[0]
}

func runGit(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), msg)
	}
	return string(out), nil
}
