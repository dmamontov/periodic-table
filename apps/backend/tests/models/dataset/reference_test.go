package dataset_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	catalogv1 "github.com/dmamontov/periodic-table/apps/backend/gen/catalog/v1"
	"github.com/dmamontov/periodic-table/apps/backend/internal/models/dataset"
	"github.com/dmamontov/periodic-table/apps/backend/migrations"
)

func TestExportCheckedInReference(t *testing.T) {
	source := filepath.Join("..", "..", "..", migrations.ReferenceMediaDir)

	destination := filepath.Join(t.TempDir(), "new")
	if err := dataset.ExportReference(source, destination); err != nil {
		t.Fatal(err)
	}

	set, err := dataset.Load(destination)
	if err != nil {
		t.Fatal(err)
	}

	snapshot := set.Snapshot
	if snapshot.Version != migrations.ReferenceVersion || len(snapshot.Elements) != 118 || len(snapshot.Media) != 210 ||
		len(snapshot.Collection) != 0 || len(snapshot.Wishlist) != 0 {
		t.Fatalf("unexpected public reference data: %d elements, %d assets, %d collections, %d wishlists",
			len(snapshot.Elements), len(snapshot.Media), len(snapshot.Collection), len(snapshot.Wishlist))
	}

	iron := snapshot.Elements[25]
	if iron.Symbol != "Fe" || iron.Name.En != "Iron" || iron.Name.Ru != "Железо" || iron.Name.Zh != "铁" {
		t.Fatal("expected the real translated element")
	}

	spectra, err := os.ReadDir(filepath.Join(destination, "media", "collection-spectra"))
	if err != nil || len(spectra) != 0 {
		t.Fatalf("seed export must have an empty spectra directory: %v", err)
	}

	if err := dataset.ExportReference(source, destination); err == nil {
		t.Fatal("seed export must refuse to overwrite the draft")
	}

	objects, err := dataset.ReadReferenceObjects(source, snapshot.Media)
	if err != nil || len(objects) != len(set.Objects) {
		t.Fatalf("manifest did not match public assets: %v", err)
	}

	for hash, original := range set.Objects {
		if !bytes.Equal(objects[hash], original) {
			t.Fatalf("manifest resolved wrong bytes for %s", hash)
		}
	}

	first := snapshot.Media[0]
	first.Size++

	if _, err := dataset.ReadReferenceObjects(source, snapshot.Media[:1]); err == nil {
		t.Fatal("accepted a mismatched file")
	}

	first.Kind = catalogv1.MediaKind_MEDIA_KIND_GAMMA_SPECTRUM

	if _, err := dataset.ReadReferenceObjects(source, snapshot.Media[:1]); err == nil {
		t.Fatal("accepted a private media kind")
	}
}

func TestReferenceCleansFailedExport(t *testing.T) {
	dir := t.TempDir()

	destination := filepath.Join(dir, "draft")
	if err := dataset.ExportReference(dir, destination); err == nil {
		t.Fatal("accepted missing media directories")
	}

	if _, err := os.Stat(destination); !os.IsNotExist(err) {
		t.Fatalf("failed export must not leave a draft: %v", err)
	}
}
