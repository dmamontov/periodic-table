package cli

import (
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
	"github.com/joho/godotenv"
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
	siteURL := cmd.Flags().String("site-url", "", "canonical website URL (defaults to VITE_SITE_URL)")
	output := cmd.Flags().String("output", "", "destination XML file")
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		address := *siteURL

		if !cmd.Flags().Changed("site-url") {
			var err error

			address, err = sitemapSiteURL()
			if err != nil {
				return err
			}
		}

		out := *output
		if out == "" {
			out = filepath.Join(projectFile("apps/web/public"), "sitemap.xml")
		}

		symbols, err := dataset.ReferenceSymbols()
		if err != nil {
			return err
		}

		count, err := writeSitemap(symbols, address, out)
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

func sitemapSiteURL() (string, error) {
	const key = "VITE_SITE_URL"
	if address, ok := os.LookupEnv(key); ok {
		return address, nil
	}

	directory := filepath.Dir(projectFile("apps/web/.env"))
	for _, name := range []string{".env.production.local", ".env.production", ".env.local", ".env"} {
		values, err := godotenv.Read(filepath.Join(directory, name))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}

		if err != nil {
			return "", fmt.Errorf("read %s: %w", name, err)
		}

		if address, ok := values[key]; ok {
			return address, nil
		}
	}

	return "", errors.New(key + " is required")
}

func writeSitemap(symbols []string, address, output string) (int, error) {
	base, err := url.Parse(address)
	if err != nil || base.Host == "" || (base.Scheme != "https" && base.Scheme != "http") ||
		base.RawQuery != "" || base.Fragment != "" || base.User != nil {
		return 0, errors.New("site URL must be an absolute HTTP or HTTPS URL")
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
