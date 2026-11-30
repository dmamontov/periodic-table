package catalog

import (
	"context"
	"errors"
	"fmt"

	"github.com/dmamontov/periodic-table/apps/backend/internal/models/dataset"
	"github.com/dmamontov/periodic-table/apps/backend/migrations"
)

// InstallReference loads the public migration assets into S3 and activates the initial catalog.
func (u *UseCase) InstallReference(ctx context.Context, path string) error {
	id := migrations.ReferenceVersion

	version, err := u.catalog.LoadVersion(ctx, id, false)
	if err != nil {
		return err
	}

	snapshot := version.Snapshot
	if snapshot.Version != id || len(snapshot.Elements) != 118 || len(snapshot.Media) == 0 ||
		len(snapshot.Collection) != 0 || len(snapshot.Wishlist) != 0 {
		return errors.New("invalid migrated public catalog snapshot")
	}

	data, err := dataset.ReadReferenceObjects(path, snapshot.Media)
	if err != nil {
		return err
	}

	if err := u.uploadObjects(ctx, snapshot.Media, data); err != nil {
		return err
	}

	for _, medium := range distinctMedia(snapshot.Media) {
		if err := u.objects.VerifyContent(ctx, medium); err != nil {
			return fmt.Errorf("verify public media %s: %w", medium.LogicalId, err)
		}
	}

	return u.catalog.ActivateReference(ctx, id)
}
