package core

import (
	"slices"
	"strings"
)

func (res *ProcessedResult) filterNativeDomains(exact map[Rule]bool, matcher *RuleMatcher) {
	removed := func(r Rule) bool {
		return exact[r] || matcher.IsCrossKilled(r.Value, r.Type)
	}
	filter := func(lines []string, format string) []string {
		kept := lines[:0]
		for _, line := range lines {
			r := Parse(line, format)
			switch {
			case r == nil || !strings.HasPrefix(r.Type, "DOMAIN"):
				// Preserve opaque directives and non-domain rules verbatim.
			case format == "dnsmasq":
				line = filterDnsmasqDomains(line, removed)
				if line == "" {
					continue
				}
			case removed(*r):
				continue
			}
			kept = append(kept, line)
		}
		clear(lines[len(kept):])
		return kept
	}
	res.RawAdblockRules = filter(res.RawAdblockRules, "adblock")
	res.RawDnsmasqRules = filter(res.RawDnsmasqRules, "dnsmasq")
	res.RawSmartDNSRules = filter(res.RawSmartDNSRules, "smartdns")
}

// A parsed dnsmasq directive can share one target across several domains.
// Only edit the list between the first and last slash, ignoring inline comments.
func splitDnsmasqDomains(line string) (string, []string, string) {
	directive := line
	if i := strings.IndexAny(line, " \t"); i >= 0 {
		directive = line[:i]
	}
	first, last := strings.IndexByte(directive, '/'), strings.LastIndexByte(directive, '/')
	if first < 0 || first == last {
		return line, nil, ""
	}
	return line[:first+1], strings.Split(directive[first+1:last], "/"), line[last:]
}

func filterDnsmasqDomains(line string, removed func(Rule) bool) string {
	prefix, domains, suffix := splitDnsmasqDomains(line)
	if len(domains) == 0 {
		return line
	}
	n := len(domains)
	domains = slices.DeleteFunc(domains, func(domain string) bool {
		return removed(Rule{"DOMAIN-SUFFIX", strings.ToLower(domain)})
	})
	if len(domains) == 0 {
		return ""
	}
	if len(domains) == n {
		return line
	}
	return prefix + strings.Join(domains, "/") + suffix
}

type dnsmasqLineProcessor = func(line, format string, isAdd, isRm bool, source string)

// Parse retains the first suffix and records the original native line.
// Pass the other suffixes through the ordinary rules path so they contribute
// to counts, removals and non-native exports without duplicating the line.
func withDnsmasqDomains(process dnsmasqLineProcessor) dnsmasqLineProcessor {
	return func(line, format string, isAdd, isRm bool, source string) {
		process(line, format, isAdd, isRm, source)
		if format != "dnsmasq" {
			return
		}
		line = strings.TrimSpace(line)
		prefix := ""
		if (isAdd || isRm) && strings.HasPrefix(line, "EXACT:") {
			prefix = "EXACT:"
			line = strings.TrimSpace(strings.TrimPrefix(line, prefix))
		}
		if !dnsmasqRegex.MatchString(line) {
			return
		}
		_, domains, _ := splitDnsmasqDomains(line)
		for i, domain := range domains {
			if i > 0 && domain != "" {
				process(prefix+"DOMAIN-SUFFIX,"+domain, "clash", isAdd, isRm, source)
			}
		}
	}
}
