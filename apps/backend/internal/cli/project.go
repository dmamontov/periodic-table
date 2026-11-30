package cli

import (
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/dmamontov/periodic-table/apps/backend/internal/config"
	"github.com/dmamontov/periodic-table/apps/backend/internal/models/dataset"
	"github.com/dmamontov/periodic-table/apps/backend/migrations"
	"github.com/spf13/cobra"
)

func projectFile(path string) string {
	current, err := os.Getwd()
	if err != nil {
		return path
	}

	for {
		candidate := filepath.Join(current, path)
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}

		parent := filepath.Dir(current)
		if parent == current {
			return path
		}

		current = parent
	}
}

func referenceDirectory() string {
	return config.Value("CATALOG_SEED_DIR", projectFile(filepath.Join("apps/backend", migrations.ReferenceMediaDir)))
}

func newSitemapCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "sitemap", Short: "Generate the site's element sitemap", Args: cobra.NoArgs}
	config := cmd.Flags().String("site-config", "", "JSON file with a siteUrl property")
	output := cmd.Flags().String("output", "", "destination XML file")
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		configPath := *config
		if configPath == "" {
			configPath = projectFile("apps/web/src/data/site-url.json")
		}

		out := *output
		if out == "" {
			out = filepath.Join(projectFile("apps/web/public"), "sitemap.xml")
		}

		symbols, err := dataset.ReferenceSymbols()
		if err != nil {
			return err
		}

		count, err := writeSitemap(symbols, configPath, out)
		if err != nil {
			return err
		}

		fmt.Fprintf(cmd.OutOrStdout(), "Wrote %s (%d URLs)\n", out, count)

		return nil
	}

	return cmd
}

type sitemapEntry struct {
	Location string `xml:"loc"`
	Priority string `xml:"priority"`
}

type sitemap struct {
	XMLName   xml.Name       `xml:"urlset"`
	Namespace string         `xml:"xmlns,attr"`
	URLs      []sitemapEntry `xml:"url"`
}

func writeSitemap(symbols []string, config, output string) (int, error) {
	data, err := os.ReadFile(config) // #nosec G304 -- Local sitemap config supplied by the operator.
	if err != nil {
		return 0, err
	}

	var site struct {
		URL string `json:"siteUrl"`
	}
	if err := json.Unmarshal(data, &site); err != nil {
		return 0, err
	}

	base, err := url.Parse(site.URL)
	if err != nil || base.Host == "" || (base.Scheme != "https" && base.Scheme != "http") ||
		base.RawQuery != "" || base.Fragment != "" || base.User != nil {
		return 0, errors.New("siteUrl must be an absolute HTTP or HTTPS URL")
	}

	document := sitemap{Namespace: "http://www.sitemaps.org/schemas/sitemap/0.9"}

	document.URLs = append(document.URLs, sitemapEntry{Location: strings.TrimRight(base.String(), "/") + "/", Priority: "1.0"})
	for _, symbol := range symbols {
		document.URLs = append(document.URLs, sitemapEntry{
			Location: base.JoinPath("element", strings.ToLower(symbol)).String(), Priority: "0.6",
		})
	}

	body, err := xml.MarshalIndent(document, "", "  ")
	if err != nil {
		return 0, err
	}

	if err := writeAtomic(output, append(append([]byte(xml.Header), body...), '\n'), 0644); err != nil {
		return 0, err
	}

	return len(document.URLs), nil
}

func writeAtomic(path string, data []byte, mode os.FileMode) error {
	file, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+"-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())

	_, writeErr := file.Write(data)
	if err := errors.Join(writeErr, file.Chmod(mode), file.Close()); err != nil {
		return err
	}

	return os.Rename(file.Name(), path)
}
