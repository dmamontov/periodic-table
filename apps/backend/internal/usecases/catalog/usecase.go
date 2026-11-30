package catalog

import (
	"context"
	"fmt"

	catalogv1 "github.com/dmamontov/periodic-table/apps/backend/gen/catalog/v1"
	"github.com/dmamontov/periodic-table/apps/backend/internal/models/dataset"
)

type catalogRepository interface {
	ActiveVersion(context.Context) (string, error)
	SaveEditedVersion(context.Context, string, *dataset.Dataset) error
	LoadVersion(context.Context, string, bool) (*dataset.Dataset, error)
	ActivateReference(context.Context, string) error
}

type objectRepository interface {
	Put(context.Context, *catalogv1.Media, []byte) error
	VerifyContent(context.Context, *catalogv1.Media) error
}

type UseCase struct {
	catalog catalogRepository
	objects objectRepository
}

func New(catalog catalogRepository, objects objectRepository) *UseCase {
	return &UseCase{catalog: catalog, objects: objects}
}

func (u *UseCase) uploadObjects(ctx context.Context, media []*catalogv1.Media, data map[string][]byte) error {
	for _, medium := range distinctMedia(media) {
		if err := u.objects.Put(ctx, medium, data[medium.Sha256]); err != nil {
			return fmt.Errorf("upload %s: %w", medium.LogicalId, err)
		}
	}

	return nil
}

func distinctMedia(media []*catalogv1.Media) []*catalogv1.Media {
	seen := make(map[string]bool, len(media))

	unique := make([]*catalogv1.Media, 0, len(media))
	for _, medium := range media {
		if !seen[medium.Sha256] {
			unique = append(unique, medium)
			seen[medium.Sha256] = true
		}
	}

	return unique
}
