package ignore

import (
	"os"
	"path"
	"strings"
)

var builtInDenylist = []string{
	".env",
	".env.*",
	"*.key",
	"*.pem",
	"*.crt",
	"*.p12",
	"*.pfx",
	"*.sql",
	"*.dump",
	"*.sqlite",
	"*.db",
	"seed/",
	"seeds/",
	"scratch/",
	"scripts/",
	"generated/",
	"vendor/",
	"node_modules/",
	"storage/",
	"bootstrap/cache/",
	"dist/",
	"build/",
	"coverage/",
	"repomix-output.*",
	"docs/REPO_PACK*",
	"docs/AI_CONTEXT_INPUT.md",
	"docs/vendor/",
	"docs/TrendPulse*",
	"docs/blog-api*",
	"docs/GoLearn*",
}

type Matcher struct {
	patterns []string
}

func NewMatcher(extra []string) Matcher {
	patterns := make([]string, 0, len(builtInDenylist)+len(extra))
	patterns = append(patterns, builtInDenylist...)
	patterns = append(patterns, extra...)
	return Matcher{patterns: patterns}
}

func (m Matcher) Match(filePath string) (string, bool) {
	clean := CleanPath(filePath)
	for _, pattern := range m.patterns {
		p := cleanPattern(pattern)
		if p == "" {
			continue
		}
		if matchPattern(clean, p) {
			return pattern, true
		}
	}
	return "", false
}

func ReadPatterns(filePath string) ([]string, error) {
	data, err := os.ReadFile(filePath)
	if err == nil {
		return ParsePatterns(string(data)), nil
	}
	if os.IsNotExist(err) {
		return nil, nil
	}
	return nil, err
}

func ParsePatterns(data string) []string {
	var patterns []string
	for _, line := range strings.Split(data, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		patterns = append(patterns, line)
	}
	return patterns
}

func CleanPath(filePath string) string {
	filePath = strings.ReplaceAll(filePath, "\\", "/")
	return strings.TrimPrefix(filePath, "./")
}

func cleanPattern(pattern string) string {
	pattern = strings.TrimSpace(strings.ReplaceAll(pattern, "\\", "/"))
	return strings.TrimPrefix(pattern, "./")
}

func matchPattern(filePath, pattern string) bool {
	if strings.HasSuffix(pattern, "/") {
		prefix := strings.TrimSuffix(pattern, "/")
		if filePath == prefix || strings.HasPrefix(filePath, prefix+"/") {
			return true
		}
		if !strings.Contains(prefix, "/") {
			return strings.Contains(filePath, "/"+prefix+"/")
		}
		return false
	}

	if strings.Contains(pattern, "/") {
		if ok, _ := path.Match(pattern, filePath); ok {
			return true
		}
		return filePath == pattern
	}

	base := path.Base(filePath)
	if ok, _ := path.Match(pattern, base); ok {
		return true
	}
	if ok, _ := path.Match(pattern, filePath); ok {
		return true
	}
	return filePath == pattern || base == pattern
}
