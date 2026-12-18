package core

import (
	"os"
	"slices"
	"testing"
)

func TestEgernRemovalListsKeepSectionTypes(t *testing.T) {
	const source = `DOMAIN,child.example.test
DOMAIN,other.example
DOMAIN,tracker.other
DOMAIN,exact.other
DOMAIN,escaped.test
DOMAIN,escapedxtest
DOMAIN,keep.example
IP-CIDR,192.0.2.0/24
DST-PORT,443
`
	const remove = `domain_suffix_set: # excluded suffixes
  - example.test # descendants too
  - other.example
domain_keyword_set:
  - TRACKER
domain_set:
  - exact.other
domain_regex_set:
  - "^escaped\\.test$"
ip_cidr_set:
  - 192.0.2.128/25
dest_port_set:
  - 443
`
	for name, parser := range map[string]string{"explicit": "egern", "inferred": ""} {
		t.Run(name, func(t *testing.T) {
			withWorkingDirectory(t, t.TempDir())
			if err := os.MkdirAll("temp/raw", 0755); err != nil {
				t.Fatal(err)
			}
			for path, content := range map[string]string{
				"temp/raw/sample_1.txt":    source,
				"temp/raw/rm_sample_1.txt": remove,
			} {
				if err := os.WriteFile(path, []byte(content), 0644); err != nil {
					t.Fatal(err)
				}
			}
			cat := Category{
				Name:       "sample",
				Upstreams:  []Upstream{{URL: "source", Parser: "clash"}},
				RemoveURLs: []Upstream{{URL: "remove", Parser: parser}},
			}
			r := ProcessCategory(cat, &Config{})
			if got := r.DomRules["DOMAIN"]; !slices.Equal(got, []string{"escapedxtest", "keep.example"}) {
				t.Errorf("domains = %v", got)
			}
			if got := r.IPRules["IP-CIDR"]; !slices.Equal(got, []string{"192.0.2.0/25"}) {
				t.Errorf("remaining networks = %v", got)
			}
			if got := r.IPRules["DST-PORT"]; len(got) != 0 {
				t.Errorf("remaining ports = %v", got)
			}
			if r.RmCount != 7 {
				t.Errorf("removal count = %d, want 7", r.RmCount)
			}
		})
	}
}

func TestEgernQuotedCommentMarkerRemainsPartOfRule(t *testing.T) {
	line := `- '^before # after$' # this part is a comment`
	want := Rule{Type: "DOMAIN-REGEX", Value: "^before # after$"}
	if got := parseRule(line, "egern", "domain_regex_set"); got == nil || *got != want {
		t.Fatalf("rule = %v, want %v", got, want)
	}
}
