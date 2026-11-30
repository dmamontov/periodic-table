package dataset_test

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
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

func fixture() catalogSource {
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

	return catalogSource{
		Elements: elements,
		Collection: map[string]json.RawMessage{
			"Aa": json.RawMessage(`{"history":[{"spectrum":{"id":"example","backgroundSpectrumId":"background"}}]}`),
		},
		Wishlist: map[string]json.RawMessage{"Ab": json.RawMessage(`[{"isotope":"","status":"ordered"}]`)},
	}
}

func build(t *testing.T, input catalogSource) (*dataset.Dataset, error) {
	t.Helper()

	raw, err := json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}

	hash := fmt.Sprintf("%x", sha256.Sum256([]byte(example)))
	size := uint32(len(example))
	kind := catalogv1.MediaKind_MEDIA_KIND_GAMMA_SPECTRUM

	return dataset.Build(raw, []*catalogv1.Media{
		{Kind: kind, LogicalId: "background", Sha256: hash, Size: size, ContentType: "application/xml"},
		{Kind: kind, LogicalId: "example", Sha256: hash, Size: size, ContentType: "application/xml"},
	})
}

func TestBuildDeterministicSnapshot(t *testing.T) {
	input := fixture()

	first, err := build(t, input)
	if err != nil {
		t.Fatal(err)
	}

	if !dataset.ValidHash(first.Snapshot.Version) || len(first.Snapshot.Elements) != 118 ||
		len(first.Snapshot.Media) != 2 ||
		len(first.Snapshot.Collection) != 1 || len(first.Snapshot.Wishlist) != 1 {
		t.Fatalf("unexpected catalog version or data counts")
	}

	var decoded catalogv1.GetCatalogSnapshotResponse
	if err := proto.Unmarshal(first.Encoded, &decoded); err != nil || !proto.Equal(first.Snapshot, &decoded) {
		t.Fatalf("snapshot did not round trip: %v", err)
	}

	input.Elements[0].Base = json.RawMessage(`{"col":1,"row":1,"number":1,"symbol":"Aa"}`)
	input.Elements[0], input.Elements[1] = input.Elements[1], input.Elements[0]

	second, err := build(t, input)
	if err != nil || first.Snapshot.Version != second.Snapshot.Version {
		t.Fatalf("key and element order changed the content address: %v", err)
	}
}

func TestBuildRejectsBrokenCatalogs(t *testing.T) {
	tests := []struct {
		name string
		edit func(*catalogSource)
		want string
	}{
		{"partial reference catalog", func(input *catalogSource) {
			input.Elements = input.Elements[:117]
		}, "expected 118"},
		{"duplicate element", func(input *catalogSource) {
			input.Elements[1].Symbol = "Aa"
		}, "duplicate element"},
		{"missing translation", func(input *catalogSource) {
			delete(input.Elements[0].Name, "zh")
		}, "expected names"},
		{"invalid base", func(input *catalogSource) {
			input.Elements[0].Base = json.RawMessage(`{}`)
		}, "invalid base"},
		{"invalid detail", func(input *catalogSource) {
			input.Elements[0].Detail = json.RawMessage(`{"overview":[]}`)
		}, "cannot unmarshal"},
		{"unknown collection symbol", func(input *catalogSource) {
			input.Collection["Invalid"] = json.RawMessage(`{}`)
		}, "unknown element"},
		{"invalid sample", func(input *catalogSource) {
			input.Collection["Aa"] = json.RawMessage(`[]`)
		}, "invalid collection entry"},
		{"missing background", func(input *catalogSource) {
			input.Collection["Aa"] = json.RawMessage(`{"spectrum":{"id":"example","backgroundSpectrumId":"missing"}}`)
		}, "missing spectrum"},
		{"invalid wishlist", func(input *catalogSource) {
			input.Wishlist["Aa"] = json.RawMessage(`null`)
		}, "invalid wishlist"},
		{"missing image", func(input *catalogSource) {
			input.Elements[0].Detail = json.RawMessage(`{"overview":{"hasImage":true}}`)
		}, "missing element photo"},
		{"missing optical spectrum", func(input *catalogSource) {
			input.Elements[0].Detail = json.RawMessage(`{"overview":{"hasSpectre":true}}`)
		}, "missing optical spectrum"},
		{"missing grid", func(input *catalogSource) {
			input.Elements[0].Detail = json.RawMessage(`{"grid":{"structureCode":"1 | 12"}}`)
		}, "missing crystal structure"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			input := fixture()
			tc.edit(&input)

			if _, err := build(t, input); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %q, got %v", tc.want, err)
			}
		})
	}
}

func TestInvalidCatalogDocument(t *testing.T) {
	for _, bad := range []string{`{"unrecognized":7}`, `{"elements":[]} {}`, "["} {
		if _, err := dataset.Build([]byte(bad), nil); err == nil {
			t.Fatalf("accepted invalid catalog document %q", bad)
		}
	}
}
