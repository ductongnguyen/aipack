package packer

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

type Document struct {
	Branch      string
	Commit      string
	TotalFiles  int
	Redactions  int
	Files       []File
	Skipped     []Warning
	IncludeDiff bool
	Diff        string
}

type File struct {
	Path    string
	Content []byte
}

type Warning struct {
	Path   string
	Reason string
}

func WriteMarkdown(out *bytes.Buffer, doc Document) {
	fmt.Fprintf(out, "# AI Context Input\n\n")
	fmt.Fprintf(out, "- Generated: %s\n", time.Now().UTC().Format(time.RFC3339))
	fmt.Fprintf(out, "- Git branch: %s\n", fallback(doc.Branch, "unknown"))
	fmt.Fprintf(out, "- Git commit: %s\n\n", fallback(doc.Commit, "unknown"))

	fmt.Fprintf(out, "## Summary\n\n")
	fmt.Fprintf(out, "- Total files: %d\n", doc.TotalFiles)
	fmt.Fprintf(out, "- Packed files: %d\n", len(doc.Files))
	fmt.Fprintf(out, "- Skipped files: %d\n", len(doc.Skipped))
	fmt.Fprintf(out, "- Redactions: %d\n", doc.Redactions)
	fmt.Fprintf(out, "- Estimated tokens: %d\n\n", estimateTokens(doc))

	fmt.Fprintf(out, "## File Tree\n\n")
	fmt.Fprintf(out, "```text\n")
	for _, file := range doc.Files {
		fmt.Fprintf(out, "%s\n", file.Path)
	}
	fmt.Fprintf(out, "```\n\n")

	fmt.Fprintf(out, "## Packed Files\n\n")
	for _, file := range doc.Files {
		fmt.Fprintf(out, "### %s\n\n", file.Path)
		fmt.Fprintf(out, "```%s\n", fenceHint(file.Path))
		out.Write(file.Content)
		if len(file.Content) == 0 || file.Content[len(file.Content)-1] != '\n' {
			out.WriteByte('\n')
		}
		fmt.Fprintf(out, "```\n\n")
	}

	fmt.Fprintf(out, "## Skipped Files / Warnings\n\n")
	if len(doc.Skipped) == 0 {
		fmt.Fprintf(out, "No skipped files.\n\n")
	} else {
		groups := groupWarnings(doc.Skipped)
		for _, group := range groups {
			fmt.Fprintf(out, "- %s: %d file(s)", group.Reason, group.Count)
			if len(group.Examples) > 0 {
				fmt.Fprintf(out, " Example(s): ")
				for i, example := range group.Examples {
					if i > 0 {
						fmt.Fprintf(out, ", ")
					}
					fmt.Fprintf(out, "`%s`", example)
				}
			}
			fmt.Fprintf(out, "\n")
		}
		fmt.Fprintf(out, "\n")
	}

	if doc.IncludeDiff {
		fmt.Fprintf(out, "## Git Diff\n\n")
		fmt.Fprintf(out, "```diff\n%s", doc.Diff)
		if doc.Diff == "" || doc.Diff[len(doc.Diff)-1] != '\n' {
			fmt.Fprintf(out, "\n")
		}
		fmt.Fprintf(out, "```\n")
	}
}

type warningGroup struct {
	Reason   string
	Count    int
	Examples []string
}

func groupWarnings(warnings []Warning) []warningGroup {
	byReason := make(map[string]*warningGroup)
	var order []string
	for _, warning := range warnings {
		group := byReason[warning.Reason]
		if group == nil {
			group = &warningGroup{Reason: warning.Reason}
			byReason[warning.Reason] = group
			order = append(order, warning.Reason)
		}
		group.Count++
		if len(group.Examples) < 3 {
			group.Examples = append(group.Examples, warning.Path)
		}
	}

	groups := make([]warningGroup, 0, len(order))
	for _, reason := range order {
		groups = append(groups, *byReason[reason])
	}
	return groups
}

func estimateTokens(doc Document) int {
	bytes := 0
	for _, file := range doc.Files {
		bytes += len(file.Path) + len(file.Content)
	}
	bytes += len(doc.Diff)
	if bytes == 0 {
		return 0
	}
	return (bytes + 3) / 4
}

func fenceHint(filePath string) string {
	switch strings.ToLower(filepath.Ext(filePath)) {
	case ".go":
		return "go"
	case ".md":
		return "markdown"
	case ".json":
		return "json"
	case ".yaml", ".yml":
		return "yaml"
	case ".toml":
		return "toml"
	case ".sh":
		return "sh"
	default:
		return ""
	}
}

func fallback(value, replacement string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return replacement
	}
	return value
}
