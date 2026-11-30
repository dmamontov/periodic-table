package dataset_test

import (
	"encoding/json"
	"path/filepath"
	"testing"

	catalogv1 "github.com/dmamontov/periodic-table/apps/backend/gen/catalog/v1"
	"github.com/dmamontov/periodic-table/apps/backend/internal/models/dataset"
	"github.com/dmamontov/periodic-table/apps/backend/migrations"
	"google.golang.org/protobuf/proto"
)

func TestPublicReference(t *testing.T) {
	raw, err := dataset.ReferenceSource()
	if err != nil {
		t.Fatal(err)
	}

	var input catalogSource
	if err := json.Unmarshal(raw, &input); err != nil {
		t.Fatal(err)
	}

	if len(input.Elements) != 118 || len(input.Collection) != 0 || len(input.Wishlist) != 0 {
		t.Fatalf("unexpected public data: %d elements, %d collection entries, %d wishlists",
			len(input.Elements), len(input.Collection), len(input.Wishlist))
	}

	iron := input.Elements[25]
	if iron.Symbol != "Fe" || iron.Name["en"] != "Iron" || iron.Name["ru"] != "Железо" || iron.Name["zh"] != "铁" {
		t.Fatal("expected the real translated element")
	}
}

func TestReferenceMedia(t *testing.T) {
	source := filepath.Join("..", "..", "..", migrations.ReferenceMediaDir)
	photo := &catalogv1.Media{
		Kind: catalogv1.MediaKind_MEDIA_KIND_ELEMENT_IMAGE, LogicalId: "1", ContentType: "image/jpeg",
		Sha256: "2cd0deaf402e6c727df08fc05594781943d19ac1222d5b02ec90ab39d39190f2", Size: 34547,
	}

	objects, err := dataset.ReadReferenceObjects(source, []*catalogv1.Media{photo})
	if err != nil || len(objects[photo.Sha256]) != int(photo.Size) {
		t.Fatalf("read reference photo: %v", err)
	}

	for _, test := range []struct {
		name string
		edit func(*catalogv1.Media)
	}{
		{"wrong size", func(media *catalogv1.Media) { media.Size++ }},
		{"invalid ID", func(media *catalogv1.Media) { media.LogicalId = "999" }},
		{"private XML", func(media *catalogv1.Media) { media.Kind = catalogv1.MediaKind_MEDIA_KIND_GAMMA_SPECTRUM }},
		{"wrong type", func(media *catalogv1.Media) { media.ContentType = "text/plain" }},
	} {
		t.Run(test.name, func(t *testing.T) {
			bad := proto.CloneOf(photo)
			test.edit(bad)

			if _, err := dataset.ReadReferenceObjects(source, []*catalogv1.Media{bad}); err == nil {
				t.Fatal("accepted invalid reference media")
			}
		})
	}
}
