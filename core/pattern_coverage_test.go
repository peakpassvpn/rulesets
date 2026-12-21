package core

import (
	"os"
	"slices"
	"strings"
	"testing"
)

func TestPositivePatternCoverage(t *testing.T) {
	withWorkingDirectory(t, t.TempDir())
	for _, dir := range []string{"add", "remove"} {
		if err := os.Mkdir(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	keep := []string{
		"^needed\\.example\\.org$|^sub\\.example\\.net$",
		"sub\\.example\\.net",
		"^sub.example.net$",
		"^needed\\.example\\.org$|^wordmatch\\.test$",
		"^wordmatch?\\.test$",
	}
	drop := []string{
		"^(api|cdn)\\.example\\.net$",
		"^www\\.wordmatch\\.test$",
		"^old\\.removed\\.org$",
		"^archived\\.org$",
	}
	add := []string{"v2ray=domain:example.net", "v2ray=keyword:wordmatch"}
	for _, pattern := range append(slices.Clone(keep), drop...) {
		add = append(add, "v2ray=regexp:"+pattern)
	}
	if err := os.WriteFile("add/sample.list", []byte(strings.Join(add, "\n")), 0644); err != nil {
		t.Fatal(err)
	}
	remove := "v2ray=domain:removed.org\nv2ray=regexp:^archived\\.org$\n"
	if err := os.WriteFile("remove/sample.list", []byte(remove), 0644); err != nil {
		t.Fatal(err)
	}
	result := ProcessCategory(Category{Name: "sample"}, &Config{})
	got := result.DomRules["DOMAIN-REGEX"]
	for _, pattern := range keep {
		if !slices.Contains(got, pattern) {
			t.Errorf("lost partly covered pattern %q", pattern)
		}
	}
	for _, pattern := range drop {
		if slices.Contains(got, pattern) {
			t.Errorf("kept redundant or removed pattern %q", pattern)
		}
	}
}
