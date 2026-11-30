package dataset

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	catalogv1 "github.com/dmamontov/periodic-table/apps/backend/gen/catalog/v1"
	"google.golang.org/protobuf/proto"
)

const MaxObjectSize = 8 << 20
const MaxSnapshotSize = 4 << 20

type Dataset struct {
	Source   []byte
	Snapshot *catalogv1.GetCatalogSnapshotResponse
	Encoded  []byte
	Objects  map[string][]byte
}

type source struct {
	Elements   []sourceElement            `json:"elements"`
	Collection map[string]json.RawMessage `json:"collection"`
	Wishlist   map[string]json.RawMessage `json:"wishlist"`
}

type sourceElement struct {
	Number int               `json:"number"`
	Symbol string            `json:"symbol"`
	Name   map[string]string `json:"name"`
	Base   json.RawMessage   `json:"base"`
	Detail json.RawMessage   `json:"detail"`
}

type mediaType struct {
	folder string
	ext    string
	mime   string
}

var mediaTypes = map[catalogv1.MediaKind]mediaType{
	catalogv1.MediaKind_MEDIA_KIND_ELEMENT_IMAGE:    {"element-images", ".jpg", "image/jpeg"},
	catalogv1.MediaKind_MEDIA_KIND_OPTICAL_SPECTRUM: {"element-spectra", ".webp", "image/webp"},
	catalogv1.MediaKind_MEDIA_KIND_CRYSTAL_GRID:     {"grid-structures", ".gif", "image/gif"},
	catalogv1.MediaKind_MEDIA_KIND_GAMMA_SPECTRUM:   {"collection-spectra", ".xml", "application/xml"},
}

