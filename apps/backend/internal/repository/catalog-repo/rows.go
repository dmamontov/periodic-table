package catalogrepo

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/dmamontov/periodic-table/apps/backend/internal/transformers/catalogdata"
	"github.com/jackc/pgx/v5"
)

func writeCatalogRows(ctx context.Context, tx pgx.Tx, id string, source []byte) error {
	document, err := catalogdata.Parse(source)
	if err != nil {
		return err
	}

	codec, err := catalogdata.CatalogCodec()
	if err != nil {
		return err
	}

	batch := &pgx.Batch{}
	if err := queueElements(batch, codec, id, document.Elements); err != nil {
		return err
	}

	if err := queueSamples(batch, codec, id, document.Collection); err != nil {
		return err
	}

	if err := queueWishlist(batch, codec, id, document.Wishlist); err != nil {
		return err
	}

	if err := tx.SendBatch(ctx, batch).Close(); err != nil {
		return fmt.Errorf("insert catalog rows: %w", err)
	}

	return nil
}

func queueElements(batch *pgx.Batch, codec *catalogdata.Codec, id string, rows []catalogdata.Element) error {
	for _, e := range rows {
		base, err := codec.Encode("catalog_element_base", e.Base)
		if err != nil {
			return fmt.Errorf("%s base: %w", e.Symbol, err)
		}

		detail, err := codec.Encode("catalog_element_detail", e.Detail)
		if err != nil {
			return fmt.Errorf("%s detail: %w", e.Symbol, err)
		}

		shape := catalogdata.Shape(catalogdata.Object{"base": e.Base, "detail": e.Detail})
		batch.Queue(`INSERT INTO elements (version_id, atomic_number, symbol, base_data, detail_data, wire_shape)
			VALUES ($1, $2, $3, $4::text::catalog_element_base, $5::text::catalog_element_detail, $6)`,
			id, e.Number, e.Symbol, base, detail, shape)

		for locale, name := range e.Name {
			batch.Queue("INSERT INTO element_translations (version_id, symbol, locale, name) VALUES ($1, $2, $3, $4)",
				id, e.Symbol, locale, name)
		}

		if err := queueElementChildren(batch, id, e); err != nil {
			return fmt.Errorf("%s reference data: %w", e.Symbol, err)
		}
	}

	return nil
}

func queueElementChildren(batch *pgx.Batch, id string, e catalogdata.Element) error {
	group, _ := e.Detail["isotopes"].(catalogdata.Object)
	for i, item := range catalogdata.ObjectList(group, "isotopes") {
		isotope, err := catalogdata.ObjectValue(item)
		if err != nil {
			return err
		}

		mass, ok := isotope["mass"].(json.Number)
		if !ok {
			return fmt.Errorf("isotope %d has no mass number", i+1)
		}

		number, err := mass.Int64()
		if err != nil {
			return fmt.Errorf("parse isotope mass: %w", err)
		}

		batch.Queue("INSERT INTO element_isotopes (version_id, symbol, position, mass, abundance) VALUES ($1, $2, $3, $4, $5)",
			id, e.Symbol, i+1, number, catalogdata.Text(isotope["abundance"]))
	}

	for i, item := range catalogdata.ObjectList(e.Detail, "productionCountries") {
		country, err := catalogdata.ObjectValue(item)
		if err != nil {
			return err
		}

		batch.Queue("INSERT INTO production_countries (version_id, symbol, position, country, share) VALUES ($1, $2, $3, $4, $5)",
			id, e.Symbol, i+1, catalogdata.Text(country["country"]), catalogdata.Text(country["share"]))
	}

	return nil
}

func queueSamples(batch *pgx.Batch, codec *catalogdata.Codec, id string, collection map[string]catalogdata.Object) error {
	for symbol, entry := range collection {
		if err := queueSample(batch, codec, id, symbol, "current", 0, entry, catalogdata.Shape(entry)); err != nil {
			return err
		}

		for _, child := range []struct{ field, role string }{{"history", "history"}, {"alternates", "alternate"}} {
			for i, item := range catalogdata.ObjectList(entry, child.field) {
				sample, err := catalogdata.ObjectValue(item)
				if err != nil {
					return err
				}

				if err := queueSample(batch, codec, id, symbol, child.role, i+1, sample, []string{}); err != nil {
					return err
				}
			}
		}
	}

	return nil
}

