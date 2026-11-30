package catalogrepo

import (
	"context"
	"errors"
	"fmt"

	sq "github.com/Masterminds/squirrel"
	"github.com/dmamontov/periodic-table/apps/backend/internal/models"
	"github.com/dmamontov/periodic-table/apps/backend/internal/models/dataset"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var psql = sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) SaveDraft(ctx context.Context, input *dataset.Dataset) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		id := input.Snapshot.Version

		inserted, err := tx.Exec(ctx, "INSERT INTO catalog_versions (id) VALUES ($1) ON CONFLICT DO NOTHING", id)
		if err != nil || inserted.RowsAffected() == 0 {
			return err
		}

		batch := &pgx.Batch{}

		for _, medium := range input.Snapshot.Media {
			if medium.Size < 1 || medium.Size > dataset.MaxObjectSize {
				return fmt.Errorf("invalid media size for %s", medium.LogicalId)
			}

			batch.Queue("INSERT INTO media_objects (sha256, bytes, content_type) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING",
				medium.Sha256, int32(medium.Size), medium.ContentType)
			batch.Queue("INSERT INTO catalog_media (version_id, kind, logical_id, sha256) VALUES ($1, $2, $3, $4)",
				id, int32(medium.Kind), medium.LogicalId, medium.Sha256)
		}

		if err := tx.SendBatch(ctx, batch).Close(); err != nil {
			return fmt.Errorf("store catalog media: %w", err)
		}

		if err := writeCatalogRows(ctx, tx, id, input.Source); err != nil {
			return fmt.Errorf("store catalog fields: %w", err)
		}

		_, err = loadVersion(ctx, tx, id, false)

		return err
	})
}

func (r *Repository) ActiveVersion(ctx context.Context) (string, error) {
	const query = "SELECT version_id FROM active_catalog WHERE singleton"

	var version string

	err := r.pool.QueryRow(ctx, query).Scan(&version)

	return version, translateNotFound(err)
}

func (r *Repository) PublishedMedia(ctx context.Context, hash string) (models.MediaObject, error) {
	const query = `
SELECT m.sha256, m.bytes, m.content_type FROM media_objects m
WHERE m.sha256 = $1 AND EXISTS (
    SELECT 1 FROM catalog_media cm JOIN catalog_versions v ON v.id = cm.version_id
    WHERE cm.sha256 = m.sha256 AND v.published_at IS NOT NULL
)`

	var medium models.MediaObject

	err := r.pool.QueryRow(ctx, query, hash).Scan(&medium.Sha256, &medium.Bytes, &medium.ContentType)

	return medium, translateNotFound(err)
}

func (r *Repository) ActiveSpectrumHash(ctx context.Context, id string) (string, error) {
	const query = `
SELECT m.sha256 FROM catalog_media m
JOIN catalog_versions v ON v.id = m.version_id
LEFT JOIN active_catalog a ON a.version_id = m.version_id
WHERE m.kind = 4 AND m.logical_id = $1 AND v.published_at IS NOT NULL
ORDER BY (a.version_id IS NOT NULL) DESC, v.published_at DESC, v.id
LIMIT 1`

	var hash string

	err := r.pool.QueryRow(ctx, query, id).Scan(&hash)

	return hash, translateNotFound(err)
}

func (r *Repository) Activate(ctx context.Context, id string, initialOnly bool) error {
	const query = `
WITH activated AS (
    INSERT INTO active_catalog (singleton, version_id)
    SELECT true, candidate.id FROM catalog_versions candidate WHERE candidate.id = $1
    ON CONFLICT (singleton) DO UPDATE SET version_id = EXCLUDED.version_id
    WHERE NOT $2::boolean
    RETURNING version_id
)
UPDATE catalog_versions v SET published_at = COALESCE(v.published_at, now())
FROM activated WHERE v.id = activated.version_id`

	result, err := r.pool.Exec(ctx, query, id, initialOnly)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 && !initialOnly {
		return errors.New("catalog version does not exist")
	}

	return nil
}

func translateNotFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return models.ErrNotFound
	}

	return err
}
