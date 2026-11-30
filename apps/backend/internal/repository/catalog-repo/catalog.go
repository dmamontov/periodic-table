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

// SaveEditedVersion publishes the complete snapshot only if the version the operator edited is still active.
func (r *Repository) SaveEditedVersion(ctx context.Context, expected string, input *dataset.Dataset) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var active string
		if err := tx.QueryRow(ctx, "SELECT version_id FROM active_catalog WHERE singleton FOR UPDATE").Scan(&active); err != nil {
			return fmt.Errorf("lock active catalog: %w", err)
		}

		if active != expected {
			return errors.New("the active catalog changed during editing; reopen the command and try again")
		}

		if active == input.Snapshot.Version {
			return nil
		}

		if err := saveVersion(ctx, tx, input); err != nil {
			return err
		}

		const publish = "UPDATE catalog_versions SET published_at = COALESCE(published_at, now()) WHERE id = $1"
		if _, err := tx.Exec(ctx, publish, input.Snapshot.Version); err != nil {
			return fmt.Errorf("publish edited catalog: %w", err)
		}

		const activate = "UPDATE active_catalog SET version_id = $1 WHERE singleton"
		if _, err := tx.Exec(ctx, activate, input.Snapshot.Version); err != nil {
			return fmt.Errorf("activate edited catalog: %w", err)
		}

		return nil
	})
}

func saveVersion(ctx context.Context, tx pgx.Tx, input *dataset.Dataset) error {
	id := input.Snapshot.Version

	inserted, err := tx.Exec(ctx, "INSERT INTO catalog_versions (id) VALUES ($1) ON CONFLICT DO NOTHING", id)
	if err != nil {
		return fmt.Errorf("store catalog version: %w", err)
	}

	if inserted.RowsAffected() != 0 {
		if err := writeVersionRows(ctx, tx, input); err != nil {
			return err
		}
	}

	_, err = loadVersion(ctx, tx, id, false)

	return err
}

func writeVersionRows(ctx context.Context, tx pgx.Tx, input *dataset.Dataset) error {
	batch := &pgx.Batch{}

	for _, medium := range input.Snapshot.Media {
		if medium.Size < 1 || medium.Size > dataset.MaxObjectSize {
			return fmt.Errorf("invalid media size for %s", medium.LogicalId)
		}

		batch.Queue("INSERT INTO media_objects (sha256, bytes, content_type) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING",
			medium.Sha256, int32(medium.Size), medium.ContentType)
		batch.Queue("INSERT INTO catalog_media (version_id, kind, logical_id, sha256) VALUES ($1, $2, $3, $4)",
			input.Snapshot.Version, int32(medium.Kind), medium.LogicalId, medium.Sha256)
	}

	if err := tx.SendBatch(ctx, batch).Close(); err != nil {
		return fmt.Errorf("store catalog media: %w", err)
	}

	if err := writeCatalogRows(ctx, tx, input.Snapshot.Version, input.Source); err != nil {
		return fmt.Errorf("store catalog fields: %w", err)
	}

	return nil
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

func (r *Repository) ActivateReference(ctx context.Context, id string) error {
	const query = `
WITH activated AS (
    INSERT INTO active_catalog (singleton, version_id)
    SELECT true, candidate.id FROM catalog_versions candidate WHERE candidate.id = $1
    ON CONFLICT (singleton) DO NOTHING
    RETURNING version_id
)
UPDATE catalog_versions v SET published_at = COALESCE(v.published_at, now())
FROM activated WHERE v.id = activated.version_id`

	_, err := r.pool.Exec(ctx, query, id)

	return err
}

func translateNotFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return models.ErrNotFound
	}

	return err
}
