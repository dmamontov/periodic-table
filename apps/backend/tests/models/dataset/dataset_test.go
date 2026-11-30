package dataset_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	catalogv1 "github.com/dmamontov/periodic-table/apps/backend/gen/catalog/v1"
	"github.com/dmamontov/periodic-table/apps/backend/internal/models/dataset"
	"google.golang.org/protobuf/proto"
)

type catalogSource struct {
	Elements   []elementSource            `json:"elements"`
	Collection map[string]json.RawMessage `json:"collection"`
	Wishlist   map[string]json.RawMessage `json:"wishlist"`
}

type elementSource struct {
	Number int               `json:"number"`
	Symbol string            `json:"symbol"`
	Name   map[string]string `json:"name"`
	Base   json.RawMessage   `json:"base"`
	Detail json.RawMessage   `json:"detail"`
}

func fixture(t *testing.T) (string, catalogSource) {
	t.Helper()

	directory := t.TempDir()
	for _, folder := range []string{"element-images", "element-spectra", "grid-structures", "collection-spectra"} {
		if err := os.MkdirAll(filepath.Join(directory, "media", folder), 0700); err != nil {
			t.Fatal(err)
		}
	}

	elements := make([]elementSource, 118)
	for i := range elements {
		symbol := fmt.Sprintf("%c%c", 'A'+i/26, 'a'+i%26)
		elements[i] = elementSource{
			Number: i + 1, Symbol: symbol,
			Name:   map[string]string{"ru": symbol, "en": symbol, "zh": symbol},
			Base:   json.RawMessage(fmt.Sprintf(`{"symbol":%q,"number":%d,"row":1,"col":1}`, symbol, i+1)),
			Detail: json.RawMessage(`{}`),
		}
	}

	input := catalogSource{
		Elements: elements,
		Collection: map[string]json.RawMessage{
			"Aa": json.RawMessage(`{"history":[{"spectrum":{"id":"example","backgroundSpectrumId":"background"}}]}`),
		},
		Wishlist: map[string]json.RawMessage{"Ab": json.RawMessage(`[{"isotope":"","status":"ordered"}]`)},
	}

	file(t, directory, dataset.ObjectPath(catalogv1.MediaKind_MEDIA_KIND_GAMMA_SPECTRUM, "example"), example)
	file(t, directory, dataset.ObjectPath(catalogv1.MediaKind_MEDIA_KIND_GAMMA_SPECTRUM, "background"), example)

	return directory, input
}

func file(t *testing.T, directory, path, value string) {
	t.Helper()

	if err := os.WriteFile(filepath.Join(directory, path), []byte(value), 0600); err != nil {
		t.Fatal(err)
	}
}

func save(t *testing.T, directory string, input catalogSource) {
	t.Helper()

	raw, err := json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}

	file(t, directory, "catalog.json", string(raw))
}

func TestLoadDeterministicSnapshot(t *testing.T) {
	path, input := fixture(t)
	save(t, path, input)

	first, err := dataset.Load(path)
	if err != nil {
		t.Fatal(err)
	}

	if !dataset.ValidHash(first.Snapshot.Version) || len(first.Snapshot.Elements) != 118 ||
		len(first.Snapshot.Media) != 2 || len(first.Objects) != 1 ||
		len(first.Snapshot.Collection) != 1 || len(first.Snapshot.Wishlist) != 1 {
		t.Fatalf("unexpected catalog version or data counts")
	}

	var decoded catalogv1.GetCatalogSnapshotResponse
	if err := proto.Unmarshal(first.Encoded, &decoded); err != nil || !proto.Equal(first.Snapshot, &decoded) {
		t.Fatalf("snapshot did not round trip: %v", err)
	}

	input.Elements[0].Base = json.RawMessage(`{"col":1,"row":1,"number":1,"symbol":"Aa"}`)
	input.Elements[0], input.Elements[1] = input.Elements[1], input.Elements[0]
	save(t, path, input)

	second, err := dataset.Load(path)
	if err != nil || first.Snapshot.Version != second.Snapshot.Version {
		t.Fatalf("key and element order changed the content address: %v", err)
	}
}

