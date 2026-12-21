package core

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestRegexpRepetitionInRules(t *testing.T) {
	const pattern = `^https://api[0-9]{1,3}\.example/`
	for _, parser := range []string{"clash", "surge", "shadowrocket", "loon", "stash"} {
		for _, suffix := range []string{"", ",DIRECT"} {
			got := Parse("URL-REGEX,"+pattern+suffix, parser)
			if got == nil || *got != (Rule{"URL-REGEX", pattern}) {
				t.Errorf("%s with suffix %q: got %v", parser, suffix, got)
			}
		}
	}
}

func TestURLRegexSurvivesSurgeExport(t *testing.T) {
	withWorkingDirectory(t, t.TempDir())
	if err := os.MkdirAll("temp/raw", 0755); err != nil {
		t.Fatal(err)
	}
	const line = `URL-REGEX,^https://api[0-9]{1,3}\.example/`
	if err := os.WriteFile("temp/raw/sample_1.txt", []byte(line+"\n"), 0644); err != nil {
		t.Fatal(err)
	}
	cat := Category{Name: "sample", Upstreams: []Upstream{{URL: "source", Parser: "surge"}}}
	cfg := &Config{Global: GlobalConfig{Surge: AppleOutput{Enable: true, SingleFile: true}}}
	ExportFiles(cat, ProcessCategory(cat, cfg), cfg, false)
	data, err := os.ReadFile("publish/surge/sample.list")
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(string(data)); got != line {
		t.Fatalf("export = %q, want %q", got, line)
	}
}

func TestURLRegexPolicyBoundary(t *testing.T) {
	for _, pattern := range []string{
		`^https://example/[a-z]{2,}/[0-9]{2,4}$`,
		`^https://example/[^,]+$`,
		`^https://example/foo\,bar`,
		`^https://example/plain`,
	} {
		got := Parse("url-regex, "+pattern+", Preview Group", "surge")
		if got == nil || got.Value != pattern {
			t.Errorf("pattern %q: got %v", pattern, got)
		}
	}
}

func TestURLRegexWithBracketInsideClass(t *testing.T) {
	for _, pattern := range []string{
		`^https://example/[[:alpha:],]+$`,
		`^https://example/[^[:digit:],]+$`,
		`^https://example/[],a]+$`,
		`^https://example/[^],]+$`,
		`^https://example/[[]x`,
	} {
		if _, err := regexp.Compile(pattern); err != nil {
			t.Fatalf("invalid test pattern %q: %v", pattern, err)
		}
		for _, suffix := range []string{"", ",DIRECT"} {
			got := Parse("URL-REGEX,"+pattern+suffix, "surge")
			if got == nil || got.Value != pattern {
				t.Errorf("pattern %q with suffix %q: got %v", pattern, suffix, got)
			}
		}
	}
}
