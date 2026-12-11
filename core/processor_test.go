package core

import (
	"os"
	"strings"
	"testing"
)

func TestPortableListsKeepExplicitDomainsCoveredByPositivePatterns(t *testing.T) {
	withWorkingDirectory(t, t.TempDir())
	for _, dir := range []string{"add", "remove"} {
		if err := os.Mkdir(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	add := `v2ray=full:status.example
v2ray=full:status.example
v2ray=regexp:^status[.]example$
v2ray=full:cdn-a.example
DOMAIN-WILDCARD,cdn-*.example
v2ray=full:retired.example
v2ray=full:old-a.example
`
	remove := "v2ray=regexp:^retired[.]example$\nDOMAIN-WILDCARD,old-*.example\n"
	if err := os.WriteFile("add/sample.list", []byte(add), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("remove/sample.list", []byte(remove), 0644); err != nil {
		t.Fatal(err)
	}
	apple := AppleOutput{Enable: true, SingleFile: true}
	cfg := &Config{Global: GlobalConfig{
		Surge: apple, Loon: apple, Shadowrocket: apple, QuantumultX: apple,
		Mihomo: MihomoOutput{Enable: true, SingleFile: true, YAML: true},
	}}
	cat := Category{Name: "sample"}
	ExportFiles(cat, ProcessCategory(cat, cfg), cfg, false)
	for _, client := range []string{"surge", "loon", "shadowrocket", "quantumultx"} {
		data, err := os.ReadFile("publish/" + client + "/sample.list")
		if err != nil {
			t.Fatal(err)
		}
		for _, host := range []string{"status.example", "cdn-a.example"} {
			line := "DOMAIN," + host
			if client == "quantumultx" {
				line = "host," + host + ",sample"
			}
			if strings.Count(string(data), line) != 1 {
				t.Errorf("%s: expected one %q in %s", client, line, data)
			}
		}
		if strings.Contains(string(data), "retired.example") || strings.Contains(string(data), "old-a.example") {
			t.Errorf("%s: remove-list pattern did not remove an exact host: %s", client, data)
		}
	}
	data, err := os.ReadFile("publish/mihomo/sample.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, pattern := range []string{"DOMAIN-REGEX,^status[.]example$", "DOMAIN-WILDCARD,cdn-*.example"} {
		if !strings.Contains(string(data), pattern) {
			t.Errorf("Mihomo is missing %q: %s", pattern, data)
		}
	}
}
