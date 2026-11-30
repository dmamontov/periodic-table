package catalogrepo

import (
	"context"
	"fmt"

	sq "github.com/Masterminds/squirrel"
	catalogv1 "github.com/dmamontov/periodic-table/apps/backend/gen/catalog/v1"
	"github.com/dmamontov/periodic-table/apps/backend/internal/models/dataset"
	"github.com/jackc/pgx/v5"
)

type queryer interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

func (r *Repository) LoadVersion(ctx context.Context, id string, publishedOnly bool) (*dataset.Dataset, error) {
	return loadVersion(ctx, r.pool, id, publishedOnly)
}

func (r *Repository) PublishedSnapshot(ctx context.Context, id string) ([]byte, error) {
	version, err := r.LoadVersion(ctx, id, true)
	if err != nil {
		return nil, err
	}

	return version.Encoded, nil
}

func loadVersion(ctx context.Context, tx queryer, id string, publishedOnly bool) (*dataset.Dataset, error) {
	versionQuery := psql.Select("id").From("catalog_versions").Where(sq.Eq{"id": id})
	if publishedOnly {
		versionQuery = versionQuery.Where(sq.NotEq{"published_at": nil})
	}

	query, args, err := versionQuery.ToSql()
	if err != nil {
		return nil, fmt.Errorf("build catalog version query: %w", err)
	}

	if err := tx.QueryRow(ctx, query, args...).Scan(&id); err != nil {
		return nil, fmt.Errorf("read catalog version: %w", translateNotFound(err))
	}

	document, err := readCatalogRows(ctx, tx, id)
	if err != nil {
		return nil, err
	}

	media, err := readMedia(ctx, tx, id)
	if err != nil {
		return nil, fmt.Errorf("read catalog media: %w", err)
	}

	version, err := dataset.Build(document, media)
	if err != nil {
		return nil, fmt.Errorf("assemble catalog document: %w", err)
	}

	if version.Snapshot.Version != id {
		return nil, fmt.Errorf("reconstructed catalog hash %s does not match %s", version.Snapshot.Version, id)
	}

	return version, nil
}

func readMedia(ctx context.Context, tx queryer, id string) ([]*catalogv1.Media, error) {
	const query = `
SELECT cm.kind, cm.logical_id, m.sha256, m.bytes, m.content_type
FROM catalog_media AS cm JOIN media_objects AS m USING (sha256)
WHERE cm.version_id = $1
ORDER BY cm.kind, (cm.logical_id || '.') COLLATE "C"`

	rows, err := tx.Query(ctx, query, id)
	if err != nil {
		return nil, err
	}

	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (*catalogv1.Media, error) {
		var medium catalogv1.Media

		var kind, size int32
		if err := row.Scan(&kind, &medium.LogicalId, &medium.Sha256, &size, &medium.ContentType); err != nil {
			return nil, err
		}

		if size < 1 || size > dataset.MaxObjectSize {
			return nil, fmt.Errorf("invalid media size for %s", medium.LogicalId)
		}

		medium.Kind, medium.Size = catalogv1.MediaKind(kind), uint32(size)

		return &medium, nil
	})
}
