package catalog

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	catalogv1 "github.com/dmamontov/periodic-table/apps/backend/gen/catalog/v1"
	"github.com/dmamontov/periodic-table/apps/backend/internal/models/dataset"
)

func (u *UseCase) Export(ctx context.Context, id, path string) error {
	if !dataset.ValidHash(id) {
		return errors.New("invalid catalog version")
	}

	draft, err := u.catalog.LoadVersion(ctx, id, false)
	if err != nil {
		return err
	}

	if err := os.Mkdir(path, 0700); err != nil {
		return fmt.Errorf("export requires a new directory: %w", err)
	}

	for _, kind := range []catalogv1.MediaKind{1, 2, 3, 4} {
		if err := os.MkdirAll(filepath.Join(path, filepath.Dir(dataset.ObjectPath(kind, "_"))), 0700); err != nil {
			return err
		}
	}

	for _, medium := range draft.Snapshot.Media {
		if err := u.exportMedium(ctx, medium, path); err != nil {
			return err
		}
	}

	var formatted bytes.Buffer
	if err := json.Indent(&formatted, draft.Source, "", "  "); err != nil {
		return err
	}

	formatted.WriteByte('\n')

	return os.WriteFile(filepath.Join(path, "catalog.json"), formatted.Bytes(), 0600)
}

func (u *UseCase) exportMedium(ctx context.Context, medium *catalogv1.Media, path string) error {
	object, err := u.objects.Get(ctx, medium.Sha256)
	if err != nil {
		return err
	}
	defer object.Close()

	data, err := io.ReadAll(io.LimitReader(object, int64(medium.Size)+1))
	if err != nil {
		return err
	}

	hash := sha256.Sum256(data)
	if len(data) != int(medium.Size) || hex.EncodeToString(hash[:]) != medium.Sha256 {
		return fmt.Errorf("%s failed checksum verification", medium.LogicalId)
	}

	return os.WriteFile(filepath.Join(path, dataset.ObjectPath(medium.Kind, medium.LogicalId)), data, 0600)
}
