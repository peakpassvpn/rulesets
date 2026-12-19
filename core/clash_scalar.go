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

// Only YAML list items use YAML escaping. Quoted lines in a plain text
// list can contain literal Windows path separators.
func clashPayloadValue(line string) string {
	if tail, ok := strings.CutPrefix(line, "- "); ok {
		line = strings.TrimSpace(tail)
		if len(line) >= 2 && (line[0] == '\'' || line[0] == '"') {
			var scalar string
			if err := yaml.Unmarshal([]byte(line), &scalar); err == nil {
				return scalar
			}
		}
	}
	return unquoteClashValue(line)
}

// A list may quote just the value, optionally followed by policy flags.
// Remove a matched pair only. A literal closing quote can be part of a path.
func unquoteClashValue(value string) string {
	if len(value) < 2 || (value[0] != '\'' && value[0] != '"') {
		return value
	}
	if value[len(value)-1] == value[0] {
		return value[1 : len(value)-1]
	}
	if field, rest, ok := strings.Cut(value, ","); ok {
		field = strings.TrimSpace(field)
		if len(field) >= 2 && field[len(field)-1] == value[0] {
			return field[1:len(field)-1] + "," + rest
		}
	}
	return value
}
