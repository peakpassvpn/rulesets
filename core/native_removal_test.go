package core

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestNativeDNSExportsRespectDomainRemovals(t *testing.T) {
	for _, tc := range []struct {
		parser, filename, template, opaque string
	}{
		{"adblock", "sample.txt", "||%s^", "||opaque.example^$third-party"},
		{"dnsmasq", "sample.conf", "server=/%s/192.0.2.1", "cache-size=1000"},
		{"smartdns", "sample.conf", "address /%s/192.0.2.2", "nameserver /opaque.example/group1"},
	} {
		t.Run(tc.parser, func(t *testing.T) {
			withWorkingDirectory(t, t.TempDir())
			for _, dir := range []string{"temp/raw", "remove", "add"} {
				if err := os.MkdirAll(dir, 0755); err != nil {
					t.Fatal(err)
				}
			}
			native := func(domain string) string { return fmt.Sprintf(tc.template, domain) }
			keep := []string{native("keep.example"), native("sub.keep.example"), native("child.exact.example"), tc.opaque}
			drop := []string{native("DROP.example"), native("child.drop.example"), native("exact.example"), native("by-keyword.example")}
			lines := append(slices.Clone(keep), drop...)
			for path, content := range map[string]string{
				"temp/raw/sample_1.txt":    strings.Join(lines, "\n"),
				"remove/sample.list":       "DOMAIN-SUFFIX,drop.example\nEXACT:DOMAIN-SUFFIX,exact.example\n",
				"temp/raw/rm_sample_1.txt": "DOMAIN-KEYWORD,by-keyword\n",
				"add/sample.list":          "DOMAIN-SUFFIX,keep.example\n",
			} {
				if err := os.WriteFile(path, []byte(content), 0644); err != nil {
					t.Fatal(err)
				}
			}
			cat := Category{
				Name: "sample", Upstreams: []Upstream{{URL: "source", Parser: tc.parser}},
				RemoveURLs:     []Upstream{{URL: "removals", Parser: "clash"}},
				PublishAdblock: true, PublishDnsmasq: true, PublishSmartDNS: true,
			}
			cfg := &Config{}
			res := ProcessCategory(cat, cfg)
			if got := res.DomRules["DOMAIN-SUFFIX"]; !slices.Equal(got, []string{"child.exact.example", "keep.example"}) {
				t.Fatalf("unexpected normalized suffixes: %v", got)
			}
			ExportFiles(cat, res, cfg, false)
			content, err := os.ReadFile("publish/" + tc.parser + "/" + tc.filename)
			if err != nil {
				t.Fatal(err)
			}
			output := strings.Split(string(content), "\n")
			for _, line := range drop {
				if slices.Contains(output, line) {
					t.Errorf("removed line returned in native file: %s", line)
				}
			}
			for _, line := range keep {
				if !slices.Contains(output, line) {
					t.Errorf("retained line missing from native file: %s", line)
				}
			}
		})
	}
}

func TestNativeDNSMasqPreservesOtherDomainsOnSharedLine(t *testing.T) {
	withWorkingDirectory(t, t.TempDir())
	if err := os.MkdirAll("temp/raw", 0755); err != nil {
		t.Fatal(err)
	}
	for path, content := range map[string]string{
		"temp/raw/sample_1.txt":    "server=/drop.example/keep.example/192.0.2.1#53 # a/b\naddress=/other.example/DROP.example/0.0.0.0\nlocal=/drop.example/child.drop.example/\n",
		"temp/raw/rm_sample_1.txt": "DOMAIN-SUFFIX,drop.example\n",
	} {
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	cat := Category{
		Name:           "sample",
		Upstreams:      []Upstream{{URL: "source", Parser: "dnsmasq"}},
		RemoveURLs:     []Upstream{{URL: "removals", Parser: "clash"}},
		PublishDnsmasq: true,
	}
	res := ProcessCategory(cat, &Config{})
	if got := res.DomRules["DOMAIN-SUFFIX"]; !slices.Equal(got, []string{"keep.example", "other.example"}) {
		t.Errorf("normalized suffixes = %v", got)
	}
	want := []string{"server=/keep.example/192.0.2.1#53 # a/b", "address=/other.example/0.0.0.0"}
	if !slices.Equal(res.RawDnsmasqRules, want) {
		t.Errorf("got %q, want %q", res.RawDnsmasqRules, want)
	}
}

func TestSharedDnsmasqDirectivesCountAndFilterEachDomain(t *testing.T) {
	withWorkingDirectory(t, t.TempDir())
	if err := os.MkdirAll("temp/raw", 0755); err != nil {
		t.Fatal(err)
	}
	for path, content := range map[string]string{
		"temp/raw/sample_1.txt":    "server=/drop.example/KEEP.example/also-drop.example/192.0.2.1 # list/a\n",
		"temp/raw/rm_sample_1.txt": "local=/drop.example/also-drop.example/\n",
	} {
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	cat := Category{
		Name:       "sample",
		Upstreams:  []Upstream{{URL: "source", Parser: "dnsmasq"}},
		RemoveURLs: []Upstream{{URL: "removals", Parser: "dnsmasq"}},
	}
	res := ProcessCategory(cat, &Config{})
	if res.RawCount != 3 || res.RmCount != 2 || res.FinalCount != 1 {
		t.Errorf("raw = %d, removed = %d, final = %d", res.RawCount, res.RmCount, res.FinalCount)
	}
	if got := res.DomRules["DOMAIN-SUFFIX"]; !slices.Equal(got, []string{"keep.example"}) {
		t.Errorf("suffixes = %v", got)
	}
	if !slices.Equal(res.RawDnsmasqRules, []string{"server=/KEEP.example/192.0.2.1 # list/a"}) {
		t.Errorf("native output = %v", res.RawDnsmasqRules)
	}
}
