package cli_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fixtureDraft = `{
  "elements": [
    {"symbol":"Fe","name":{"en":"Iron","ru":"Железо","zh":"铁"}},
    {"symbol":"He","name":{"en":"Helium"}}
  ],
  "collection": {"Fe":{"history":[{"physical":{"weight":{"mg":1.23456789012345678}}}]}},
  "wishlist":{"He":[{"isotope":""}]},
  "futureField":{"enabled":false}
}`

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

func setTestEditor(t *testing.T, directory, script string) {
	t.Helper()

	editor := filepath.Join(directory, "editor.sh")
	writeTestFile(t, editor, script)
	t.Setenv("VISUAL", `sh "$PERIODIC_TEST_EDITOR"`)
	t.Setenv("PERIODIC_TEST_EDITOR", editor)
}

func runCollection(ctx context.Context, dir, symbol string, input io.Reader, output io.Writer) error {
	args := []string{"collection", "--draft", dir}
	if symbol != "" {
		args = append(args, symbol)
	}

	return runCommand(ctx, input, output, args...)
}

func readDraft(t *testing.T, path string) (map[string]json.RawMessage, map[string]json.RawMessage) {
	t.Helper()

	var fields, samples map[string]json.RawMessage
	if err := json.Unmarshal(bytesAt(t, path), &fields); err != nil {
		t.Fatal(err)
	}

	if err := json.Unmarshal(fields["collection"], &samples); err != nil {
		t.Fatal(err)
	}

	return fields, samples
}

func TestCollectionEditingPreservesOtherDraftData(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "catalog.json")
	writeTestFile(t, path, fixtureDraft)

	setTestEditor(t, dir, `set -eu
grep -q '1.23456789012345678' "$1"
printf '%s' '{"physical":{"weight":{"mg":0,"approx":false}},"extra":{"x":true}}' > "$1"
`)

	var output bytes.Buffer
	if err := runCollection(t.Context(), dir, "铁", strings.NewReader("e\n"), &output); err != nil {
		t.Fatal(err)
	}

	fields, samples := readDraft(t, path)

	var edited map[string]json.RawMessage
	if err := json.Unmarshal(samples["Fe"], &edited); err != nil || len(edited) != 2 {
		t.Fatalf("edited sample did not round trip: %v", err)
	}

	var before map[string]json.RawMessage
	if err := json.Unmarshal([]byte(fixtureDraft), &before); err != nil {
		t.Fatal(err)
	}

	for key, expected := range before {
		if key == "collection" {
			continue
		}

		var oldJSON, newJSON bytes.Buffer
		if err := errors.Join(json.Compact(&oldJSON, expected), json.Compact(&newJSON, fields[key])); err != nil {
			t.Fatal(err)
		}

		if oldJSON.String() != newJSON.String() {
			t.Errorf("editing changed %s", key)
		}
	}

	if !strings.Contains(output.String(), "Draft saved") {
		t.Fatal("the confirmation was missing")
	}
}

func TestCollectionAddDeleteAndCancel(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "catalog.json")
	writeTestFile(t, path, fixtureDraft)
	setTestEditor(t, dir, "exit 0")

	run := func(symbol, input string) error {
		return runCollection(t.Context(), dir, symbol, strings.NewReader(input), io.Discard)
	}
	if err := run("", "invalid\nHelium\ne\n\n"); err != nil {
		t.Fatal(err)
	}

	baseline := bytesAt(t, path)
	if !bytes.Contains(baseline, []byte(`"He": {}`)) {
		t.Fatal("an empty sample should add a collected element")
	}

	if err := run("Fe", "d\nn\n"); err != nil || !bytes.Equal(baseline, bytesAt(t, path)) {
		t.Fatal("cancelled removal must preserve the draft")
	}

	if err := run("Fe", "d\nyes\n"); err != nil {
		t.Fatal(err)
	}

	if _, samples := readDraft(t, path); len(samples) != 1 || samples["He"] == nil {
		t.Fatal("confirmed removal failed")
	}

	if err := run("Not-an-element", "\n"); err == nil {
		t.Fatal("accepted an unknown element")
	}
}

func TestCollectionRejectsInvalidAndConcurrentEdits(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "catalog.json")
	writeTestFile(t, path, fixtureDraft)

	for _, invalid := range []string{"null", "[]", "{"} {
		setTestEditor(t, dir, `printf '%s' '`+invalid+`' > "$1"`)

		err := runCollection(t.Context(), dir, "Fe", strings.NewReader("e\n"), io.Discard)
		if err == nil || string(bytesAt(t, path)) != fixtureDraft {
			t.Fatal("invalid editor output must preserve the draft")
		}
	}

	t.Setenv("PERIODIC_TEST_DRAFT", path)
	setTestEditor(t, dir, `set -eu
printf '%s' '{"physical":{}}' > "$1"
printf '\n' >> "$PERIODIC_TEST_DRAFT"
`)

	err := runCollection(t.Context(), dir, "Fe", strings.NewReader("e\n"), io.Discard)
	if err == nil || !strings.Contains(err.Error(), "changed") || string(bytesAt(t, path)) != fixtureDraft+"\n" {
		t.Fatal("a concurrent writer must not be overwritten")
	}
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

func TestSpectrumCommandStagesTheOriginal(t *testing.T) {
	dir := t.TempDir()
	original := filepath.Join(dir, "input.xml")
	writeTestFile(t, original, `<ResultDataFile><ResultDataList><ResultData><EnergySpectrum>
<MeasurementTime>60</MeasurementTime>
<EnergyCalibration><Coefficients>
<Coefficient>0</Coefficient><Coefficient>1</Coefficient><Coefficient>0</Coefficient>
</Coefficients></EnergyCalibration>
<Spectrum><DataPoint>4</DataPoint></Spectrum>
</EnergySpectrum></ResultData></ResultDataList></ResultDataFile>`)

	draft := filepath.Join(dir, "draft")

	run := func(id string) error {
		return runCommand(t.Context(), nil, io.Discard, "spectrum", "--draft", draft, original, id)
	}
	if err := run("example"); err != nil {
		t.Fatal(err)
	}

	target := filepath.Join(draft, "media", "collection-spectra", "example.xml")

	expected := bytesAt(t, original)
	if !bytes.Equal(expected, bytesAt(t, target)) {
		t.Fatal("staging must preserve original XML bytes")
	}

	writeTestFile(t, original, "<unrelated/>")

	if run("example") == nil || !bytes.Equal(expected, bytesAt(t, target)) {
		t.Fatal("an invalid measurement must not overwrite a staged file")
	}

	if run("../outside") == nil {
		t.Fatal("an invalid output ID was accepted")
	}
}

func TestProjectMenuShowsHelpWithoutTerminal(t *testing.T) {
	var output bytes.Buffer
	if err := runCommand(t.Context(), strings.NewReader(""), &output); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(output.String(), "Available Commands:") {
		t.Fatal("expected CLI help")
	}
}

func TestReadChoiceCancelsPendingInput(t *testing.T) {
	reader, writer := io.Pipe()
	defer reader.Close()
	defer writer.Close()

	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "catalog.json"), fixtureDraft)

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	if err := runCollection(ctx, dir, "", reader, io.Discard); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancelled input: %v", err)
	}
}
