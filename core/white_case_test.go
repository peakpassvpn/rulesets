package core

import (
	"os"
	"slices"
	"testing"
)

func TestMixedCaseExceptionExtraction(t *testing.T) {
	for _, behavior := range []string{"remove", "extract_only"} {
		t.Run(behavior, func(t *testing.T) {
			withWorkingDirectory(t, t.TempDir())
			if err := os.MkdirAll("temp/raw", 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile("temp/raw/sample_1.txt", []byte("||example.org^\n@@||EXAMPLE.org^\n@@||ExAmPlE.org^\n@@|MiXeD.test|\n||keep.test^\n"), 0644); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile("temp/raw/sample_2.txt", []byte("DOMAIN,mixed.test\n"), 0644); err != nil {
				t.Fatal(err)
			}
			cat := Category{Name: "sample", AutoExtractWhite: true, WhiteBehavior: behavior, Upstreams: []Upstream{{URL: "filters", Parser: "adblock"}, {URL: "hosts", Parser: "clash"}}}
			r := ProcessCategory(cat, &Config{})
			if !slices.Equal(r.WhiteDomRules["DOMAIN-SUFFIX"], []string{"example.org"}) || !slices.Equal(r.WhiteDomRules["DOMAIN"], []string{"mixed.test"}) {
				t.Errorf("exception set = %v", r.WhiteDomRules)
			}
			keep := behavior == "extract_only"
			if !slices.Contains(r.DomRules["DOMAIN-SUFFIX"], "keep.test") || slices.Contains(r.DomRules["DOMAIN-SUFFIX"], "example.org") != keep || slices.Contains(r.DomRules["DOMAIN"], "mixed.test") != keep {
				t.Errorf("normalized rules = %v", r.DomRules)
			}
			if !slices.Contains(r.RawWhiteAdblockRules, "@@|MiXeD.test|") {
				t.Error("original exception was lost")
			}
		})
	}
}
