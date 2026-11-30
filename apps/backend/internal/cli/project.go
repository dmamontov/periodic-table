package cli

import (
	"bufio"
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	catalogv1 "github.com/dmamontov/periodic-table/apps/backend/gen/catalog/v1"
	"github.com/dmamontov/periodic-table/apps/backend/internal/config"
	"github.com/dmamontov/periodic-table/apps/backend/internal/models/dataset"
	"github.com/dmamontov/periodic-table/apps/backend/migrations"
	"github.com/spf13/cobra"
)

func addProjectCommands(root, catalog *cobra.Command) {
	root.AddCommand(newSitemapCommand(), newSpectrumCommand(), newCollectionCommand())

	seed := &cobra.Command{Use: "seed DIRECTORY", Short: "Export the public reference catalog to a new draft", Args: cobra.ExactArgs(1)}
	source := seed.Flags().String("source", "", "migration directory containing the public media")
	seed.RunE = func(cmd *cobra.Command, args []string) error {
		if err := dataset.ExportReference(referenceDirectory(*source), args[0]); err != nil {
			return err
		}

		fmt.Fprintln(cmd.OutOrStdout(), "Exported reference catalog to", args[0])

		return nil
	}
	catalog.AddCommand(seed, &cobra.Command{
		Use: "reference", Short: "Print the public reference catalog", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			raw, err := dataset.ReferenceSource()
			if err != nil {
				return err
			}

			if _, err := cmd.OutOrStdout().Write(raw); err != nil {
				return fmt.Errorf("write the public reference catalog: %w", err)
			}

			return nil
		},
	})

	root.RunE = projectMenu
}

func projectMenu(cmd *cobra.Command, _ []string) error {
	in, ok := cmd.InOrStdin().(*os.File)
	if !ok {
		return cmd.Help()
	}

	info, err := in.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		return cmd.Help()
	}

	reader := bufio.NewReader(in)

	fmt.Fprintln(cmd.OutOrStdout(), "1. Manage collection\n2. Stage a spectrum XML\n3. Build sitemap\nEnter to exit")
	fmt.Fprint(cmd.OutOrStdout(), "Project tool: ")

	choice, err := readChoice(cmd.Context(), reader)
	if errors.Is(err, context.Canceled) {
		return nil
	}

	if err != nil {
		return fmt.Errorf("read project tool: %w", err)
	}

	var args []string

	switch choice {
	case "1":
		args = []string{"collection"}
	case "2":
		args = []string{"spectrum"}

		for _, prompt := range []string{"Path to XML: ", "Spectrum ID: "} {
			fmt.Fprint(cmd.OutOrStdout(), prompt)

			value, err := readChoice(cmd.Context(), reader)
			if errors.Is(err, context.Canceled) {
				return nil
			}

			if err != nil {
				return fmt.Errorf("read spectrum prompt: %w", err)
			}

			args = append(args, value)
		}
	case "3":
		args = []string{"sitemap"}
	case "":
		return nil
	default:
		return errors.New("unknown project tool")
	}

	command, commandArgs, err := cmd.Find(args)
	if err != nil {
		return err
	}

	if command.Args != nil {
		if err := command.Args(command, commandArgs); err != nil {
			return err
		}
	}

	command.SetContext(cmd.Context())
	command.SetIn(reader)

	return command.RunE(command, commandArgs)
}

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

func referenceDirectory(explicit string) string {
	if explicit != "" {
		return explicit
	}

	return config.Value("CATALOG_SEED_DIR", projectFile(filepath.Join("apps/backend", migrations.ReferenceMediaDir)))
}

func defaultDraft(explicit string) (string, error) {
	if explicit != "" {
		return explicit, nil
	}

	if directory := os.Getenv("CATALOG_DRAFT_DIR"); directory != "" {
		return directory, nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(home, ".local", "share", "periodic-table", "draft"), nil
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

func newSpectrumCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "spectrum INPUT.xml ID", Short: "Validate and stage the original spectrum XML", Args: cobra.ExactArgs(2)}
	draft := cmd.Flags().String("draft", "", "private draft directory")
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		if !dataset.ValidID(args[1]) {
			return errors.New("invalid spectrum ID")
		}

		directory, err := defaultDraft(*draft)
		if err != nil {
			return err
		}

		data, err := dataset.ReadSpectrum(args[0])
		if err != nil {
			return err
		}

		path := filepath.Join(directory, dataset.ObjectPath(catalogv1.MediaKind_MEDIA_KIND_GAMMA_SPECTRUM, args[1]))
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return err
		}

		if err := writeAtomic(path, data, 0600); err != nil {
			return err
		}

		fmt.Fprintln(cmd.OutOrStdout(), "Staged", path)

		return nil
	}

	return cmd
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
