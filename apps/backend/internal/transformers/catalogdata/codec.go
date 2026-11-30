package catalogdata

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
)

type Object = map[string]any

// Codec uses pgx's existing PostgreSQL text codecs for the catalog's value types.
// Text format keeps encoding independent of each database's assigned type OIDs.
type Codec struct {
	types *pgtype.Map
}

func NewCodec(schema []byte) (*Codec, error) {
	types := pgtype.NewMap()
	records := regexp.MustCompile(`(?s)CREATE TYPE (catalog_\w+) AS \(\n(.*?)\n\);`).FindAllSubmatch(schema, -1)
	field := regexp.MustCompile(`^\s*"(\w+)" ([\w\[\]]+),?$`)
	oid := uint32(80000)

	for _, record := range records {
		name := string(record[1])
		fields := make([]pgtype.CompositeCodecField, 0)

		for _, line := range strings.Split(string(record[2]), "\n") {
			parts := field.FindStringSubmatch(line)
			if parts == nil {
				return nil, fmt.Errorf("invalid field in %s: %s", name, line)
			}

			fieldType, ok := types.TypeForName(postgresTypeName(parts[2]))
			if !ok {
				return nil, fmt.Errorf("unsupported field type %s in %s", parts[2], name)
			}

			fields = append(fields, pgtype.CompositeCodecField{Name: parts[1], Type: fieldType})
		}

		entry := &pgtype.Type{
			Name: name, OID: oid, Codec: &pgtype.CompositeCodec{Fields: fields},
		}
		types.RegisterType(entry)
		types.RegisterType(&pgtype.Type{Name: "_" + name, OID: oid + 1, Codec: &pgtype.ArrayCodec{ElementType: entry}})

		oid += 2
	}

	return &Codec{types: types}, nil
}

func postgresTypeName(name string) string {
	if element, ok := strings.CutSuffix(name, "[]"); ok {
		return "_" + postgresTypeName(element)
	}

	switch name {
	case "smallint":
		return "int2"
	case "boolean":
		return "bool"
	default:
		return name
	}
}

func (c *Codec) Encode(name string, value any) (string, error) {
	field, ok := c.types.TypeForName(postgresTypeName(name))
	if !ok {
		return "", fmt.Errorf("unknown column type %s", name)
	}

	arg, err := typedValue(field, value)
	if err != nil {
		return "", err
	}

	buf, err := c.types.Encode(field.OID, pgtype.TextFormatCode, arg, nil)
	if err != nil {
		return "", fmt.Errorf("encode %s: %w", name, err)
	}

	return string(buf), nil
}

func typedValue(field *pgtype.Type, value any) (any, error) {
	if value == nil {
		return nil, nil
	}

	switch codec := field.Codec.(type) {
	case *pgtype.CompositeCodec:
		return typedRecord(codec, field.Name, value)
	case *pgtype.ArrayCodec:
		items, ok := value.([]any)
		if !ok {
			return nil, fmt.Errorf("expected an array for %s", field.Name)
		}

		result := make([]any, len(items))
		for i, item := range items {
			arg, err := typedValue(codec.ElementType, item)
			if err != nil {
				return nil, err
			}

			result[i] = arg
		}

		return pgtype.FlatArray[any](result), nil
	}

	switch number := value.(type) {
	case json.Number:
		switch field.Name {
		case "int2":
			integer, err := strconv.ParseInt(number.String(), 10, 16)
			if err != nil {
				return nil, fmt.Errorf("invalid small integer: %w", err)
			}

			return int16(integer), nil
		case "numeric":
			var parsed pgtype.Numeric

			if err := parsed.ScanScientific(number.String()); err != nil {
				return nil, fmt.Errorf("invalid decimal: %w", err)
			}

			return parsed, nil
		}
	case string:
		if field.Name == "text" {
			return number, nil
		}
	case bool:
		if field.Name == "bool" {
			return number, nil
		}
	}

	return nil, fmt.Errorf("unexpected value type %T for %s", value, field.Name)
}

func typedRecord(codec *pgtype.CompositeCodec, name string, value any) (pgtype.CompositeFields, error) {
	document, ok := value.(Object)
	if text, isText := value.(string); isText && unionField(name) != "" {
		document, ok = Object{unionField(name): text}, true
	}

	if !ok {
		return nil, fmt.Errorf("expected an object for %s", name)
	}

	result := make(pgtype.CompositeFields, len(codec.Fields))

	for i, field := range codec.Fields {
		child, err := typedValue(field.Type, document[field.Name])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", field.Name, err)
		}

		result[i] = child
	}

	return result, nil
}

func (c *Codec) Decode(name, raw string) (any, error) {
	field, ok := c.types.TypeForName(postgresTypeName(name))
	if !ok {
		return nil, fmt.Errorf("unknown column type %s", name)
	}

	value, err := field.Codec.DecodeValue(c.types, field.OID, pgtype.TextFormatCode, []byte(raw))
	if err != nil {
		return nil, fmt.Errorf("decode %s: %w", name, err)
	}

	return wireValue(field, value), nil
}

func wireValue(field *pgtype.Type, value any) any {
	switch codec := field.Codec.(type) {
	case *pgtype.CompositeCodec:
		document, ok := value.(Object)
		if !ok {
			return nil
		}

		if key := unionField(field.Name); key != "" {
			if plain, ok := document[key].(string); ok {
				return plain
			}
		}

		result := make(Object, len(document))
		for _, attr := range codec.Fields {
			if child := document[attr.Name]; child != nil {
				result[attr.Name] = wireValue(attr.Type, child)
			}
		}

		return result
	case *pgtype.ArrayCodec:
		items, ok := value.([]any)
		if !ok {
			return nil
		}

		result := make([]any, len(items))
		for i, item := range items {
			result[i] = wireValue(codec.ElementType, item)
		}

		return result
	default:
		return value
	}
}

func unionField(name string) string {
	switch name {
	case "catalog_localized_text":
		return "plain"
	case "catalog_partial_date":
		return "exact"
	default:
		return ""
	}
}
