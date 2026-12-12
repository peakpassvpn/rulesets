package core

import (
	"os"
	"slices"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestEgernExportPreservesYAMLScalars(t *testing.T) {
	withWorkingDirectory(t, t.TempDir())
	result := &ProcessedResult{
		DomRules: map[string][]string{
			"DOMAIN-SUFFIX":   {"null"},
			"DOMAIN":          {"example.org"},
			"DOMAIN-REGEX":    {`^cdn[0-9]+\.example$`, `^foo\d+\.example$`, `^a"b'c\.example$`},
			"URL-REGEX":       {`^https://example\.org/path\?q="a"&x='b'$`},
			"DOMAIN-WILDCARD": {"*.example.org"},
			"USER-AGENT":      {`Browser "Test" #1`},
		},
		IPRules: map[string][]string{
			"IP-ASN":   {"64501", "AS64502"},
			"DST-PORT": {"443"},
		},
		ExactCounts: make(map[string]int),
	}
	cfg := &Config{Global: GlobalConfig{Egern: AppleOutput{Enable: true, SingleFile: true}}}
	ExportFiles(Category{Name: "sample"}, result, cfg, false)
	data, err := os.ReadFile("publish/egern/sample.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var output struct {
		NoResolve bool                `yaml:"no_resolve"`
		Sets      map[string][]string `yaml:",inline"`
	}
	if err := yaml.Unmarshal(data, &output); err != nil {
		t.Fatal(err)
	}
	if !output.NoResolve {
		t.Error("expected no_resolve to be enabled")
	}
	for key, want := range map[string][]string{
		"domain_suffix_set":   result.DomRules["DOMAIN-SUFFIX"],
		"domain_set":          result.DomRules["DOMAIN"],
		"domain_regex_set":    result.DomRules["DOMAIN-REGEX"],
		"url_regex_set":       result.DomRules["URL-REGEX"],
		"domain_wildcard_set": result.DomRules["DOMAIN-WILDCARD"],
		"user_agent_set":      result.DomRules["USER-AGENT"],
		"asn_set":             {"AS64501", "AS64502"},
		"dest_port_set":       {"443"},
	} {
		if got := output.Sets[key]; !slices.Equal(got, want) {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}
}