func TestLoadRejectsBrokenCatalogs(t *testing.T) {
	tests := []struct {
		name string
		edit func(*testing.T, string, *catalogSource)
		want string
	}{
		{"partial reference catalog", func(_ *testing.T, _ string, input *catalogSource) {
			input.Elements = input.Elements[:117]
		}, "expected 118"},
		{"duplicate element", func(_ *testing.T, _ string, input *catalogSource) {
			input.Elements[1].Symbol = "Aa"
		}, "duplicate element"},
		{"missing translation", func(_ *testing.T, _ string, input *catalogSource) {
			delete(input.Elements[0].Name, "zh")
		}, "expected names"},
		{"invalid base", func(_ *testing.T, _ string, input *catalogSource) {
			input.Elements[0].Base = json.RawMessage(`{}`)
		}, "invalid base"},
		{"invalid detail", func(_ *testing.T, _ string, input *catalogSource) {
			input.Elements[0].Detail = json.RawMessage(`{"overview":[]}`)
		}, "cannot unmarshal"},
		{"unknown collection symbol", func(_ *testing.T, _ string, input *catalogSource) {
			input.Collection["Invalid"] = json.RawMessage(`{}`)
		}, "unknown element"},
		{"invalid sample", func(_ *testing.T, _ string, input *catalogSource) {
			input.Collection["Aa"] = json.RawMessage(`[]`)
		}, "invalid collection entry"},
		{"missing background", func(_ *testing.T, _ string, input *catalogSource) {
			input.Collection["Aa"] = json.RawMessage(`{"spectrum":{"id":"example","backgroundSpectrumId":"missing"}}`)
		}, "missing spectrum"},
		{"invalid wishlist", func(_ *testing.T, _ string, input *catalogSource) {
			input.Wishlist["Aa"] = json.RawMessage(`null`)
		}, "invalid wishlist"},
		{"missing image", func(_ *testing.T, _ string, input *catalogSource) {
			input.Elements[0].Detail = json.RawMessage(`{"overview":{"hasImage":true}}`)
		}, "missing element photo"},
		{"missing optical spectrum", func(_ *testing.T, _ string, input *catalogSource) {
			input.Elements[0].Detail = json.RawMessage(`{"overview":{"hasSpectre":true}}`)
		}, "missing optical spectrum"},
		{"missing grid", func(_ *testing.T, _ string, input *catalogSource) {
			input.Elements[0].Detail = json.RawMessage(`{"grid":{"structureCode":"1 | 12"}}`)
		}, "missing crystal structure"},
		{"malformed archive", func(t *testing.T, path string, _ *catalogSource) {
			file(t, path, "media/collection-spectra/invalid.xml", "<XML>")
		}, "invalid.xml"},
		{"unrecognized image content", func(t *testing.T, path string, _ *catalogSource) {
			file(t, path, "media/element-images/1.jpg", "not a jpeg")
		}, "expected image/jpeg"},
		{"unrecognized image ID", func(t *testing.T, path string, _ *catalogSource) {
			file(t, path, "media/element-images/999.jpg", "fake")
		}, "invalid numeric media id"},
		{"unrecognized XML ID", func(t *testing.T, path string, _ *catalogSource) {
			file(t, path, "media/collection-spectra/Uppercase.xml", example)
		}, "invalid spectrum id"},
		{"wrong file size", func(t *testing.T, path string, _ *catalogSource) {
			file(t, path, "media/element-images/1.jpg", "")
		}, "invalid file size"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path, input := fixture(t)
			tc.edit(t, path, &input)
			save(t, path, input)

			if _, err := dataset.Load(path); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %q, got %v", tc.want, err)
			}
		})
	}
}

func TestInvalidCatalogFile(t *testing.T) {
	path := t.TempDir()
	if _, err := dataset.Load(filepath.Join(path, "missing")); err == nil {
		t.Fatal("missing draft directory was accepted")
	}

	if _, err := dataset.Load(path); err == nil {
		t.Fatal("missing catalog.json was accepted")
	}

	for _, bad := range []string{`{"unrecognized":7}`, `{"elements":[]} {}`, "["} {
		file(t, path, "catalog.json", bad)

		if _, err := dataset.Load(path); err == nil {
			t.Fatalf("accepted incomplete source %q", bad)
		}
	}
}