func queueSample(
	batch *pgx.Batch, codec *catalogdata.Codec, id, symbol, role string, position int, sample catalogdata.Object, shape []string,
) error {
	record, err := codec.Encode("catalog_sample", sample)
	if err != nil {
		return fmt.Errorf("encode %s %s sample %d: %w", symbol, role, position, err)
	}

	spectrum, _ := sample["spectrum"].(catalogdata.Object)
	batch.Queue(`INSERT INTO collection_samples (version_id, symbol, role, position, spectrum_id, background_id, sample_data, wire_shape)
		VALUES ($1, $2, $3, $4, $5, $6, $7::text::catalog_sample, $8)`,
		id, symbol, role, position, catalogdata.Text(spectrum["id"]), catalogdata.Text(spectrum["backgroundSpectrumId"]), record, shape)

	return nil
}

func queueWishlist(batch *pgx.Batch, codec *catalogdata.Codec, id string, wishlist map[string][]any) error {
	for symbol, entries := range wishlist {
		batch.Queue("INSERT INTO catalog_wishlists (version_id, symbol, wire_shape) VALUES ($1, $2, $3)",
			id, symbol, catalogdata.Shape(entries))

		for i, entry := range entries {
			candidate, err := codec.Encode("catalog_wishlist_candidate", entry)
			if err != nil {
				return fmt.Errorf("encode %s wishlist entry %d: %w", symbol, i+1, err)
			}

			batch.Queue(`INSERT INTO wishlist_entries (version_id, symbol, position, candidate_data)
				VALUES ($1, $2, $3, $4::text::catalog_wishlist_candidate)`, id, symbol, i+1, candidate)
		}
	}

	return nil
}

func readCatalogRows(ctx context.Context, q queryer, id string) ([]byte, error) {
	codec, err := catalogdata.CatalogCodec()
	if err != nil {
		return nil, err
	}

	document := catalogdata.NewDocument()

	document.Elements, err = readElements(ctx, q, codec, id)
	if err != nil {
		return nil, err
	}

	if err := readSamples(ctx, q, codec, id, document.Collection); err != nil {
		return nil, err
	}

	if err := readWishlist(ctx, q, codec, id, document.Wishlist); err != nil {
		return nil, err
	}

	raw, err := json.Marshal(document)
	if err != nil {
		return nil, fmt.Errorf("serialize catalog: %w", err)
	}

	return raw, nil
}

func readElements(ctx context.Context, q queryer, codec *catalogdata.Codec, id string) ([]catalogdata.Element, error) {
	elements := make([]catalogdata.Element, 0)
	bySymbol := make(map[string]catalogdata.Element)
	shapes := make(map[string][]string)

	var row catalogdata.ElementRow

	destinations := []any{&row.Number, &row.Symbol, &row.Base, &row.Detail, &row.Shape}
	if err := eachRow(ctx, q, id, `SELECT atomic_number, symbol, base_data::text, detail_data::text, wire_shape
		FROM elements WHERE version_id = $1 ORDER BY atomic_number`, destinations, func() error {
		e, err := codec.Element(row)
		if err != nil {
			return err
		}

		elements = append(elements, e)
		bySymbol[e.Symbol], shapes[e.Symbol] = e, row.Shape

		return nil
	}); err != nil {
		return nil, fmt.Errorf("read elements: %w", err)
	}

	if err := readElementChildren(ctx, q, id, bySymbol); err != nil {
		return nil, err
	}

	for _, element := range elements {
		element.Restore(shapes[element.Symbol])
	}

	return elements, nil
}

