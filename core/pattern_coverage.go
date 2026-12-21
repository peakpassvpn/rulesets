package core

import (
	"regexp/syntax"
	"strings"
)

// The main matcher contains positive rules as well as explicit removals.
// Keep the existing removal policy even when a positive rule would be
// insufficient to prove that every match of an expression is redundant.
func regexRemovals(removed map[Rule]bool, suffixes, keywords map[string]bool) *RuleMatcher {
	trie := NewSuffixTrie()
	words := make(map[string]bool)
	for r := range removed {
		switch r.Type {
		case "DOMAIN-SUFFIX":
			if suffixes[r.Value] {
				trie.Insert(r.Value)
			}
		case "DOMAIN-KEYWORD":
			if keywords[r.Value] {
				words[r.Value] = true
			}
		}
	}
	return NewRuleMatcher(words, nil, trie)
}

// Only top-level literals in a concatenation are mandatory. A suffix must
// also immediately precede an end-of-text anchor. For unsupported syntax
// or uncertain coverage retain the original expression.
func (m *RuleMatcher) coversRegex(pattern string) bool {
	re, err := syntax.Parse(pattern, syntax.Perl)
	if err != nil {
		return false
	}
	parts := []*syntax.Regexp{re}
	if re.Op == syntax.OpConcat {
		parts = re.Sub
	}
	for i, part := range parts {
		if part.Op != syntax.OpLiteral || part.Flags&syntax.FoldCase != 0 {
			continue
		}
		literal := string(part.Rune)
		for _, keyword := range m.keywords {
			if strings.Contains(literal, keyword) {
				return true
			}
		}
		if i == len(parts)-2 && parts[i+1].Op == syntax.OpEndText && m.trie.MatchParentSuffix(literal) {
			return true
		}
	}
	return false
}
