package core

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestDownloadFormatFollowsSourcePath(t *testing.T) {
	t.Setenv("GITHUB_TOKEN", "")
	const jsonRules = `{"version":3,"rules":[{"domain":["remote.example"]}]}`
	const textRules = "DOMAIN,remote.example"
	for _, tc := range []struct{ url, body string }{
		{"/rules.json", jsonRules},
		{"/rules.JSON?revision=2#part", jsonRules},
		{"/nested/rules%2Ejson#part", jsonRules},
		{"/rules.json?export=.mrs", jsonRules},
		{"/rules.txt?name=rules.json", textRules},
		{"/rules#rules.srs", textRules},
	} {
		t.Run(tc.url, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(tc.body))
			}))
			t.Cleanup(server.Close)
			dest := filepath.Join(t.TempDir(), "raw.txt")
			if !downloadWithRetry(server.Client(), server.URL+tc.url, dest, 1) {
				t.Fatal("download failed")
			}
			got, err := os.ReadFile(dest)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != textRules {
				t.Fatalf("downloaded rules = %q, want %q", got, textRules)
			}
		})
	}
}
