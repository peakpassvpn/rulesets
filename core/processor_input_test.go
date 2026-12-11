package core

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestProcessCategoryReadsThroughLongLines(t *testing.T) {
	withWorkingDirectory(t, t.TempDir())
	comment := "#" + strings.Repeat("x", 70_000) + "\r\n"
	for path, content := range map[string]string{
		"temp/raw/sample_1.txt":    comment + "full:upstream.example\nfull:removed-remote.example",
		"temp/raw/other_1.txt":     "domain_set:\n" + comment + "- merged.example",
		"temp/raw/rm_sample_1.txt": comment + "full:removed-remote.example",
		"add/sample.list":          comment + "DOMAIN,added.example\nDOMAIN,removed-local.example",
		"remove/sample.list":       comment + "DOMAIN,removed-local.example",
	} {
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	category := Category{
		Name: "sample", Upstreams: []Upstream{{URL: "rules"}},
		MergeFrom: []string{"other"}, RemoveURLs: []Upstream{{URL: "remove"}},
	}
	cfg := &Config{Categories: []Category{{Name: "other", Upstreams: []Upstream{{URL: "merged", Parser: "egern"}}}}}
	result := ProcessCategory(category, cfg)
	if result.Err != nil {
		t.Fatal(result.Err)
	}
	want := []string{"added.example", "merged.example", "upstream.example"}
	if !slices.Equal(result.DomRules["DOMAIN"], want) {
		t.Fatalf("got %v, want %v", result.DomRules["DOMAIN"], want)
	}
}

func TestProcessCategoryInputErrors(t *testing.T) {
	for _, tc := range []struct {
		name       string
		category   Category
		failedPath string
	}{
		{"missing optional lists", Category{Name: "sample"}, ""},
		{"missing required input", Category{Name: "sample", Upstreams: []Upstream{{URL: "rules", Parser: "v2ray"}}}, "temp/raw/sample_1.txt"},
		{"missing merge input", Category{Name: "sample", MergeFrom: []string{"other"}}, "temp/raw/other_1.txt"},
		{"missing removal input", Category{Name: "sample", RemoveURLs: []Upstream{{URL: "remove"}}}, "temp/raw/rm_sample_1.txt"},
		{"unreadable local removal", Category{Name: "sample"}, "remove/sample.list"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			withWorkingDirectory(t, t.TempDir())
			if tc.failedPath == "remove/sample.list" {
				if err := os.MkdirAll(tc.failedPath, 0755); err != nil {
					t.Fatal(err)
				}
			}
			cfg := &Config{Categories: []Category{{Name: "other", Upstreams: []Upstream{{URL: "rules"}}}}}
			result := ProcessCategory(tc.category, cfg)
			if tc.failedPath == "" {
				if result.Err != nil {
					t.Fatal(result.Err)
				}
				return
			}
			if result.Err == nil || !strings.Contains(result.Err.Error(), tc.failedPath) {
				t.Fatalf("error = %v, want error naming %s", result.Err, tc.failedPath)
			}
		})
	}
}
