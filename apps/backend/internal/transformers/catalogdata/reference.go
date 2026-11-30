package catalogdata

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/dmamontov/periodic-table/apps/backend/migrations"
)

func CatalogCodec() (*Codec, error) {
	schema, err := migrations.Schema()
	if err != nil {
		return nil, err
	}

	return NewCodec(schema)
}

// Reference reads the literal INSERT rows for offline tooling. The database
// applies the same file without using this parser.
func Reference() (Document, error) {
	raw, err := migrations.ReferenceSQL()
	if err != nil {
		return Document{}, err
	}

	codec, err := CatalogCodec()
	if err != nil {
		return Document{}, err
	}

	doc := NewDocument()
	elements := make(map[string]Element)
	shapes := make(map[string][]string)
	sql := string(raw)

	if err := eachPublicRow(sql, "elements", 6, func(row []string) error {
		number, err := strconv.Atoi(row[1])
		if err != nil {
			return fmt.Errorf("parse atomic number: %w", err)
		}

		shape, err := codec.Decode("text[]", row[5])
		if err != nil {
			return err
		}

		element, err := codec.Element(ElementRow{Number: number, Symbol: row[2], Base: row[3], Detail: row[4], Shape: nil})
		if err != nil {
			return err
		}

		elements[element.Symbol] = element
		doc.Elements = append(doc.Elements, element)

		if items, ok := shape.([]any); ok {
			for _, item := range items {
				shapes[element.Symbol] = append(shapes[element.Symbol], item.(string))
			}
		}

		return nil
	}); err != nil {
		return Document{}, err
	}

	if err := eachPublicRow(sql, "element_translations", 4, func(row []string) error {
		elements[row[1]].Name[row[2]] = row[3]

		return nil
	}); err != nil {
		return Document{}, err
	}

	if err := eachPublicRow(sql, "element_isotopes", 5, func(row []string) error {
		mass, err := strconv.Atoi(row[3])
		if err != nil {
			return fmt.Errorf("parse isotope mass: %w", err)
		}

		elements[row[1]].AddIsotope(mass, nonNullCell(row[4]))

		return nil
	}); err != nil {
		return Document{}, err
	}

	if err := eachPublicRow(sql, "production_countries", 5, func(row []string) error {
		elements[row[1]].AddCountry(row[3], nonNullCell(row[4]))

		return nil
	}); err != nil {
		return Document{}, err
	}

	for _, element := range doc.Elements {
		element.Restore(shapes[element.Symbol])
	}

	return doc, nil
}

const nullCell = "\x00"

func nonNullCell(cell string) *string {
	if cell == nullCell {
		return nil
	}

	return &cell
}

func eachPublicRow(sql, table string, columns int, visit func([]string) error) error {
	_, input, found := strings.Cut(sql, "\nINSERT INTO "+table+" (")
	if !found {
		return fmt.Errorf("reference migration is missing %s", table)
	}

	_, input, found = strings.Cut(input, ") VALUES\n")
	if !found {
		return fmt.Errorf("reference migration has invalid %s columns", table)
	}

	for {
		input = strings.TrimSpace(input)
		if !strings.HasPrefix(input, "(") {
			return fmt.Errorf("expected %s row", table)
		}

		row, tail, err := literalRow(input[1:], columns)
		if err != nil {
			return fmt.Errorf("read %s: %w", table, err)
		}

		if err := visit(row); err != nil {
			return err
		}

		tail = strings.TrimSpace(tail)

		switch {
		case strings.HasPrefix(tail, ";"):
			return nil
		case strings.HasPrefix(tail, ","):
			input = tail[1:]
		default:
			return fmt.Errorf("expected SQL delimiter after %s row", table)
		}
	}
}

func literalRow(input string, columns int) ([]string, string, error) {
	row := make([]string, 0, columns)

	for column := range columns {
		input = strings.TrimSpace(input)

		var cell string

		if strings.HasPrefix(input, "$v$") {
			var ok bool

			cell, input, ok = strings.Cut(input[3:], "$v$")
			if !ok {
				return nil, "", fmt.Errorf("unterminated literal in column %d", column+1)
			}
		} else {
			end := strings.IndexAny(input, ",)")
			if end < 0 {
				return nil, "", fmt.Errorf("unterminated column %d", column+1)
			}

			cell, input = strings.TrimSpace(input[:end]), input[end:]
			if cell == "NULL" {
				cell = nullCell
			} else if _, err := strconv.Atoi(cell); err != nil {
				return nil, "", fmt.Errorf("unexpected SQL literal in column %d", column+1)
			}
		}

		row = append(row, cell)
		input = strings.TrimSpace(input)

		delimiter := ","
		if column == columns-1 {
			delimiter = ")"
		}

		if !strings.HasPrefix(input, delimiter) {
			return nil, "", fmt.Errorf("unexpected delimiter in column %d", column+1)
		}

		input = input[1:]
	}

	return row, input, nil
}