func readElementChildren(ctx context.Context, q queryer, id string, elements map[string]catalogdata.Element) error {
	var (
		symbol, locale, name, country string
		text                          *string
		mass                          int
	)

	if err := eachRow(ctx, q, id, "SELECT symbol, locale, name FROM element_translations WHERE version_id = $1",
		[]any{&symbol, &locale, &name}, func() error {
			elements[symbol].Name[locale] = name

			return nil
		}); err != nil {
		return fmt.Errorf("read element translations: %w", err)
	}

	if err := eachRow(ctx, q, id, "SELECT symbol, mass, abundance FROM element_isotopes WHERE version_id = $1 ORDER BY symbol, position",
		[]any{&symbol, &mass, &text}, func() error {
			elements[symbol].AddIsotope(mass, text)

			return nil
		}); err != nil {
		return fmt.Errorf("read element isotopes: %w", err)
	}

	if err := eachRow(ctx, q, id, "SELECT symbol, country, share FROM production_countries WHERE version_id = $1 ORDER BY symbol, position",
		[]any{&symbol, &country, &text}, func() error {
			elements[symbol].AddCountry(country, text)

			return nil
		}); err != nil {
		return fmt.Errorf("read production countries: %w", err)
	}

	return nil
}

func readSamples(ctx context.Context, q queryer, codec *catalogdata.Codec, id string, collection map[string]catalogdata.Object) error {
	shapes := make(map[string][]string)

	var row catalogdata.SampleRow

	err := eachRow(ctx, q, id, `SELECT symbol, role, sample_data::text, spectrum_id, background_id, wire_shape
		FROM collection_samples WHERE version_id = $1 ORDER BY symbol, (role <> 'current'), position`,
		[]any{&row.Symbol, &row.Role, &row.Data, &row.Spectrum, &row.Back, &row.Shape}, func() error {
			sample, err := codec.Sample(row)
			if err != nil {
				return err
			}

			if row.Role != "current" && collection[row.Symbol] == nil {
				return fmt.Errorf("%s sample has no current entry", row.Symbol)
			}

			switch row.Role {
			case "current":
				collection[row.Symbol] = sample
				shapes[row.Symbol] = row.Shape
			case "history":
				catalogdata.Append(collection[row.Symbol], "history", sample)
			case "alternate":
				catalogdata.Append(collection[row.Symbol], "alternates", sample)
			}

			return nil
		})
	if err != nil {
		return fmt.Errorf("read collection samples: %w", err)
	}

	for symbol, sample := range collection {
		catalogdata.RestoreShape(sample, shapes[symbol])
	}

	return nil
}

func readWishlist(ctx context.Context, q queryer, codec *catalogdata.Codec, id string, wishlist map[string][]any) error {
	shapes := make(map[string][]string)

	var (
		symbol, data string
		shape        []string
	)

	if err := eachRow(ctx, q, id, "SELECT symbol, wire_shape FROM catalog_wishlists WHERE version_id = $1",
		[]any{&symbol, &shape}, func() error {
			wishlist[symbol], shapes[symbol] = make([]any, 0), shape

			return nil
		}); err != nil {
		return fmt.Errorf("read wishlists: %w", err)
	}

	if err := eachRow(ctx, q, id, `SELECT symbol, candidate_data::text FROM wishlist_entries
		WHERE version_id = $1 ORDER BY symbol, position`, []any{&symbol, &data}, func() error {
		item, err := codec.Object("catalog_wishlist_candidate", data)
		if err != nil {
			return err
		}

		wishlist[symbol] = append(wishlist[symbol], item)

		return nil
	}); err != nil {
		return fmt.Errorf("read wishlist entries: %w", err)
	}

	for symbol, entries := range wishlist {
		catalogdata.RestoreShape(entries, shapes[symbol])
	}

	return nil
}

func eachRow(ctx context.Context, db queryer, id, sql string, dst []any, visit func() error) error {
	rows, err := db.Query(ctx, sql, id)
	if err != nil {
		return fmt.Errorf("query catalog rows: %w", err)
	}

	if _, err := pgx.ForEachRow(rows, dst, visit); err != nil {
		return fmt.Errorf("scan catalog rows: %w", err)
	}

	return nil
}
