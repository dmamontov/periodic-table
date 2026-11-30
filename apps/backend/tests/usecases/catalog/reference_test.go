package catalog_test

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	catalogv1 "github.com/dmamontov/periodic-table/apps/backend/gen/catalog/v1"
	"github.com/dmamontov/periodic-table/apps/backend/internal/models/dataset"
	"github.com/dmamontov/periodic-table/apps/backend/internal/usecases/catalog"
	"github.com/dmamontov/periodic-table/apps/backend/migrations"
)

type referenceCatalog struct {
	snapshot *catalogv1.GetCatalogSnapshotResponse
	activate func(string) error
}

func (r referenceCatalog) LoadVersion(_ context.Context, id string, publishedOnly bool) (*dataset.Dataset, error) {
	if id != migrations.ReferenceVersion || publishedOnly {
		return nil, fmt.Errorf("unexpected reference lookup: %s, published only: %t", id, publishedOnly)
	}

	return &dataset.Dataset{Snapshot: r.snapshot}, nil
}

func (r referenceCatalog) ActivateReference(_ context.Context, id string) error {
	return r.activate(id)
}

func (referenceCatalog) ActiveVersion(context.Context) (string, error) {
	return "", errors.New("unexpected active version lookup")
}

func (referenceCatalog) SaveEditedVersion(context.Context, string, *dataset.Dataset) error {
	return errors.New("unexpected edited version write")
}

type referenceObjects struct {
	put           func([]byte) error
	verifyContent func() error
}

func (r referenceObjects) Put(_ context.Context, _ *catalogv1.Media, data []byte) error {
	return r.put(data)
}

func (r referenceObjects) VerifyContent(context.Context, *catalogv1.Media) error {
	return r.verifyContent()
}

func TestPublicMigrationActivatesOnlyAfterVerifyingS3(t *testing.T) {
	t.Parallel()

	const body = "public photo fixture"

	medium := &catalogv1.Media{
		Kind: catalogv1.MediaKind_MEDIA_KIND_ELEMENT_IMAGE, LogicalId: "1", ContentType: "image/jpeg",
		Sha256: fmt.Sprintf("%x", sha256.Sum256([]byte(body))), Size: uint32(len(body)),
	}
	snapshot := &catalogv1.GetCatalogSnapshotResponse{
		Version: migrations.ReferenceVersion, Elements: make([]*catalogv1.Element, 118),
		Media: []*catalogv1.Media{medium},
	}

	dir := t.TempDir()

	file := filepath.Join(dir, "media", "element-images", "1.jpg")
	if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(file, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}

	failure := errors.New("S3 connection closed")

	for _, tc := range []struct {
		name   string
		upload error
		verify error
		want   []string
	}{
		{"upload failed", failure, nil, []string{"upload"}},
		{"read-back failed", nil, failure, []string{"upload", "verify"}},
		{"verified", nil, nil, []string{"upload", "verify", "activate"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls []string

			repository := referenceCatalog{snapshot: snapshot, activate: func(id string) error {
				calls = append(calls, "activate")

				if id != migrations.ReferenceVersion {
					t.Fatal("reference migration must preserve an active version")
				}

				return nil
			}}
			objects := referenceObjects{
				put: func(data []byte) error {
					calls = append(calls, "upload")

					if string(data) != body {
						t.Fatalf("expected original migration bytes, got %q", data)
					}

					return tc.upload
				},
				verifyContent: func() error {
					calls = append(calls, "verify")

					return tc.verify
				},
			}

			wantErr := tc.upload
			if tc.verify != nil {
				wantErr = tc.verify
			}

			if err := catalog.New(repository, objects).InstallReference(t.Context(), dir); !errors.Is(err, wantErr) {
				t.Fatalf("expected error %v, got %v", wantErr, err)
			}

			if !reflect.DeepEqual(calls, tc.want) {
				t.Fatalf("expected operations %v, got %v", tc.want, calls)
			}
		})
	}
}
