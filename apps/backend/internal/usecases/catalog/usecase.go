package catalog

import (
	"context"
	"fmt"
	"io"

	catalogv1 "github.com/dmamontov/periodic-table/apps/backend/gen/catalog/v1"
	"github.com/dmamontov/periodic-table/apps/backend/internal/models/dataset"
)

type catalogRepository interface {
	SaveDraft(context.Context, *dataset.Dataset) error
	LoadVersion(context.Context, string, bool) (*dataset.Dataset, error)
	Activate(context.Context, string, bool) error
}

type objectRepository interface {
	Put(context.Context, *catalogv1.Media, []byte) error
	Verify(context.Context, *catalogv1.Media) error
	VerifyContent(context.Context, *catalogv1.Media) error
	Get(context.Context, string) (io.ReadCloser, error)
}

type UseCase struct {
	catalog catalogRepository
	objects objectRepository
}

func New(catalog catalogRepository, objects objectRepository) *UseCase {
	return &UseCase{catalog: catalog, objects: objects}
}

func (u *UseCase) Import(ctx context.Context, input *dataset.Dataset) error {
	if err := u.uploadObjects(ctx, input.Snapshot.Media, input.Objects); err != nil {
		return err
	}

	return u.catalog.SaveDraft(ctx, input)
}

func (u *UseCase) Publish(ctx context.Context, id string, publishedOnly bool) error {
	version, err := u.catalog.LoadVersion(ctx, id, publishedOnly)
	if err != nil {
		return err
	}

	for _, medium := range distinctMedia(version.Snapshot.Media) {
		if err := u.objects.Verify(ctx, medium); err != nil {
			return fmt.Errorf("verify %s: %w", medium.LogicalId, err)
		}
	}

	return u.catalog.Activate(ctx, id, false)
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
