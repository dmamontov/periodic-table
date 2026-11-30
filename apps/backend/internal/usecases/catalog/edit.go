package catalog

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	catalogv1 "github.com/dmamontov/periodic-table/apps/backend/gen/catalog/v1"
	"github.com/dmamontov/periodic-table/apps/backend/internal/models/dataset"
	"github.com/dmamontov/periodic-table/apps/backend/internal/transformers/catalogdata"
)

type Edit struct {
	Document catalogdata.Document

	base        string
	media       []*catalogv1.Media
	attachments map[string][]byte
}

func (u *UseCase) OpenEdit(ctx context.Context) (*Edit, error) {
	id, err := u.catalog.ActiveVersion(ctx)
	if err != nil {
		return nil, fmt.Errorf("read active catalog: %w", err)
	}

	version, err := u.catalog.LoadVersion(ctx, id, true)
	if err != nil {
		return nil, err
	}

	document, err := catalogdata.Parse(version.Source)
	if err != nil {
		return nil, err
	}

	return &Edit{
		Document: document, base: id, media: slices.Clone(version.Snapshot.Media), attachments: make(map[string][]byte),
	}, nil
}

// AttachSpectrum preserves the original XML and leaves earlier measurements accessible.
func (edit *Edit) AttachSpectrum(symbol, path string) error {
	sample, ok := edit.Document.Collection[symbol]
	if !ok {
		return fmt.Errorf("%s is not in the collection", symbol)
	}

	data, err := dataset.ReadSpectrum(path)
	if err != nil {
		return err
	}

	hash := fmt.Sprintf("%x", sha256.Sum256(data))
	id := strings.ToLower(symbol) + "-" + hash
	kind := catalogv1.MediaKind_MEDIA_KIND_GAMMA_SPECTRUM

	if current, ok := sample["spectrum"].(catalogdata.Object); ok && current["id"] == id {
		return nil
	}

	exists := slices.ContainsFunc(edit.media, func(medium *catalogv1.Media) bool {
		return medium.Kind == kind && medium.LogicalId == id
	})
	if !exists {
		edit.media = append(edit.media, &catalogv1.Media{
			Kind: kind, LogicalId: id, Sha256: hash,
			Size: uint32(len(data)), ContentType: "application/xml", // #nosec G115 -- ReadSpectrum limits the input to MaxObjectSize.
		})
		edit.attachments[hash] = data
	}

	sample["spectrum"] = catalogdata.Object{"id": id, "filename": filepath.Base(path)}

	return nil
}

func (u *UseCase) SaveEdit(ctx context.Context, edit *Edit) (string, error) {
	source, err := json.Marshal(edit.Document)
	if err != nil {
		return "", fmt.Errorf("encode catalog edit: %w", err)
	}

	// Match the repository's ordering, including IDs where one is a prefix of another.
	slices.SortFunc(edit.media, func(a, b *catalogv1.Media) int {
		if order := cmp.Compare(a.Kind, b.Kind); order != 0 {
			return order
		}

		return strings.Compare(a.LogicalId+".", b.LogicalId+".")
	})

	updated, err := dataset.Build(source, edit.media)
	if err != nil {
		return "", err
	}

	for _, medium := range distinctMedia(edit.media) {
		data, added := edit.attachments[medium.Sha256]
		if !added {
			continue
		}

		if err := u.objects.Put(ctx, medium, data); err != nil {
			return "", fmt.Errorf("upload spectrum: %w", err)
		}

		if err := u.objects.VerifyContent(ctx, medium); err != nil {
			return "", fmt.Errorf("verify spectrum: %w", err)
		}
	}

	if err := u.catalog.SaveEditedVersion(ctx, edit.base, updated); err != nil {
		return "", err
	}

	return updated.Snapshot.Version, nil
}
