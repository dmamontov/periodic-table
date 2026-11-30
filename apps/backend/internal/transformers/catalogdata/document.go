package catalogdata

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type Document struct {
	Elements   []Element         `json:"elements"`
	Collection map[string]Object `json:"collection"`
	Wishlist   map[string][]any  `json:"wishlist"`
}

type Element struct {
	Number int               `json:"number"`
	Symbol string            `json:"symbol"`
	Name   map[string]string `json:"name"`
	Base   Object            `json:"base"`
	Detail Object            `json:"detail"`
}

type ElementRow struct {
	Number int
	Symbol string
	Base   string
	Detail string
	Shape  []string
}

type SampleRow struct {
	Symbol   string
	Role     string
	Data     string
	Spectrum *string
	Back     *string
	Shape    []string
}

func Parse(source []byte) (Document, error) {
	var document Document

	decoder := json.NewDecoder(bytes.NewReader(source))
	decoder.UseNumber()

	if err := decoder.Decode(&document); err != nil {
		return Document{}, fmt.Errorf("decode catalog input: %w", err)
	}

	return document, nil
}

func NewDocument() Document {
	return Document{
		Elements: make([]Element, 0), Collection: make(map[string]Object), Wishlist: make(map[string][]any),
	}
}

func (c *Codec) Element(row ElementRow) (Element, error) {
	base, err := c.Object("catalog_element_base", row.Base)
	if err != nil {
		return Element{}, err
	}

	detail, err := c.Object("catalog_element_detail", row.Detail)
	if err != nil {
		return Element{}, err
	}

	base["number"], base["symbol"] = row.Number, row.Symbol
	element := Element{
		Number: row.Number, Symbol: row.Symbol, Base: base, Detail: detail, Name: make(map[string]string),
	}

	return element, nil
}

func (c *Codec) Object(name, raw string) (Object, error) {
	value, err := c.Decode(name, raw)
	if err != nil {
		return nil, err
	}

	object, ok := value.(Object)
	if !ok {
		return nil, fmt.Errorf("expected %s record", name)
	}

	return object, nil
}

func (c *Codec) Sample(row SampleRow) (Object, error) {
	sample, err := c.Object("catalog_sample", row.Data)
	if err != nil {
		return nil, err
	}

	if spectrum, ok := sample["spectrum"].(Object); ok {
		if row.Spectrum != nil {
			spectrum["id"] = *row.Spectrum
		}

		if row.Back != nil {
			spectrum["backgroundSpectrumId"] = *row.Back
		}
	}

	return sample, nil
}

func (e Element) Restore(shape []string) {
	RestoreShape(Object{"base": e.Base, "detail": e.Detail}, shape)
}

func (e Element) AddIsotope(mass int, abundance *string) {
	group, ok := e.Detail["isotopes"].(Object)
	if !ok {
		group = make(Object)
		e.Detail["isotopes"] = group
	}

	item := Object{"mass": mass}
	if abundance != nil {
		item["abundance"] = *abundance
	}

	Append(group, "isotopes", item)
}

func (e Element) AddCountry(country string, share *string) {
	item := Object{"country": country}
	if share != nil {
		item["share"] = *share
	}

	Append(e.Detail, "productionCountries", item)
}

func Append(doc Object, key string, value Object) {
	items, _ := doc[key].([]any)
	doc[key] = append(items, value)
}

// Shape preserves wire distinctions between an absent field, JSON null, and
// empty containers that have no corresponding child rows.
func Shape(document any) []string {
	result := make([]string, 0)

	appendShape(document, "", &result)
	slices.Sort(result)

	return result
}

func appendShape(value any, path string, out *[]string) {
	switch item := value.(type) {
	case nil:
		*out = append(*out, "n"+path)
	case Object:
		if len(item) == 0 && path != "" {
			*out = append(*out, "o"+path)
		}

		for key, child := range item {
			appendShape(child, path+"/"+key, out)
		}
	case []any:
		if len(item) == 0 && path != "" {
			*out = append(*out, "a"+path)
		}

		for i, child := range item {
			appendShape(child, path+"/"+strconv.Itoa(i), out)
		}
	}
}

func RestoreShape(document any, shape []string) {
	for _, entry := range shape {
		if len(entry) < 3 || entry[1] != '/' {
			continue
		}

		var value any

		switch entry[0] {
		case 'o':
			value = Object{}
		case 'a':
			value = []any{}
		}

		setPath(document, strings.Split(entry[2:], "/"), value)
	}
}

func setPath(parent any, path []string, value any) {
	key, last := path[0], len(path) == 1

	switch node := parent.(type) {
	case Object:
		if last {
			node[key] = value
		} else {
			setPath(node[key], path[1:], value)
		}
	case []any:
		index, err := strconv.Atoi(key)
		if err != nil || index < 0 || index >= len(node) {
			return
		}

		if last {
			node[index] = value
		} else {
			setPath(node[index], path[1:], value)
		}
	}
}

func ObjectList(entry Object, name string) []any {
	items, _ := entry[name].([]any)

	return items
}

func ObjectValue(value any) (Object, error) {
	item, ok := value.(Object)
	if !ok {
		return nil, errors.New("expected object")
	}

	return item, nil
}

func Text(value any) *string {
	text, ok := value.(string)
	if !ok {
		return nil
	}

	return &text
}
