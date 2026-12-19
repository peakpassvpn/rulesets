package core

import "testing"

func TestClashQuotedPayloads(t *testing.T) {
	for _, tc := range []struct{ line, kind, value string }{
		{"- 'PROCESS-PATH,/Applications/O''Neil.app'", "PROCESS-PATH", "/Applications/O'Neil.app"},
		{"- 'PROCESS-PATH,/Apps/Build #2 // Test' # ignored", "PROCESS-PATH", "/Apps/Build #2 // Test"},
		{"- \"DOMAIN-REGEX,^host\\\\.example$\"", "DOMAIN-REGEX", "^host\\.example$"},
		{"- 'DOMAIN,UPPER.Example' # ignored", "DOMAIN", "upper.example"},
		{"- 'PROCESS-PATH,/Apps/O''Neil // Preview' // it's ignored", "PROCESS-PATH", "/Apps/O'Neil // Preview"},
		{"- \"PROCESS-PATH,/Apps/\\\"One\\\" #2\" # end", "PROCESS-PATH", "/Apps/\"One\" #2"},
		{"- 'DOMAIN-REGEX,^host\\.example$' # ignored", "DOMAIN-REGEX", "^host\\.example$"},
		{"\"PROCESS-PATH,C:\\tools\\bin\\foo.exe\"", "PROCESS-PATH", "C:\\tools\\bin\\foo.exe"},
		{"- \"PROCESS-PATH,C:\\\\tools\\\\bin\\\\foo.exe\"", "PROCESS-PATH", "C:\\tools\\bin\\foo.exe"},
		{"- \"PROCESS-PATH,/Applications/Editor \\\"Preview\\\"\"", "PROCESS-PATH", "/Applications/Editor \"Preview\""},
		{"- 'PROCESS-PATH,/Applications/Users'' Documents'''", "PROCESS-PATH", "/Applications/Users' Documents'"},
		{"- PROCESS-PATH,/Apps/O'Neil.app # ignored", "PROCESS-PATH", "/Apps/O'Neil.app"},
		{"- DOMAIN,UPPER.Example // ignored", "DOMAIN", "upper.example"},
	} {
		if got := Parse(tc.line, "clash"); got == nil || *got != (Rule{tc.kind, tc.value}) {
			t.Errorf("%q => %#v, want %s %q", tc.line, got, tc.kind, tc.value)
		}
	}
}