var hashPattern = regexp.MustCompile(`^[a-f0-9]{64}$`)
var symbolPattern = regexp.MustCompile(`^[A-Z][a-z]?$`)
var idPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,95}$`)

func ValidHash(value string) bool { return hashPattern.MatchString(value) }
func ValidID(value string) bool   { return idPattern.MatchString(value) }

func ObjectPath(kind catalogv1.MediaKind, id string) string {
	info := mediaTypes[kind]

	return filepath.Join("media", info.folder, id+info.ext)
}

func Load(path string) (*Dataset, error) {
	root, err := os.OpenRoot(path)
	if err != nil {
		return nil, err
	}
	defer root.Close()

	data, err := readFile(root, "catalog.json", MaxSnapshotSize)
	if err != nil {
		return nil, err
	}

	snapshot := &catalogv1.GetCatalogSnapshotResponse{}

	objects, err := loadMedia(root, snapshot)
	if err != nil {
		return nil, err
	}

	result, err := Build(data, snapshot.Media)
	if err != nil {
		return nil, err
	}

	result.Objects = objects

	return result, nil
}

// Build converts a portable catalog document and its ordered manifest into the v1 response.
func Build(data []byte, media []*catalogv1.Media) (*Dataset, error) {
	input, err := decodeSource(data)
	if err != nil {
		return nil, err
	}

	snapshot := &catalogv1.GetCatalogSnapshotResponse{Media: media}
	if err := loadElements(input, snapshot); err != nil {
		return nil, err
	}

	if err := loadCollection(input, snapshot); err != nil {
		return nil, err
	}

	marshal := proto.MarshalOptions{Deterministic: true}

	encoded, err := marshal.Marshal(snapshot)
	if err != nil {
		return nil, err
	}

	digest := sha256.Sum256(encoded)
	snapshot.Version = hex.EncodeToString(digest[:])

	encoded, err = marshal.Marshal(snapshot)
	if err != nil {
		return nil, err
	}

	if len(encoded) > MaxSnapshotSize {
		return nil, errors.New("catalog snapshot exceeds size limit")
	}

	return &Dataset{Source: data, Snapshot: snapshot, Encoded: encoded}, nil
}

func decodeSource(data []byte) (source, error) {
	var input source

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&input); err != nil {
		return source{}, fmt.Errorf("catalog.json: %w", err)
	}

	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		return source{}, errors.New("unexpected data after catalog.json")
	}

	return input, nil
}

func loadElements(input source, snapshot *catalogv1.GetCatalogSnapshotResponse) error {
	if len(input.Elements) != 118 {
		return fmt.Errorf("expected 118 elements, got %d", len(input.Elements))
	}

	sort.Slice(input.Elements, func(i, j int) bool { return input.Elements[i].Number < input.Elements[j].Number })

	symbols := make(map[string]bool)

	media := make(map[catalogv1.MediaKind]map[string]bool)
	for _, file := range snapshot.Media {
		if media[file.Kind] == nil {
			media[file.Kind] = make(map[string]bool)
		}

		media[file.Kind][file.LogicalId] = true
	}

	for index, item := range input.Elements {
		if item.Number != index+1 || !symbolPattern.MatchString(item.Symbol) || symbols[item.Symbol] {
			return fmt.Errorf("invalid or duplicate element %d %q", item.Number, item.Symbol)
		}

		symbols[item.Symbol] = true
		if item.Name["ru"] == "" || item.Name["en"] == "" || item.Name["zh"] == "" {
			return fmt.Errorf("%s: expected names in ru/en/zh", item.Symbol)
		}

		var base struct {
			Number int    `json:"number"`
			Symbol string `json:"symbol"`
			Row    int    `json:"row"`
			Col    int    `json:"col"`
		}
		if err := json.Unmarshal(item.Base, &base); err != nil || base.Number != item.Number || base.Symbol != item.Symbol ||
			base.Row < 1 || base.Row > 9 || base.Col < 1 || base.Col > 18 || !isObject(item.Detail) {
			return fmt.Errorf("%s: invalid base or detail", item.Symbol)
		}

		if err := validateElementMedia(item, media); err != nil {
			return err
		}

		snapshot.Elements = append(snapshot.Elements, &catalogv1.Element{
			Number: uint32(item.Number), Symbol: item.Symbol, // #nosec G115 -- Number equals its index in the 118-element catalog.
			Name:     &catalogv1.LocalizedName{Ru: item.Name["ru"], En: item.Name["en"], Zh: item.Name["zh"]},
			BaseJson: canonicalJSON(item.Base), DetailJson: canonicalJSON(item.Detail),
		})
	}

	return nil
}

func validateElementMedia(item sourceElement, media map[catalogv1.MediaKind]map[string]bool) error {
	var detail struct {
		Overview struct {
			HasImage    bool `json:"hasImage"`
			HasSpectrum bool `json:"hasSpectre"`
		} `json:"overview"`
		Grid struct {
			Code string `json:"structureCode"`
		} `json:"grid"`
	}
	if err := json.Unmarshal(item.Detail, &detail); err != nil {
		return fmt.Errorf("%s: %w", item.Symbol, err)
	}

	id := strconv.Itoa(item.Number)
	if detail.Overview.HasImage && !media[catalogv1.MediaKind_MEDIA_KIND_ELEMENT_IMAGE][id] {
		return fmt.Errorf("%s: missing element photo", item.Symbol)
	}

	if detail.Overview.HasSpectrum && !media[catalogv1.MediaKind_MEDIA_KIND_OPTICAL_SPECTRUM][id] {
		return fmt.Errorf("%s: missing optical spectrum", item.Symbol)
	}

	for code := range strings.SplitSeq(detail.Grid.Code, "|") {
		code = strings.TrimSpace(code)
		if _, err := strconv.Atoi(code); err == nil && !media[catalogv1.MediaKind_MEDIA_KIND_CRYSTAL_GRID][code] {
			return fmt.Errorf("%s: missing crystal structure %s", item.Symbol, code)
		}
	}

	return nil
}

type spectrumReference struct {
	ID         string `json:"id"`
	Background string `json:"backgroundSpectrumId"`
}

type collectionEntry struct {
	Spectrum   *spectrumReference `json:"spectrum"`
	History    []collectionEntry  `json:"history"`
	Alternates []collectionEntry  `json:"alternates"`
}

func loadCollection(input source, snapshot *catalogv1.GetCatalogSnapshotResponse) error {
	spectra := make(map[string]bool)

	for _, medium := range snapshot.Media {
		if medium.Kind == catalogv1.MediaKind_MEDIA_KIND_GAMMA_SPECTRUM {
			spectra[medium.LogicalId] = true
		}
	}

	for _, element := range snapshot.Elements {
		symbol := element.Symbol
		if raw, ok := input.Collection[symbol]; ok {
			var entry collectionEntry
			if !isObject(raw) || json.Unmarshal(raw, &entry) != nil {
				return fmt.Errorf("%s: invalid collection entry", symbol)
			}

			samples := append([]collectionEntry{entry}, entry.History...)

			samples = append(samples, entry.Alternates...)
			for _, sample := range samples {
				spectrum := sample.Spectrum
				if spectrum != nil && (!spectra[spectrum.ID] || (spectrum.Background != "" && !spectra[spectrum.Background])) {
					return fmt.Errorf("%s: missing spectrum or background XML for %q", symbol, spectrum.ID)
				}
			}

			snapshot.Collection = append(snapshot.Collection, &catalogv1.CollectionEntry{Symbol: symbol, SampleJson: canonicalJSON(raw)})
		}

		if raw, ok := input.Wishlist[symbol]; ok {
			var entries []map[string]json.RawMessage
			if json.Unmarshal(raw, &entries) != nil || entries == nil {
				return fmt.Errorf("%s: invalid wishlist entries", symbol)
			}

			snapshot.Wishlist = append(snapshot.Wishlist, &catalogv1.WishlistEntry{Symbol: symbol, CandidatesJson: canonicalJSON(raw)})
		}
	}

	if len(input.Collection) != len(snapshot.Collection) || len(input.Wishlist) != len(snapshot.Wishlist) {
		return errors.New("collection or wishlist contains unknown element symbols")
	}

	return nil
}

func loadMedia(root *os.Root, snapshot *catalogv1.GetCatalogSnapshotResponse) (map[string][]byte, error) {
	objects := make(map[string][]byte)

	for kind := catalogv1.MediaKind_MEDIA_KIND_ELEMENT_IMAGE; kind <= catalogv1.MediaKind_MEDIA_KIND_GAMMA_SPECTRUM; kind++ {
		info := mediaTypes[kind]
		dir := filepath.Join("media", info.folder)

		file, err := root.Open(dir)
		if err != nil {
			return nil, err
		}

		entries, err := file.ReadDir(-1)

		err = errors.Join(err, file.Close())
		if err != nil {
			return nil, err
		}

		sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })

		for _, entry := range entries {
			if filepath.Ext(entry.Name()) != info.ext {
				continue
			}

			id := entry.Name()[:len(entry.Name())-len(info.ext)]

			relative := ObjectPath(kind, id)
			if err := validateMediaID(kind, id); err != nil {
				return nil, fmt.Errorf("%s: %w", relative, err)
			}

			data, err := readFile(root, relative, MaxObjectSize)
			if err != nil {
				return nil, err
			}

			if kind == catalogv1.MediaKind_MEDIA_KIND_GAMMA_SPECTRUM {
				if err := validateSpectrum(data); err != nil {
					return nil, fmt.Errorf("%s: %w", relative, err)
				}
			} else if actual := http.DetectContentType(data); actual != info.mime {
				return nil, fmt.Errorf("%s: expected %s, detected %s", relative, info.mime, actual)
			}

			digest := sha256.Sum256(data)
			hash := hex.EncodeToString(digest[:])
			objects[hash] = data
			snapshot.Media = append(snapshot.Media, &catalogv1.Media{
				Kind: kind, LogicalId: id, Sha256: hash,
				Size: uint32(len(data)), ContentType: info.mime, // #nosec G115 -- readFile enforces MaxObjectSize.
			})
		}
	}

	return objects, nil
}

func validateMediaID(kind catalogv1.MediaKind, id string) error {
	if kind == catalogv1.MediaKind_MEDIA_KIND_GAMMA_SPECTRUM {
		if !ValidID(id) {
			return errors.New("invalid spectrum id")
		}

		return nil
	}

	number, err := strconv.Atoi(id)
	if err != nil || strconv.Itoa(number) != id || number < 1 || number > 118 ||
		(kind == catalogv1.MediaKind_MEDIA_KIND_CRYSTAL_GRID && number > 12) {
		return errors.New("invalid numeric media id")
	}

	return nil
}

func readFile(root *os.Root, path string, limit int64) ([]byte, error) {
	file, err := root.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return nil, err
	}

	if !info.Mode().IsRegular() || info.Size() < 1 || info.Size() > limit {
		return nil, fmt.Errorf("%s: invalid file size or type", path)
	}

	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err == nil && int64(len(data)) > limit {
		return nil, fmt.Errorf("%s: file exceeds size limit", path)
	}

	return data, err
}

func isObject(raw json.RawMessage) bool {
	return bytes.HasPrefix(bytes.TrimSpace(raw), []byte("{"))
}

func canonicalJSON(raw json.RawMessage) []byte {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber() // Preserve the decimal precision of the source.

	var value any
	if err := decoder.Decode(&value); err != nil {
		panic(err) // The source has already been decoded as valid JSON.
	}

	result, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}

	return result
}
