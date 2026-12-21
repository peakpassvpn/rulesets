package core

import (
	"net/http"
	"strings"
	"testing"
)

func TestSourceValidation(t *testing.T) {
	for _, field := range []string{"upstreams", "remove_urls"} {
		for _, source := range []Upstream{
			{URL: " "}, {URL: "https://example.invalid/%zz"}, {URL: "https:///rules"},
			{URL: "https://example.invalid/data", Parser: "clahs"},
		} {
			cat := Category{Name: "sample"}
			if field == "upstreams" {
				cat.Upstreams = []Upstream{source}
			} else {
				cat.RemoveURLs = []Upstream{source}
			}
			cfg := Config{Categories: []Category{cat}}
			if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "sample") || !strings.Contains(err.Error(), field+"[1]") {
				t.Errorf("%s %+v: expected indexed source error, got %v", field, source, err)
			}
		}
	}
	cfg := Config{Categories: []Category{{Name: "ok", Upstreams: []Upstream{{URL: "https://example.invalid/list?format=1"}}, RemoveURLs: []Upstream{{URL: "http://example.invalid/file", Parser: "hosts"}}}}}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestBadRequestDoesNotPanicOrRetry(t *testing.T) {
	if downloadWithRetry(http.DefaultClient, "https://example.invalid/%zz", t.TempDir()+"/list", 1) {
		t.Fatal("malformed request succeeded")
	}
}
