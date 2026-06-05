package ignore

import "testing"

func TestMatcherBuiltInDenylist(t *testing.T) {
	matcher := NewMatcher(nil)

	cases := []string{
		".env",
		".env.local",
		"secrets/private.pem",
		"dump.sql",
		"vendor/module/file.go",
		"seed/users.go",
		"scratch/debug.txt",
		"scripts/generate.sh",
		"generated/openapi.go",
		"node_modules/pkg/index.js",
		"docs/REPO_PACK.md",
		"docs/AI_CONTEXT_INPUT.md",
		"docs/TrendPulse.md",
		"docs/blog-api-notes.md",
		"docs/GoLearn.md",
	}

	for _, filePath := range cases {
		if _, ok := matcher.Match(filePath); !ok {
			t.Fatalf("expected %q to be ignored", filePath)
		}
	}
}

func TestMatcherAipackIgnorePatterns(t *testing.T) {
	patterns := ParsePatterns(`
# comment
tmp/
*.log
notes/private.md
`)
	matcher := NewMatcher(patterns)

	cases := []string{
		"tmp/cache.txt",
		"logs/app.log",
		"notes/private.md",
	}

	for _, filePath := range cases {
		if _, ok := matcher.Match(filePath); !ok {
			t.Fatalf("expected %q to be ignored", filePath)
		}
	}

	if _, ok := matcher.Match("notes/public.md"); ok {
		t.Fatal("did not expect notes/public.md to be ignored")
	}
}
