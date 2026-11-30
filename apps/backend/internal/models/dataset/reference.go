package dataset

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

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

type referenceMediaType struct {
	folder string
	ext    string
	mime   string
}

var referenceMediaTypes = map[catalogv1.MediaKind]referenceMediaType{
	catalogv1.MediaKind_MEDIA_KIND_ELEMENT_IMAGE:    {"element-images", ".jpg", "image/jpeg"},
	catalogv1.MediaKind_MEDIA_KIND_OPTICAL_SPECTRUM: {"element-spectra", ".webp", "image/webp"},
	catalogv1.MediaKind_MEDIA_KIND_CRYSTAL_GRID:     {"grid-structures", ".gif", "image/gif"},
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
		info, known := referenceMediaTypes[medium.Kind]
		if !known || medium.ContentType != info.mime || !ValidHash(medium.Sha256) {
			return nil, errors.New("invalid public reference media manifest")
		}

		if err := validateReferenceMediaID(medium.Kind, medium.LogicalId); err != nil {
			return nil, err
		}

		path := filepath.Join("media", info.folder, medium.LogicalId+info.ext)

		data, err := readObjectFile(root, path)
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

func validateReferenceMediaID(kind catalogv1.MediaKind, id string) error {
	number, err := strconv.Atoi(id)
	if err != nil || strconv.Itoa(number) != id || number < 1 || number > 118 ||
		(kind == catalogv1.MediaKind_MEDIA_KIND_CRYSTAL_GRID && number > 12) {
		return errors.New("invalid numeric media id")
	}

	return nil
}
