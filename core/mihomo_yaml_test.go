package core

import (
	"os"
	"slices"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestMihomoYAMLPreservesQuotedValues(t *testing.T) {
	withWorkingDirectory(t, t.TempDir())
	cfg := &Config{Global: GlobalConfig{Mihomo: MihomoOutput{Enable: true, SingleFile: true, YAML: true}}}
	const path = "/Applications/Reader's Edition.app/Contents/MacOS/Reader"
	result := &ProcessedResult{
		DomRules: map[string][]string{
			"PROCESS-PATH": {path},
			"DOMAIN-REGEX": {`^news\.[a-z]+$`},
		},
		ExactCounts: make(map[string]int),
	}
	ExportFiles(Category{Name: "sample"}, result, cfg, false)
	data, err := os.ReadFile("publish/mihomo/sample.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var decoded struct{ Payload []string }
	if err := yaml.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("decode %s: %v", data, err)
	}
	want := []string{`DOMAIN-REGEX,^news\.[a-z]+$`, "PROCESS-PATH," + path}
	if !slices.Equal(decoded.Payload, want) {
		t.Fatalf("got %q, want %q", decoded.Payload, want)
	}
}
