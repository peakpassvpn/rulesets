package core

import (
	"net/netip"
	"strings"
)

type ruleLineProcessor func(line, format string, isAdd, isRm bool, source string)

// withHostsAliases feeds every hostname through the normal rule processor,
// as if each name had been written on its own hosts line.
func withHostsAliases(process ruleLineProcessor) ruleLineProcessor {
	return func(line, format string, isAdd, isRm bool, source string) {
		prefix, names := splitHostsAliases(line, format, isAdd || isRm)
		if names == nil {
			process(line, format, isAdd, isRm, source)
			return
		}
		for _, name := range names {
			if strings.HasPrefix(name, "//") {
				break
			}
			process(prefix+name, "hosts", isAdd, isRm, source)
		}
	}
}

func splitHostsAliases(line, format string, override bool) (string, []string) {
	if format != "hosts" && format != "clash" {
		return "", nil
	}
	record, _, _ := strings.Cut(line, "#")
	record = strings.TrimSpace(record)
	prefix := ""
	if override && strings.HasPrefix(record, "EXACT:") {
		prefix = "EXACT:"
		record = strings.TrimPrefix(record, prefix)
	}
	fields := strings.Fields(record)
	if len(fields) < 3 {
		return "", nil
	}
	if _, err := netip.ParseAddr(fields[0]); err != nil {
		return "", nil
	}
	return prefix + fields[0] + " ", fields[1:]
}
