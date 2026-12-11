package core

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestHostsAliasesInCategoryInputs(t *testing.T) {
	withWorkingDirectory(t, t.TempDir())
	for path, content := range map[string]string{
		"temp/raw/sample_1.txt":    "0.0.0.0 keep.example\n0.0.0.0 FIRST.example alias.example kept-alias.example KEPT-ALIAS.example\tlocalhost # ignore.example\n",
		"temp/raw/sample_2.txt":    "2001:db8::1 keep-v6.example remove-a.example remove-b.example *.wild.example // ignore.example\n",
		"temp/raw/rm_sample_1.txt": "127.0.0.1 remove-a.example remove-b.example\n",
		"add/sample.list":          "hosts=::1 added.example added-alias.example\n2001:db8::10 plain.example plain-alias.example\n",
		"remove/sample.list":       "hosts=EXACT: ::1 alias.example added-alias.example\n",
	} {
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	category := Category{
		Name:       "sample",
		Upstreams:  []Upstream{{URL: "inferred"}, {URL: "explicit", Parser: "hosts"}},
		RemoveURLs: []Upstream{{URL: "removed", Parser: "hosts"}},
	}
	result := ProcessCategory(category, &Config{})
	want := []string{"added.example", "first.example", "keep-v6.example", "keep.example", "kept-alias.example", "plain-alias.example", "plain.example"}
	if got := result.DomRules["DOMAIN"]; !slices.Equal(got, want) {
		t.Errorf("domains = %v, want %v", got, want)
	}
	if got := result.DomRules["DOMAIN-REGEX"]; !slices.Equal(got, []string{`^[^.]+\.wild\.example$`}) {
		t.Errorf("wildcard rules = %v", got)
	}
	if result.RawCount != 9 || result.AddCount != 4 || result.RmCount != 4 {
		t.Errorf("raw/add/remove counts = %d/%d/%d, want 9/4/4", result.RawCount, result.AddCount, result.RmCount)
	}
}
