package cli_test

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTestFile(t *testing.T, path, body string) {
	t.Helper()

	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
}

func bytesAt(t *testing.T, path string) []byte {
	t.Helper()

	data, err := os.ReadFile(path) // #nosec G304 -- Test fixture path under t.TempDir.
	if err != nil {
		t.Fatal(err)
	}

	return data
}

func TestSitemapMatchesRoutes(t *testing.T) {
	dir := t.TempDir()
	config := filepath.Join(dir, "site.json")
	dest := filepath.Join(dir, "sitemap.xml")

	writeTestFile(t, config, `{"siteUrl":"https://example.test/subpath/"}`)

	run := func() error {
		return runCommand(t.Context(), nil, io.Discard, "sitemap", "--site-config", config, "--output", dest)
	}
	if err := run(); err != nil {
		t.Fatal(err)
	}

	body := string(bytesAt(t, dest))
	if strings.Count(body, "<loc>") != 119 {
		t.Fatal("expected the home page and 118 element URLs")
	}

	for _, path := range []string{"subpath/", "subpath/element/h", "subpath/element/fe"} {
		if !strings.Contains(body, "<loc>https://example.test/"+path+"</loc>") {
			t.Errorf("missing sitemap URL for %s", path)
		}
	}

	writeTestFile(t, config, `{"siteUrl":"javascript:bad"}`)

	if err := run(); err == nil {
		t.Fatal("accepted an invalid site URL")
	}
}
