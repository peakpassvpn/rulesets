package core

import (
	"strings"

	"gopkg.in/yaml.v3"
)

// Search for a comment after a quoted YAML list item. The payload itself
// may contain the same marker, doubled apostrophes or escaped quotes.
func ruleCommentIndex(line, mark string) int {
	first := strings.Index(line, mark)
	if first < 0 || !strings.HasPrefix(line, "- ") {
		return first
	}
	value := strings.TrimSpace(line[2:])
	if len(value) < 2 || (value[0] != '\'' && value[0] != '"') {
		return first
	}
	quote := value[0]
	for i := 1; i < len(value); i++ {
		if quote == '"' && value[i] == '\\' {
			i++
			continue
		}
		if value[i] != quote {
			continue
		}
		if quote == '\'' && i+1 < len(value) && value[i+1] == quote {
			i++
			continue
		}
		if tail := strings.Index(value[i+1:], mark); tail >= 0 {
			return len(line) - len(value) + i + 1 + tail
		}
		return -1
	}
	return first
}

// Keep the legacy fallback for unquoted values and non-YAML lists.
func quotedClashScalar(line string) (string, bool) {
	if len(line) < 2 || (line[0] != '\'' && line[0] != '"') {
		return "", false
	}
	var scalar string
	if err := yaml.Unmarshal([]byte(line), &scalar); err != nil {
		return "", false
	}
	return scalar, true
}
