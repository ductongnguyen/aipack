package security

import "regexp"

type Scanner struct {
	patterns []*regexp.Regexp
}

type Redactor struct {
	patterns []redactPattern
}

type redactPattern struct {
	re          *regexp.Regexp
	replacement string
}

func NewScanner() Scanner {
	return Scanner{patterns: []*regexp.Regexp{
		regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----`),
		regexp.MustCompile(`AKIA[0-9A-Z]{16}`),
		regexp.MustCompile(`gh[pousr]_[A-Za-z0-9_]{30,}`),
		regexp.MustCompile(`(?i)(api[_-]?key|secret|token)\s*[:=]\s*["']?[A-Za-z0-9_./+=-]{16,}`),
	}}
}

func NewRedactor() Redactor {
	return Redactor{patterns: []redactPattern{
		{
			re:          regexp.MustCompile(`(?i)\b(postgres(?:ql)?|mysql|mongodb(?:\+srv)?|redis|mssql|sqlserver)://[^\s"'` + "`" + `]+`),
			replacement: `$1://[REDACTED_DB_URI]`,
		},
		{
			re:          regexp.MustCompile(`(?i)\b(password|passwd|db_password|database_password)\s*([:=])\s*["']?[^"'\s,;)}]+["']?`),
			replacement: `$1$2[REDACTED_PASSWORD]`,
		},
		{
			re:          regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`),
			replacement: `[REDACTED_EMAIL]`,
		},
		{
			re:          regexp.MustCompile(`(?i)\b(project[_-]?id|projectID|gcp_project|firebase_project)\s*([:=])\s*["']?[A-Za-z][A-Za-z0-9-]{4,}[A-Za-z0-9]["']?`),
			replacement: `$1$2[REDACTED_PROJECT_ID]`,
		},
		{
			re:          regexp.MustCompile(`(?i)("project_id"\s*:\s*)"[^"]+"`),
			replacement: `$1"[REDACTED_PROJECT_ID]"`,
		},
	}}
}

func (s Scanner) Suspicious(data []byte) (string, bool) {
	text := string(data)
	for _, pattern := range s.patterns {
		if pattern.MatchString(text) {
			return pattern.String(), true
		}
	}
	return "", false
}

func (r Redactor) Redact(data []byte) ([]byte, int) {
	text := string(data)
	total := 0
	for _, pattern := range r.patterns {
		matches := pattern.re.FindAllStringIndex(text, -1)
		if len(matches) == 0 {
			continue
		}
		total += len(matches)
		text = pattern.re.ReplaceAllString(text, pattern.replacement)
	}
	return []byte(text), total
}
