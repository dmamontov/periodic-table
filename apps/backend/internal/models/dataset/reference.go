package dataset

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	catalogv1 "github.com/dmamontov/periodic-table/apps/backend/gen/catalog/v1"
	"github.com/dmamontov/periodic-table/apps/backend/internal/transformers/catalogdata"
)

func ReferenceSource() ([]byte, error) {
	document, err := catalogdata.Reference()
	if err != nil {
		return nil, err
	}

	raw, err := json.Marshal(document)
	if err != nil {
		return nil, fmt.Errorf("encode reference catalog: %w", err)
	}

	return append(raw, '\n'), nil
}

func ReferenceSymbols() ([]string, error) {
	data, err := ReferenceSource()
	if err != nil {
		return nil, err
	}

	reference, err := decodeSource(data)
	if err != nil {
		return nil, err
	}

	symbols := make([]string, 0, len(reference.Elements))
	for _, el := range reference.Elements {
		if !symbolPattern.MatchString(el.Symbol) {
			return nil, fmt.Errorf("invalid reference symbol %q", el.Symbol)
		}

		symbols = append(symbols, el.Symbol)
	}

	return symbols, nil
}

// ExportReference copies the public reference catalog and media into a new draft.
func ExportReference(path, destination string) (err error) {
	data, err := ReferenceSource()
	if err != nil {
		return err
	}

	if err := os.Mkdir(destination, 0700); err != nil {
		return fmt.Errorf("seed export requires a new directory: %w", err)
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, os.RemoveAll(destination))
		}
	}()

	if err := os.WriteFile(filepath.Join(destination, "catalog.json"), data, 0600); err != nil {
		return err
	}

	for _, folder := range []string{"element-images", "element-spectra", "grid-structures"} {
		if err := os.CopyFS(filepath.Join(destination, "media", folder), os.DirFS(filepath.Join(path, "media", folder))); err != nil {
			return fmt.Errorf("copy reference media %s: %w", folder, err)
		}
	}

	return os.Mkdir(filepath.Join(destination, "media", "collection-spectra"), 0700)
}

// ReadReferenceObjects verifies the public files against the migrated snapshot before uploading.
func ReadReferenceObjects(path string, media []*catalogv1.Media) (map[string][]byte, error) {
	root, err := os.OpenRoot(path)
	if err != nil {
		return nil, err
	}
	defer root.Close()

	objects := make(map[string][]byte, len(media))
	for _, medium := range media {
		info, known := mediaTypes[medium.Kind]
		if !known || medium.Kind == catalogv1.MediaKind_MEDIA_KIND_GAMMA_SPECTRUM ||
			medium.ContentType != info.mime || !ValidHash(medium.Sha256) {
			return nil, errors.New("invalid public reference media manifest")
		}

		if err := validateMediaID(medium.Kind, medium.LogicalId); err != nil {
			return nil, err
		}

		path := ObjectPath(medium.Kind, medium.LogicalId)

		data, err := readFile(root, path, MaxObjectSize)
		if err != nil {
			return nil, err
		}

		digest := sha256.Sum256(data)
		if len(data) != int(medium.Size) || hex.EncodeToString(digest[:]) != medium.Sha256 {
			return nil, fmt.Errorf("%s: bytes do not match the migrated SHA-256 and size", path)
		}

		objects[medium.Sha256] = data
	}

	return objects, nil
}
